package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	assets "the-shop"
	"time"
)

type Home_ProductData struct {
	Name  string
	Price string
	Image string
	UUID  string
}

type Home_PageData struct {
	Title    string
	Year     int
	Products []Home_ProductData
}

func retreive_product_list() ([]Home_ProductData, error) {
	var data []Home_ProductData

	db, err := sql.Open("mysql", db_conf().FormatDSN())
	if err != nil {
		return data, nil
	}

	rows, err := db.Query("SELECT name, price, image, uuid FROM products")
	if err != nil {
		return data, err
	}
	defer rows.Close()

	for rows.Next() {
		var row_data Home_ProductData
		err = rows.Scan(&row_data.Name, &row_data.Price, &row_data.Image, &row_data.UUID)
		if err != nil {
			return data, err
		}
		data = append(data, row_data)
	}

	err = rows.Err()
	return data, err
}

func Home(w http.ResponseWriter, r *http.Request) {

	db_data, err := retreive_product_list()
	if check_err(w, err) {
		return
	}

	var data Home_PageData
	data.Title = "products"
	data.Year = time.Now().Year()
	data.Products = db_data

	template_set, err := template.ParseFS(assets.TemplateFS, "templates/base.html", "templates/home.html")
	if check_err(w, err) {
		return
	}

	err = template_set.Execute(w, data)
	if check_err(w, err) {
		return
	}
}
