package server

import (
	"06_10_25/internal/repo"
	"context"
	"errors"
	"log"
	"net/http"
	"time"
)

type Server struct {
	httpServer  *http.Server
	taskManager *repo.TaskRepo
}

func NewServer(addr string, handler http.Handler, taskManager *repo.TaskRepo) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		taskManager: taskManager,
	}
}

// Start запускает HTTP сервер и блокирует, пока он в работе.
func (s *Server) Start(ctx context.Context) error {
	log.Println("Сервер стартует на", s.httpServer.Addr)
	errCh := make(chan error, 1)

	go func() {
		err := s.httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}

// Shutdown выключает сервер корректно, ожидая завершения текущих запросов,
// а также сохраняет состояние задач.
func (s *Server) Shutdown(ctx context.Context) error {
	s.taskManager.PauseRunningTask()
	if err := s.taskManager.SaveState(); err != nil {
		log.Println("Ошибка сохранения состояния задач:", err)
	}

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return err
	}

	return nil
}
