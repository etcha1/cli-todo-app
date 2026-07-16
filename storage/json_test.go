package storage

import (
	"path/filepath"
	"testing"

	"github.com/etcha1/cli-todo-app/models"
)

func TestGetTasksReturnsEmptyWhenFileDoesNotExist(t *testing.T) {
	dir := t.TempDir()
	SetFilename(filepath.Join(dir, "tasks.json"))
	defer SetFilename("tasks.json")

	tasks := GetTasks()
	if len(tasks) != 0 {
		t.Fatalf("expected no tasks, got %d", len(tasks))
	}
}

func TestAddTaskPersistsTaskWithIncrementedID(t *testing.T) {
	dir := t.TempDir()
	SetFilename(filepath.Join(dir, "tasks.json"))
	defer SetFilename("tasks.json")

	AddTask(models.Task{Title: "First task"})
	AddTask(models.Task{Title: "Second task"})

	tasks := GetTasks()
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}

	if tasks[0].ID != 1 || tasks[0].Title != "First task" {
		t.Fatalf("unexpected first task: %+v", tasks[0])
	}

	if tasks[1].ID != 2 || tasks[1].Title != "Second task" {
		t.Fatalf("unexpected second task: %+v", tasks[1])
	}
}
