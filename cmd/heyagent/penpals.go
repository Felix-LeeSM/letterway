package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/Felix-LeeSM/heyagent/personas"
)

var errSettings = errors.New("invalid pen pal configuration")

func penpals(ctx context.Context, mux *http.ServeMux, accounts store.Store) error {
	sheets, err := personas.All()
	if err != nil {
		return err
	}
	if err = public.SeedWorld(ctx, accounts.Pool, time.Now(), sheets); err != nil {
		return err
	}
	api := httpapi.API{
		Accounts: accounts,
		Mail:     mail.Store{Pool: accounts.Pool},
		World:    public.Store{Pool: accounts.Pool},
		Budget:   billing.Ledger{Pool: accounts.Pool},
	}
	inbox := httpapi.Mail{API: api, Roster: sheets, Clock: time.Now}
	workerRoster := sheets
	worker := mail.Worker{World: public.Worker{Roster: workerRoster, Pool: accounts.Pool, Clock: time.Now}, Catalog: personas.Works()}
	avatars := map[string]string{}
	assets := map[string]map[string]mail.Asset{}
	if ns := os.Getenv("HEYAGENT_OCI_NAMESPACE"); ns != "" {
		b, e := objectstore.New(ns, os.Getenv("HEYAGENT_OCI_ACCESS_KEY"), os.Getenv("HEYAGENT_OCI_SECRET_KEY"))
		if e != nil {
			return errSettings
		}
		inbox.Storage = objectstore.Store{Bucket: &b, Pool: accounts.Pool}
		worker.Get = b.Get
		go b.Maintain(ctx, accounts.Pool, time.Now)
	}
	if manifest := os.Getenv("HEYAGENT_CATALOG_JSON"); manifest != "" {
		if inbox.Storage.Bucket == nil {
			return errSettings
		}
		specs := make([]photos.CatalogSpec, len(sheets))
		for i, s := range sheets {
			if len(s.PhotoCatalog) != 2 {
				return errSettings
			}
			specs[i] = photos.CatalogSpec{
				PersonaID:     s.PersonaID,
				AvatarPhotoID: s.Profile.AvatarPhotoID,
				PhotoIDs:      [2]string{s.PhotoCatalog[0].PhotoID, s.PhotoCatalog[1].PhotoID},
			}
		}
		validated, e := photos.ValidateCatalog([]byte(manifest), specs)
		if e != nil {
			return errSettings
		}
		avatars = validated.Avatars
		for pid, group := range validated.Attachments {
			assets[pid] = make(map[string]mail.Asset, len(group))
			for id, a := range group {
				assets[pid][id] = mail.Asset{Full: a.Full, Thumb: a.Thumb, Width: a.Width, Height: a.Height}
			}
		}
	} else {
		for i := range workerRoster {
			workerRoster[i].PhotoCatalog = nil
		}
		worker.World.Roster = workerRoster
	}
	inbox.Register(mux)
	languages := map[string]string{}
	for _, s := range sheets {
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	api.RegisterAudit(mux, sheets, os.Getenv("HEYAGENT_PAID_FLEX") == "1")
	api.RegisterAlerts(mux)
	api.RegisterNotes(mux, languages)
	httpapi.Media{API: api, Avatars: avatars, Get: worker.Get}.Register(mux)

	go func(worker mail.Worker) {
		ticks := time.NewTicker(5 * time.Second)
		defer ticks.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks.C:
				_ = worker.Deliver(ctx, assets)
			}
		}
	}(worker)
	if os.Getenv("HEYAGENT_PAID_FLEX") != "1" {
		httpapi.Controls{API: api, Ledger: billing.Ledger{Pool: accounts.Pool}, Worker: worker}.Register(mux)
		return nil
	}
	model, key := os.Getenv("HEYAGENT_MODEL"), os.Getenv("GEMINI_API_KEY")
	var rates budget.Rates
	if key == "" || model == "" || json.Unmarshal([]byte(os.Getenv("HEYAGENT_RATES_JSON")), &rates) != nil {
		return errSettings
	}
	if _, err = rates[model].Maximum(false, 4); err != nil {
		return errSettings
	}
	worker.World.Model = model
	ledger := billing.Ledger{Pool: accounts.Pool, Rates: rates, Reevaluate: worker.ReevaluateBudgetHolds}
	api.Budget = ledger
	worker.World.Client = gemini.New(ledger, key)
	httpapi.Controls{API: api, Ledger: ledger, Worker: worker}.Register(mux)
	go ledger.Maintain(ctx)
	go worker.World.Run(ctx)
	for range 2 {
		go worker.Run(ctx)
	}
	return nil
}
