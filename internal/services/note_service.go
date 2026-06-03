package services

import (
	"NotesAndTonic/internal/models"
	"NotesAndTonic/internal/repository"
)

type NoteService struct {
	repo repository.NoteRepository
}

func NewNoteService(repo repository.NoteRepository) *NoteService {
	return &NoteService{
		repo: repo,
	}
}

func (s *NoteService) ListNotes() ([]models.Note, error) {
	return s.repo.List()
}
