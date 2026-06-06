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

func (s *NoteService) GetNote(id int) (models.Note, error) {
	if id <= 0 {
		return models.Note{}, errors.New("invalid note id")
	}

	return s.repo.GetByID(id)
}

func (s *NoteService) UpdateNote(id int, title string, content string) error {
	if id <= 0 {
		return errors.New("invalid note id")
	}

	if strings.TrimSpace(title) == "" {
		return errors.New("title is required")
	}

	note, err := s.repo.GetByID(id)

	if err != nil {
		return err
	}

	note.Title = title
	note.Content = content
	note.UpdatedAt = time.Now()

	return s.repo.Update(note)
}

func (s *NoteService) DeleteNote(id int) error {
	if id <= 0 {
		return errors.New("invalid note id")
	}

	return s.repo.Delete(id)
}
