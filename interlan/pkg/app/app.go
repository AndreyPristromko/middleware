package app

import (
	"fmt"
	"log"

	"github.com/AndreyPristromko/middleware/interlan/app/endpoint"
	"github.com/AndreyPristromko/middleware/interlan/app/mw"
	"github.com/AndreyPristromko/middleware/interlan/app/service"
	"github.com/labstack/echo/v5"
)

type App struct {
	Endpoint *endpoint.Endpoint
	Service  *service.Service
	echo     *echo.Echo
}

func New() (*App, error) {
	a := &App{}
	a.Service = service.New()
	a.Endpoint = endpoint.New(a.Service)

	a.echo = echo.New()

	a.echo.Use(mw.RoleCheck)

	a.echo.GET("/status", a.Endpoint.Status)

	return a, nil
}

func (a *App) Run() error {
	fmt.Println("Server is running...")

	err := a.echo.Start(":8080")
	if err != nil {
		log.Fatal(err)
	}

	return nil
}
