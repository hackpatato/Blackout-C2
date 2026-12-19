package tcp

import (
	"BlackoutServer/data"
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"
	"sync"
)

var (
	ServerListenAddr = "127.0.0.1:8080"
	ServerCertFile   = "server.crt"
	ServerKeyFile    = "server.key"
	ServerCAFile     = "ca.crt"
	ServerHandshakeT = 5 * time.Second
)
type clientEntry struct {
	conn    net.Conn
	writeMu sync.Mutex
}

var (
	clientsMu sync.RWMutex
	clients   = make(map[string]*clientEntry)
)

//--- 
func clientKey(conn net.Conn) string {
	if tlsConn, ok := conn.(*tls.Conn); ok {
		state := tlsConn.ConnectionState()
		if len(state.PeerCertificates) > 0 && state.PeerCertificates[0].Subject.CommonName != "" {
			return state.PeerCertificates[0].Subject.CommonName
		}
	}
	return conn.RemoteAddr().String()
}

func registerClient(conn net.Conn) string {
	key := clientKey(conn)
	entry := &clientEntry{conn: conn}

	clientsMu.Lock()
	if old, exists := clients[key]; exists {
		_ = old.conn.Close()
	}
	clients[key] = entry
	clientsMu.Unlock()

	return key
}

func unregisterClient(key string, conn net.Conn) {
	clientsMu.Lock()
	if cur, exists := clients[key]; exists && cur.conn == conn {
		delete(clients, key)
	}
	clientsMu.Unlock()
}
//---
func loadServerMTLSConfig() (*tls.Config, error) {
	serverCert, err := tls.LoadX509KeyPair(ServerCertFile, ServerKeyFile)
	if err != nil {
		return nil, err
	}

	caPEM, err := os.ReadFile(ServerCAFile)
	if err != nil {
		return nil, err
	}

	clientCAs := x509.NewCertPool()
	if !clientCAs.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("ServerCAFile error: %s", ServerCAFile)
	}

	return &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    clientCAs,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	}, nil
}


func Server() {
	tlsCfg, err := loadServerMTLSConfig()
	if err != nil {
		fmt.Println("tls config error", err)
		return
	}


	listener, err := net.Listen("tcp", ServerListenAddr)
	if err != nil {
		fmt.Println("server not started", err)
		return
	}
	defer listener.Close()

	fmt.Println("mtls server is started , waiting connet...")

	for {
		rawConn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener accept error ", err)
			continue
		}
		tlsConn := tls.Server(rawConn, tlsCfg)
		if ServerHandshakeT > 0 {
			_ = tlsConn.SetDeadline(time.Now().Add(ServerHandshakeT))
		}
		if err := tlsConn.Handshake()
		err != nil{
			fmt.Println("tls hadnshake error", rawConn.RemoteAddr(), err)
			_ = rawConn.Close()
			continue
		}

		if ServerHandshakeT > 0 {
			_ = tlsConn.SetDeadline(time.Time{})
		}
		go handleClient(tlsConn)
	}
}


func handleClient(conn net.Conn) {
	key := registerClient(conn)
	defer func() {
		unregisterClient(key, conn)
		_ = conn.Close()
	}()
	fmt.Println("new client connected", key, conn.RemoteAddr().String())

	scanner := bufio.NewScanner(conn)
	const maxLineSize = 1 * 1024 * 1024
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("line", line)

		var msg data.SystemUser
		err := json.Unmarshal([]byte(line), &msg)
		if err != nil {
			fmt.Println("json unmarshal error", err)
			continue
		}
		err = data.SaveToDatabase(msg)
		if err != nil {
			fmt.Println("registery error",err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("reading error:", err)
	}
	fmt.Println("client is disconnected:", conn.RemoteAddr().String())
}