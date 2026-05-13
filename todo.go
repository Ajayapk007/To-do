package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aquasecurity/table"
)

type Todo struct {
	Title       string
	Status      bool
	CreateAt    time.Time
	CompletedAt *time.Time
}

type Todos []Todo 
func (todos *Todos) add(title string) {
	todo := Todo{
		Title:       title,
		Status:      false,
		CreateAt:    time.Now(),
		CompletedAt: nil,
	}
	*todos = append(*todos, todo)
}
 
func (todos *Todos) validateIndex(index int) error {
	if index < 0 || index >= len(*todos) {
		err := errors.New("invalid index")
		fmt.Println("Error:", err)
		return err
	}
	return nil
} 
func (todos *Todos) deleteTask(index int) {
	err := todos.validateIndex(index)
	if err != nil {
		return
	}

	*todos = append((*todos)[:index], (*todos)[index+1:]...)
}
 
func (todos *Todos) done(index int) error {
	err := todos.validateIndex(index)
	if err != nil {
		return err
	}
 
	if !(*todos)[index].Status {
		currTime := time.Now()
		(*todos)[index].CompletedAt = &currTime
		(*todos)[index].Status = true
	}
	return nil
}
 
func (todos *Todos) edit(index int, newTask string) error {
	err := todos.validateIndex(index)
	if err != nil {
		return err
	}

	(*todos)[index].Title = newTask
	return nil
}
 
func (todos *Todos) printList() {
	t := table.New(os.Stdout)
	t.SetRowLines(false)
	t.SetHeaders("#", "Title", "Status", "Creation Time", "Completion Time")

	for index, item := range *todos {
		done := "❌"
		completedAt := ""

		if item.Status {
			done = "💎"
			if item.CompletedAt != nil {
				completedAt = item.CompletedAt.Format(time.RFC1123)
			}
		}

		t.AddRow(
			strconv.Itoa(index),
			item.Title,
			done,
			item.CreateAt.Format(time.RFC1123),
			completedAt,
		)
	}
	t.Render()
}