package categoryController

import (
	"belajar-golang-crud/entities"
	"belajar-golang-crud/models/categoryModel"
	"net/http"
	"strconv"
	"text/template"
	"time"
)

func Index(w http.ResponseWriter, r *http.Request) {
	categories := categoryModel.GetAll()

	data := map[string]any{
		"categories": categories,
	}

	temp, err := template.ParseFiles("views/category/index.html")
	if err != nil {
		panic(err)
	}

	temp.Execute(w, data)
}
func Add(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {
		temp, err := template.ParseFiles("views/category/tambah.html")
		if err != nil {
			panic(err)
		}

		temp.Execute(w, nil)

	}

	if r.Method == "POST" {
		var category entities.Category

		category.CategoryName = r.FormValue("nama")
		category.CreatedAt = time.Now()
		category.UpdatedAt = time.Now()

		if status := categoryModel.Create(category); !status {
			temp, _ := template.ParseFiles("views/category/tambah.html")

			temp.Execute(w, nil)
		}

		http.Redirect(w, r, "/categories", http.StatusSeeOther)

	}
}
func Edit(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {

		temp, err := template.ParseFiles("views/category/edit.html")

		if err != nil {
			panic(err)
		}

		idString := r.URL.Query().Get("id")

		id, err := strconv.Atoi(idString)

		if err != nil {
			panic(err)
		}

		category := categoryModel.Detail(id)

		data := map[string]any{
			"category": category,
		}
		temp.Execute(w, data)
	}

	if r.Method == "POST" {

		var category entities.Category

		idString := r.FormValue("categoryId")

		id, err := strconv.Atoi(idString)
		if err != nil {
			panic(err)
		}

		category.CategoryName = r.FormValue("nama")
		category.UpdatedAt = time.Now()

		if status := categoryModel.Update(id, category); !status {

			http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
			return

		}

		http.Redirect(w, r, "/categories", http.StatusSeeOther)

	}

}
func Delete(w http.ResponseWriter, r *http.Request) {

	idString := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idString)
	if err != nil {
		panic(err)
	}

	if err := categoryModel.Delete(id); err != nil {
		panic(err)
	}

	http.Redirect(w, r, "/categories", http.StatusSeeOther)

}
