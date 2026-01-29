package mw

import (
	"log"

	"github.com/labstack/echo/v5"
)

const RoleAdmin = "admin"
const UserRoleHeader = "User-role"

func RoleCheck(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		val := ctx.Request().Header.Get(UserRoleHeader)

		if val == RoleAdmin {
			log.Println("Admin access granted")
		}

		err := next(ctx)
		if err != nil {
			return err
		}

		return nil
	}
}
