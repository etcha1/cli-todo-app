package service

import (
	"fmt"
	"slices"

	"github.com/etcha1/cli-todo-app/models"
	"github.com/etcha1/cli-todo-app/storage"
)

func AddTask(title string) {
	// Define the new item we want to add
	task := models.Task{
		ID:        1,
		Title:     title,
		Completed: false,
	}

	storage.AddTask(task)

	fmt.Println("Added task with title:", title)
}

func ListTask() {
	tasks := storage.GetTasks()

	for _, task := range tasks {
		done := "[ ]"
		if task.Completed {
			done = "[X]"
		}

		fmt.Println(done, task.Title)
	}
}

func DoneTask(id int) {
	tasks := storage.GetTasks()

	// Find the index of the struct you want to update
	idx := slices.IndexFunc(tasks, func(t models.Task) bool {
		return t.ID == id
	})

	// Modify using the index directly
	if idx != -1 {
		tasks[idx].Completed = true
	}

	storage.UpdateTasks(tasks)

	fmt.Printf("Task #%d completed.\n", id)
}

func DeleteTask(id int) {
	tasks := storage.GetTasks()

	// Find the index of the struct you want to update
	idx := slices.IndexFunc(tasks, func(t models.Task) bool {
		return t.ID == id
	})

	// Modify using the index directly
	if idx != -1 {
		tasks = append(tasks[:idx], tasks[idx+1:]...)
	}

	storage.UpdateTasks(tasks)

	fmt.Println("Deleted task #", id)
}

func UpdateTask(id int, title string) {
	tasks := storage.GetTasks()

	// Find the index of the struct you want to update
	idx := slices.IndexFunc(tasks, func(t models.Task) bool {
		return t.ID == id
	})

	// Modify using the index directly
	if idx != -1 {
		tasks[idx].Title = title
	}

	storage.UpdateTasks(tasks)

	fmt.Printf("Updated task #%d with title: %s\n", id, title)
}

func ClearTask() {
	tasks := []models.Task{}
	storage.UpdateTasks(tasks)

	fmt.Println("Cleared all tasks")
}
