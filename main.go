package main

import (
	"embed"
	"log"

	"github.com/joho/godotenv"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not loaded:", err)
	}

	app, err := NewApp()
	if err != nil {
		log.Fatal(err)
	}

	err = wails.Run(&options.App{
		Title:  "Assess",
		Width:  1440,
		Height: 768,

		WindowStartState: options.Maximised,

		AssetServer: &assetserver.Options{
			Assets: assets,
		},

		BackgroundColour: &options.RGBA{
			R: 27,
			G: 38,
			B: 54,
			A: 1,
		},

		OnStartup: app.startup,

		Bind: []interface{}{
			app,
			app.AssessAPI,
		},
	})

	if err != nil {
		log.Println("Error:", err)
	}
}
