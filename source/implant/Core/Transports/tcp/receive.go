package tcp

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

var (
	ServerAddress  = "127.0.0.1:8080"
	TLSServerName  = "127.0.0.1" // sertifikadaki SAN ile birebir aynı olmalı
	ClientCertFile = "client.crt"
	ClientKeyFile  = "client.key"
	CACertFile     = "ca.crt"
	HandshakeTime  = 5 * time.Second
)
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
// cryptoooo
func loadClientMTLSConfig() (*tls.Config, error) {
	clientCert, err := tls.LoadX509KeyPair(ClientCertFile, ClientKeyFile)
	if err != nil {
		return nil, err
	}

	caPEM, err := os.ReadFile(CACertFile)
	if err != nil {
		return nil, err
	}

	rootCAs := x509.NewCertPool()
	if !rootCAs.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("ca sertifikasi yuklenemedi: %s", CACertFile)
	}

	return &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      rootCAs,
		ServerName:   TLSServerName,
		MinVersion:   tls.VersionTLS12,
	}, nil
}
// ---
func ConnectAndListen() error {
	tlsCfg, err := loadClientMTLSConfig()
	if err != nil {
		return err
	}

	rawConn, err := net.Dial("tcp", ServerAddress)
	if err != nil {
		return err
	}

	tlsConn := tls.Client(rawConn, tlsCfg)
	if HandshakeTime > 0 {
		_ = tlsConn.SetDeadline(time.Now().Add(HandshakeTime))
	}

	if err := tlsConn.Handshake(); err != nil {
		_ = rawConn.Close()
		return err
	}

	if HandshakeTime > 0 {
		_ = tlsConn.SetDeadline(time.Time{}) // okuma/yazma döngüsünü kilitleme
	}

	connMu.Lock()
	activeConn = tlsConn
	connMu.Unlock()

	go readLoop(tlsConn)
	return nil
}

func SendMessage(text string) error {
	connMu.Lock()
	conn := activeConn
	connMu.Unlock()

	if conn == nil {
		return fmt.Errorf("baglanti acik degil")
	}

	_, err := fmt.Fprintln(conn, text) 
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