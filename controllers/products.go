package controllers

import (
	"errors"

	"fmt"

	"pro/database"
	"pro/models"
	"time"
)

func GetProductByID(id int) (models.Product, error) {
	var product models.Product
	for _, v := range database.ProductsData {

		if v.ID != id {
			return models.Product{}, errors.New("no product of this name found into inventory")
		}
		product = v
	}
	return product, nil
}

func GetAllProducts() []models.Product {
	return database.ProductsData
}

func CheckForStock(name string) (bool, error) {
	for _, v := range database.ProductsData {

		if v.Name != name {
			return false, errors.New("no product of this name found into inventory")
		}

		if v.Quantity < 1 {
			return false, errors.New("out of stock ")
		}

	}
	return true, nil

}

func GetProductByName(name string) (models.Product, error) {
	var product models.Product
	for _, v := range database.ProductsData {
		if v.Name != name {
			return models.Product{}, errors.New("no product of this name found into inventory")
		}
		product = v
	}
	return product, nil
}

func AskDetail() models.Product {
	var p models.Product
	// p.ID = LoginID()
	fmt.Print("Enter  Name : ")
	fmt.Scanf("%s\n", &p.Name)
	fmt.Print("Enter Category :")
	fmt.Scanf("%s\n", &p.Category)
	fmt.Print("Enter Quantity : ")
	fmt.Scanf("%d\n", &p.Quantity)

	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	p.ID = len(database.ProductsData) + 1

	return p

}

func AddProductToDatabase(p models.Product) {
	database.ProductsData = append(database.ProductsData, p)
}

func LoginID() int {
	var id int
	id = len(database.ProductsData) + 1
	return id
}

func AddProduct() {
	p := AskDetail()
	AddProductToDatabase(p)
	fmt.Println("Good..... product Added Successfully!")
}

func DleteProduct(id int) ([]models.Product, error) {

	var newSlice []models.Product

	for _, v := range database.ProductsData {

		if v.ID != id {
			newSlice = append(newSlice, v)
		}

	}

	return newSlice, nil

}
