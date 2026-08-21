package httpapi

import (
	"example.com/task148/sonartrace/internal/model"
	"net/http"
	"time"
)

func (a *API) listTracks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	status := model.NormalizeStatus(r.URL.Query().Get("status"))
	items, err := a.data.ListTracks(ctx, r.URL.Query().Get("array_id"), status)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}

func (a *API) getTrack(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	item, err := a.data.GetTrack(ctx, r.PathValue("id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

func (a *API) trackPoints(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	items, err := a.data.ListTrackPoints(ctx, r.PathValue("id"), parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}

func (a *API) confirmTrack(w http.ResponseWriter, r *http.Request) {
	a.changeTrackStatus(w, r, model.StatusConfirmed)
}

func (a *API) closeTrack(w http.ResponseWriter, r *http.Request) {
	a.changeTrackStatus(w, r, model.StatusClosed)
}

func (a *API) changeTrackStatus(w http.ResponseWriter, r *http.Request, status model.TrackStatus) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	item, err := a.data.GetTrack(ctx, r.PathValue("id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	if !model.CanTransition(item.Status, status) {
		a.writeError(w, model.ErrInvalidObservation)
		return
	}
	item.Status = status
	item.UpdatedAt = nowUTC()
	if err := a.data.UpdateTrack(ctx, item); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

func nowUTC() time.Time { return time.Now().UTC() }

func (a *API) trackSummary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	id := r.PathValue("id")
	t, err := a.data.GetTrack(ctx, id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	points, err := a.data.ListTrackPoints(ctx, id, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	events, err := a.data.ListAnomalies(ctx, id, nil, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	reviews, err := a.data.CountReviews(ctx, t.ArrayID)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, model.TrackSummary{Track: t, Recent: points, Anomalies: events, ReviewCount: reviews})
}
