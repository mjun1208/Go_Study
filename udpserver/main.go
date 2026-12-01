package main

import (
	"log"
	"net"
)

func main() {
	conn, err := net.ListenPacket("udp", "127.0.0.1:7778")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	log.Println("UDP Server Started!")

	buf := make([]byte, 1024)

	for {
		// n : 受信 byte数
		// addr : 住所
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			log.Println("Read Error:", err)
			continue
		}

		log.Println("From:", addr)
		log.Println("Message:", string(buf[:n]))

		_, err = conn.WriteTo(buf[:n], addr)
		if err != nil {
			log.Println("Write Error:", err)
			continue
		}
	}
}
