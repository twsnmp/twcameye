package main

import (
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/twsnmp/twcameye/internal/store"
	"github.com/twsnmp/twcameye/internal/ui"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "dev"

func main() {
	// FluidUI uses native GPU rendering with no web frontend dev server.
	// Clear FRONTEND_DEVSERVER_URL injected by `wails3 dev` so startup never blocks waiting for Vite.
	_ = os.Unsetenv("FRONTEND_DEVSERVER_URL")
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		log.Fatalf("resolve database path: %v", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	app := application.New(application.Options{
		Name:        "twCamEye",
		Description: "Local-First AI Video Investigation Desktop Application",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: func() {
			if err := st.Close(); err != nil {
				log.Printf("close database: %v", err)
			}
		},
	})

	appUI, err := ui.NewAppUI(app, st)
	if err != nil {
		_ = st.Close()
		log.Fatalf("initialize UI: %v", err)
	}

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:     "twCamEye — ローカル AI 映像調査 (" + Version + ")",
		Width:     1440,
		Height:    900,
		MinWidth:  1024,
		MinHeight: 680,
		Content:   appUI.Content(),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
