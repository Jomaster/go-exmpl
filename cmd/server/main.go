package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go-starter/internal/config"
	"go-starter/internal/database"
	"go-starter/internal/handlers"
	"go-starter/internal/middleware"
	"go-starter/internal/router"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Создание необходимых директорий
	createDirectories(cfg)

	// Инициализация базы данных
	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	// Миграции
	if err := db.Migrate(); err != nil {
		log.Fatalf("Ошибка миграции БД: %v", err)
	}

	// Инициализация обработчиков
	h := handlers.New(db, cfg)

	// Настройка роутера
	r := router.New(cfg, h)

	// Применение middleware
	handler := middleware.Chain(
		r,
		middleware.Logger,
		middleware.Recovery,
	)

	// Настройка HTTP-сервера
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Сервер запущен на %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-quit
	log.Println("Завершение работы сервера...")
}

func createDirectories(cfg *config.Config) {
	dirs := []string{
		"./data",
		"./logs",
		cfg.Templates.Dir,
		cfg.Static.Dir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("Предупреждение: не удалось создать директорию %s: %v", dir, err)
		}
	}
}
