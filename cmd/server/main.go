// Command server runs the 650km remake web server.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
	"km650/internal/web"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfgPath := flag.String("config", "config.yaml", "path to the YAML configuration")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if errors.Is(err, fs.ErrNotExist) {
		log.Printf("warning: %s not found, using default settings", *cfgPath)
		cfg, err = config.Default(), nil
	}
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	c, err := content.Load(cfg.Data)
	if err != nil {
		return fmt.Errorf("invalid content in %s:\n%w", cfg.Data, err)
	}

	st, err := store.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer st.Close()
	if cfg.AdminLogin != "" && cfg.AdminPassword != "" {
		if err := st.EnsureAdmin(cfg.AdminLogin, cfg.AdminPassword); err != nil {
			return fmt.Errorf("admin account: %w", err)
		}
	}

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           web.New(cfg, c, st, time.Now),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	log.Printf("650km listening on %s", cfg.Listen)
	return srv.ListenAndServe()
}
