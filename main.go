package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	filename := "tasks.json"
	taskList, err := loadTasks(filename)
	if err != nil {
		panic(err)
	}
	if len(os.Args) < 2 {
		fmt.Println(`Usage: gotodo <command> [arguments]
		Commands:
		add <description>   Add a new task
		list                List all tasks
		done <id>           Mark a task as complete
		delete <id>         Delete a task`)
		return
	}

	command := os.Args[1]
	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task description.")
			return
		}
		description := os.Args[2]
		taskList.Tasks = append(taskList.Tasks, Task{
			ID:          len(taskList.Tasks) + 1,
			Description: description,
			Completed:   false,
			CreatedAt:   time.Now(),
		})
		err = saveTasks(filename, taskList)
		if err != nil {
			panic(err)
		}
	case "list":
		for _, task := range taskList.Tasks {
			status := " "
			if task.Completed {
				status = "x"
			}
			fmt.Println("[", status, "]", task.Description)
		}
	case "complete":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task ID.")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid task ID:", os.Args[2])
			return
		}
		for i, task := range taskList.Tasks {
			if task.ID == id {
				taskList.Tasks[i].Completed = true
				break
			}
		}
		if err := saveTasks(filename, taskList); err != nil {
			panic(err)
		}
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task ID.")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid task ID:", os.Args[2])
			return
		}
		for i, task := range taskList.Tasks {
			if task.ID == id {
				taskList.Tasks = append(taskList.Tasks[:i], taskList.Tasks[i+1:]...)
				break
			}
		}
		if err := saveTasks(filename, taskList); err != nil {
			panic(err)
		}
	default:
		fmt.Println("Unknown command:", command)
		fmt.Println(`Usage: gotodo <command> [arguments]

			Commands:
			add <description>   Add a new task
			list                List all tasks
			done <id>           Mark a task as complete
			delete <id>         Delete a task`)
	}
}
