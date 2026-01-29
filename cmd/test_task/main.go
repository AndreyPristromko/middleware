package main

import "github.com/AndreyPristromko/middleware/interlan/pkg/app"

func main() {
	app, err := app.New()
	if err != nil {
		panic(err)
	}

	err = app.Run()
	if err != nil {
		panic(err)
	}
}
