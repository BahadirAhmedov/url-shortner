package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"example.com/m/internal/config"
	"example.com/m/internal/http-server/handlers/redirect"
	"example.com/m/internal/http-server/handlers/url/save"
	mwLogger "example.com/m/internal/http-server/middleware/logger"
	"example.com/m/internal/lib/logger/handlers/slogpretty"
	"example.com/m/internal/lib/logger/sl"
	"example.com/m/internal/storage/sqlite"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

const (
	envLocal = "local"
	envDev =  "dev"
	envProd = "prod"
)

func main() {
	cfg := config.MustLoad()
	fmt.Println(cfg)
	log := setupLogger(cfg.Env)

	log.Info("starting url-shortener", slog.String("env", cfg.Env))
	log.Debug("debug messages are enabled")
  
	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}
	
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)

	// middleware.Logger - будет логировать все входящие запросы 
	// router.Use(middleware.Logger)

	router.Use(mwLogger.New(log))

	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	// Автолризация:
	// Когда мы развернем свой сервис на удаленном сервере мы настроим его таким образом - 
	// чтобы мы  могли сохронять урлы удалять их обновлять, а все остальные люди должны иметь -
	// доступ всего лишь к одному хендлеру, это хендлер redirect 

	// Мы пишем для группы роутов общий префикс /url это будет группа для модифицирующих опираций урлов
	router.Route("/url", func(r chi.Router) {
		// Это простаяа авторизация котораяя предполагает отправку логина и пароля в загаловке - 
		r.Use(middleware.BasicAuth("url-shortner", map[string]string{
			cfg.User: cfg.Password,
		}))
		
		r.Post("/", save.New(log, storage))
	})


	router.Get("/{alias}", redirect.New(log, storage))

	log.Info("starting server", slog.String("address", cfg.Address))
	
	srv := &http.Server{
		Addr: cfg.Address,		
		Handler: router,
		ReadTimeout: cfg.HTTPServer.Timeout, // Время на то чтобы мы успели прочитать запрос 
		WriteTimeout: cfg.HTTPServer.Timeout, // Время на то чтобы написать ответ, чтобы клиент ответ прочитал
		IdleTimeout: cfg.HTTPServer.IdleTimeout,
	}
	
	if err := srv.ListenAndServe(); err != nil {
		log.Error("failed to start server")
	}

	// Если код ниже сработает, это значит произашла какая-то ошибка и сервер остановлен
	log.Error("server stopped")
}

func setupLogger(env string) (*slog.Logger){
	var log *slog.Logger
	
	switch env{
		case envLocal:
			log = setupPrettySlog()
	
		case envDev:
			log = slog.New(
				slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
			)

		case envProd:
			log = slog.New(
				slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
			)
		}  
	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}