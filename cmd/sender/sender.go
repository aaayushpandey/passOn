package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9000") // connect to the server

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	go func() {
		for {
			text, err := reader.ReadString('\n')

			if err != nil {
				log.Fatal("read error", err)
			}

			conn.Write([]byte(text)) // write to the connection which server can retrieve
		}
	}()

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)

		if err != nil {
			log.Fatal("read error:", err)
		}

		fmt.Print("received:", string(buffer[:n]))
	}
}
