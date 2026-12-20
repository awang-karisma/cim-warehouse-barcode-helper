// Command warehouse-barcode-helper runs the Helper on a Print Station, installs
// it or uninstalls it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/install"
	"warehouse-barcode-helper/internal/instance"
	"warehouse-barcode-helper/internal/printer"
	"warehouse-barcode-helper/internal/tray"
)

const usage = `Usage:
  warehouse-barcode-helper [-settings file]  run the Helper
  warehouse-barcode-helper install           install or update it, and start it at every login
  warehouse-barcode-helper uninstall         remove it, but keep its settings

`

func main() {
	settings := flag.String("settings", "", "settings `file`, created if missing (default settings.yaml in the user's configuration folder)")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usage)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *version {
		fmt.Println(helper.Version)
		return
	}

	command := flag.Arg(0)
	known := command == "" || command == "install" || command == "uninstall"
	if !known || flag.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", flag.Args())
		flag.Usage()
		os.Exit(2)
	}
	if command == "" {
		if err := run(*settings); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := setUp(command, *settings); err != nil {
		fmt.Fprintf(os.Stderr, "%s failed: %v\n", command, err)
		os.Exit(1)
	}
}

func setUp(command, settings string) error {
	if settings != "" {
		return errors.New("the installed Helper always uses the default settings file, so leave out -settings")
	}
	settings, err := defaultSettings()
	if err != nil {
		return err
	}
	if command == "uninstall" {
		return install.Uninstall(os.Stdout, settings)
	}
	return install.Install(os.Stdout, settings)
}

func defaultSettings() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "warehouse-barcode-helper", "settings.yaml"), nil
}

func run(settings string) error {
	if err := instance.Claim(); err != nil {
		return err
	}
	if settings == "" {
		var err error
		if settings, err = defaultSettings(); err != nil {
			return err
		}
	}
	h, err := helper.New(settings, printer.USB{})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the program right away
	log.Printf("Helper %s listening on http://%s", helper.Version, h.Addr())
	install.Started()
	tray.Start(ctx, h, settings, stop)
	return h.Serve(ctx)
}
