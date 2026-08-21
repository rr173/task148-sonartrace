package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
)

type API struct {
	data    *store.Store
	engine  *track.Engine
	version string
	mux     *http.ServeMux
}

func New(data *store.Store, engine *track.Engine, version string) *API {
	a := &API{data: data, engine: engine, version: version, mux: http.NewServeMux()}
	a.registerRoutes()
	return a
}

func (a *API) Handler() http.Handler { return logging(a.mux) }

func (a *API) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *API) writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, model.ErrInvalidArray) || errors.Is(err, model.ErrInvalidObservation) || errors.Is(err, model.ErrTimestampRewind) {
		status = http.StatusBadRequest
	}
	if errors.Is(err, model.ErrUnknownArray) || errors.Is(err, model.ErrTrackNotFound) {
		status = http.StatusNotFound
	}
	a.writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func pathID(path, prefix string) string { return strings.Trim(strings.TrimPrefix(path, prefix), "/") }

func parseLimit(r *http.Request) int {
	v, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if v <= 0 {
		v = 1000
	}
	return v
}

func parseWindow(r *http.Request) (time.Time, time.Time, error) {
	now := time.Now().UTC()
	from := now.Add(-24 * time.Hour)
	to := now
	if raw := r.URL.Query().Get("from"); raw != "" {
		v, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		from = v
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		v, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = v
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, errors.New("window end precedes start")
	}
	return from, to, nil
}

func contextWithTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Sonartrace-Version", "task148")
		next.ServeHTTP(w, r)
	})
}
