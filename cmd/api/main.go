package main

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

	chimw "github.com/go-chi/chi/v5/middleware"

	"aulstay/internal/client"
	"aulstay/internal/config"
	bookingHandler "aulstay/internal/handler/booking"
	homeHandler "aulstay/internal/handler/home"
	partnerHandler "aulstay/internal/handler/partner"
	"aulstay/internal/logger"
	"aulstay/internal/middleware"
	bookingRepo "aulstay/internal/repository/booking"
	homeRepo "aulstay/internal/repository/home"
	partnerRepo "aulstay/internal/repository/partner"
	bookingService "aulstay/internal/service/booking"
	homeService "aulstay/internal/service/home"
	partnerService "aulstay/internal/service/partner"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func run() error {
	// получаем конфиг
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("Error while reading .env: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	// создаем клиент тг для отправки алертов
	tgClient := client.NewTelegramClient(cfg.TelegramToken, cfg.TelegramChatID)
	emailClient := client.NewEmailClient(cfg.ResendAPIKey, cfg.EmailFrom)

	// настраиваем логгер
	level := logger.ParseLevel(cfg.LogLevel)
	inner := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	alertHandler := logger.NewAlertHandler(inner, tgClient.Alert)
	contextHandler := logger.NewContextHandler(alertHandler)
	slog.SetDefault(slog.New(contextHandler))

	// настраиваем коннекты к бд
	dbConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("Error while pgxpool parse connection string: %w", err)
	}

	dbConfig.MaxConns = 10
	dbConfig.MinConns = 2
	dbConfig.HealthCheckPeriod = time.Minute * 5

	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, dbConfig)
	if err != nil {
		return fmt.Errorf("Error while connecting to database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("Database is not reachable: %w", err)
	}

	// подключаем мигратор и завершаем после применения миграций
	db := stdlib.OpenDBFromPool(pool)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("Error while set postgres dialect for goose: %w", err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("Error while running migrations: %w", err)
	}
	if err := db.Close(); err != nil {
		log.Println("Error while close goose connection:", err.Error())
	}

	// создаем ручки, репозитории, сервисы
	homeRepository := homeRepo.New(pool)
	bookingRepository := bookingRepo.New(pool)
	partnerRepository := partnerRepo.New(pool)

	homeServ := homeService.New(homeRepository, bookingRepository)
	bookingServ := bookingService.New(pool, bookingRepository, homeRepository, tgClient, emailClient)
	partnerServ := partnerService.New(partnerRepository, tgClient)

	homeHandle := homeHandler.New(homeServ)
	bookingHandle := bookingHandler.New(bookingServ)
	partnerHandle := partnerHandler.New(partnerServ)

	router := chi.NewRouter()
	router.Use(chimw.Timeout(40 * time.Second)) // таймаут обработки запроса, todo: подумать над значениями
	router.Use(middleware.RequestLogger)
	router.Route("/api/v1", func(r chi.Router) {
		r.Route("/homes", func(r chi.Router) {
			r.Get("/", homeHandle.GetAll)
			r.Get("/{id}", homeHandle.GetOne)
			r.Get("/{id}/calendar", homeHandle.Calendar)
		})

		r.Route("/partners", func(r chi.Router) {
			r.Post("/", partnerHandle.Create)
		})

		r.Post("/bookings", bookingHandle.Create)
	})

	router.Route("/admin/v1", func(r chi.Router) {
		r.Use(middleware.AdminAuth(cfg.AdminAPIKey))
		r.Post("/homes", homeHandle.CreateOne)

		r.Get("/bookings", bookingHandle.GetAll)
		r.Post("/bookings/{id}/confirm", bookingHandle.Confirm)
		r.Post("/bookings/{id}/cancel", bookingHandle.Cancel)
		r.Post("/bookings/{id}/complete", bookingHandle.Complete)

		r.Get("/partners/{id}", partnerHandle.GetByID)
	})

	// нужны ли нам тут таймауты будет nginx
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second, // по сути nginx решает проблему, но пусть будет
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second, // обрубает соединение с клиентом, todo: подумать еще над значением
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	// defer close(serverErr) есть риск записи в закрытый канал, если после Shutdown() сервер вернет не ErrServerClosed
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("Error while connect to http server: %w", err)
		}
	}()

	log.Println("Server running on port", cfg.Port)

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case <-quit:
		log.Println("Shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("Server forced to shutdown: %w", err)
	}

	done := make(chan struct{})
	go func() {
		bookingServ.Wait() // обёртка над s.wg.Wait()
		partnerServ.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("background tasks finished")
	case <-time.After(20 * time.Second):
		log.Println("background tasks timeout, forcing exit")
	}

	log.Println("Server stopped")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err) // по хорошему бы проверить что деферы уже отработали
	}
}
