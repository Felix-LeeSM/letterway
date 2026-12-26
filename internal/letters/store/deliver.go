package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/jackc/pgx/v5"
)

type Asset struct {
	Full, Thumb   string
	Width, Height int
}

func (j Job) note(ctx context.Context, tx pgx.Tx, n *letters.Note, kind string, target int64, body letters.Paragraphs) error {
	if n == nil {
		return nil
	}
	if kind == "correction" {
		id, err := strconv.ParseInt(n.Target, 10, 64)
		if err != nil {
			return err
		}
		target = id
		if err = tx.QueryRow(ctx, "SELECT paragraphs FROM letters l JOIN reply_job_inputs i ON l.id=i.letter_id WHERE l.id=$1 AND i.job_id=$2 AND l.thread_id=$3", id, j.ID, j.Thread).Scan(&body); err != nil {
			return err
		}
	}
	original := body.At(n.Paragraph, n.Sentence)
	if original == "" {
		return ErrLost
	}
	_, err := tx.Exec(ctx, `INSERT INTO letter_notes(thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,alt_suggestion,tone_label,explanation,visible_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,now())`, j.Thread, target, kind, n.Paragraph, n.Sentence, original, n.Suggestion, n.Alternative, n.Tone, n.Explanation)
	return err
}

func (w Worker) Deliver(ctx context.Context, assets map[string]map[string]Asset) error {
	var selected int64
	err := pgx.BeginFunc(ctx, w.World.Pool, func(tx pgx.Tx) error {
		var j Job
		var r letters.Reply
		var due, planned time.Time
		err := tx.QueryRow(ctx, `SELECT j.id,t.id,t.user_id,t.persona_id,j.scheduled_write_at,j.actual_written_at,j.deliver_at,j.draft_payload
FROM reply_jobs j JOIN threads t ON t.id=j.thread_id WHERE j.status='scheduled' AND j.deliver_at<=now() AND j.next_attempt_at<=now()
ORDER BY j.deliver_at,j.id LIMIT 1 FOR UPDATE OF t,j SKIP LOCKED`).Scan(&j.ID, &j.Thread, &j.User, &j.Persona, &planned, &j.Written, &due, &r)
		if err != nil {
			return err
		}
		selected = j.ID
		i := w.index(j.Persona)
		if i < 0 || len(r.Body) == 0 {
			return ErrLost
		}
		var text []string
		for _, p := range r.Body {
			text = append(text, strings.Join(p, " "))
		}
		var letter int64
		err = tx.QueryRow(ctx, `INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,sent_at,scheduled_write_at,actual_written_at,deliver_at,delivered_at,reply_job_id)
SELECT $1,coalesce(max(seq),0)+1,'persona',$2,$3,$4,$5,$4,$6,now(),$7 FROM letters WHERE thread_id=$1 RETURNING id`, j.Thread, r.Body, strings.Join(text, "\n\n"), j.Written, planned, due, j.ID).Scan(&letter)
		if err != nil {
			return err
		}
		if r.Photo != "" {
			a, ok := assets[j.Persona][r.Photo]
			if !ok {
				return ErrLost
			}
			_, err = tx.Exec(ctx, `INSERT INTO letter_photos(letter_id,source,catalog_photo_id,object_key,thumb_object_key,width,height) VALUES($1,'persona_catalog',$2,$3,$4,$5,$6)`, letter, r.Photo, a.Full, a.Thumb, a.Width, a.Height)
			if err != nil {
				return err
			}
		}
		if err = j.note(ctx, tx, r.Correction, "correction", letter, r.Body); err != nil {
			return err
		}
		if err = j.note(ctx, tx, r.Nuance, "nuance", letter, r.Body); err != nil {
			return err
		}
		if err = j.apply(ctx, tx, r); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE threads SET unread_count=unread_count+1,last_activity_at=now() WHERE id=$1", j.Thread); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO notifications(user_id,thread_id,kind) VALUES($1,$2,'delivered')", j.User, j.Thread); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE reply_jobs SET status='delivered',draft_payload=NULL WHERE id=$1", j.ID); err != nil {
			return err
		}
		return Queue(ctx, tx, j.Thread, w.World.Roster[i], w.World.Clock())
	})

	if err != nil && selected != 0 {
		retry, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, e := w.World.Pool.Exec(retry, `UPDATE reply_jobs SET next_attempt_at=now()+interval '5 minutes',last_error_code=$2
WHERE id=$1 AND status='scheduled' AND next_attempt_at<=now()`, selected, string(letters.ErrCodeDelivery))
		if e != nil {
			return e
		}
	}
	return err
}
