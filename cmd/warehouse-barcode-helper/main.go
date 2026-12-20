// Command warehouse-barcode-helper runs the Helper on a Print Station.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
	"warehouse-barcode-helper/internal/tray"
)

func main() {
	settings := flag.String("settings", "", "settings `file`, created if missing (default settings.yaml in the user's configuration folder)")
	flag.Parse()
	if err := run(*settings); err != nil {
		log.Fatal(err)
	}
}

func run(settings string) error {
	if settings == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		settings = filepath.Join(config, "warehouse-barcode-helper", "settings.yaml")
	}
	h, err := helper.New(settings, printer.USB{})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the program right away
	log.Printf("Helper %s listening on http://%s", helper.Version, h.Addr())
	tray.Start(ctx, h, settings, stop)
	return h.Serve(ctx)
}
