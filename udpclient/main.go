package main

import (
	"log"
	"net"
	"time"
)

func main() {
	conn, err := net.Dial("udp", "127.0.0.1:7778")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	message := []byte("Hello UDP!")

	_, err = conn.Write(message)

	conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	buf := make([]byte, 1024)

	n, err := conn.Read(buf)
	if err != nil {
		log.Println("Read Error:", err)
		return
	}

	log.Println("Received:", string(buf[:n]))
}
