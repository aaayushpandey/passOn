package main

import (
	"log"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9000") // connect to the server

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	conn.Write([]byte("hello world!")) // write to the connection which server can retrieve
}
