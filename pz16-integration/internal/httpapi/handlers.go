package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pz16/internal/models"
	"pz16/internal/service"
)

type Router struct {
	Svc *service.Service
}

func (rt Router) Register(r *gin.Engine) {
	r.POST("/notes", rt.createNote)
	r.GET("/notes/:id", rt.getNote)
	r.GET("/notes", rt.listNotes)
	r.PATCH("/notes/:id", rt.updateNote)
	r.DELETE("/notes/:id", rt.deleteNote)
}

func (rt Router) createNote(c *gin.Context) {
	var in struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.BindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
		return
	}
	n := models.Note{Title: in.Title, Content: in.Content}
	if err := rt.Svc.Create(c, &n); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (rt Router) getNote(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	n, err := rt.Svc.Get(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, n)
}

func (rt Router) listNotes(c *gin.Context) {
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		limit, _ = strconv.Atoi(l)
	}
	if o := c.Query("offset"); o != "" {
		offset, _ = strconv.Atoi(o)
	}
	notes, err := rt.Svc.List(c, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, notes)
}

func (rt Router) updateNote(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.BindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad json"})
		return
	}
	n, err := rt.Svc.Update(c, id, in.Title, in.Content)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, n)
}

func (rt Router) deleteNote(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := rt.Svc.Delete(c, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}