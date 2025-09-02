package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp4", "localhost:42069")
	if err != nil {
		fmt.Printf("Can't resolve udp address to open UDP connection %s", err)
	}
	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		fmt.Printf("Can't connect into udp4 address. Error %s", err)
	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(">")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Can't read string from the buffer, error %s", err)
			continue
		}
		_, err = conn.Write([]byte(line))
		if err != nil {
			fmt.Printf("Can't write data into UDP connection, err: %s", err)
		}
	}
}
