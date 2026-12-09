package main

import (
	"fmt"
	"log"
	"net"
	"os"
)




func main(){

	if len(os.Args) < 2 {
		log.Fatal("Give port Number")
	}


	// var ConnMapper map[string]*net.Conn

	port := fmt.Sprintf(":%s", os.Args[1])

	socket, err := net.Listen("tcp", port)

	if err != nil {
		log.Fatal(err)
	}
	log.Print("Socket Created")
	for {

		conn, err := socket.Accept()



		if err != nil {
			continue
		}

		log.Print("Connection Accepted.....")
		
		go handleConn(conn)
	}
	
}

func handleConn(conn net.Conn){

	// ConnMapper[conn.RemoteAddr().String()] = &conn
	defer conn.Close()
	for {
		data := make([]byte, 1024)
		n, _ := conn.Read(data)
		fmt.Printf("%s", string(data[:n]))
	}
}


// func Parsing(data string){
	
// }