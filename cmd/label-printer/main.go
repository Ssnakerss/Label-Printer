package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"label-printer/internal/browser"
	"label-printer/internal/server"
)

const (
	listenAddr = "127.0.0.1:8080"

	// shutdownTimeout — время на завершение активных запросов при остановке.
	// Взято с запасом: генерация 2000 этикеток занимает около 10 секунд.
	shutdownTimeout = 30 * time.Second
)

func main() {
	srv := server.New()

	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Листенер создаётся синхронно: после этого порт принимает соединения,
	// а ошибку запуска (например, занятый порт) видно сразу.
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}

	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	appURL := fmt.Sprintf("http://%s", listenAddr)
	log.Printf("Сервис запущен: %s", appURL)

	// Открытие браузера — best effort: неудача не должна останавливать сервер.
	if err := browser.Open(appURL); err != nil {
		log.Printf("Браузер не открылся: %v", err)
	}

	// Ловим сигналы ОС, чтобы завершаться корректно.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	sig := <-stop
	log.Printf("Получен сигнал %v, завершаем обработку запросов...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Не удалось завершить обработку запросов: %v", err)
	}

	log.Println("Сервис остановлен")
}
