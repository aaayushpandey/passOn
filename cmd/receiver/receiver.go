package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":9000") //set up a listener which listens on port 9000

	if err != nil {
		log.Fatal("error listening: ", err)
	}

	defer listener.Close()

	conn, _ := listener.Accept() //sets up a connection with the sender

	defer conn.Close()

	buffer := make([]byte, 1024)

	n, _ := conn.Read(buffer) //reads bytes into the buffer from the sender through the connection

	fmt.Println("received: ", string(buffer[:n]))
}
