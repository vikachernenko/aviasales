package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpDelivery "aviaSales-project/internal/aviaSales/delivery/http"
	"aviaSales-project/internal/aviaSales/repository"
	"aviaSales-project/internal/aviaSales/usecase"
)

func main() {
	repo := repository.New()
	uc := usecase.New(repo)
	h := httpDelivery.New(uc)

	mux := http.NewServeMux()
	mux.HandleFunc("/test", h.Test())

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// 2. Канал для перехвата сигналов завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// 3. Запуск сервера в горутине
	go func() {
		fmt.Println("localhost:8080/test")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-quit
	fmt.Println("\nВыключаем сервер")

	// 4. Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при выключении: %v", err)
	}

	fmt.Println("graceful shutdown")
}
