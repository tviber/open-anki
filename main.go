// Command cadence is a flashcard app: a native interface drawn by MyGo, cards
// rendered in the system web view, and FSRS deciding what to show and when.
package main

import (
	"context"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sqlite"

	"openanki/internal/app"
	"openanki/internal/store"
)

func main() {
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatalf("cadence: user data directory: %v", err)
	}

	// SQLite ships as a prebuilt native module: loading it explicitly turns a
	// late failure into an early one.
	if err := sqlite.Load(); err != nil {
		log.Fatalf("cadence: sqlite: %v", err)
	}

	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(dataDir, "cadence.db"))
	if err != nil {
		log.Fatalf("cadence: %v", err)
	}
	defer db.Close()

	a := app.New(ctx, db, dataDir)

	// The card page is served from a scheme of the app's own, registered
	// before any window asks for it.
	if err := mygo.Protocol.Handle("card", a.Server()); err != nil {
		log.Fatalf("cadence: card protocol: %v", err)
	}

	if err := a.Run(); err != nil {
		log.Fatalf("cadence: %v", err)
	}
}
