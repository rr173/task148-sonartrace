package httpapi

import (
	"example.com/task148/sonartrace/internal/model"
	"net/http"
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
	// Delegate to the engine so the in-memory active index is updated in lockstep with
	// the persisted status. Updating only the database would leave a closed track in the
	// candidate pool and let the next close-by observation append points to it.
	item, err := a.engine.SetTrackStatus(ctx, r.PathValue("id"), status)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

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
	reviews, err := a.data.CountReviews(ctx)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, model.TrackSummary{Track: t, Recent: points, Anomalies: events, ReviewCount: reviews})
}
