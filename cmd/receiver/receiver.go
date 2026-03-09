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
		log.Fatal("No files chosen")
	}

	fileSlice := strings.Split(trimmedChosenFile, "|")

	binary.Write(conn, binary.BigEndian, int32(len(fileSlice)))

	fileBuffer := make([]byte, 1024)

	for _, oneFile := range fileSlice {

		fileToSend, err := os.Open(oneFile)

		if err != nil {
			log.Fatal("error opening the file", err)
		}

		defer fileToSend.Close()

		recFileInfo, err := fileToSend.Stat()

		if err != nil {
			log.Fatal(err)
		}

		recFileSize := recFileInfo.Size()
		recFileName := recFileInfo.Name()

		binary.Write(conn, binary.BigEndian, int32(len(recFileName)))

		conn.Write([]byte(recFileName))

		binary.Write(conn, binary.BigEndian, recFileSize)

		for {
			n, err := fileToSend.Read(fileBuffer)

			conn.Write(fileBuffer[:n])

			if err != nil {
				if err == io.EOF {
					break
				}
				log.Fatal("error reading from st:", err)
			}

		}
	}

}

func receiveFile(conn net.Conn) {
	var totalFiles int32

	binary.Read(conn, binary.BigEndian, &totalFiles)

	var fileNameLen int32

	var totalFileSize int64

	for i := int32(0); i < totalFiles; i++ {
		binary.Read(conn, binary.BigEndian, &fileNameLen)

		fileName := make([]byte, fileNameLen)

		_, err := io.ReadFull(conn, fileName)

		if err != nil {
			log.Fatal(err)
		}

		file, err := os.Create("/home/aayush/Documents/passStore/" + string(fileName))

		if err != nil {
			log.Fatal("error opening file:", err)
		}

		binary.Read(conn, binary.BigEndian, &totalFileSize)

		io.CopyN(file, conn, totalFileSize)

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
