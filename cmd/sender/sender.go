package main

import (
	"io"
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

	file, err := os.Open("sent.txt")

	if err != nil {
		log.Fatal("error file opening", err)
	}

	fileBuffer := make([]byte, 32*1024)

	go func() {
		for {
			n, err := file.Read(fileBuffer)

			if n > 0 {
				conn.Write(fileBuffer[:n]) // write to the connection which server can retrieve
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				log.Fatal("error reading from file", err)
			}

		}
	}()

	buffer := make([]byte, 32*1024)

	receivedFile, err := os.Create("receiveFromReceiver.txt")

	if err != nil {
		log.Fatal("error opening file", err)
	}

	for {
		n, err := conn.Read(buffer)

		if err != nil {
			log.Fatal("read error:", err)
		}

		_, err = receivedFile.Write(buffer[:n])

		if err != nil {
			log.Fatal("error writing to file", err)
		}
	}
}
