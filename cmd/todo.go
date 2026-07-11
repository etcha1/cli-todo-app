package cmd

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/etcha1/cli-todo-app/service"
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
		service.AddTask(title)
	case "list":
		service.ListTask()
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}

		idArg := os.Args[2]
		id, err := strconv.Atoi(idArg)
		if err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}

		service.DoneTask(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}

		idArg := os.Args[2]
		id, err := strconv.Atoi(idArg)
		if err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}

		service.DeleteTask(id)
	case "edit":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide an id.")
			return
		}
		if len(os.Args) < 4 {
			fmt.Println("Error: Please provide a title.")
			return
		}

		idArg := os.Args[2]
		id, err := strconv.Atoi(idArg)
		if err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}
		title := os.Args[3]
		service.UpdateTask(id, title)
	case "clear":
		service.ClearTask()
	}
}
