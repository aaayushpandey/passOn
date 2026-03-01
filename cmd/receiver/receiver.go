package main

import (
	"io"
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

	sendFile, err := os.Open("sendToSender.txt")

	if err != nil {
		log.Fatal("error opening the file", err)
	}

	fileBuffer := make([]byte, 32*1024*1024)

	go func() {
		for {
			n, err := sendFile.Read(fileBuffer)

			conn.Write(fileBuffer[:n])

			if err != nil {
				if err == io.EOF {
					break
				}
				log.Fatal("error reading from st:", err)
			}

		}
	}()

	file, err := os.Create("received.jpg")

	if err != nil {
		log.Fatal("error opening file:", err)
	}

	buffer := make([]byte, 32*1024)

	for {

		n, err := conn.Read(buffer) //reads bytes into the buffer from the sender through the connection

		if err != nil {
			log.Fatal("error reading from buffer:", err)
		}

		_, err = file.Write(buffer[:n])

		if err != nil {
			log.Fatal("error writing to file:", err)
		}
	}

}
