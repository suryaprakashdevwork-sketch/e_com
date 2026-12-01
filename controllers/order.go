package controllers

import (
	"errors"
	"fmt"
	"pro/database"
	"pro/models"
	"time"
)



func GetOrdersById(id int)(models.Order,error){
	var order models.Order
	for _,v := range database.OrderData{
		if v.ID != id {
			return models.Order{},errors.New("no order with id is present into data ... invertory *******")
			
		}
		order  = v
	

	}
		return order,nil
}
func GetAllOrder()[]models.Order{
	return database.OrderData

}
func AddOrder() models.Order {
    var a models.Order

    fmt.Print("Enter ID: ")
    fmt.Scan(&a.ID)

    fmt.Print("Enter Amount: ")
    fmt.Scan(&a.Amount)

    fmt.Print("Enter Is Delivered: ")
    fmt.Scan(&a.IsDelivered)

    fmt.Print("Enter Is Paid: ")
    fmt.Scan(&a.IsPaid)

    fmt.Print("Enter PaymentIDs: ")
    fmt.Scan(&a.PaymentIDs)

    fmt.Print("Enter ProductIDs: ")
    fmt.Scan(&a.ProductIDs)

    a.CreatedAt = time.Now()
    a.UpdatedAt = time.Now()

    a.ID = len(database.OrderData) + 1

    return a
}

func AddOrderToDatabase(a models.Order) {
    database.OrderData = append(database.OrderData, a)
}

func AddOrderTOO() {
    a := AddOrder()

    AddOrderToDatabase(a)

    fmt.Println("Good..... your order have been saved Successfully!")
}

 func DeleteOrderById(id int)([]models.Order,error){
	var slice [] models.Order
	for _,v := range database.OrderData{

        if v.ID != id {
            slice = append(slice, v)
        }
    }

    return slice, nil
}
 

