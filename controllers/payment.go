package controllers

import (
	"errors"
	"fmt"
	"pro/database"
	"pro/models"
	"time"
)

	
func GetPaymentdetailsById(id int)(models.Payment,error){
	var payment models.Payment
	for _,v := range database.PaymentData{
		if v.ID != id {
			return models.Payment{},errors.New("no payment has done with this id .in.... invertory *******")
			
		}
		payment = v
	

	}
		return payment,nil
}
func GetAllPayments()[]models.Payment{
	return database.PaymentData

}
func AddPaymentDetails() models.Payment {
    var a models.Payment

    fmt.Print("Enter ID: ")
    fmt.Scan(&a.ID)

    fmt.Print("Enter OrderID: ")
    fmt.Scan(&a.OrderID)

    fmt.Print("Enter Transaction ID: ")
    fmt.Scan(&a.TransactionID)

    fmt.Print("Enter Amount: ")
    fmt.Scan(&a.Amount)

    fmt.Print("Enter IS Paid: ")
    fmt.Scan(&a.IsPaid)

    fmt.Print("Enter Mode: ")
    fmt.Scan(&a.Mode)

    a.CreatedAt = time.Now()
    a.UpdatedAt = time.Now()

    a.ID = len(database.OrderData) + 1

    return a
}

func AddPaymentToDatabase(a models.Payment) {
    database.PaymentData = append(database.PaymentData, a)
}

func AddPaymentTOO() {
    a := AddPaymentDetails()

    AddPaymentToDatabase(a)

    fmt.Println("Good..... your *payment* information have been saved Successfully!")
}

 func CancelaymentById(id int)([]models.Payment,error){
	var slice [] models.Payment
	for _,v := range database.PaymentData{

        if v.ID != id {
            slice = append(slice, v)
        }
    }

    return slice, nil
}
 

