package logs

import (
	"log"
	"os"
)


func MakeLogs() {
	f, err := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
		
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer f.Close()
	logger := log.New(f, "CUSTOM PREFIX: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.Println("This is a log entry with a custom prefix and details")
}