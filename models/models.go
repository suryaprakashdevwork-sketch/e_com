package models

import (
	"errors"
	"strings"
	"time"
)

type User struct {
	ID        int
	FirstName string
	LastName  string
	MobileNo  string
	Email     string
	Password  string
	Address   Address
	OrderIDs  []int
    
	CreatedAt time.Time
	UpdatedAt time.Time
}

func  Validate(u User) error {

	if len(u.FirstName) == 0 {
		return errors.New("first name can't be blank")
	}

	if len(u.LastName) == 0 {
		return errors.New("last name can't be blank")
	}

	if len(u.MobileNo) < 10 || len(u.MobileNo) > 10 {
		return errors.New("mobile no. grater then or less then 10 digits are not allowed ")
	}

	if len(u.Email) < 3 || strings.Contains(u.Email, "@") == false {
		return errors.New("invalid email_id or email_id can't be blank")
	}

	if len(u.Password) < 7 || len(u.Password) > 21 {
		return errors.New("password is allowed btw 7 - 20 character max ")
	}

	return nil

}

type Address struct {
	ID        int
	UserID    int
	Street    string
	City      string
	State     string
	Country   string
	ZipCode   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Order struct {
	ID          int
	Amount      int
	IsDelivered bool
	IsPaid      bool
	PaymentIDs  []int
	ProductIDs  []int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Payment struct {
	ID            int
	OrderID       string
	TransactionID string
	Amount        int
	IsPaid        bool
	Mode          string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Product struct {
	ID        int
	Name      string
	Category  string
	Quantity  int
	CreatedAt time.Time
	UpdatedAt time.Time
} 
