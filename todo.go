package main

import (
	"bufio"   //to read sentences from keyboard
	"fmt"     //print text to screen and read input
	"os"      //access keyboard input
	"strings" // to clean up input by removing extra spaces / newlines
	"time"    //working with date and time
)

/*A STRUCT is like a form with labeled boxes*/

// UserInput is a struct that describes what one task looks like
type UserInput struct {
	DailyTask string    //User input task name (task title)
	Category  string    //User input task category
	Done      bool      // true = done, false = not done
	Reminder  time.Time //time for reminder
}

// todo function asks user for input and creates a task
func todo() UserInput {

	//Create a reader (bufio.NewReader) that listens to the full lines(sentences) of input from the keyboard when user types.
	//os.Stdin - the keyboard, bufio.NewReader - a smart listener
	reader := bufio.NewReader(os.Stdin)

	//these variables store the user input
	var taskTitle string
	var category string
	//var doneOrNot bool
	var reminderInput string
	var reminderTime time.Time
	var err error

	//Ask for input (TaskTitle)
	fmt.Println("What are your plans today? ")
	/*Read the full sentence. Reader - reads everything user types till they press enter. ReadString returns 2 things; text user. I typed (tasktitle) and an error which I am ignoring for now */
	taskTitle, _ = reader.ReadString('\n')
	//Clean the input by removing extra spaces and the newline \n
	taskTitle = strings.TrimSpace(taskTitle)

	//Ask for category
	fmt.Println("Enter category")
	category, _ = reader.ReadString('\n')
	category = strings.TrimSpace(category)
	//fmt.Scan(&category)

	//Ask if task is done
	fmt.Println("Are you done? (Yes/No): ")
	doneInput, _ := reader.ReadString('\n')  // read user's input and store in doneInput. Also ignore errors "-"
	doneInput = strings.TrimSpace(doneInput) //clean the input

	doneOrNot := false //create variable to store bool. Stores false first and only changes to true if user inputs yes
	if strings.ToLower(doneInput) == "yes" || strings.ToLower(doneInput) == "y" {
		//if any conditions are met, store true in varable doneInput
		doneOrNot = true
	}

	//Ask for reminder time
	fmt.Println("Set reminder (YYYY-MM-DD HH:MM) eg. 2026-01-07 21:30")
	reminderInput, _ = reader.ReadString('\n')
	reminderInput = strings.TrimSpace(reminderInput)

	/* The time.ParseInLocation function tries to trun the text into a real time.Time value. reminderInput is the text user typed and
	time.Local makes it use the computer's local time zone. It returns two things, the parsed time (reminderTime) and (err) to tell if parsing failed.
	*/
	reminderTime, err = time.ParseInLocation("2006-01-02 15:04", reminderInput, time.Local)
	if err != nil { //if there's an error in user's input, run the code
		fmt.Println("Invalid time format. Reminder will be empty")
		reminderTime = time.Time{}
	}

	//Create a variable called task using a struct
	//task is used to store the user's entire input records in the slice (taskItems).
	task := UserInput{
		DailyTask: taskTitle,
		Category:  category,
		Done:      doneOrNot,
		Reminder:  reminderTime, //Added time
	}

	//Print the task details
	fmt.Println("\n ##Your Task Summary##")
	fmt.Printf("Task: %s\n Category: %s\n Are you done? %t\n", task.DailyTask, task.Category, task.Done)

	if task.Reminder.IsZero() { //if the task reminder is empty.......
		fmt.Println("Reminder: (none)") //print
	} else {
		fmt.Println("Reminder", task.Reminder.Format("2006-01-02 15:04"))
	}
	return task
}

// Add one task into a slice of tasks
func addTasks(taskItems []UserInput, task UserInput) []UserInput {
	/*The function addTasks takes argument of (taskItems) which is the slice we are adding to.
	It takes another agrument (task) which will contain the appended values or new tasks.*/
	var updatedTaskItems = append(taskItems, task)
	// The variable updatedTaskItems  contains the original slice and the newtask added to the end.
	return updatedTaskItems //sends the2 updated slice back to the main function so it's printed when called.
}

// Print all tasks
func printtasks(taskItems []UserInput) { //prints the list of tasks
	fmt.Println()

	for index, task := range taskItems { // For every task in the list, give its position and its value.
		fmt.Printf("## Your tasks ## %d.%+v\n", index+1, task) //%+v will print the value with field names

	}
}

func deleteTasks(taskItems []UserInput, index int) []UserInput {
	//this function returns a new slice without the deleted item
	return append(taskItems[:index], taskItems[index+1:]...)
}
