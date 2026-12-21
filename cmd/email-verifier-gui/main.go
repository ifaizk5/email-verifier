// Command email-verifier-gui is the desktop app for checking email addresses.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// version is replaced at build time with the release tag.
var version = "dev"

// The all: prefix includes .gitkeep, so the package compiles before the frontend is built.
//
//go:embed all:frontend/dist
var frontend embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configFolder, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	folder := filepath.Join(configFolder, "EmailVerifier")
	app, err := newApp(folder)
	if err != nil {
		return err
	}
	return wails.Run(&options.App{
		Title:       "Email Verifier",
		Width:       1240,
		Height:      820,
		MinWidth:    860,
		MinHeight:   600,
		Frameless:   true, // The page draws the title bar, so it always matches the theme.
		AssetServer: &assetserver.Options{Assets: frontend},
		OnStartup:   app.startup,
		OnShutdown:  app.shutdown,
		Bind:        []any{app},
		Windows:     &windows.Options{WebviewUserDataPath: filepath.Join(folder, "webview")},
	})
}
