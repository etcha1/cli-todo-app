package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/etcha1/cli-todo-app/models"
)

func Execute() {
	if len(os.Args) < 2 {
		fmt.Println("Error: Please provide at least one argument.")
		return
	}

	operation := os.Args[1]
	switch operation {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide a title.")
			return
		}

		title := os.Args[2]
		addTask(title)
	case "list":
		listTask()
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}

		id := os.Args[2]
		doneTask(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}

		id := os.Args[2]
		deleteTask(id)
	case "edit":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}
		if len(os.Args) < 4 {
			fmt.Println("Error: Please provide a title.")
			return
		}

		id := os.Args[2]
		title := os.Args[3]
		updateTask(id, title)
	case "clear":
		clearTask()
	}
}

func addTask(title string) {
	data := models.Task{
		ID:        1,
		Title:     title,
		Completed: false,
	}

	file, err := os.Create("tasks.json")
	if err != nil {
		fmt.Println(err)
		panic(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Optional: Pretty-print the JSON output

	if err := encoder.Encode(data); err != nil {
		fmt.Println(err)
		panic(err)
	}

	fmt.Println("Added task #1 with title:", title)
}

func listTask() {
	fmt.Println("[ ] 1 Learn Go")
}

func doneTask(id string) {
	fmt.Printf("Task #%s completed.\n", id)
}

func deleteTask(id string) {
	fmt.Println("Deleted task #1")
}

func updateTask(id string, title string) {
	fmt.Println("Updated task #1 with title:", title)
}

func clearTask() {
	fmt.Println("Cleared all tasks")
}
