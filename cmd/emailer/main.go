// Command emailer runs the Emailer on port 8080.
package main

import (
	"log"

	"github.com/deployagram/deployagram-go-emailer-godog-proxy-demo/emailer"
)

func main() {
	app := emailer.New(":8080")
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	log.Printf("Emailer listening on port 8080 at %s", emailer.EmailPath)
	select {}
}
