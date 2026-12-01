package database

import (
	"pro/models"
	"time"
)

var U models.User
var Input string

var UsersData = []models.User{
	{
		ID:        1,
		FirstName: "surya",
		LastName:  "dalal",
		MobileNo:  "98778978789",
		Email:     "surya1@gmail.com",
		Password:  "Surya123",
		Address: models.Address{
			ID:        1,
			UserID:    1,
			Street:    "chiri",
			City:      "Rohtak",
			State:     "Haryana",
			Country:   "India",
			ZipCode:   "124514",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
	{
		ID:        2,
		FirstName: "pawan",
		LastName:  "sharma",
		MobileNo:  "98775678789",
		Email:     "pawans@gmail.com",
		Password:  "Pawan123",
		Address: models.Address{
			ID:        2,
			UserID:    2,
			Street:    "kheri meham",
			City:      "Rohtak",
			State:     "Haryana",
			Country:   "India",
			ZipCode:   "124514",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
}

var ProductsData = []models.Product{
	{
		ID:        1,
		Name:      "Mobile",
		Category:  "Electronics",
		Quantity:  5,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
	{
		ID:        2,
		Name:      "TV",
		Category:  "Electronics",
		Quantity:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
	{
		ID:        3,
		Name:      "AC",
		Category:  "Electronics",
		Quantity:  5,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
}
    var AddressData = []models.Address{
		{    
			ID:   1,
			UserID: 1,
			Street:  "main street",
		  City: "ROHATK",
		   State: "HARYANA",
		 	Country: "INDIA",
		ZipCode: "124514",
	     CreatedAt: time.Now(),
		UpdatedAt: time.Now(),	
	},
	{      
		ID:   4,
			UserID: 2,
			Street:  "LAST street",
		  City: "SONIPAT",
		   State: "HARYANA",
		 	Country: "INDIA",
		ZipCode: "125514",
	     CreatedAt: time.Now(),
		UpdatedAt: time.Now(),	 

	},
} 
      var PaymentData = []models.Payment{
	  {
		ID:  1,
		OrderID:  "2" ,
		TransactionID: "1234567890",
		Amount: 112,
		IsPaid: true,
		Mode: "UPI",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	  },
	  {
		
		ID:  2,
		OrderID:   "3",
		TransactionID: "1234564789",
		Amount: 1112,
		IsPaid: false,
		Mode: "cash",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		  
	  },
	}
	   
		
			 var OrderData = []models.Order{
    {
        ID:          2,
        Amount:      1,
        IsDelivered: true,
        PaymentIDs:  []int{1, 2},
        ProductIDs:  []int{1, 2, 3},
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    },

	 {
        ID:          3,
        Amount:      1112,
        IsDelivered: false,
        PaymentIDs:  []int{1, 2},
        ProductIDs:  []int{1, 2, 3},
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    },

	 
}    
