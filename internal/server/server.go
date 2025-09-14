package server

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	httpHandler "github.com/yourname/todo-backend/internal/http"
)

type Server struct {
	handler *httpHandler.Handler
	port    string
}

func NewServer(handler *httpHandler.Handler, port string) *Server {
	return &Server{
		handler: handler,
		port:    port,
	}
}

func (s *Server) Start() error {
	router := mux.NewRouter()

	router.HandleFunc("/todos", s.handler.GetTodos).Methods("GET")
	router.HandleFunc("/todos/{id}", s.handler.GetTodo).Methods("GET")
	router.HandleFunc("/todos", s.handler.CreateTodo).Methods("POST")
	router.HandleFunc("/todos/{id}", s.handler.UpdateTodo).Methods("PUT")
	router.HandleFunc("/todos/{id}", s.handler.DeleteTodo).Methods("DELETE")

	corsHandler := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type"}),
	)

	loggedRouter := handlers.LoggingHandler(log.Writer(), router)
	finalHandler := handlers.RecoveryHandler()(corsHandler(loggedRouter))

	server := &http.Server{
		Addr:         ":" + s.port,
		Handler:      finalHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("🚀 Server starting on port %s", s.port)
	return server.ListenAndServe()
}