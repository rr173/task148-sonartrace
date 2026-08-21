package anomaly

import (
	"context"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

type Detector struct {
	rules RuleSet
	data  *store.Store
}

func NewDetector(data *store.Store) *Detector { return &Detector{rules: DefaultRules(), data: data} }

func (d *Detector) Rules() RuleSet { return d.rules }

func (d *Detector) Analyze(ctx context.Context, track model.Track, previous, current model.Observation) []model.AnomalyEvent {
	return d.rules.Evaluate(track, previous, current)
}

func (d *Detector) List(ctx context.Context, trackID string, confirmed *bool, limit int) ([]model.AnomalyEvent, error) {
	return d.data.ListAnomalies(ctx, trackID, confirmed, limit)
}

func (d *Detector) Confirm(ctx context.Context, id string) error {
	return d.data.ConfirmAnomaly(ctx, id)
}

func (d *Detector) Get(ctx context.Context, id string) (model.AnomalyEvent, error) {
	return d.data.GetAnomaly(ctx, id)
}
