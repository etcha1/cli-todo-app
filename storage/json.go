package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/etcha1/cli-todo-app/models"
)

var Filename string = "tasks.json"

func SetFilename(name string) {
	Filename = name
}

func AddTask(task models.Task) {
	tasks := GetTasks()
	// set task id
	if len(tasks) > 0 {
		lastTask := tasks[len(tasks)-1]
		task.ID = lastTask.ID + 1
	}

	// Append the new data to the slice
	tasks = append(tasks, task)

	UpdateTasks(tasks)
}

func UpdateTasks(tasks []models.Task) {
	// Marshal the updated slice back into JSON bytes
	// Use MarshalIndent for human-readable output, or json.Marshal for minified output
	updatedJSON, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		panic(err)
	}

	// Write the entire updated JSON array back to the file
	// 0644 gives read/write permissions to the owner and read permissions to others
	err = os.WriteFile(Filename, updatedJSON, 0644)
	if err != nil {
		panic(err)
	}
}

func GetTasks() []models.Task {
	// Read the existing file content
	var tasks []models.Task
	fileData, err := os.ReadFile(Filename)

	if err != nil {
		// If the file does not exist, initialize a clean slice.
		// For any other read error, terminate the program.
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("File does not exist. Creating a new one...")
			tasks = []models.Task{}
		} else {
			panic(err)
		}
	} else {
		// Unmarshal the byte data into our slice
		if err := json.Unmarshal(fileData, &tasks); err != nil {
			panic(fmt.Errorf("failed to unmarshal JSON: %w", err))
		}
	}

	return tasks
}
