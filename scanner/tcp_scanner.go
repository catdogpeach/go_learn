package scanner

import (
	"fmt"
	"net"
)

func TCPScanner() {
	_, err := net.Dial("tcp", "scanme.nmap.org:80")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("connected to scanme.nmap.org")
	}
}
