package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"httpy/internal/request"
	"httpy/internal/response"
	"httpy/internal/server"
)

const port = 42069

func handler(res *response.Writer, req *request.Request) *server.HandlerError {
	var responseErr *server.HandlerError
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		responseErr = &server.HandlerError{
			Code:    response.StatusCodeBadRequest,
			Message: "Your problem is not my problem\n",
		}
	case "/myproblem":
		responseErr = &server.HandlerError{
			Code:    response.StatusCodeInteralServerError,
			Message: "Woopsie, my bad\n",
		}
	default:
		res.Body.Write([]byte("All good, frfr\n"))
	}

	return responseErr
}

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
