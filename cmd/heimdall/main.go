package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"heimdall/docs"
	"heimdall/internal/app"
	"heimdall/internal/core"
	"heimdall/internal/version"
	"heimdall/web"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config.yaml")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("heimdall %s\n", version.Version)
		return
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	log := core.NewLogger(cfg.Log.Level)
	log.Info("starting", "version", version.Version, "claim", "DOCUMENT INTELLIGENCE")

	application, err := app.New(cfg, log, web.Dist, docs.FS)
	if err != nil {
		log.Error("bootstrap failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil {
		log.Error("heimdall stopped with error", "err", err)
		os.Exit(1)
	}
}

func loadConfig(path string) (core.Config, error) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return core.DefaultConfig(), nil
	}
	if err != nil {
		return core.Config{}, err
	}
	return core.LoadConfig(path)
}
