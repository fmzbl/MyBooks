package main

import (
	"fmt"
	"net/http"
)

type Server struct {
	port   string
	router *Router
}

func NewServer(port string) *Server {
	return &Server{
		port:   port,
		router: NewRouter(),
	}
}

func (s *Server) Handle(path string, method string, handler http.HandlerFunc) {
	s.router.rules[path] = make(map[string]http.HandlerFunc)
	s.router.rules[path][method] = handler
}

func (s *Server) AddMiddleware(hf http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
	for _, m := range middlewares {
		hf = m(hf)
	}
	return hf
}

func (s *Server) Listen() error {
	http.Handle("/", s.router)

	addr := fmt.Sprintf("localhost:%s", s.port)
	fmt.Println("Listening on", addr)
	err := http.ListenAndServe(addr, nil)

	if err != nil {
		return err
	}

	return nil
}
