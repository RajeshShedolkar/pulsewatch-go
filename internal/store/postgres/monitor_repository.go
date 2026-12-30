package postgres

import (
	"context"
	"github.com/example/pulsewatch/internal/monitor"
	"github.com/jackc/pgx/v5/pgxpool"
	"errors"
    "github.com/jackc/pgx/v5"
)

type MonitorRepository struct {
	db *pgxpool.Pool
}

func NewMonitorRepository(db *pgxpool.Pool) *MonitorRepository {
	return &MonitorRepository{db: db}
}

func (r *MonitorRepository) Create(ctx context.Context, in monitor.CreateInput) (monitor.Monitor, error) {
	var m monitor.Monitor
	err := r.db.QueryRow(ctx, `
		INSERT INTO monitors (name, url, interval_seconds)
		VALUES ($1, $2, $3)
		RETURNING id, name, url, interval_seconds, enabled, status, created_at
	`, in.Name, in.URL, in.Interval).Scan(
		&m.ID, &m.Name, &m.URL, &m.Interval, &m.Enabled, &m.Status, &m.CreatedAt,
	)
	return m, err
}

func (r *MonitorRepository) List(ctx context.Context) ([]monitor.Monitor, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, url, interval_seconds, enabled, status, created_at
		FROM monitors ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]monitor.Monitor, 0)
	for rows.Next() {
		var m monitor.Monitor
		if err := rows.Scan(&m.ID, &m.Name, &m.URL, &m.Interval, &m.Enabled, &m.Status, &m.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

func (r *MonitorRepository) Get(ctx context.Context, id int64) (monitor.Monitor, error) {
	var m monitor.Monitor
	err := r.db.QueryRow(ctx, `
		SELECT id, name, url, interval_seconds, enabled, status, created_at
		FROM monitors WHERE id = $1
	`, id).Scan(&m.ID, &m.Name, &m.URL, &m.Interval, &m.Enabled, &m.Status, &m.CreatedAt)
	
	// fmt.Println(err, reflect.TypeOf(err), pgx.ErrNoRow, reflect.TypeOf(pgx.ErrNoRow))
	if errors.Is(err, pgx.ErrNoRows){
		return monitor.Monitor{}, monitor.ErrRowNotFound
	}
	if err != nil {
        return monitor.Monitor{}, err
    }

    return m, nil
}

func (r *MonitorRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM monitors WHERE id = $1`, id)
	return err
}
