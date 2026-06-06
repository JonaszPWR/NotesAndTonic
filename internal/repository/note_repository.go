package repository

import "NotesAndTonic/internal/models"

type NoteRepository interface {
	List() ([]models.Note, error)
	Create(note models.Note) (models.Note, error)

	GetByID(id int) (models.Note, error)
	Update(note models.Note) error
	Delete(id int) error
}
