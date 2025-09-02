package main

import (
	"fmt"
	"net"

	"httpy/internal/request"
)

func main() {
	listener, err := net.Listen("tcp4", ":42069")
	defer listener.Close()
	if err != nil {
		fmt.Errorf("error while starting web server %e\n", err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Errorf("Cannot accept tcp connection. Error: %e\n", err)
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
		defer conn.Close()
	}
}
