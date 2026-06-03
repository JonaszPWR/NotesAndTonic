package repository

import "NotesAndTonic/internal/models"

type NoteRepository interface {
	List() ([]models.Note, error)
}
