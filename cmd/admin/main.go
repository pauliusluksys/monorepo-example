package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/coreos/go-systemd/v22/daemon"
	"github.com/cristalhq/aconfig"
	"github.com/cristalhq/aconfig/aconfigdotenv"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/pauliusluksys/first-project/internal/db"
	"github.com/pauliusluksys/first-project/internal/db/migrations"
	ihttp "github.com/pauliusluksys/first-project/internal/http"
)

func main() {
	var conf config
	loader := aconfig.LoaderFor(&conf, aconfig.Config{
		SkipFlags:          true,
		AllowUnknownFields: true,
		Files:              []string{"config.env"},
		FileDecoders: map[string]aconfig.FileDecoder{
			".env": aconfigdotenv.New(),
		},
	})

	if err := loader.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "loading config %s\n", err)
		os.Exit(1)
	}

	log := slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		NoColor: !isatty.IsTerminal(os.Stdout.Fd()),
	}))

	slog.SetDefault(log)

	if err := run(conf); err != nil {
		log.Error("running", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(conf config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	db, cleanup, err := db.SetupConnection(conf.DB)
	if err != nil {
		return fmt.Errorf("setting up database connection: %w", err)
	}
	defer cleanup()

	if err = migrations.Migrate(conf.DB.DSN, migrations.Migrations, "migrations"); err != nil {
		return fmt.Errorf("applying migrations: %w", err)
	}

	handler := newHandler(db)

	srv, err := ihttp.NewServer(conf.HTTP, handler.router())
	if err != nil {
		return fmt.Errorf("creating http server: %w", err)
	}

	var wg sync.WaitGroup

	wg.Go(func() {
		defer cancel()
		srv.Run(ctx)
	})

	_, _ = daemon.SdNotify(false, daemon.SdNotifyReady)
	<-ctx.Done()
	slog.Info("beginning graceful shutdown")
	_, _ = daemon.SdNotify(false, daemon.SdNotifyStopping)
	wg.Wait()
	slog.Info("graceful shutdown complete")

	return nil
}
