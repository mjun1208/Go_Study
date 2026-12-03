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
	droppedOnce := make(map[string]bool)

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

		// TEST : loss test
		if seq == 4 && !droppedOnce[key] {
			droppedOnce[key] = true
			log.Printf("[Simulated Loss] seq = 4")
			continue
		}

		previous, exists := lastSeq[key]

		already := false

		if exists {
			if seq == previous {
				log.Printf("[Duplicate] Seq=%d", seq)
				already = true
			}

			if seq < previous {
				log.Printf("[Old Packet] Seq=%d, Last=%d", seq, previous)
				already = true
			}
		}

		if !already {
			lastSeq[key] = seq

			log.Printf("[Accepted] Seq=%d, Move=%s", seq, string(body))
		}

		// 既に処理したPacketでもACKは送る
		ack := make([]byte, 4)
		binary.BigEndian.PutUint32(ack, seq)

		_, err = conn.WriteTo(ack, addr)
		if err != nil {
			log.Println("ACK Error:", err)
		} else {
			log.Printf("[ACK Sent] Seq=%d", seq)
		}
	}
}
