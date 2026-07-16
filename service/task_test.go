package service

import (
	"path/filepath"
	"testing"

	"github.com/etcha1/cli-todo-app/storage"
)

func setupTestStorage(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	storage.SetFilename(filepath.Join(dir, "tasks.json"))
}

func TestAddTaskAndListTask(t *testing.T) {
	setupTestStorage(t)

	AddTask("Buy milk")
	AddTask("Write tests")

	tasks := storage.GetTasks()
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}

	if tasks[0].Title != "Buy milk" || tasks[1].Title != "Write tests" {
		t.Fatalf("unexpected task titles: %+v", tasks)
	}
}

func TestDoneTaskMarksTaskCompleted(t *testing.T) {
	setupTestStorage(t)

	AddTask("Pay rent")
	DoneTask(1)

	tasks := storage.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	if !tasks[0].Completed {
		t.Fatalf("expected task to be marked completed")
	}
}

func TestDeleteTaskRemovesRequestedTask(t *testing.T) {
	setupTestStorage(t)

	AddTask("One")
	AddTask("Two")
	DeleteTask(1)

	tasks := storage.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task after delete, got %d", len(tasks))
	}

	if tasks[0].Title != "Two" {
		t.Fatalf("expected remaining task to be 'Two', got %q", tasks[0].Title)
	}
}

func TestUpdateTaskChangesTitle(t *testing.T) {
	setupTestStorage(t)

	AddTask("Old title")
	UpdateTask(1, "New title")

	tasks := storage.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	if tasks[0].Title != "New title" {
		t.Fatalf("expected title to change to 'New title', got %q", tasks[0].Title)
	}
}

func TestClearTaskRemovesAllTasks(t *testing.T) {
	setupTestStorage(t)

	AddTask("One")
	ClearTask()

	tasks := storage.GetTasks()
	if len(tasks) != 0 {
		t.Fatalf("expected no tasks after clear, got %d", len(tasks))
	}
}
