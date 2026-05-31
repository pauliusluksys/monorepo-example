package main

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	db  *sql.DB
	log *slog.Logger
}

func newHandler(dbh *sql.DB) *Handler {
	return &Handler{
		db:  dbh,
		log: slog.With(slog.String("service", "handler")),
	}
}

func (h *Handler) router() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Get("/users", h.getUsers)
	return r
}

func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	org, err := db.OrganizationGetByExternalID(r.Context(), h.db, orgID)
	if err != nil {
		httpresp.DatabaseError(w, err, func(err error) {
			h.log.Error("getting organization", slog.Any("error", err))
		})
		return
	}

	if org == nil {
		httpresp.NotFound(w, "organization")
		return
	}

	config, err := db.GameConfigurationGetByID(r.Context(), h.db, org.Settings.GameConfigID)
	if err != nil {
		httpresp.DatabaseError(w, err, func(err error) {
			h.log.Error("getting game configuration for organization", slog.Any("error", err))
		})
		return
	}

	if config == nil {
		h.log.Error("organization game configuration not found by its ID",
			slog.Any("organizationUUID", org.UUID),
			slog.Int("gameConfigurationID", org.Settings.GameConfigID),
		)

		httpresp.InternalError(w)
		return
	}

	httpresp.Ok(w, public.ModelOrganizationToPublic(*org, config))
}
