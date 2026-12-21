// Command email-verifier-gui is the desktop app for checking email addresses.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// version is replaced at build time with the release tag.
var version = "dev"

//go:embed frontend
var frontend embed.FS

func main() {
	app := &App{}
	err := wails.Run(&options.App{
		Title:       "Email Verifier " + version,
		Width:       1000,
		Height:      720,
		MinWidth:    640,
		MinHeight:   480,
		AssetServer: &assetserver.Options{Assets: frontend},
		OnStartup:   app.startup,
		Bind:        []any{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
