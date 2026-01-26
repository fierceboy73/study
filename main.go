package main

import (
	"context"
	"log"
	"os"
	"time"

	// Замени "restapi" на имя твоего модуля из go.mod
	"library/library"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 1. Настройка подключения к БД
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:1234@localhost:5432/postgres?sslmode=disable"
	}

	// Создаем контекст с таймаутом для инициализации подключения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Инициализируем пул соединений pgx
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("Не удалось создать пул соединений: %v\n", err)
	}
	defer pool.Close()

	// Проверяем доступность базы
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("База данных недоступна: %v\n", err)
	}

	// 2. Сборка зависимостей (Dependency Injection)
	// Пул -> в Library (Repository/Service)
	lib := library.NewLibrary(pool)

	// Library -> в Handlers
	handlers := library.NewHTTPHandlers(lib)

	// Handlers -> в Server
	server := library.NewHTTPServer(handlers)

	// 3. Запуск
	if err := server.StartServer(); err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v\n", err)
	}
}
