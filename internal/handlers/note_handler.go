package handlers

import (
	"NotesAndTonic/internal/models"
	"NotesAndTonic/internal/services"
	"NotesAndTonic/internal/views"

	"errors"
	"fmt"
	"net/http"
	"strconv"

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

func (handler *NoteHandler) ListNotes(c *gin.Context) {
	notes, err := handler.service.ListNotes()

	if err != nil {
		c.String(
			http.StatusInternalServerError,
			"Internal Server Error: NoteHandler",
		)
		return
	}

	c.Status(http.StatusOK)

	err = handler.templates.NotesList.ExecuteTemplate(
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

func (handler *NoteHandler) NewNoteForm(c *gin.Context) {
	c.Status(http.StatusOK)

	err := handler.templates.NewNote.ExecuteTemplate(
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

func (handler *NoteHandler) CreateNote(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")

	err := handler.service.CreateNote(title, content)

	if err != nil {
		c.Status(http.StatusBadRequest)
		err = handler.templates.NewNote.ExecuteTemplate(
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

func (handler *NoteHandler) ViewNote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.String(http.StatusBadRequest, "Invalid note ID")
		return
	}

	note, err := handler.service.GetNote(id)

	if err != nil {
		if errors.Is(err, models.ErrNoteNotFound) {
			c.String(http.StatusNotFound, "Note not found")
			return
		}

		c.String(http.StatusInternalServerError, "Internal Server Error")
		return
	}

	err = handler.templates.NoteDetail.ExecuteTemplate(
		c.Writer,
		"base",
		gin.H{
			"Title": note.Title,
			"Note":  note,
		},
	)

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}

func (h *NoteHandler) EditNoteForm(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.String(http.StatusBadRequest, "Invalid note ID")
		return
	}

	note, err := h.service.GetNote(id)

	if err != nil {
		if errors.Is(err, models.ErrNoteNotFound) {
			c.String(http.StatusNotFound, "Note not found")
			return
		}

		c.String(http.StatusInternalServerError, "Internal Server Error")
		return
	}

	err = h.templates.EditNote.ExecuteTemplate(
		c.Writer,
		"base",
		gin.H{
			"Title": "Edit Note",
			"Note":  note,
		},
	)

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}

func (h *NoteHandler) UpdateNote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.String(http.StatusBadRequest, "Invalid note ID")
		return
	}

	title := c.PostForm("title")
	content := c.PostForm("content")

	err = h.service.UpdateNote(
		id,
		title,
		content,
	)

	if err != nil {

		note, _ := h.service.GetNote(id)

		err = h.templates.EditNote.ExecuteTemplate(
			c.Writer,
			"base",
			gin.H{
				"Title": "Edit Note",
				"Note":  note,
				"Error": err.Error(),
			},
		)

		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
		}

		return
	}

	c.Redirect(
		http.StatusSeeOther,
		fmt.Sprintf("/notes/%d", id),
	)
}

func (h *NoteHandler) DeleteNote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.String(http.StatusBadRequest, "Invalid note ID")
		return
	}

	err = h.service.DeleteNote(id)

	if err != nil {

		if errors.Is(err, models.ErrNoteNotFound) {
			c.String(http.StatusNotFound, "Note not found")
			return
		}

		c.String(http.StatusInternalServerError, "Internal Server Error")
		return
	}

	c.Redirect(
		http.StatusSeeOther,
		"/notes",
	)
}
