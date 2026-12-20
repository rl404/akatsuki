package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/rl404/akatsuki/internal/service"
	"github.com/rl404/akatsuki/internal/utils"
	"github.com/rl404/fairy/log"
	"github.com/rl404/fairy/monitoring/newrelic/middleware"
)

// API contains all functions for api endpoints.
type API struct {
	service service.Service
	nrApp   *newrelic.Application
}

// New to create new api endpoints.
func New(service service.Service, nrApp *newrelic.Application) *API {
	return &API{
		service: service,
		nrApp:   nrApp,
	}
}

// Register to register api routes.
func (api *API) Register(r chi.Router) {
	r.Route("/", func(r chi.Router) {
		r.Use(middleware.NewHTTP(api.nrApp))
		r.Use(log.HTTPMiddlewareWithLog(utils.GetLogger(0), log.APIMiddlewareConfig{Error: true}))
		r.Use(log.HTTPMiddlewareWithLog(utils.GetLogger(1), log.APIMiddlewareConfig{
			RequestHeader:  true,
			RequestBody:    true,
			ResponseHeader: true,
			ResponseBody:   true,
			RawPath:        true,
			Error:          true,
		}))
		r.Use(utils.HTTPRecoverer)

		r.Get("/anime", api.HandleGetAnime)
		r.Get("/anime/{animeID}", api.HandleGetAnimeByID)
		r.Post("/anime/{animeID}/update", api.HandleUpdateAnimeByID)
		r.Get("/anime/{animeID}/history", api.HandleGetAnimeHistoriesByID)

		r.Get("/genres", api.HandleGetGenres)
		r.Get("/genres/{genreID}", api.HandleGetGenreByID)
		r.Get("/genres/{genreID}/history", api.HandleGetGenreHistoriesByID)

		r.Get("/studios", api.HandleGetStudios)
		r.Get("/studios/{studioID}", api.HandleGetStudioByID)
		r.Get("/studios/{studioID}/history", api.HandleGetStudioHistoriesByID)

		r.Get("/user/{username}/anime", api.HandleGetUserAnime)
		r.Get("/user/{username}/anime/relations", api.HandleGetUserAnimeRelations)
		r.Post("/user/{username}/update", api.HandleUpdateUserAnime)
	})
}
