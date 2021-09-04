package main

import (
	"net/http"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc

type MetaData interface{}

type Book struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Editorial string `json:"editorial"`
	Id        int    `json:"id"`
	Img       string `json:"img"`
}

type Id struct {
	Id int `json:"id"`
}
