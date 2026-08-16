package repository_test

import (
	"context"
	"errors"
	"testing"

	"reading-notes-api/internal/repository"
)

func TestRepositoryHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	db := newTestDB(t)
	repo := repository.NewBookRepository(db)

	_, _, err := repo.List(ctx, 1, 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
