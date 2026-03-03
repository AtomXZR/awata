package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/database"
	"github.com/atomxzr/awata/internal/handlers"
	"github.com/atomxzr/awata/internal/storage"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func Main(args []string) {
	var slogLevel = new(slog.LevelVar)

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slogLevel,
	})))

	//

	conf := config.GetConf()
	if err := config.GetLoadError(); err != nil {
		slog.Error("Load config error", "error", err)
		config.PrintUsage()
		os.Exit(1)
	}

	slogLevel.Set(config.GetLoggerLevel())

	slog.Info("Config loaded")
	slog.Info("Started with args", "args", args[1:])

	// CLI stuff

	if len(args) > 1 {
		if args[1] == "show-conf-keys" {
			config.PrintUsage()
			os.Exit(0)
		}
	}

	//

	database.GetConnection()
	if err := database.GetConnectionError(); err != nil {
		slog.Error("Database connection error", "error", err)
		os.Exit(1)
	}
	slog.Info("Database connected")

	//

	storage.GetStorage()
	if err := storage.GetStorageError(); err != nil {
		slog.Error("storage error", "error", err)
		os.Exit(1)
	}
	slog.Info("Storage connected")

	//

	r := chi.NewRouter()

	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("Hello Awata!"))
	})

	//

	r.Mount("/", handlers.GetRouter())

	//

	listenAddr := fmt.Sprintf("0.0.0.0:%d", conf.Port)

	slog.Info("Listening on", "addr", listenAddr)
	http.ListenAndServe(listenAddr, r)
}
