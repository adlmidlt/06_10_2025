package handler

import (
	"06_10_25/internal/repo"
	"06_10_25/internal/service"
	"encoding/json"
	"net/http"
	"strings"
)

type CreateTaskReq struct {
	URLs []string `json:"urls"`
}

type CreateTaskResp struct {
	TaskId string `json:"task_id"`
}

type TaskHandler struct {
	taskRepo          repo.TaskRepository
	downloaderService *service.FileDownloaderService
}

func NewTaskHandler(taskRepo repo.TaskRepository, downloaderService *service.FileDownloaderService) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo, downloaderService: downloaderService}
}

func (th *TaskHandler) SetupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", th.AddTask)
	mux.HandleFunc("GET /tasks", th.ListTask)
	mux.HandleFunc("GET /tasks/", th.GetTask)

	return mux
}

func (th *TaskHandler) AddTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.URLs) == 0 {
		http.Error(w, "urls is empty", http.StatusBadRequest)
		return
	}

	task := th.taskRepo.Add(req.URLs)

	resp := CreateTaskResp{TaskId: task.ID}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (th *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if path == "" {
		http.Error(w, "path is empty", http.StatusBadRequest)
		return
	}

	task, ok := th.taskRepo.GetById(path)
	if !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(task); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (th *TaskHandler) ListTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tasks := th.taskRepo.All()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
