package main

import (
	"06_10_25/internal/handler"
	"06_10_25/internal/repo"
	"06_10_25/internal/service"
	"06_10_25/server"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const pathToFile = "./tasks_state.json"
const pathToDir = "./downloader"

func main() {
	taskManager := repo.NewTaskRepo(pathToFile)
	if err := taskManager.LoadState(); err != nil {
		log.Println("Ошибка загрузки состояния:", err)
	}
	taskManager.ResumeRunningTask()
	fileDownloader := service.NewFileDownloaderService(taskManager, pathToDir)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fileDownloader.StartWorker(ctx, 3)

	taskHandler := handler.NewTaskHandler(taskManager, fileDownloader)
	mux := taskHandler.SetupRouter()

	srv := server.NewServer(":8080", mux, taskManager)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(ctx); err != nil {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	<-quit
	log.Println("Получен сигнал завершения, выключаем сервер...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("Ошибка завершения сервера:", err)
	}

	log.Println("Сервер успешно остановлен")
}
