package main

import (
	"go-web/config"
	"go-web/controllers/categorycontroller"
	"go-web/controllers/homecontroller"
	"go-web/controllers/productcontroller"
	"log"
	"net/http"
)

func main() {
	config.ConnectDB()

	// 1. Homepage
	http.HandleFunc("/", homecontroller.Welcome)

	// 2. Categories
	http.HandleFunc("/categories", categorycontroller.Index)         // GET list
	http.HandleFunc("/categories/add", categorycontroller.Add)       // POST add
	http.HandleFunc("/categories/edit", categorycontroller.Edit)     // POST edit
	http.HandleFunc("/categories/delete", categorycontroller.Delete) // POST delete

	// 3. Products
	http.HandleFunc("/products", productcontroller.Index)         // GET list
	http.HandleFunc("/products/add", productcontroller.Add)       // POST add
	http.HandleFunc("/products/detail", productcontroller.Detail) // GET detail
	http.HandleFunc("/products/edit", productcontroller.Edit)     // POST edit
	http.HandleFunc("/products/delete", productcontroller.Delete) // POST delete

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
