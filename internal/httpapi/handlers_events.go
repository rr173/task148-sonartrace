package httpapi

import (
	"example.com/task148/sonartrace/internal/model"
	"net/http"
	"strconv"
)

func (a *API) listAnomalies(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	var confirmed *bool
	if raw := r.URL.Query().Get("confirmed"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			a.writeError(w, err)
			return
		}
		confirmed = &v
	}
	items, err := a.data.ListAnomalies(ctx, r.URL.Query().Get("track_id"), confirmed, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}

func (a *API) getAnomaly(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	item, err := a.data.GetAnomaly(ctx, r.PathValue("id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

func (a *API) confirmAnomaly(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	if err := a.data.ConfirmAnomaly(ctx, r.PathValue("id")); err != nil {
		a.writeError(w, err)
		return
	}
	item, err := a.data.GetAnomaly(ctx, r.PathValue("id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

func (a *API) listReviews(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseWindow(r)
	if err != nil {
		a.writeError(w, err)
		return
	}
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	items, err := a.data.ListReviews(ctx, from, to, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}

func (a *API) exportWindow(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseWindow(r)
	if err != nil {
		a.writeError(w, err)
		return
	}
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	tracks, err := a.data.ListTracks(ctx, r.URL.Query().Get("array_id"), "")
	if err != nil {
		a.writeError(w, err)
		return
	}
	points := make([]model.TrackPoint, 0)
	events := make([]model.AnomalyEvent, 0)
	reviews, err := a.data.ListReviews(ctx, from, to, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	// Only keep tracks that have at least one observation point or anomaly
	// evidence inside the window, so historical targets that merely existed
	// outside the window are not mistaken for activity during it.
	active := make([]model.Track, 0, len(tracks))
	for _, t := range tracks {
		hasEvidence := false
		ps, err := a.data.ListTrackPoints(ctx, t.ID, parseLimit(r))
		if err != nil {
			a.writeError(w, err)
			return
		}
		for _, p := range ps {
			if !p.CreatedAt.Before(from) && !p.CreatedAt.After(to) {
				points = append(points, p)
				hasEvidence = true
			}
		}
		es, err := a.data.ListAnomalies(ctx, t.ID, nil, parseLimit(r))
		if err != nil {
			a.writeError(w, err)
			return
		}
		for _, e := range es {
			if !e.ObservedAt.Before(from) && !e.ObservedAt.After(to) {
				events = append(events, e)
				hasEvidence = true
			}
		}
		if hasEvidence {
			active = append(active, t)
		}
	}
	a.writeJSON(w, http.StatusOK, model.WindowResult{From: from, To: to, Tracks: active, Points: points, Anomalies: events, Reviews: reviews})
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	stats, err := a.data.Statistics(ctx, r.URL.Query().Get("array_id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	health, err := a.engine.HealthSnapshot(ctx)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, map[string]any{"statistics": stats, "engine": health})
}

func (a *API) reload(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	if err := a.engine.Recover(ctx); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "reloaded"})
}
