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

func (r *MemoryNoteRepository) GetByID(id int) (models.Note, error) {
	for _, note := range r.notes {
		if note.ID == id {
			return note, nil
		}
	}

	return models.Note{}, models.ErrNoteNotFound
}

func (r *MemoryNoteRepository) Update(note models.Note) error {
	for i := range r.notes {
		if r.notes[i].ID == note.ID {
			r.notes[i] = note
			return nil
		}
	}

	return models.ErrNoteNotFound
}

func (r *MemoryNoteRepository) Delete(id int) error {
	for i := range r.notes {
		if r.notes[i].ID == id {

			r.notes = append(
				r.notes[:i],
				r.notes[i+1:]...,
			)

			return nil
		}
	}

	return models.ErrNoteNotFound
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
