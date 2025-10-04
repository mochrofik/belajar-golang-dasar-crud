package homeController

import (
	"net/http"
	"text/template"
)

func Welcome(w http.ResponseWriter, r *http.Request) {
	temp, error := template.ParseFiles("views/home/index.html")

	if error != nil {
		panic(error)
	}

	temp.Execute(w, nil)
}
