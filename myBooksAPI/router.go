package main

import (
	"fmt"
	"net/http"
)

type Router struct {
	rules map[string]map[string]http.HandlerFunc
}

func (r *Router) FindHandler(path string, method string) (http.HandlerFunc, bool, bool) {
	_, exists := r.rules[path]
	handler, methodExists := r.rules[path][method]

	return handler, exists, methodExists
}

func (r *Router) ServeHTTP(rw http.ResponseWriter, request *http.Request) {
	handler, exists, methodExists := r.FindHandler(request.URL.Path, request.Method)

	if !exists {
		fmt.Fprintf(rw, "404 NOT FOUND")
		rw.WriteHeader(http.StatusNotFound)
		return
	}

	if !methodExists {
		rw.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	handler(rw, request)
}

func NewRouter() *Router {
	return &Router{
		rules: make(map[string]map[string]http.HandlerFunc),
	}
}
