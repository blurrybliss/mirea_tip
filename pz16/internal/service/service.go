package service

import (
	"context"

	"pz16/internal/models"
	"pz16/internal/repo"
)

type Service struct {
	Notes repo.NoteRepo
}

func (s Service) Create(ctx context.Context, n *models.Note) error {
	return s.Notes.Create(ctx, n)
}

func (s Service) Get(ctx context.Context, id int64) (models.Note, error) {
	return s.Notes.Get(ctx, id)
}

func (s Service) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	return s.Notes.Update(ctx, id, title, content)
}

func (s Service) Delete(ctx context.Context, id int64) error {
	return s.Notes.Delete(ctx, id)
}

func (s Service) List(ctx context.Context, limit, offset int) ([]models.Note, error) {
	return s.Notes.List(ctx, limit, offset)
}