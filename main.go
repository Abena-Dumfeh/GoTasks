package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	// Load existing tasks
	taskItems, err := loadTasksFromFile() //calls the function loadTasksfromfile to load and read the saved tasks and safely stop the program if something goes wrong
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin) //create a reader for user input

	for {
		/*This menu shows everytime the loop runs and let's user choose what to do*/
		fmt.Println("Tasks Menu")
		fmt.Println("1) Add Task")
		fmt.Println("2) View Tasks")
		fmt.Println("3) Exit")
		fmt.Print("Choose an option from 1 - 3: ")

		choice, _ := reader.ReadString('\n') //read user's menu choice and store in choice, ignore errors for now
		choice = strings.TrimSpace(choice)   //clean the input

		//Decision making
		switch choice {
		case "1":
			// Add a new task
			task := todo()
			taskItems = addTasks(taskItems, task)

			// Save after adding
			if err := saveTasksToFile(taskItems); err != nil {
				fmt.Println("Error saving tasks:", err)
			} else {
				fmt.Println("Task saved!")
			}

		case "2":
			// View tasks
			if len(taskItems) == 0 {
				fmt.Println("No tasks yet.")
			} else {
				printtasks(taskItems)
			}

		case "3":
			fmt.Println("Goodbye")
			return // this exits the loop and ends the program

		default:
			fmt.Println("Please choose 1, 2, or 3.")
		}
	}

	/*

		printtasks(taskItems)

		taskItems = addTasks(taskItems, task)
		printtasks(taskItems)

		err = saveTasksToFile(taskItems) //save tasks to the json file
		if err != nil {
			fmt.Println("Error saving tasks:", err)
			return
		}*/

}
