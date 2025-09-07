package server

import (
	"fmt"
	"net"
	"strconv"
	"sync/atomic"

	"httpy/internal/request"
	"httpy/internal/response"
)

type Server struct {
	Port     int
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type HandlerError struct {
	Code    response.StatusCode
	Message string
}

type Handler func(w *response.Writer, req *request.Request) *HandlerError

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp4", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}
	s := Server{
		Port:     port,
		listener: listener,
		closed:   atomic.Bool{},
		handler:  handler,
	}

	go s.listen()
	s.closed.Store(false)
	return &s, nil
}

func (s *Server) Close() error {
	fmt.Println("Close erver")
	s.closed.Store(true)
	err := s.listener.Close()
	return err
}

func (s *Server) listen() {
	for {
		if s.closed.Load() {
			continue
		}
		conn, err := s.listener.Accept()
		if err != nil {
			fmt.Printf("cannot accept tcp connection. Error: %s\n", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) raiseError(w *response.Writer, statusCode response.StatusCode, message string) {
	err := w.WriteStatusLine(statusCode)
	if err != nil {
		fmt.Printf("Can't write status line into response %s", err)
		return
	}
	headers := response.GetDefaultHeaders(len(message))
	err = w.WriteHeaders(headers)
	if err != nil {
		fmt.Printf("Can't write headers into response %s", err)
		return
	}
	_, err = w.WriteBody([]byte(message))
	if err != nil {
		fmt.Printf("Can't write body into response %s", err)
		return
	}
}

func (s *Server) handle(conn net.Conn) {
	r, err := request.RequestFromReader(conn)
	w := response.NewWriter()
	if err != nil {
		s.raiseError(w, 500, "Cannot parse request from the reader")
		conn.Write(w.Res.Bytes())
		conn.Close()
		return
	}

	handlerErr := s.handler(w, r)
	if handlerErr != nil {
		s.raiseError(w, handlerErr.Code, handlerErr.Message)
		conn.Write(w.Res.Bytes())
		conn.Close()
		return
	}
	w.WriteStatusLine(response.StatusCodeOk)
	headers := response.GetDefaultHeaders(w.Body.Len())
	for k, v := range response.GetDefaultHeaders(w.Body.Len()) {
		w.Headers.Set(k, v)
	}

	w.WriteHeaders(headers)
	w.WriteBody(w.Body.Bytes())
	conn.Write(w.Res.Bytes())
	conn.Close()
}
