package httpapi

import "net/http"

func (a *API) registerRoutes() {
	a.mux.HandleFunc("GET /healthz", a.health)
	a.mux.HandleFunc("GET /readyz", a.ready)
	a.mux.HandleFunc("GET /version", a.versionInfo)
	a.mux.HandleFunc("POST /arrays", a.createArray)
	a.mux.HandleFunc("GET /arrays", a.listArrays)
	a.mux.HandleFunc("GET /arrays/{id}", a.getArray)
	a.mux.HandleFunc("GET /arrays/{id}/observations", a.listArrayObservations)
	a.mux.HandleFunc("POST /observations", a.ingestObservation)
	a.mux.HandleFunc("GET /observations/{id}", a.getObservation)
	a.mux.HandleFunc("GET /tracks", a.listTracks)
	a.mux.HandleFunc("GET /tracks/{id}", a.getTrack)
	a.mux.HandleFunc("GET /tracks/{id}/points", a.trackPoints)
	a.mux.HandleFunc("POST /tracks/{id}/confirm", a.confirmTrack)
	a.mux.HandleFunc("POST /tracks/{id}/close", a.closeTrack)
	a.mux.HandleFunc("GET /tracks/{id}/summary", a.trackSummary)
	a.mux.HandleFunc("GET /anomalies", a.listAnomalies)
	a.mux.HandleFunc("GET /anomalies/{id}", a.getAnomaly)
	a.mux.HandleFunc("POST /anomalies/{id}/confirm", a.confirmAnomaly)
	a.mux.HandleFunc("GET /reviews", a.listReviews)
	a.mux.HandleFunc("GET /export/window", a.exportWindow)
	a.mux.HandleFunc("GET /stats", a.stats)
	a.mux.HandleFunc("POST /state/reload", a.reload)
	_ = http.MethodGet
}
