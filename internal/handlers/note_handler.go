package handlers

import (
	"NotesAndTonic/internal/services"
	"NotesAndTonic/internal/views"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NoteHandler struct {
	service   *services.NoteService
	templates views.Templates
}

func NewNoteHandler(service *services.NoteService, templates views.Templates) *NoteHandler {
	return &NoteHandler{
		service:   service,
		templates: templates,
	}
}

func (h *NoteHandler) ListNotes(c *gin.Context) {
	notes, err := h.service.ListNotes()

	if err != nil {
		c.String(
			http.StatusInternalServerError,
			"Internal Server Error: NoteHandler",
		)
		return
	}

	c.Status(http.StatusOK)

	err = h.templates.NotesList.ExecuteTemplate(
		c.Writer,
		"base",
		gin.H{
			"Title": "Notes",
			"Notes": notes,
		},
	)

	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
	}
}

func (h *NoteHandler) NewNoteForm(c *gin.Context) {
	c.Status(http.StatusOK)

	err := h.templates.NewNote.ExecuteTemplate(
		c.Writer,
		"base",
		gin.H{
			"Title": "New Note",
		},
	)

	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
	}
}

func (h *NoteHandler) CreateNote(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")

	err := h.service.CreateNote(title, content)

	if err != nil {
		c.Status(http.StatusBadRequest)
		err = h.templates.NewNote.ExecuteTemplate(
			c.Writer,
			"base",
			gin.H{
				"Title": "New Note",
				"Error": err.Error(),
			},
		)

		if err != nil {
			c.String(
				http.StatusInternalServerError,
				err.Error(),
			)
		}

		return
	}

	c.Redirect(http.StatusSeeOther, "/notes")
}
