package src

import (
	"BlackoutServer/Transports"
	"context"
	"fmt"
	"log"
)

func main() {
	fmt.Println("welcome de blackout c2 lite server . made by hackpatato")
	    if err := transports.Run(context.Background()); err != nil {
        log.Fatal(err)
    }

}