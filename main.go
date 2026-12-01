package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Item struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type store struct {
	mu     sync.RWMutex
	items  map[int]Item
	nextID int
}

func newStore() *store {
	return &store{items: make(map[int]Item), nextID: 1}
}

func main() {
	s := newStore()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/hello", func(c echo.Context) error {
		return c.String(http.StatusOK, "hello world!")
	})

	g := e.Group("/items")
	g.GET("", s.list)
	g.POST("", s.create)
	g.GET("/:id", s.get)
	g.PUT("/:id", s.update)
	g.DELETE("/:id", s.remove)

	e.Logger.Fatal(e.Start(":3333"))
}

func parseID(c echo.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	return id, nil
}

func (s *store) list(c echo.Context) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	return c.JSON(http.StatusOK, out)
}

func (s *store) get(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "item not found")
	}
	return c.JSON(http.StatusOK, it)
}

func (s *store) create(c echo.Context) error {
	var in Item
	if err := c.Bind(&in); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	if in.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	in.ID = s.nextID
	s.nextID++
	s.items[in.ID] = in
	return c.JSON(http.StatusCreated, in)
}

func (s *store) update(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in Item
	if err := c.Bind(&in); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return echo.NewHTTPError(http.StatusNotFound, "item not found")
	}
	in.ID = id
	s.items[id] = in
	return c.JSON(http.StatusOK, in)
}

func (s *store) remove(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return echo.NewHTTPError(http.StatusNotFound, "item not found")
	}
	delete(s.items, id)
	return c.NoContent(http.StatusNoContent)
}
