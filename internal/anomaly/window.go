package anomaly

import (
	"example.com/task148/sonartrace/internal/model"
	"sort"
	"time"
)

type Window struct {
	From   time.Time
	To     time.Time
	Events []model.AnomalyEvent
}

func NewWindow(from, to time.Time) Window {
	return Window{From: from, To: to, Events: make([]model.AnomalyEvent, 0)}
}

func (w *Window) Add(event model.AnomalyEvent) {
	if event.ObservedAt.Before(w.From) || event.ObservedAt.After(w.To) {
		return
	}
	w.Events = append(w.Events, event)
}

func (w Window) Sort() []model.AnomalyEvent {
	items := append([]model.AnomalyEvent{}, w.Events...)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].ObservedAt.Equal(items[j].ObservedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].ObservedAt.Before(items[j].ObservedAt)
	})
	return items
}

func (w Window) CountByKind() map[string]int {
	counts := map[string]int{}
	for _, event := range w.Events {
		counts[event.Kind]++
	}
	return counts
}

func (w Window) Critical() []model.AnomalyEvent {
	items := make([]model.AnomalyEvent, 0)
	for _, event := range w.Events {
		if event.Severity == model.SeverityCritical {
			items = append(items, event)
		}
	}
	return items
}

func MergeWindows(left, right Window) Window {
	from, to := left.From, left.To
	if right.From.Before(from) {
		from = right.From
	}
	if right.To.After(to) {
		to = right.To
	}
	result := NewWindow(from, to)
	for _, event := range left.Events {
		result.Add(event)
	}
	for _, event := range right.Events {
		result.Add(event)
	}
	return result
}

func Deduplicate(events []model.AnomalyEvent) []model.AnomalyEvent {
	seen := map[string]bool{}
	result := make([]model.AnomalyEvent, 0, len(events))
	for _, event := range events {
		if seen[event.ID] {
			continue
		}
		seen[event.ID] = true
		result = append(result, event)
	}
	return result
}
