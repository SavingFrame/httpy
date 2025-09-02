package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string, 1)

	go func() {
		defer close(ch)
		defer f.Close()

		line := ""
		for {
			b := make([]byte, 8)
			_, err := f.Read(b)
			if err != nil {
				break
			}
			s := string(b)
			parts := strings.Split(s, "\n")
			if len(parts) == 1 {
				line += parts[0]
			} else if len(parts) > 1 {
				for _, part := range parts[:len(parts)-1] {
					ch <- line + part
				}
				line = ""
				line = line + parts[len(parts)-1]
			}
		}
	}()

	return ch
}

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
		}
		// fmt.Printf("Connection has been accepted %s\n", conn.RemoteAddr().String())

		for v := range getLinesChannel(conn) {
			fmt.Println(v)
		}
		conn.Close()
	}
}
