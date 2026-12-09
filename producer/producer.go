package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"kafka-producer/send"
)


func main() {

	if len(os.Args) < 2 {
		log.Fatal("Producer Args are insufficent")
	}

	port := fmt.Sprintf(":%s", os.Args[1])

	conn, err := net.Dial("tcp", port)
	if err != nil {
		log.Fatal(err)
	}

	send.SendMessage("vini-01", "hi", 0, "order", conn)
	
}

