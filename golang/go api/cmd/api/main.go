package main

import (
	"log"

	"github.com/sarty/social/internal/env"
	"github.com/sarty/social/internal/store"
)


func main() {
	cfg := config{
		addr: env.GetString("ADDR",":8080"),
	}
	store:=store.NewStorage(nil)
	app := &application{
		config: cfg,
		store: store,
	}

	mux:=app.mount()

	log.Fatal(app.run(mux))
}

// install air with go install github.com/air-verse/air@latest
//do air init
//run do _> air

//swag

//zap for logging


/*
Common Commands
Command	Description
go mod init api	Initializes a Go module named api
go get github.com/user/package	Adds a dependency
go mod tidy	Removes unused dependencies
go list -m all	Lists all modules in the project
go mod graph	Shows module dependency graph
go mod verify	Checks if dependencies are correct

*/

/**/