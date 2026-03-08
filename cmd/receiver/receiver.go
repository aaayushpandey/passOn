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

	trimmedChosenFile := strings.TrimSpace(string(chosenFile))

	sendFile, err := os.Open(trimmedChosenFile)

	if err != nil {
		log.Fatal("error opening the file", err)
	}

	recFileInfo, err := sendFile.Stat()

	if err != nil {
		log.Fatal(err)
	}

	recFileSize := recFileInfo.Size()
	recFileName := recFileInfo.Name()

	binary.Write(conn, binary.BigEndian, int32(len(recFileName)))

	conn.Write([]byte(recFileName))

	binary.Write(conn, binary.BigEndian, recFileSize)

	fileBuffer := make([]byte, 1024)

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
}

func receiveFile(conn net.Conn) {
	var fileNameLen int32

	binary.Read(conn, binary.BigEndian, &fileNameLen)

	fileName := make([]byte, fileNameLen)

	_, err := conn.Read(fileName)

	if err != nil {
		log.Fatal(err)
	}

	file, err := os.Create(string(fileName))

	if err != nil {
		log.Fatal("error opening file:", err)
	}

	var totalFileSize int64

	binary.Read(conn, binary.BigEndian, &totalFileSize)

	buffer := make([]byte, 1024)

	received := int64(0)

	for received < totalFileSize {

		n, err := conn.Read(buffer) //reads bytes into the buffer from the sender through the connection

		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal("error reading from buffer:", err)
		}

		_, err = file.Write(buffer[:n])

		if err != nil {
			log.Fatal("error writing to file:", err)
		}

		received += int64(n)
	}

}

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

	mode := make([]byte, 1)

	conn.Read(mode)

	switch mode[0] {
	case 0:
		receiveFile(conn)
	case 1:
		sendFile(conn)
	}
}
