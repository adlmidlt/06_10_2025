package repo

import (
	"06_10_25/internal/domain"
	"fmt"
	"log"
	"sync"
	"time"
)

type TaskRepo struct {
	tasks     map[string]*domain.Task
	mutex     sync.RWMutex
	stateFile string
}

type TaskRepository interface {
	Add(urls []string) *domain.Task
	All() []*domain.Task
	GetById(taskId string) (*domain.Task, bool)
	UpdStatus(taskId string, taskStatus domain.TaskStatus) bool
	UpdProgress(taskId string, url string, status domain.TaskStatus) bool
	GetPendingTasks() []*domain.Task
	PauseRunningTask()
	ResumeRunningTask()
}

func NewTaskRepo(stateFile string) *TaskRepo {
	return &TaskRepo{tasks: make(map[string]*domain.Task), mutex: sync.RWMutex{}, stateFile: stateFile}
}

func (tr *TaskRepo) Add(urls []string) *domain.Task {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	progress := make(map[string]string)

	for _, url := range urls {
		progress[url] = domain.StatusPending.String()
	}

	tsk := &domain.Task{
		ID:        generateIdForTask(),
		URLs:      urls,
		Status:    domain.StatusPending,
		Progress:  progress,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tr.tasks[tsk.ID] = tsk

	return tsk
}

func (tr *TaskRepo) All() []*domain.Task {
	tr.mutex.RLock()
	defer tr.mutex.RUnlock()

	taskList := make([]*domain.Task, 0, len(tr.tasks))
	for _, tsk := range tr.tasks {
		taskList = append(taskList, tsk)
	}

	if len(taskList) == 0 {
		log.Printf("Список задач пуст!")
	}

	return taskList
}

func (tr *TaskRepo) GetById(taskId string) (*domain.Task, bool) {
	tr.mutex.RLock()
	defer tr.mutex.RUnlock()

	task, ok := tr.tasks[taskId]
	if !ok {
		log.Printf("Задачи %s не существует!", taskId)

		return nil, false
	}

	return task, true
}

func (tr *TaskRepo) UpdStatus(taskId string, taskStatus domain.TaskStatus) bool {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	task, ok := tr.tasks[taskId]
	if !ok {
		log.Printf("Задачи %s не существует!", taskId)

		return false
	}

	task.Status = taskStatus
	task.UpdatedAt = time.Now()

	return true
}

func (tr *TaskRepo) UpdProgress(taskId string, url string, status domain.TaskStatus) bool {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	task, ok := tr.tasks[taskId]
	if !ok {
		log.Printf("Задачи %s не существует!", taskId)

		return false
	}

	if task.Progress == nil {
		task.Progress = make(map[string]string)
	}

	task.Progress[url] = status.String()
	task.UpdatedAt = time.Now()

	return true
}

func (tr *TaskRepo) GetPendingTasks() []*domain.Task {
	tr.mutex.RLock()
	defer tr.mutex.RUnlock()

	var pendingTaskList []*domain.Task
	for _, task := range tr.tasks {
		if task.Status == domain.StatusPending || task.Status == domain.StatusPaused {
			pendingTaskList = append(pendingTaskList, task)
		}
	}

	return pendingTaskList
}

func (tr *TaskRepo) PauseRunningTask() {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	for _, task := range tr.tasks {
		if task.Status == domain.StatusRunning {
			task.Status = domain.StatusPaused
			task.UpdatedAt = time.Now()
		}
	}
}

func (tr *TaskRepo) ResumeRunningTask() {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	for _, task := range tr.tasks {
		if task.Status == domain.StatusPaused || task.Status == domain.StatusFailed {
			task.Status = domain.StatusPending
			task.UpdatedAt = time.Now()

			if task.Status == domain.StatusFailed {
				for url, status := range task.Progress {
					if status == domain.StatusFailed.String() {
						task.Progress[url] = domain.StatusPending.String()
					}
				}
			}
		}
	}
}

func generateIdForTask() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}
