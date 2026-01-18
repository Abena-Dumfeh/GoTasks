package main // This file is part of the runnable Go program (the entry-point package)

import ( // Import the packages (tools) we need
	"bufio"   // Lets us read full lines of text from the keyboard (including spaces)
	"fmt"     // Lets us print messages to the terminal
	"os"      // Gives access to OS features like the keyboard input (os.Stdin)
	"strconv" // Converts strings to numbers (e.g., "3" -> 3)
	"strings" // Helps clean and manipulate strings (e.g., remove spaces/newlines)
)

func main() { // main() is the first function that runs when you start the program

	// Load existing tasks from tasks.json into a slice (taskItems)
	taskItems, err := loadTasksFromFile() // Call your function that reads tasks.json and returns (tasks, error)

	if err != nil { // If something went wrong while loading...
		fmt.Println("Error loading tasks:", err) // Print the error message
		return                                   // Stop the program early (exit main)
	}

	reader := bufio.NewReader(os.Stdin) // Create a "reader" that listens to the keyboard and reads full lines

	for { // Start an infinite loop so the app keeps running until the user chooses Exit

		// Show the menu every time the loop runs
		fmt.Println("\nTasks Menu")                // Print a menu title (with a blank line before it)
		fmt.Println("1) Add Task")                 // Option 1
		fmt.Println("2) View Tasks")               // Option 2
		fmt.Println("3) Mark Task as Done")        // Option 3
		fmt.Println("4) Delete Task")              // Option 4
		fmt.Println("5) Exit")                     // Option 5
		fmt.Print("Choose an option from 1 - 5: ") // Ask the user for a choice (Print keeps cursor on same line)

		choice, _ := reader.ReadString('\n') // Read what the user types until they press Enter (ignore error for now)
		choice = strings.TrimSpace(choice)   // Remove extra spaces and the ending newline (\n)

		switch choice { // Decide what to do based on the user's menu choice

		case "1": // If user chose 1...

			task := todo()                        // Call todo() to ask questions and return ONE new UserInput task
			taskItems = addTasks(taskItems, task) // Add the new task to the slice (list) of tasks

			// Save the updated task list into tasks.json
			if err := saveTasksToFile(taskItems); err != nil { // Try to save; if saving returns an error...
				fmt.Println("Error saving tasks:", err) // Print the error
			} else { // If saving worked...
				fmt.Println("Task saved!") // Confirm success to the user
			}

		case "2": // If user chose 2...

			if len(taskItems) == 0 { // If there are no tasks in the slice...
				fmt.Println("No tasks yet.") // Tell the user the list is empty
			} else { // Otherwise (we have tasks)...
				printtasks(taskItems) // Print all tasks nicely
			}

		case "3": // If user chose 3...

			if len(taskItems) == 0 { // If there are no tasks...
				fmt.Println("No tasks to mark") // Tell the user there is nothing to mark as done
				break                           // Exit ONLY this case and go back to the menu loop
			}

			printtasks(taskItems) // Show tasks so the user can see the numbers

			fmt.Print("Enter the task number to mark as done: ") // Ask which task number to complete
			input, _ := reader.ReadString('\n')                  // Read the user's input until Enter
			input = strings.TrimSpace(input)                     // Clean input (remove spaces/newlines)

			index, err := strconv.Atoi(input)                      // Convert the input string (e.g., "2") into an integer (2)
			if err != nil || index < 1 || index > len(taskItems) { // If conversion failed OR number is out of range...
				fmt.Println("Invalid task number") // Tell the user it's invalid
				break                              // Exit this case and return to menu loop
			}

			taskItems[index-1].Done = true // Mark the selected task as done (index-1 because slices start at 0)

			// Save the updated tasks (with Done=true) back into tasks.json
			if err := saveTasksToFile(taskItems); err != nil { // Try saving; if error occurs...
				fmt.Println("Error saving tasks:", err) // Print the error
			} else { // If saving worked...
				fmt.Println("Task marked as done") // Confirm success
			}

		case "4": //Delete a task
			if len(taskItems) == 0 {
				fmt.Println("No tasks to delete")
				break
			}

			printtasks(taskItems)

			fmt.Print("Enter the task number to delete:")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)

			num, err := strconv.Atoi(input)
			if err != nil || num < 1 || num > len(taskItems) {
				fmt.Println("Invalid task number.")
				break
			}

			//Change task number to slice index
			index := num - 1

			//Remove the task
			taskItems = deleteTasks(taskItems, index)

			//Save after deleting
			if err := saveTasksToFile(taskItems); err != nil {
				fmt.Println("Error saving tasks:", err)
			} else {
				fmt.Println("Task has been deleted")
			}

		case "5": // If user chose 5...

			fmt.Println("Goodbye") // Say goodbye
			return                 // Exit main() -> program ends (stops the infinite loop)

		default: // If user typed anything else...

			fmt.Println("Please choose 1, 2, 3,4 or 5.") // Tell user to enter a valid menu option
		}
	}
}
