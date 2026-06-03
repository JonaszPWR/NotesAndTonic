// in-memory DB
package repository

import (
	"time"

	"NotesAndTonic/internal/models"
)

type MemoryNoteRepository struct {
	notes []models.Note
}

func (repo *MemoryNoteRepository) List() ([]models.Note, error) {
	return repo.notes, nil
}

func NewMemoryNoteRepository() *MemoryNoteRepository {
	return &MemoryNoteRepository{
		notes: []models.Note{
			{
				ID:        1,
				Title:     "Hello world",
				Content:   "first note",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID:        2,
				Title:     "Gin",
				Content:   "Would you like some tonic with that?",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
}
