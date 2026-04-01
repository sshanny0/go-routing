package api

import (
	"go-routing/services/user"
	"log"
	"net/http"
)

type APIServer struct {
	addr string
}

func NewAPIServer(addr string) *APIServer {
	return &APIServer{addr: addr}
}

func (s *APIServer) Run() error {
	userHandler := user.NewHandler()
	userRouter := userHandler.RegisterRoutes()

	router := http.NewServeMux()
	router.Handle("/users/", http.StripPrefix("/users", userRouter))

	log.Println("Starting server on port", s.addr)
	return http.ListenAndServe(s.addr, router)
}
