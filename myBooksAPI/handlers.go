package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func HandleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi, Welcome to the API")
}

func AddBook(rw http.ResponseWriter, r *http.Request) {
	// decode the recived json book to a book struct
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var book Book
	err := decoder.Decode(&book)

	// if the request book does not match the Book struct
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid json")
		return
	}

	// checking if the request book is empty
	if book.Title == "" || book.Author == "" || book.Editorial == "" {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid values")
		return
	}

	//query
	_, err = db.Exec("INSERT INTO books (title, author, editorial, img) VALUES (?, ?, ?, ?);", book.Title, book.Author, book.Editorial, book.Img)

	if err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	rw.WriteHeader(http.StatusCreated)
	fmt.Fprint(rw, "Book added succesfully!")
}

func GetBooks(rw http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT * FROM books;")

	if err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []Book

	// read trough each row and fill the temp book with the row data, at the end, add it to the books slice
	var book Book
	for rows.Next() {
		err = rows.Scan(&book.Title, &book.Author, &book.Editorial, &book.Img, &book.Id)
		if err != nil {
			fmt.Println(err.Error())
		}
		books = append(books, book)
	}

	// create a json of the books slice and write response
	res, err := json.Marshal(books)
	if err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	rw.Header().Set("Access-Control-Allow-Origin", "*")
	rw.Header().Set("Content-Type", "application/json")
	rw.Write(res)
}

func UpdateBook(rw http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var book Book

	err := decoder.Decode(&book)

	// if the request book does not match the Book struct
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid json")
		return
	}

	// checking if the request book is empty
	if book.Title == "" || book.Author == "" || book.Editorial == "" || book.Id == 0 {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid values")
		return
	}

	// query
	_, err = db.Exec("UPDATE books SET title=?, author=?, editorial=?, img=? WHERE id=?;", book.Title, book.Author, book.Editorial, book.Img, book.Id)

	if err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	rw.WriteHeader(http.StatusAccepted)
	fmt.Fprint(rw, "Book updated succesfully!")
}

func DeleteBook(rw http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var rId Id
	err := decoder.Decode(&rId)

	// if the request does not match the id struct
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid json")
		return
	}

	// if the id is empty/zero value
	if rId.Id == 0 {
		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(rw, "Sorry, not valid values")
		return
	}

	//query
	res, err := db.Exec("DELETE FROM books WHERE id=?", rId.Id)

	if err != nil {
		rw.WriteHeader(http.StatusInternalServerError)
		return
	}

	// if there where no rows affected (the id isnt in the DB)
	if ra, _ := res.RowsAffected(); ra == 0 {
		fmt.Fprintf(rw, "There is no item with that ID")
		return
	}

	rw.WriteHeader(http.StatusAccepted)
	fmt.Fprint(rw, "Book deleted succesfully!")
}
