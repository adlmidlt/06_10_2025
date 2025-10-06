package service

import (
	"06_10_25/internal/domain"
	"06_10_25/internal/repo"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FileDownloaderService struct {
	repoTask    repo.TaskRepository
	downloadDir string
	workerWg    sync.WaitGroup
}

func NewFileDownloaderService(repoTask repo.TaskRepository, downloadDir string) *FileDownloaderService {
	err := os.MkdirAll(downloadDir, os.ModePerm)
	if err != nil && !os.IsExist(err) {
		log.Printf("Предупреждение: не удалось создать директорию %s: %v", downloadDir, err)
	}

	return &FileDownloaderService{repoTask: repoTask, downloadDir: downloadDir}
}

// StartWorker запускает воркер.
func (fd *FileDownloaderService) StartWorker(ctx context.Context, numberOfWorkers int) {
	for i := 0; i < numberOfWorkers; i++ {
		fd.workerWg.Add(1)
		go fd.worker(ctx)
	}
}

// worker периодически проверяет и обрабатывает задачи.
func (fd *FileDownloaderService) worker(ctx context.Context) {
	defer fd.workerWg.Done()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fd.processPendingTasks(ctx)
		}
	}
}

// processPendingTasks обрабатывает все ожидающие задачи из очереди.
func (fd *FileDownloaderService) processPendingTasks(ctx context.Context) {
	pendingTasks := fd.repoTask.GetPendingTasks()

	for _, task := range pendingTasks {
		select {
		case <-ctx.Done():
			return
		default:
			fd.processTask(ctx, task)
		}
	}
}

// processTask выгружает последовательно все URLs из задачи с управлением статусами.
func (fd *FileDownloaderService) processTask(ctx context.Context, task *domain.Task) {
	actualTask, ok := fd.repoTask.GetById(task.ID)
	if !ok {
		log.Printf("Ошибка получения задачи %s", task.ID)
		return
	}

	if actualTask.Status == domain.StatusCompleted || actualTask.Status == domain.StatusFailed {
		return
	}

	fd.repoTask.UpdStatus(actualTask.ID, domain.StatusRunning)

	hasError := false

	for _, url := range task.URLs {
		select {
		case <-ctx.Done():
			fd.repoTask.UpdStatus(actualTask.ID, domain.StatusPaused)
			return
		default:
			currentProgress, ok := actualTask.Progress[url]
			if ok && (currentProgress == domain.StatusCompleted.String()) {
				continue
			}

			err := fd.downloadFile(ctx, actualTask.ID, url)
			if err != nil {
				fd.repoTask.UpdProgress(actualTask.ID, url, domain.StatusFailed)
				hasError = true
			} else {
				fd.repoTask.UpdProgress(actualTask.ID, url, domain.StatusCompleted)
			}
		}
	}

	if hasError {
		fd.repoTask.UpdStatus(actualTask.ID, domain.StatusFailed)
	} else {
		fd.repoTask.UpdStatus(actualTask.ID, domain.StatusCompleted)
	}
}

// downloadFile загружает файл из интернета по-указанному URL и сохраняет его на локальный диск.
func (fd *FileDownloaderService) downloadFile(ctx context.Context, taskId string, url string) error {
	fd.repoTask.UpdProgress(taskId, url, domain.StatusRunning)

	resp, err := fd.createHTTPRequest(ctx, url)
	if err != nil {
		return fmt.Errorf("HTTP запрос: %w", err)
	}

	defer fd.closeResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	filename := filepath.Join(fd.downloadDir, fmt.Sprintf("%s_%s", taskId, filepath.Base(url)))
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Нет прав записи на диск %s: %v", filename, err)

		return err
	}

	defer fd.closeFile(file)

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		log.Printf("Ошибка записи на диск: %v", err)

		return err
	}

	return nil
}

// createHTTPRequest создает и выполняет HTTP запрос с таймаутом
func (fd *FileDownloaderService) createHTTPRequest(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать запрос: %w", err)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос: %w", err)
	}

	return resp, nil
}

// closeResponseBody безопасно закрывает тело HTTP ответа.
func (fd *FileDownloaderService) closeResponseBody(resp *http.Response) {
	if err := resp.Body.Close(); err != nil {
		log.Printf("Предупреждение: не удалось закрыть тело ответа: %v", err)
	}
}

// closeFile безопасно закрывает файл
func (fd *FileDownloaderService) closeFile(file *os.File) {
	if err := file.Close(); err != nil {
		log.Printf("Предупреждение: не удалось закрыть файл: %v", err)
	}
}
