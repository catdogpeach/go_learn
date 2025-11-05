package main

import (
	"fmt"
	"net"
)

func main() {
	for i := 1; i <= 1024; i++ {
		address := fmt.Sprintf("scanme.nmap.org:%d", i)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			fmt.Println(err)
			continue
		}
		defer conn.Close()
		fmt.Printf("Connected to %s\n", address)
	}

}
