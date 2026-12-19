package tcp

import (
	"fmt"
	"time"
)


const serverTımeOut = 3 * time.Second




func SendToClientByKey(key, text string) error {
	clientsMu.RLock()
	entry, ok := clients[key]
	clientsMu.RUnlock()
	if !ok {
		return fmt.Errorf("client err by tcp send: %s", key)
	}

	entry.writeMu.Lock()
	defer entry.writeMu.Unlock()

	_ = entry.conn.SetWriteDeadline(time.Now().Add(serverTımeOut))
	_, err := fmt.Fprintln(entry.conn, text)
	_ = entry.conn.SetWriteDeadline(time.Time{})
	return err
}
func SendAmessage() {
	fmt.Println("first client name second command message")
	var client string
	var message string
	fmt.Scan(&client)
	fmt.Scanln(&message)
	err := SendToClientByKey(client, message)
	if err != nil {
		fmt.Println("Send message error:", err)
	}
}
