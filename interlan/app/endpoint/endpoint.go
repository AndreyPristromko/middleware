package endpoint

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

type Service interface {
	DaysLeft() int64
}

type Endpoint struct {
	s Service
}

func New(s Service) *Endpoint {
	return &Endpoint{s: s}
}

func (e *Endpoint) Status(ctx *echo.Context) error {
	dur := e.s.DaysLeft()
	s := fmt.Sprintf("Days left: %d", dur)
	ctx.String(http.StatusOK, s)
	return nil
}
