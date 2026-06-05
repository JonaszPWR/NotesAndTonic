package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"NotesAndTonic/internal/handlers"
	"NotesAndTonic/internal/repository"
	"NotesAndTonic/internal/services"
)

func main() {
	var router *gin.Engine = gin.Default()

	/*router.GET("/", func(c *gin.Context) {
		c.String(200, "Notes App")
	})*/

	repo := repository.NewMemoryNoteRepository()

	service := services.NewNoteService(repo)

	noteHandler := handlers.NewNoteHandler(service)

	router.LoadHTMLGlob("templates/**/*.tmpl")
	router.Static("/static", "./static")

	//homeHandler := handlers.NewHomeHandler()

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/notes")
	})
	notes := router.Group("/notes")
	{
		notes.GET("", noteHandler.ListNotes)
		notes.GET("/new", noteHandler.NewNoteForm)
		notes.POST("", noteHandler.CreateNote)
	}

	log.Println("Server starting on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/notes")
	})
}
