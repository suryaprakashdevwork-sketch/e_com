package main

import (
	"encoding/json"
	"log"
	"os"
)

type User struct {
	Id        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
}

const FileName = `C:\Users\surya\surya\flipcart\samplePractice\data.json`

func main() {

	log.Println("Starting the program")

	// check if file already exists into system

	// os.File

	f, err := os.Create(FileName)
	if err != nil {
		log.Printf("\n\nfaild to create %s file into system due to this error : %s\n\n", FileName, err)
		os.Exit(1)
	}

	var data User = User{
		Id:        2,
		FirstName: "XXXXXX",
		LastName:  "XXXXXX",
		Age:       99,
	}

	convertedData, err := json.Marshal(data)
	if err != nil {
		log.Printf("failed to convert struct into json due to this error : %s\n", err)
		os.Exit(1)
	}

	_, err = f.Write(convertedData)
	if err != nil {
		log.Printf("\n\nfaild to write data into %s file due to this error : %s\n\n", FileName, err)
		os.Exit(1)
	}

	log.Println("User Added Successfully !")
	log.Printf("Data Added Successfully into file : %s\n\n", FileName)

	fileData, err := os.ReadFile(FileName)
	if err != nil {
		log.Printf("failed to read data from file : %s due to this error : %s\n\n", FileName, err)
	}

	var newData User

	if err = json.Unmarshal(fileData, &newData); err != nil {
		log.Println("failed to unmarshal data back to user struct")
	}

	log.Println("final output is : ")
	log.Println(newData)
}
