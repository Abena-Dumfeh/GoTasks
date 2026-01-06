package main

import (
	"fmt"  //print and read input
	"time" //working with time
)

// UserInput is a struct that describes what one task looks like
type UserInput struct {
	DailyTask string    //task name
	SetTime   time.Time //time for reminder
	Category  string    //task category
	Done      bool      // true = done, false = not done
}

// todo function asks user for input and creates a task
func todo() {

	//these variables store the user input
	var taskTitle string
	var category string
	var doneOrNot bool

	//Ask for tasks name
	fmt.Println("What are your plans today? ")
	fmt.Scan(&taskTitle)

	//Ask for category
	fmt.Println("Enter category")
	fmt.Scan(&category)

	//Ask if task is done
	fmt.Println("Are you done")
	fmt.Scan(&doneOrNot)

	//Create a task using a struct
	task := UserInput{
		DailyTask: taskTitle,
		Category:  category,
		Done:      doneOrNot,
	}

	//Prin the task details
	fmt.Printf("Task 1: %s\n Category: %s\n Are you done?%t\n",
		task.DailyTask,
		task.Category,
		task.Done)

}
