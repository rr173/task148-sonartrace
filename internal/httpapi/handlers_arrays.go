package httpapi

import (
	"example.com/task148/sonartrace/internal/model"
	"net/http"
)

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	if err := a.data.Ping(ctx); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (a *API) versionInfo(w http.ResponseWriter, r *http.Request) {
	a.writeJSON(w, http.StatusOK, map[string]string{"version": a.version, "service": "sonartrace"})
}

func (a *API) createArray(w http.ResponseWriter, r *http.Request) {
	var value model.ArrayStation
	if err := decode(r, &value); err != nil {
		a.writeError(w, err)
		return
	}
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	if err := a.data.PutArray(ctx, value); err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusCreated, value)
}

func (a *API) listArrays(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	items, err := a.data.ListArrays(ctx)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}

func (a *API) getArray(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	item, err := a.data.GetArray(ctx, id)
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}

func (a *API) listArrayObservations(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	from, to, err := parseWindow(r)
	if err != nil {
		a.writeError(w, err)
		return
	}
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	items, err := a.data.ListObservations(ctx, id, from, to, parseLimit(r))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, items)
}
