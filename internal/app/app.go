package app

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Marlliton/slogpretty"
	"github.com/fatih/color"
	"github.com/giicoo/go-starter/internal/config"
	"github.com/giicoo/go-starter/internal/infra/postgres"
	"github.com/giicoo/go-starter/internal/repository"
	"github.com/giicoo/go-starter/internal/service"
	handler "github.com/giicoo/go-starter/internal/transport/http"
)

func RunApp() {
	printBanner("1.0.0", 8080)
	config := config.MustLoad()
	setupLogger(config.Env)

	slog.Info("Config load")

	pool := postgres.InitDatabese(config)

	trm := repository.NewTransactionManager(pool)
	repo := repository.NewRepository(pool)

	templateRepo := repository.NewTemplateRepository(repo)
	templateService := service.NewTemplateService(templateRepo, trm)
	templateHandler := handler.NewTemplateHandler(templateService)

	router := handler.Router(templateHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool.Close()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}

	<-ctx.Done()
	slog.Info("Server exiting")
}

const (
	envLocal = "local"
	envDev   = "dev"
)

func setupLogger(env string) {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	}

	slog.SetDefault(log)
}

func setupPrettySlog() *slog.Logger {
	handler := slogpretty.New(os.Stdout, &slogpretty.Options{
		Level:      slog.LevelDebug,
		AddSource:  true,
		Colorful:   true,
		Multiline:  true,
		TimeFormat: slogpretty.DefaultTimeFormat,
	})

	return slog.New(handler)
}

const art = `
________      .___
\_____  \   __| _/____   _____
  _(__  <  / __ |/  _ \ /     \
 /       \/ /_/ (  <_> )  Y Y  \
/______  /\____ |\____/|__|_|  /
       \/      \/            \/
`

func printBanner(version string, port int) {
	cyan := color.New(color.FgCyan).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	blue := color.New(color.FgBlue).SprintFunc()

	fmt.Println(cyan(art))

	fmt.Printf(" %s  %s\n", blue("Version:"), yellow(version))
	fmt.Printf(" %s  %s\n", blue("Port:"), yellow(fmt.Sprintf(":%d", port)))
	fmt.Printf(" %s  %s\n", blue("Status:"), color.GreenString("Running"))
	fmt.Println()
}
