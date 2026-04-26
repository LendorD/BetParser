package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w nethttp.ResponseWriter, err error) {
	status := nethttp.StatusInternalServerError
	if errors.Is(err, pgx.ErrNoRows) {
		status = nethttp.StatusNotFound
	}
	if err != nil && (err.Error() == "invalid id" || err.Error() == "invalid match_id") {
		status = nethttp.StatusBadRequest
	}
	writeJSON(w, status, errorResponse{Error: err.Error()})
}

func parseID(r *nethttp.Request, key string) (int64, error) {
	value := chi.URLParam(r, key)
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid " + key)
	}
	return id, nil
}

func parseListOptions(r *nethttp.Request) repository.ListOptions {
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))
	return repository.ListOptions{
		Limit:        limit,
		Offset:       offset,
		TeamIDs:      parseTeamIDs(query["team_ids"], query["team_id"]),
		Query:        strings.TrimSpace(query.Get("q")),
		Status:       parseMatchStatus(query.Get("status")),
		UpcomingOnly: parseBool(query.Get("upcoming")),
	}
}

func parseTeamIDs(groups ...[]string) []int64 {
	seen := make(map[int64]struct{})
	ids := make([]int64, 0)

	for _, group := range groups {
		for _, raw := range group {
			for _, part := range strings.Split(raw, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				id, err := strconv.ParseInt(part, 10, 64)
				if err != nil || id <= 0 {
					continue
				}
				if _, ok := seen[id]; ok {
					continue
				}
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}

	return ids
}

func parseMatchStatus(value string) domain.MatchStatus {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(domain.MatchStatusUpcoming):
		return domain.MatchStatusUpcoming
	case string(domain.MatchStatusFinished):
		return domain.MatchStatusFinished
	case string(domain.MatchStatusUnknown):
		return domain.MatchStatusUnknown
	default:
		return ""
	}
}

func parseBool(value string) bool {
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	return err == nil && parsed
}
