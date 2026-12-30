package monitor

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

var ErrInvalidInput = errors.New("invalid monitor input")
var ErrRowNotFound = errors.New("Record does not exist")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Monitor, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || in.Interval < 10 || in.Interval > 86400 {
		return Monitor{}, ErrInvalidInput
	}
	parsed, err := url.ParseRequestURI(in.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Monitor{}, ErrInvalidInput
	}
	return s.repo.Create(ctx, in)
}

func (s *Service) List(ctx context.Context) ([]Monitor, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (Monitor, error) {
	if id <= 0 {
		return Monitor{}, ErrInvalidInput
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	return s.repo.Delete(ctx, id)
}
