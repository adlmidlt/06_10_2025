package repo

import (
	"06_10_25/internal/domain"
	"encoding/json"
	"os"
)

type persistedState struct {
	Tasks []*domain.Task `json:"tasks"`
}

type JSONTaskRepository interface {
	SaveState() error
	LoadState() error
}

// SaveState сохраняет все состояния задач в файл.
func (tr *TaskRepo) SaveState() error {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	state := &persistedState{
		Tasks: make([]*domain.Task, 0),
	}

	for _, task := range tr.tasks {
		state.Tasks = append(state.Tasks, task)
	}

	data, err := json.MarshalIndent(state, "", " ")
	if err != nil {
		return err
	}

	tempFile := tr.stateFile + ".tmp"
	if err = os.WriteFile(tempFile, data, 0644); err != nil {
		return err
	}

	return os.Rename(tempFile, tr.stateFile)
}

// LoadState загружает состояние задач из файла.
func (tr *TaskRepo) LoadState() error {
	tr.mutex.Lock()
	defer tr.mutex.Unlock()

	data, err := os.ReadFile(tr.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var state persistedState
	if err = json.Unmarshal(data, &state); err != nil {
		return err
	}

	tr.tasks = make(map[string]*domain.Task)
	for _, task := range state.Tasks {
		tr.tasks[task.ID] = task

		if task.Status == domain.StatusRunning || task.Status == domain.StatusPaused {
			task.Status = domain.StatusPending
		}
	}

	return nil
}
