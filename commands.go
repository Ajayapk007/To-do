package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type cmdFlags struct {
	Add    string
	Del    int
	Edit   string
	Status int
	List   bool
}

func newCmdFlags() *cmdFlags {
	cf := cmdFlags{}

	flag.StringVar(&cf.Add, "add", "", "Add new task")
	flag.IntVar(&cf.Del, "del", -1, "Delete task by index")
	flag.IntVar(&cf.Status, "toggle", -1, "Specify todo by index to toggle")
	flag.StringVar(&cf.Edit, "edit", "", "Edit task by index (format 'index:new_title')")
	flag.BoolVar(&cf.List, "list", false, "List all todos")

	flag.Parse()

	return &cf
}

func (cf *cmdFlags) Execute(todos *Todos) {
	switch {
	case cf.List:
		todos.printList()

	case cf.Add != "":
		todos.add(cf.Add)

	case cf.Edit != "":
		parts := strings.SplitN(cf.Edit, ":", 2)
		if len(parts) != 2 {
			fmt.Println("Error: invalid format for edit. Use 'index:new_title'")
			os.Exit(1)
		}
		
		index, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println("Error: invalid index for edit")
			os.Exit(1)
		}
		 
		err = todos.edit(index, parts[1])
		if err != nil {
			fmt.Println("Error executing edit:", err)
			os.Exit(1)
		}

	case cf.Status != -1: 
		err := todos.done(cf.Status)
		if err != nil {
			fmt.Println("Error marking task as done:", err)
			os.Exit(1)
		}

	case cf.Del != -1:
		todos.deleteTask(cf.Del)

	default:
		fmt.Println("Invalid command. Use -help to see options.")
	}
}