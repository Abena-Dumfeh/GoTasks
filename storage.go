package main

import (
	"encoding/json"
	"os"
)

func saveTasksToFile(tasks []UserInput) error { //this function receives a list of tasks and returns an error so caller knows if saving failed or not
	file, err := os.Create("tasks.json") // create or overwrite file tasks.json
	//error check
	if err != nil {
		return err
	}
	defer file.Close() //close file

	encoder := json.NewEncoder(file) //write directly to json file
	encoder.SetIndent("", "  ")      // pretty JSON

	return encoder.Encode(tasks)
}

func loadTasksFromFile() ([]UserInput, error) { //this function returns slice of tasks and an error
	file, err := os.Open("tasks.json") //open the file and read from it
	//error check
	if err != nil {
		if os.IsNotExist(err) {
			return []UserInput{}, nil // no file yet = no tasks
		}
		return nil, err
	}
	defer file.Close()

	var tasks []UserInput            //create the slice
	decoder := json.NewDecoder(file) //read json
	err = decoder.Decode(&tasks)

	return tasks, err
}
