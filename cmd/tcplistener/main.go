package main

import (
	"fmt"
	"net"

	"httpy/internal/request"
)

func main() {
	listener, err := net.Listen("tcp4", ":42069")
	if err != nil {
		panic("error while starting web server")
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("cannot accept tcp connection. Error: %s\n", err)
			continue
		}
		fmt.Printf("Connection has been accepted %s\n", conn.RemoteAddr().String())

		r, err := request.RequestFromReader(conn)
		if err != nil {
			continue
		}
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for key, value := range r.Headers {
			fmt.Printf("- %s: %s\n", key, value)
		}
		conn.Close()
	}
}
