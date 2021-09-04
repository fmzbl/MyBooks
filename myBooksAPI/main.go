package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB
var err error

func connectDB() {
	db, err = sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/myBooks")
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println("Succesfully connected to database")
	}
}

func main() {
	defer db.Close()
	connectDB()
	server := NewServer("5050")

	server.Handle("/", "GET", HandleRoot)
	server.Handle("/getbooks", "GET", GetBooks)
	server.Handle("/addbook", "POST", AddBook)
	server.Handle("/delbook", "POST", DeleteBook)
	server.Handle("/updatebook", "POST", UpdateBook)

	err := server.Listen()
	if err != nil {
		fmt.Println(err)
	}
}
