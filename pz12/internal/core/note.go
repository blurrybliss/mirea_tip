package core

import "time"

type Note struct {
	ID        int64     `json:"id" example:"1"`
	Title     string    `json:"title" example:"My Note"`
	Content   string    `json:"content" example:"Note content"`
	CreatedAt time.Time `json:"createdAt" example:"2025-01-15T10:00:00Z"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty" example:"2025-01-15T11:00:00Z"`
}

type NoteCreate struct {
	Title   string `json:"title" example:"New Note"`
	Content string `json:"content" example:"Note content"`
}

type NoteUpdate struct {
	Title   *string `json:"title,omitempty" example:"Updated Title"`
	Content *string `json:"content,omitempty" example:"Updated content"`
}