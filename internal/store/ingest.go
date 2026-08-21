package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/task148/sonartrace/internal/model"
)

func (s *Store) CommitIngest(ctx context.Context, observation model.Observation, track *model.Track, point *model.TrackPoint, review *model.ReviewItem, events []model.AnomalyEvent) error {
	return s.WithTx(ctx, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM observations WHERE id=?`, observation.ID).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			return model.ErrDuplicate
		}
		if err := insertObservation(ctx, tx, observation); err != nil {
			return err
		}
		if review != nil {
			_, err := tx.ExecContext(ctx, `INSERT INTO reviews(observation_id,reason,created_at) VALUES(?,?,?)`, observation.ID, review.Reason, nowText(review.CreatedAt))
			return err
		}
		if track == nil || point == nil {
			return errors.New("track point is required for a tracked observation")
		}
		var trackExists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM tracks WHERE id=?`, track.ID).Scan(&trackExists); err != nil {
			return err
		}
		var err error
		if trackExists == 0 {
			err = insertTrack(ctx, tx, *track)
		} else {
			err = updateTrack(ctx, tx, *track)
		}
		if err != nil {
			return err
		}
		if err := insertPoint(ctx, tx, *point); err != nil {
			return fmt.Errorf("commit point: %w", err)
		}
		for _, event := range events {
			if err := insertAnomaly(ctx, tx, event); err != nil {
				return fmt.Errorf("commit anomaly: %w", err)
			}
		}
		return nil
	})
}

func (s *Store) FindPointByObservation(ctx context.Context, observationID string) (model.TrackPoint, error) {
	var p model.TrackPoint
	var review int
	var created string
	err := s.db.QueryRowContext(ctx, `SELECT track_id,observation_id,score,review,created_at FROM track_points WHERE observation_id=?`, observationID).Scan(&p.TrackID, &p.ObservationID, &p.Score, &review, &created)
	if err != nil {
		return p, err
	}
	p.Review = review != 0
	p.CreatedAt, err = parseText(created)
	return p, err
}
