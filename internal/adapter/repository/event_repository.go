package repository

import (
	"context"
)

func (r *PostgresRepository) IsEventProcessed(
	ctx context.Context,
	eventID string,
) (bool, error) {

	var exists bool

	err := r.db.QueryRowContext(
		ctx,
		`
		SELECT EXISTS(
			SELECT 1
			FROM processed_events
			WHERE event_id = $1
		)
		`,
		eventID,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PostgresRepository) MarkEventProcessed(
	ctx context.Context,
	eventID string,
) error {

	_, err := r.db.ExecContext(
		ctx,
		`
		INSERT INTO processed_events(event_id)
		VALUES($1)
		`,
		eventID,
	)

	return err
}
