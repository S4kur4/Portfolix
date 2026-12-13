package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/S4kur4/Portfolix/internal/core"
	"github.com/S4kur4/Portfolix/internal/mcpserver"
)

func main() {
	bundleID := "app.portfolix.mac"
	if exe, err := os.Executable(); err == nil {
		// Derive app bundle identifier if launched from inside a custom-bundle .app for isolated verification.
		if strings.Contains(exe, ".app/Contents/MacOS/") {
			parts := strings.Split(exe, ".app/Contents/MacOS/")
			_ = filepath.Clean(parts[0] + ".app")
		}
	}
	dbPath := core.DefaultDatabasePath(bundleID)
	srv := mcpserver.New(dbPath)
	if err := srv.ServeStdio(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "portfolix-mcp: %v\n", err)
		os.Exit(1)
	}
}
