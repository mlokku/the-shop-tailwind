package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	assets "the-shop"
	"time"
)

type Products_ProductData struct {
	Name        string
	SKU         string
	Price       string
	Image       string
	Description string
}

type Products_PageData struct {
	Title        string
	Year         int
	Product_info Products_ProductData
}

func retreive_product_data(uuid string) (Products_ProductData, error) {
	var data Products_ProductData

	db, err := sql.Open("mysql", db_conf().FormatDSN())
	if err != nil {
		return data, err
	}

	row := db.QueryRow("SELECT name, sku, price, image, description FROM products WHERE uuid = ?", uuid)
	err = row.Scan(&data.Name, &data.SKU, &data.Price, &data.Image, &data.Description)

	return data, err
}

func Products(w http.ResponseWriter, r *http.Request) {
	uuid := r.PathValue("uuid")

	if uuid == "" {
		Home(w, r)
		return
	}

	db_data, err := retreive_product_data(uuid)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	} else if check_err(w, err) {
		return
	}

	var data Products_PageData
	data.Title = db_data.Name
	data.Year = time.Now().Year()
	data.Product_info = db_data

	template_set, err := template.ParseFS(assets.TemplateFS, "templates/base.html", "templates/products.html")
	if check_err(w, err) {
		return
	}

	err = template_set.Execute(w, data)
	if check_err(w, err) {
		return
	}
}
