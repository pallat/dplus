package language

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type language struct {
	Name     string `json:"name"`
	ImageURL string `json:"imageUrl"`
}

type storageSaver interface {
	SaveLanguage(language) error
}

type Handler struct {
	// db *sql.DB
	storage storageSaver
}

func NewHandler(storage storageSaver) *Handler {
	return &Handler{storage: storage}
}

func (handler *Handler) SaveLanguage(c *gin.Context) {
	var lang language
	if err := c.BindJSON(&lang); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := handler.storage.SaveLanguage(lang); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  "DB0111",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, lang)
}

type Storage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) SaveLanguage(lang language) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO laguages (name,imageUrl) VALUES (?,?)`, lang.Name, lang.ImageURL); err != nil {
		return err
	}
	return nil
}
