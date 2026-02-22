package main

import (
	"time"
)

type Task struct {
	ID          int
	Description string
	Completed   bool
	CreatedAt   time.Time
}

type TaskList struct {
	Tasks []Task
}
