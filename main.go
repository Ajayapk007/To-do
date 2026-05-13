package main

import "fmt"

func main() {
	fmt.Println("____________Inside To-do Space______________")
 
	todos := make(Todos, 0)
 
	todos.add("buy condoms")
	todos.add("call bhawna")
	todos.add("Enjoy sex with Bhawna")
 
	cmd := newCmdFlags()
 
	if !cmd.List && cmd.Add == "" && cmd.Edit == "" && cmd.Status == -1 && cmd.Del == -1 {
		fmt.Println("No flags provided. Showing current task list:")
		todos.printList()
		return
	}
 
	cmd.Execute(&todos)
 
	fmt.Println("\n--- Updated Task List ---")
	todos.printList()
}