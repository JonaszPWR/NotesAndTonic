package services

import (
	"NotesAndTonic/internal/models"
	"NotesAndTonic/internal/repository"
	"errors"
	"strings"
	"time"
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

func (s *NoteService) CreateNote(title, content string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("title is required")
	}

	note := models.Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err := s.repo.Create(note)
	return err
}
