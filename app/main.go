package main

import (
	"fmt"
	"net"
	"os"
)

var (
	port = 9092
	addr = "0.0.0.0"
)

func main() {

	fmt.Println("= kafgo v0.0.1")

	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", addr, port))
	if err != nil {
		fmt.Printf("! error: failed to bind to port %d\n", port)
		os.Exit(1)
	}

	fmt.Printf("= listening on %s:%d ..\n", addr, port)

	_, err = listener.Accept()
	if err != nil {
		fmt.Println("! error: failed to accept connection: ", err)
		os.Exit(1)
	}
}
