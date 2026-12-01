package main

import (
	"encoding/binary"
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
	// Sequence 管理
	lastSeq := make(map[string]uint32)

	for {
		// n : 受信 byte数
		// addr : 住所
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			log.Println("Read Error:", err)
			continue
		}

		if n < 4 {
			log.Println("Invalid Packet: too short")
			continue
		}

		// Header & Body
		seq := binary.BigEndian.Uint32(buf[:4])
		body := buf[4:n]

		key := addr.String()

		previous, exists := lastSeq[key]

		if exists && seq <= previous {
			log.Printf("[Ignored] Seq=%d, Last=%d", seq, previous)
			continue
		}

		lastSeq[key] = seq

		log.Println("From:", addr)
		log.Println("Message:", string(body))

		_, err = conn.WriteTo(body, addr)
		if err != nil {
			log.Println("Write Error:", err)
			continue
		}
	}
}
