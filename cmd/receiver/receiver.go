package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", ":9000") //set up a listener which listens on port 9000

	if err != nil {
		log.Fatal("error listening:", err)
	}

	defer listener.Close()

	conn, err := listener.Accept() //sets up a connection with the sender

	if err != nil {
		log.Fatal("error connectinng with sender:", err)
	}

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	go func() {
		for {
			text, err := reader.ReadString('\n')

			if err != nil {
				log.Fatal("error reading from stdin:", err)
			}

			conn.Write([]byte(text))
		}
	}()

	buffer := make([]byte, 1024)

	for {

		n, err := conn.Read(buffer) //reads bytes into the buffer from the sender through the connection

		if err != nil {
			log.Fatal("error reading from buffer:", err)
		}

		fmt.Print("received:", string(buffer[:n]))
	}

}
