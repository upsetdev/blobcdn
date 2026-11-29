// Command blobcdn serves BlobCDN, the CDN for beautiful SVG shapes.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"

	"github.com/upsetdev/blobcdn/internal/js"
	"github.com/upsetdev/blobcdn/internal/server"
)

func main() {
	portEnv := os.Getenv("PORT")
	if portEnv == "" {
		portEnv = "3000"
	}
	port := js.ParseInt(portEnv)
	if math.IsNaN(port) || port < 0 || port > 65535 {
		log.Fatalf("invalid PORT %q", portEnv)
	}

	hostname, _ := os.Hostname()
	srv := server.New(server.Config{
		Hostname: hostname,
		PopID:    os.Getenv("POP_ID"),
		Random:   rand.Float64,
	})

	fmt.Printf("BlobCDN listening at http://localhost:%d\n", int(port))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", int(port)), srv))
}
