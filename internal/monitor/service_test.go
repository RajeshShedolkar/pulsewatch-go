package monitor

import (
	"context"
	"testing"
)

type fakeRepo struct {
	created CreateInput
}

func (f *fakeRepo) Create(_ context.Context, in CreateInput) (Monitor, error) {
	f.created = in
	return Monitor{Name: in.Name, URL: in.URL, Interval: in.Interval}, nil
}
func (f *fakeRepo) List(context.Context) ([]Monitor, error) { return nil, nil }
func (f *fakeRepo) Get(context.Context, int64) (Monitor, error) { return Monitor{}, nil }
func (f *fakeRepo) Delete(context.Context, int64) error { return nil }

func TestCreateRejectsUnsupportedScheme(t *testing.T) {
	s := NewService(&fakeRepo{})
	_, err := s.Create(context.Background(), CreateInput{
		Name: "internal", URL: "ftp://example.com/file", Interval: 60,
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestCreateTrimsName(t *testing.T) {
	repo := &fakeRepo{}
	s := NewService(repo)
	_, err := s.Create(context.Background(), CreateInput{
		Name: "  docs  ", URL: "https://example.com", Interval: 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.created.Name != "docs" {
		t.Fatalf("expected trimmed name, got %q", repo.created.Name)
	}
}
