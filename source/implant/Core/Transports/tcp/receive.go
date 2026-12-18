package tcp

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	
)

var ServerAddress = "127.0.0.1:8080"

type LastMessage struct {
	Text       string
}

var (
	lastMsgMu  sync.RWMutex
	lastMsgVal LastMessage

	connMu     sync.Mutex
	activeConn net.Conn
) 
func GetLastMessage() LastMessage {
	lastMsgMu.RLock()
	defer lastMsgMu.RUnlock()
	return lastMsgVal
}

func setLastMessage(text string) {
	lastMsgMu.Lock()
	defer lastMsgMu.Unlock()
	lastMsgVal = LastMessage{Text: text}
}

// ---
func ConnectAndListen() error {
	conn, err := net.Dial("tcp", ServerAddress)
	if err != nil {
		return err
	}

	connMu.Lock()
	activeConn = conn
	connMu.Unlock()

	go readLoop(conn)
	return nil
}

func SendMessage(text string) error {
	connMu.Lock()
	conn := activeConn
	connMu.Unlock()

	if conn == nil {
		return fmt.Errorf("baglanti acik degil")
	}

	_, err := fmt.Fprintln(conn, text) // scanner.Scan() için \n ekler
	return err
}

func readLoop(conn net.Conn) {
	defer func() {
		conn.Close()
		connMu.Lock()
		if activeConn == conn {
			activeConn = nil
		}
		connMu.Unlock()
	}()

	scanner := bufio.NewScanner(conn)
	const maxLineSize = 1 * 1024 * 1024
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)

	for scanner.Scan() {
		setLastMessage(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("reading error:", err)
	}
}