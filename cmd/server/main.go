// Command server runs the 650km remake web server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
)

// examplePassword is the admin password shipped in config.example.yaml.
const examplePassword = "change-me"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	// SIGHUP (systemctl reload 650km) is caught from the start: one received while the content loads must not kill
	// the process (default action); it is handled once the server runs, see reload.go.
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)

	fl := flag.NewFlagSet("650km", flag.ContinueOnError)
	cfgPath := fl.String("config", "config.yaml", "path to the YAML configuration")
	backupOnly := fl.Bool("backup", false, "write one backup of the database (ops.backup.dir) and exit")
	if err := fl.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*cfgPath)
	if errors.Is(err, fs.ErrNotExist) {
		log.Printf("warning: %s not found, using default settings", *cfgPath)
		cfg, err = config.Default(), nil
	}
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if *backupOnly {
		return backupOnce(cfg, time.Now())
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
			if errors.Is(err, store.ErrNotAdmin) {
				return fmt.Errorf("admin account: %q is an existing player account; choose another admin.login in %s", cfg.AdminLogin, *cfgPath)
			}
			return fmt.Errorf("admin account: %w", err)
		}
		if cfg.AdminPassword == examplePassword {
			log.Printf("warning: the admin password is still %q; change admin.password in %s", examplePassword, *cfgPath)
		}
	}

	h, err := newLiveHandler(*cfgPath, cfg, c, st, time.Now)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second, // lifted for static files, see web.longWriteDeadline
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); stop() }() // restore default handling: a second signal exits at once
	go backupLoop(ctx, st, cfg.Ops.Backup, time.Now)

	// SIGHUP (systemctl reload 650km) reloads the data and the configuration, see reload.go.
	go func() {
		for {
			select {
			case <-hup:
				h.reloadAudited()
			case <-ctx.Done():
				return
			}
		}
	}()
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	log.Printf("650km listening on %s", cfg.Listen)
	return serve(ctx, srv, ln) // the deferred st.Close runs after the shutdown
}

var shutdownTimeout = 10 * time.Second

// serve runs srv on ln until ctx is done, then shuts it down gracefully.
func serve(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Print("shutting down")
	sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		srv.Close() // drops connections and cancels request contexts; it does not wait for handlers
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
