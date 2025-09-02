package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		fmt.Errorf("error while opening file %e", err)
	}
	line := ""
	for {
		b := make([]byte, 8)
		_, err := f.Read(b)
		if err != nil {
			break
		}
		s := string(b)
		parts := strings.Split(s, "\n")
		for _, v := range parts[:len(parts)-1] {
			fmt.Printf("read: %s\n", line+v)
		}
		line = "" + parts[len(parts)-1]
	}
}
