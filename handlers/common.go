package handlers

import (
	"log"
	"net/http"
	"os"

	"github.com/go-sql-driver/mysql"
)

func GetEnv(key string, fallback string) string {
	value, is_set := os.LookupEnv(key)
	if is_set {
		return value
	} else {
		return fallback
	}
}

func db_conf() *mysql.Config {
	conf := mysql.NewConfig()
	conf.User = GetEnv("MARIADB_USER", "root")
	conf.Passwd = os.Getenv("MARIADB_PASSWORD")
	conf.Net = "tcp"
	conf.Addr = GetEnv("MARIADB_ADDRESS", "127.0.0.1:3306")
	conf.DBName = GetEnv("MARIADB_DATABASE", "the-shop-db")
	return conf
}

func check_err(w http.ResponseWriter, e error) bool {
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		log.Println(e.Error())
		return true
	} else {
		return false
	}
}
