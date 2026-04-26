package http

import (
	nethttp "net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lendor/betparser/backend/internal/usecase"
)

type Handler struct {
	catalog     *usecase.CatalogUseCase
	predictions *usecase.PredictionUseCase
	stats       *usecase.StatsUseCase
	sync        *usecase.SyncUseCase
}

func NewHandler(catalog *usecase.CatalogUseCase, predictions *usecase.PredictionUseCase, stats *usecase.StatsUseCase, sync *usecase.SyncUseCase) *Handler {
	return &Handler{
		catalog:     catalog,
		predictions: predictions,
		stats:       stats,
		sync:        sync,
	}
}

func NewRouter(handler *Handler) nethttp.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors)

	r.Get("/healthz", handler.health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/teams", handler.listTeams)
		r.Get("/teams/tier1", handler.listTier1Teams)
		r.Get("/teams/{id}", handler.getTeam)
		r.Get("/teams/{id}/matches", handler.listTeamMatches)

		r.Get("/matches", handler.listMatches)
		r.Get("/matches/{id}", handler.getMatch)

		r.Get("/heroes", handler.listHeroes)
		r.Get("/heroes/stats", handler.listHeroDraftStats)
		r.Get("/heroes/{id}/stats", handler.getHeroStats)

		r.Post("/predictions", handler.createPrediction)
		r.Get("/predictions/{match_id}", handler.getPredictionByMatch)

		r.Post("/sync/opendota", handler.syncOpenDota)
		r.Post("/sync/opendota/tier1", handler.syncOpenDotaTier1)
		r.Post("/sync/upcoming", handler.syncUpcoming)
	})

	return r
}

func cors(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == nethttp.MethodOptions {
			w.WriteHeader(nethttp.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
