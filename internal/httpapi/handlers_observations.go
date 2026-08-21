package httpapi

import (
	"example.com/task148/sonartrace/internal/model"
	"net/http"
)

func (a *API) ingestObservation(w http.ResponseWriter, r *http.Request) {
	var value model.Observation
	if err := decode(r, &value); err != nil {
		a.writeError(w, err)
		return
	}
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	result, err := a.engine.Ingest(ctx, value)
	if err != nil {
		a.writeError(w, err)
		return
	}
	status := http.StatusCreated
	if result.Duplicate {
		status = http.StatusOK
	}
	a.writeJSON(w, status, result)
}

func (a *API) getObservation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()
	item, err := a.data.GetObservation(ctx, r.PathValue("id"))
	if err != nil {
		a.writeError(w, err)
		return
	}
	a.writeJSON(w, http.StatusOK, item)
}
