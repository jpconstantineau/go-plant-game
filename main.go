package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jpconstantineau/go-plant-game/plant"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed dist/*
var assets embed.FS

var platform application.WindowsOptions

func main() {
	dir := os.Getenv("PLANT_SAVES")
	if dir == "" {
		home, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(home, "PlantFloor", "Saves")
	}
	s := plant.Library(dir)
	app := application.New(application.Options{Windows: platform, Name: "Plant Floor", Services: []application.Service{application.NewService(s)}, Assets: application.AssetOptions{Handler: application.BundledAssetFileServer(assets)}})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Plant Floor", Width: 1440, Height: 900, MinWidth: 960, MinHeight: 640})
	app.Event.OnApplicationEvent(events.Windows.APMSuspend, func(*application.ApplicationEvent) { plant.Suspend(s) })
	go func() {
		tick := time.NewTicker(time.Second / 30)
		defer tick.Stop()
		for range tick.C {
			plant.Tick(s, time.Now())
		}
	}()
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if err := s.Close(); err != nil {
			e.Cancel()
			app.Event.Emit("failure", err.Error())
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
