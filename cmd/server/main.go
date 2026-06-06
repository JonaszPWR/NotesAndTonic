package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"NotesAndTonic/internal/handlers"
	"NotesAndTonic/internal/repository"
	"NotesAndTonic/internal/services"
	"NotesAndTonic/internal/views"
)

func main() {
	var router *gin.Engine = gin.Default()

	repo := repository.NewMemoryNoteRepository()

	service := services.NewNoteService(repo)

	//router.LoadHTMLGlob("templates/**/*.tmpl")
	templates := views.Templates{
		NotesList: template.Must(
			template.ParseFiles(
				"templates/layouts/base.tmpl",
				"templates/pages/notes_list.tmpl",
			),
		),

		NewNote: template.Must(
			template.ParseFiles(
				"templates/layouts/base.tmpl",
				"templates/pages/new_note.tmpl",
			),
		),

		NoteDetail: template.Must(
			template.ParseFiles(
				"templates/layouts/base.tmpl",
				"templates/pages/note_detail.tmpl",
			),
		),

		EditNote: template.Must(
			template.ParseFiles(
				"templates/layouts/base.tmpl",
				"templates/pages/edit_note.tmpl",
			),
		),
	}

	noteHandler := handlers.NewNoteHandler(service, templates)
	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/notes")
	})
	notes := router.Group("/notes")
	{
		notes.GET("", noteHandler.ListNotes)

		notes.GET("/new", noteHandler.NewNoteForm)
		notes.POST("", noteHandler.CreateNote)

		notes.GET("/:id", noteHandler.ViewNote)

		notes.GET("/:id/edit", noteHandler.EditNoteForm)
		notes.POST("/:id", noteHandler.UpdateNote)

		notes.POST("/:id/delete", noteHandler.DeleteNote)
	}

	log.Println("Server starting on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/notes")
	})
}
