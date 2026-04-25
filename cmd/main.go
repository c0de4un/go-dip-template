package main

import (
	"github.com/c0de4un/go-dip-template/modules/app"
)

func main() {
	a, err := app.New()
	if err != nil {
		panic(err)
	}

	err = a.Run()
	if err != nil {
		panic(err)
	}
}
