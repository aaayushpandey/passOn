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
	chosenFile, err := exec.Command("yad", "--file", "--multiple", "--title=Select files or folders", "--center").Output()

	if err != nil {
		log.Println("File picker cancelled or failed")
		return
	}

	trimmedChosenFile := strings.TrimSpace(string(chosenFile))

	if trimmedChosenFile == "" {
		log.Fatal("no files chosen")
	}

	allFiles := strings.Split(trimmedChosenFile, "|")

	binary.Write(conn, binary.BigEndian, int32(len(allFiles)))

	fileBuffer := make([]byte, 1024)

	for _, aFile := range allFiles {
		file, err := os.Open(aFile)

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

}

func receiveFile(conn net.Conn) {
	var numFiles int32

	var lenFileName int32

	var sendFileSize int64

	binary.Read(conn, binary.BigEndian, &numFiles)

	for i := int32(0); i < numFiles; i++ {
		binary.Read(conn, binary.BigEndian, &lenFileName)

		sendFileName := make([]byte, lenFileName)

		_, err := io.ReadFull(conn, sendFileName)

		if err != nil {
			log.Fatal("error reading from connection, err")
		}

		receivedFile, err := os.Create(string(sendFileName))

		if err != nil {
			log.Fatal("error opening file", err)
		}

		binary.Read(conn, binary.BigEndian, &sendFileSize)

		io.CopyN(receivedFile, conn, sendFileSize)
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
