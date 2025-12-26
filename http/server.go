package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HttpServer struct {
	httpHandlers *HttpHandlers
}

func NewHttpServer(httpHandler *HttpHandlers) *HttpServer {
	return &HttpServer{
		httpHandlers: httpHandler,
	}
}

func (s *HttpServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/todos").Methods("POST").HandlerFunc(s.httpHandlers.HandleCreate)
	router.Path("/todos/{id}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetTask)
	router.Path("/todos").Methods("GET").Queries("completed", "true").HandlerFunc(s.httpHandlers.HandleGetAllCompletedTasks)
	router.Path("/todos").Methods("GET").Queries("completed", "false").HandlerFunc(s.httpHandlers.HandleGetAllUncompletedTasks)
	router.Path("/todos").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAllTasks)
	router.Path("/todos/{id}").Methods("PUT").HandlerFunc(s.httpHandlers.HandleCompleteTask)
	router.Path("/todos/{id}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandleDeleteTask)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
