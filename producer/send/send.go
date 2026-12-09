package send

import (
	"fmt"
	"net"
)

func SendMessage(key string, msg string, partition int32, topic string, conn net.Conn) (int, error) {
	
	result := fmt.Sprintf("key-%s\r\nmsg-%s\r\npartition-%d\r\ntopic-%s\r\n", key, msg, partition, topic)
	producerMessage := []byte(result)
	return conn.Write(producerMessage)
}