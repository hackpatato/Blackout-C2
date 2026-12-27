package transports

import (
	"context"
	"crypto/x509"
	"log"
	"os"
	"strings"
	"time"

	"BlackoutC2Lite.linux/Modules/Execution"

	"github.com/hackpatato/EasyTcpLib"
)
const address = "127.0.0.1:8443"
const mesbuffer = 1

func clients(messages string) {
	cert, err := os.ReadFile("cert.pem")
	if err != nil {
		log.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cert) {
		log.Fatal("invalid certificate")
	}

	client := easytcp.Client{Roots: roots}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := client.DialContext(ctx, address)
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		log.Print(err)
		return
	}

	msg := []byte(messages)
	if _, err := conn.Write(msg); err != nil {
		log.Print(err)
		return
	}

	reply := make([]byte, mesbuffer)
	parseReply(reply)


}
func parseReply(reply []byte) int {
	switch strings.TrimSpace(string(reply)) {
	case "1":
		return 1
	case "2":
		return 2
	default:
		return 0
	}
}