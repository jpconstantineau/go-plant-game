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

//go:embed packaging/smoke.js
var smoke string

func main() {
	selfTest := len(os.Args) == 2 && os.Args[1] == "--self-test"
	dir := os.Getenv("PLANT_SAVES")
	if selfTest {
		if dir == "" {
			var err error
			dir, err = os.MkdirTemp("", "PlantFloor-check-")
			if err != nil {
				log.Fatal(err)
			}
		} else if err := os.Mkdir(dir, 0700); err != nil {
			log.Fatal("self-test needs a new folder")
		}
		platform.WebviewUserDataPath = filepath.Join(dir, "profile")
	}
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
	if selfTest {
		time.AfterFunc(40*time.Second, func() { os.Exit(3) })
		app.Event.On("self-test-success", func(e *application.CustomEvent) { app.Quit() })
		win.OnWindowEvent(events.Common.WindowRuntimeReady, func(e *application.WindowEvent) { win.ExecJS(smoke) })
	}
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
