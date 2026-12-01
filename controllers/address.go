package controllers

import (
	"errors"
	"fmt"
	"pro/database"
	"pro/models"
	"time"
)

func GetAddressById(id int)(models.Address,error){
	var address models.Address
	for _,v := range database.AddressData{
		if v.ID != id {
			return models.Address{},errors.New("no address with id is present into data ... invertory *******")
			
		}
		address  = v
	

	}
		return address,nil
}
func GetAllAddress()[]models.Address{
	return database.AddressData

}


func AddAddressBy() models.Address {
    var a models.Address

    fmt.Print("Enter UserID: ")
    fmt.Scan(&a.UserID)

    fmt.Print("Enter Street: ")
    fmt.Scan(&a.Street)

    fmt.Print("Enter City: ")
    fmt.Scan(&a.City)

    fmt.Print("Enter State: ")
    fmt.Scan(&a.State)

    fmt.Print("Enter Country: ")
    fmt.Scan(&a.Country)

    fmt.Print("Enter ZipCode: ")
    fmt.Scan(&a.ZipCode)

    a.CreatedAt = time.Now()
    a.UpdatedAt = time.Now()

    a.ID = len(database.AddressData) + 1

    return a
}

func AddAddressToDatabase(a models.Address) {
    database.AddressData = append(database.AddressData, a)
}

func AddAddress() {
    a := AddAddressBy()

    AddAddressToDatabase(a)

    fmt.Println("Good..... Address saved Successfully!")
}

 func DeleteAddressById(id int)([]models.Address,error){
	var slice [] models.Address
	for _,v := range database.AddressData{

        if v.ID != id {
            slice = append(slice, v)
        }
    }

    return slice, nil
}
 
