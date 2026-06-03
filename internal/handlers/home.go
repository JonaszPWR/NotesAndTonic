package handlers

import "github.com/gin-gonic/gin"

type HomeHandler struct{}

func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

func (h *HomeHandler) Home(c *gin.Context) {
	c.HTML(200, "home.tmpl", gin.H{
		"Title": "Notes & Tonic",
	})
}
