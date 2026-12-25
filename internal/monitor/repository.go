package monitor

import "context"

type Repository interface {
	Create(context.Context, CreateInput) (Monitor, error)
	List(context.Context) ([]Monitor, error)
	Get(context.Context, int64) (Monitor, error)
	Delete(context.Context, int64) error
}
