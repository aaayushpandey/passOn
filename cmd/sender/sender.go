package main

import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"strings"
)

func sendFile(conn net.Conn) {
	chosenFile, err := exec.Command("zenity", "--file-selection").Output()

	if err != nil {
		log.Fatal(err)
	}

	trimmedChosenFile := strings.TrimSpace(string(chosenFile))

	file, err := os.Open(trimmedChosenFile)

	if err != nil {
		log.Fatal("error file opening ", err)
	}

	filInfo, err := file.Stat()

	if err != nil {
		log.Fatal(err)
	}

	fileName := filInfo.Name()
	fileSize := filInfo.Size()

	binary.Write(conn, binary.BigEndian, int32(len(fileName)))

	conn.Write([]byte(fileName))

	binary.Write(conn, binary.BigEndian, fileSize)

	fileBuffer := make([]byte, 1024)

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
}

func receiveFile(conn net.Conn) {
	buffer := make([]byte, 1024)

	var lenFileName int32

	binary.Read(conn, binary.BigEndian, &lenFileName)

	sendFileName := make([]byte, lenFileName)

	conn.Read(sendFileName)

	receivedFile, err := os.Create(string(sendFileName))

	if err != nil {
		log.Fatal("error opening file", err)
	}

	var sendFileSize int64

	binary.Read(conn, binary.BigEndian, &sendFileSize)

	received := int64(0)

	for received < sendFileSize {
		n, err := conn.Read(buffer)

		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal("read error:", err)
		}

		_, err = receivedFile.Write(buffer[:n])

		if err != nil {
			log.Fatal("error writing to file", err)
		}

		received += int64(n)
	}
}

func main() {
	conn, err := net.Dial("tcp", "localhost:9000") // connect to the server

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	choice := os.Args[1]

	switch choice {
	case "1":
		conn.Write([]byte{0x00}) // send file
		sendFile(conn)

	case "2":
		conn.Write([]byte{0x01}) // receive file
		receiveFile(conn)

	default:
		log.Fatal("invalid choice")
	}
}
