package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/world"
)

var (
	ErrResponse  = errors.New("invalid model response")
	ErrConfig    = errors.New("model unavailable")
	ErrTemporary = errors.New("transient model failure")
	keyValue     = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	modelID      = regexp.MustCompile(`^gemini-[a-z0-9.-]+$`)
)

type Client struct {
	ledger        store.Ledger
	httpClient    *http.Client
	endpoint, key string
}

func defaultHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       15 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func New(l store.Ledger, paidKey string) Client {
	return Client{
		ledger:     l,
		httpClient: defaultHTTPClient(),
		endpoint:   "https://generativelanguage.googleapis.com/v1beta/models/",
		key:        paidKey,
	}
}

type Request struct {
	Call   store.Call
	Text   string
	Images [][]byte
}

func (c Client) request(ctx context.Context, r Request) (*http.Request, error) {
	limit, output := 12000, 2048
	if r.Call.World {
		limit, output = 4000, 800
	}
	rate, ok := c.ledger.Rates[r.Call.Model]
	if !ok || !modelID.MatchString(r.Call.Model) || !keyValue.MatchString(c.key) || len(r.Images) != r.Call.Photos || len(r.Images) > 4 || r.Call.World && len(r.Images) != 0 {
		return nil, ErrConfig
	}
	if _, err := rate.Maximum(r.Call.World, r.Call.Photos); err != nil {
		return nil, ErrConfig
	}
	if !utf8.ValidString(r.Text) || len(r.Text) == 0 || len(r.Text) > limit {
		return nil, ErrConfig
	}
	parts := []any{map[string]string{"text": r.Text}}
	for _, img := range r.Images {
		if len(img) == 0 || len(img) > 4<<20 {
			return nil, ErrConfig
		}
		parts = append(parts, map[string]any{"inlineData": map[string]any{"mimeType": "image/jpeg", "data": img}})
	}
	maxOutput := int64(output)
	thinkingConfig := map[string]any{"thinkingBudget": rate.Cap}
	if rate.Level != "" {
		// Gemini 4 caps output + thinking together under maxOutputTokens.
		maxOutput = int64(output) + rate.Cap
		thinkingConfig = map[string]any{"thinkingLevel": rate.Level}
	}
	body, err := json.Marshal(map[string]any{"serviceTier": "flex", "contents": []any{map[string]any{"role": "user", "parts": parts}},
		"generationConfig": map[string]any{"responseMimeType": "application/json", "maxOutputTokens": maxOutput, "thinkingConfig": thinkingConfig}})
	if err != nil {
		return nil, ErrConfig
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+r.Call.Model+":generateContent", bytes.NewReader(body))
	if err != nil {
		return nil, ErrConfig
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	return req, nil
}

func (c Client) Generate(ctx context.Context, r Request) ([]byte, error) {
	return c.GenerateWith(ctx, r, nil)
}
func (c Client) GenerateWith(ctx context.Context, r Request, claim func(pgx.Tx) error) ([]byte, error) {
	req, err := c.request(ctx, r)
	if err != nil {
		return nil, err
	}
	id, err := c.ledger.ReserveWith(ctx, r.Call, claim)
	if err != nil {
		return nil, err
	}
	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = defaultHTTPClient()
	}
	data, usage, timedOut, err := send(httpClient, req)
	errCode := failureCode(r.Call.World, ctx, timedOut, err)
	settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if c.ledger.Settle(settle, id, usage, errCode) != nil {
		return nil, ErrTemporary
	}
	if usage != nil {
		rate := c.ledger.Rates[r.Call.Model]
		inCap, outCap := int64(12000)+int64(r.Call.Photos)*budget.PhotoInputTokens, int64(2048)
		if r.Call.World {
			inCap, outCap = 4000, 800
		}
		over := usage.Input > inCap || usage.Output > outCap || usage.Thinking > rate.Cap
		if rate.Level != "" {
			over = usage.Input > inCap || usage.Output+usage.Thinking > outCap+rate.Cap
		}
		if over {
			return nil, ErrResponse
		}
	}
	return data, err
}

func failureCode(isWorld bool, ctx context.Context, timedOut bool, err error) string {
	if err == nil {
		return ""
	}
	if timedOut || errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(budget.ErrCodeTimeout)
	}
	if isWorld {
		return string(world.ErrCodeWorld)
	}
	return string(letters.ErrCodeGeneration)
}

func send(client *http.Client, req *http.Request) ([]byte, *budget.Usage, bool, error) {
	resp, err := client.Do(req)
	if err != nil {
		var netErr net.Error
		timedOut := errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout())
		return nil, nil, timedOut, ErrTemporary
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == 429 || resp.StatusCode >= 500 {
		return nil, nil, false, ErrTemporary
	}
	if resp.StatusCode != 200 {
		return nil, nil, false, ErrConfig
	}
	var result struct {
		Candidates []struct {
			FinishReason string
			Content      struct {
				Parts []struct {
					Text    string
					Thought bool
				}
			}
		}
		UsageMetadata struct {
			PromptTokenCount, CandidatesTokenCount, ThoughtsTokenCount, TotalTokenCount int64
			ServiceTier                                                                 string
		}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &result) != nil {
		return nil, nil, false, ErrResponse
	}
	m := result.UsageMetadata
	if m.ServiceTier != "flex" || m.PromptTokenCount < 1 || m.CandidatesTokenCount < 1 || m.ThoughtsTokenCount < 0 || m.TotalTokenCount != m.PromptTokenCount+m.CandidatesTokenCount+m.ThoughtsTokenCount {
		return nil, nil, false, ErrResponse
	}
	usage := &budget.Usage{Input: m.PromptTokenCount, Output: m.CandidatesTokenCount, Thinking: m.ThoughtsTokenCount}
	if len(result.Candidates) != 1 || result.Candidates[0].FinishReason != "STOP" {
		return nil, usage, false, ErrResponse
	}
	var text []byte
	for _, p := range result.Candidates[0].Content.Parts {
		if !p.Thought {
			text = append(text, p.Text...)
		}
	}
	if !json.Valid(text) {
		return nil, usage, false, ErrResponse
	}
	return text, usage, false, nil
}
