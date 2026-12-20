package main

import (
	"github.com/petars-dev/govibe"
	"github.com/petars-dev/govibe/examples/hello/assets"
	"github.com/petars-dev/govibe/examples/hello/routes"
	migrations "github.com/petars-dev/govibe/examples/hello/storage/migrations"
)

// newApp declares what this application contributes; the framework boots it.
func newApp() govibe.App {
	return govibe.App{
		Name:       "hello",
		Migrations: migrations.FS,
		Assets:     assets.FS,
		Routes:     routes.Register,
		Commands:   routes.Console,
	}
}

func main() { govibe.Main(newApp()) }
