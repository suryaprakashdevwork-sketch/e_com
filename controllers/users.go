package controllers

import (
	"fmt"
	"os"
	"pro/database"
	"pro/models"
	"time"
)

func Start() {
	fmt.Println("Please Login")
	fmt.Print("Enter Your Email : ")
	fmt.Scanf("%s\n", &database.U.Email)
	fmt.Print("Enter Your Password : ")
	fmt.Scanf("%s\n", &database.U.Password)

	// check emailid and password are correct or not

	for _, v := range database.UsersData {
		if database.U.Email == v.Email {
			if database.U.Password == v.Password {
				fmt.Println("Logged In Successfully !!")
				break
			} else {
				fmt.Println("Wrong Password , Please Check And Try Again !")
				break

			}
		} else {
			fmt.Println("User Not Found , Please Create Your Account First Or Check Your Email")
			fmt.Println("Want To Create Your Account ? Reply With 'Y' or 'N'")
			fmt.Scanf("%s\n", &database.Input)

			switch database.Input {
			case "Y":
				// ask user information
				fmt.Println("Adding User")
				CreateNewUser()
				for _, v := range database.UsersData {
					fmt.Println(v)
					time.Sleep(2 * time.Second)
				}
			default:
				fmt.Println("GoodBye !")
				os.Exit(1)
			}
			break
		}
	}
}

func AskInfo() models.User {
	var u models.User
	u.ID = AssignID()
	fmt.Print("Enter First Name : ")
	fmt.Scanf("%s\n", &u.FirstName)
	fmt.Print("Enter Last Name :")
	fmt.Scanf("%s\n", &u.LastName)
	fmt.Print("Enter MobileNo : ")
	fmt.Scanf("%s\n", &u.MobileNo)
	fmt.Print("Enter Email : ")
	fmt.Scanf("%s\n", &u.Email)
	fmt.Print("Enter Password :")
	fmt.Scanf("%s\n", &u.Password)

	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()

	return u

}

func AddUserToDatabase(u models.User) {
	database.UsersData = append(database.UsersData, u)
}

func AssignID() int {
	var id int
	id = len(database.UsersData) + 1
	return id
}

func CreateNewUser() {
	u := AskInfo()
	if err := models.Validate(u); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	AddUserToDatabase(u)
	fmt.Println("Hurrey.....  User Added Successfully !")
}
