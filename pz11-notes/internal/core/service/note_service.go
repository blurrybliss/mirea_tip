package service

import (
	"context"
	"errors"

	"example.com/notes-api/internal/core"
	"example.com/notes-api/internal/repo"
)

type NoteService struct {
	repo *repo.NoteRepoMem
}

func NewNoteService(r *repo.NoteRepoMem) *NoteService {
	return &NoteService{repo: r}
}

func (s *NoteService) Create(ctx context.Context, in core.NoteCreate) (*core.Note, error) {
	n := core.Note{Title: in.Title, Content: in.Content}
	id, err := s.repo.Create(n)
	if err != nil {
		return nil, err
	}
	n.ID = id
	return &n, nil
}

func (s *NoteService) Get(ctx context.Context, id int64) (*core.Note, error) {
	return s.repo.Get(id)
}

func (s *NoteService) List(ctx context.Context) ([]*core.Note, error) {
	return s.repo.List()
}

func (s *NoteService) Update(ctx context.Context, id int64, in core.NoteUpdate) (*core.Note, error) {
	return s.repo.Update(id, in.Title, in.Content)
}

func (s *NoteService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(id)
}

var ErrNotFound = errors.New("note not found")