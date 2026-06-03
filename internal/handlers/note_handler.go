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
		"Title": "Notes",
		"Notes": notes,
	})
}
