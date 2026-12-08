package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Conn net.Conn
	Send chan string
	Name string
}

var (
	clients = make(map[*Client]struct{})

	mu sync.Mutex

	messages = make(chan string, 100)
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:7780")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Chat Server Started!")

	go broadcastLoop()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accpet Error", err)
			continue
		}

		client := &Client{
			Conn: conn,
			Send: make(chan string, 32),
			Name: conn.RemoteAddr().String(),
		}

		mu.Lock()
		clients[client] = struct{}{}
		mu.Unlock()

		go writeLoop(client)

		go readLoop(client)
	}
}

func readLoop(c *Client) {
	defer func() {
		removeClient(c)
		messages <- fmt.Sprintf("%s left!", c.Name)
	}()

	messages <- fmt.Sprintf("%s joined!", c.Name)

	scanner := bufio.NewScanner(c.Conn)

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())

		if text == "" {
			continue
		}

		messages <- fmt.Sprintf("%s : %s", c.Name, text)
	}

	if err := scanner.Err(); err != nil {
		log.Println("Read Error: ", err)
	}
}

func writeLoop(c *Client) {
	for message := range c.Send {
		err := c.Conn.SetWriteDeadline(
			time.Now().Add(3 * time.Second),
		)

		if err != nil {
			log.Println("Deadline Error: ", err)
			removeClient(c)
			return
		}

		// Send
		_, err = fmt.Fprintln(c.Conn, message)

		if err != nil {
			log.Println("Write Error: ", err)
			removeClient(c)
			return
		}
	}
}

func removeClient(c *Client) {
	mu.Lock()

	if _, exists := clients[c]; !exists {
		mu.Unlock()
		return
	}

	delete(clients, c)
	close(c.Send)

	mu.Unlock()

	c.Conn.Close()
}

func broadcastLoop() {
	for message := range messages {
		log.Println(message)

		var slowClients []*Client

		mu.Lock()
		for c := range clients {
			select {
			case c.Send <- message:
				// 송신 큐
			default:
				slowClients = append(slowClients, c)
			}
		}
		mu.Unlock()

		for _, c := range slowClients {
			log.Printf("[Slow Client] %s", c.Name)
			removeClient(c)
		}
	}
}
