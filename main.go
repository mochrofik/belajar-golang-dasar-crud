package main

import (
	"belajar-golang-crud/config"
	"belajar-golang-crud/controllers/categoryController"
	"belajar-golang-crud/controllers/homeController"
	"log"
	"net/http"
)

func main() {

	config.ConnectDB()

	http.HandleFunc("/", homeController.Welcome)

	http.HandleFunc("/categories", categoryController.Index)
	http.HandleFunc("/categories/add", categoryController.Add)
	http.HandleFunc("/categories/edit", categoryController.Edit)
	http.HandleFunc("/categories/delete", categoryController.Delete)

	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)

}
