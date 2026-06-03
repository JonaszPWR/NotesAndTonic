package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"NotesAndTonic/internal/handlers"
)

func main() {
	var router *gin.Engine = gin.Default()

	/*router.GET("/", func(c *gin.Context) {
		c.String(200, "Notes App")
	})*/

	router.LoadHTMLGlob("templates/**/*.tmpl")
	router.Static("/static", "./static")

	homeHandler := handlers.NewHomeHandler()

	router.GET("/", homeHandler.Home)

	log.Println("Server starting on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
