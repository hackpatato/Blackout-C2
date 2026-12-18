package tcp

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

var ServerAddres = "127.0.0.1:8080"

type LastMessage struct {
	Text       string
}

var (
	lastMsgMu  sync.RWMutex
	lastMsgVal LastMessage
) 
func GetLastMessage() LastMessage {
	lastMsgMu.RLock()
	defer lastMsgMu.RUnlock()
	return lastMsgVal
}

func setLastMessage(text string) {
	lastMsgMu.Lock()
	defer lastMsgMu.Unlock()
	lastMsgVal = LastMessage{
		Text:       text,
	}
}

// ---
func ReciveMsg() {
	listener, err := net.Listen("tcp", ServerAddres)
	if err != nil {
		fmt.Println("server not started", err)
		return
	}

	defer listener.Close()

	fmt.Println("tcp is started, waiting connet")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener accept error ", err)
			continue
		}
		go HandleConnection(conn)
	}

}

func HandleConnection(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	fmt.Println("new client connected", addr)

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()
		setLastMessage(line)

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("reading error ", err)

	}

	fmt.Println("client is disconted", addr)
}