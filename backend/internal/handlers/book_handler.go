package handlers

import (
	"net/http"
	"github.com/Edx0n/reading-club-app/internal/models"
	"github.com/Edx0n/reading-club-app/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type BookHandler struct {
	store *store.Store
}

func NewBookHandler() *BookHandler {
	return &BookHandler{store: store.New()}
}

func (h *BookHandler) List(c echo.Context) error {
	return c.JSON(http.StatusOK, h.store.List())
}

func (h *BookHandler) Get(c echo.Context) error {
	id := c.Param("id")
	b, ok := h.store.Get(id)
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	return c.JSON(http.StatusOK, b)
}

func (h *BookHandler) Create(c echo.Context) error {
	b := new(models.Book)
	if err := c.Bind(b); err != nil || b.Title == "" { return echo.NewHTTPError(http.StatusBadRequest) }
	b.ID = uuid.New().String()
	h.store.Save(*b)
	return c.JSON(http.StatusCreated, b)
}

func (h *BookHandler) Delete(c echo.Context) error {
	h.store.Delete(c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}