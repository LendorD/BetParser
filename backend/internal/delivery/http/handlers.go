package http

import (
	"encoding/json"
	"errors"
	"io"
	nethttp "net/http"

	"github.com/lendor/betparser/backend/internal/usecase"
)

func (h *Handler) health(w nethttp.ResponseWriter, r *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listTeams(w nethttp.ResponseWriter, r *nethttp.Request) {
	teams, err := h.catalog.ListTeams(r.Context(), parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, teams)
}

func (h *Handler) listTier1Teams(w nethttp.ResponseWriter, r *nethttp.Request) {
	teams, err := h.catalog.ListTier1Teams(r.Context(), parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, teams)
}

func (h *Handler) getTeam(w nethttp.ResponseWriter, r *nethttp.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	team, err := h.catalog.GetTeam(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, team)
}

func (h *Handler) listTeamMatches(w nethttp.ResponseWriter, r *nethttp.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	matches, err := h.catalog.ListTeamMatches(r.Context(), id, parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, matches)
}

func (h *Handler) listMatches(w nethttp.ResponseWriter, r *nethttp.Request) {
	matches, err := h.catalog.ListMatches(r.Context(), parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, matches)
}

func (h *Handler) getMatch(w nethttp.ResponseWriter, r *nethttp.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	match, err := h.catalog.GetMatch(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, match)
}

func (h *Handler) listHeroes(w nethttp.ResponseWriter, r *nethttp.Request) {
	heroes, err := h.catalog.ListHeroes(r.Context(), parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, heroes)
}

func (h *Handler) getHeroStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	hero, err := h.catalog.GetHeroStats(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, hero)
}

func (h *Handler) listHeroDraftStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	opts := parseListOptions(r)
	stats, err := h.stats.HeroDraftStats(r.Context(), opts.TeamIDs, opts.WithDefaults(50, 150).Limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, stats)
}

func (h *Handler) createPrediction(w nethttp.ResponseWriter, r *nethttp.Request) {
	var request usecase.PredictionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, err)
		return
	}

	prediction, err := h.predictions.Create(r.Context(), request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusCreated, prediction)
}

func (h *Handler) getPredictionByMatch(w nethttp.ResponseWriter, r *nethttp.Request) {
	id, err := parseID(r, "match_id")
	if err != nil {
		writeError(w, err)
		return
	}
	prediction, err := h.predictions.GetByMatchID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, prediction)
}

func (h *Handler) syncOpenDota(w nethttp.ResponseWriter, r *nethttp.Request) {
	if h.sync == nil {
		writeError(w, errors.New("sync is not configured"))
		return
	}
	var request usecase.SyncOpenDotaRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, err)
		return
	}

	result, err := h.sync.SyncOpenDota(r.Context(), request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusAccepted, result)
}

func (h *Handler) syncOpenDotaTier1(w nethttp.ResponseWriter, r *nethttp.Request) {
	if h.sync == nil {
		writeError(w, errors.New("sync is not configured"))
		return
	}

	var request usecase.SyncOpenDotaRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, err)
		return
	}

	teams, err := h.catalog.ListTier1Teams(r.Context(), parseListOptions(r))
	if err != nil {
		writeError(w, err)
		return
	}

	request.TeamIDs = make([]int64, 0, len(teams))
	for _, team := range teams {
		request.TeamIDs = append(request.TeamIDs, team.ID)
	}

	result, err := h.sync.SyncOpenDota(r.Context(), request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusAccepted, result)
}

func (h *Handler) syncUpcoming(w nethttp.ResponseWriter, r *nethttp.Request) {
	if h.sync == nil {
		writeError(w, errors.New("sync is not configured"))
		return
	}

	result, err := h.sync.SyncUpcoming(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusAccepted, result)
}
