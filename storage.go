package main

import (
	"encoding/json"
	"os"
)

func loadTasks(filename string) (TaskList, error) {
	var taskList TaskList

	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return TaskList{}, nil
		}
		return taskList, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&taskList)
	return taskList, err
}

func saveTasks(filename string, taskList TaskList) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(taskList)
}
