// in-memory DB
package repository

import (
	"time"

	"NotesAndTonic/internal/models"
)

type MemoryNoteRepository struct {
	notes  []models.Note
	nextID int
}

func (repo *MemoryNoteRepository) List() ([]models.Note, error) {
	return repo.notes, nil
}

func (repo *MemoryNoteRepository) Create(note models.Note) (models.Note, error) {
	note.ID = repo.nextID
	repo.nextID++

	repo.notes = append(repo.notes, note)
	return note, nil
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
		},
		nextID: 2,
	}
}
