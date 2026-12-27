package transports

import (
	"bufio"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	easytcp "github.com/hackpatato/EasyTcpLib"
)

const address = "127.0.0.1:8443"

func Startserver() {
	l, err := easytcp.Listen(address, "cert.pem", "key.pem")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go sendmsg(conn)
	}
}

func sendmsg(conn net.Conn) {
	defer conn.Close()
	setDeadline(conn)

	_, _ = conn.Write([]byte("what you want? (if you dont know read HowToUse.md)\n"))

	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Print(err)
		return
	}

	cmd, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		_, _ = conn.Write([]byte("wtf?\n"))
		return
	}

	switch cmd {
	case 1:
		msgsender(conn, 1)
	case 2:
		msgsender(conn, 2)
	default:
		_, _ = conn.Write([]byte("wtf?\n"))
	}
}

func setDeadline(conn net.Conn) {
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		log.Print(err)
	}
}

func msgsender(conn net.Conn, message int) {
	msg := []byte(strconv.Itoa(message) + "\n")
	if _, err := conn.Write(msg); err != nil {
		log.Print(err)
	}
}