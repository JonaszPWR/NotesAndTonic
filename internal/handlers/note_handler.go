package handlers

import (
	"NotesAndTonic/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NoteHandler struct {
	service *services.NoteService
}

func NewNoteHandler(service *services.NoteService) *NoteHandler {
	return &NoteHandler{
		service: service,
	}
}

func (handler *NoteHandler) ListNotes(context *gin.Context) {
	notes, err := handler.service.ListNotes()

	if err != nil {
		context.String(http.StatusInternalServerError, "Internal Server Error: NoteHandler")
		return
	}

	context.HTML(http.StatusOK, "notes_list.tmpl", gin.H{
		"ContentTemplate": "notes_list_content",
		"Title":           "Notes",
		"Notes":           notes,
	})
}

func (h *NoteHandler) NewNoteForm(c *gin.Context) {
	c.HTML(http.StatusOK, "new_note.tmpl", gin.H{
		"ContentTemplate": "new_note_content",
	})
}

func (h *NoteHandler) CreateNote(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")

	err := h.service.CreateNote(title, content)

	if err != nil {
		c.HTML(http.StatusBadRequest, "new_note.tmpl", gin.H{
			"Error": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/notes")
}
