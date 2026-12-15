// Command replay records the answers a browser gets for a page and serves them again, with the timings they came
// with, so a page's load is measured without the network's moods:
//
//	go run ./tools/replay -dir DIR -record   # forward to the real hosts and keep what they answer
//	go run ./tools/replay -dir DIR           # answer from what was kept
//
// It listens on 127.0.0.1:8443 as every host it is asked for, with certificates of its own certificate authority
// (DIR/ca.pem), which light is told to trust:
//
//	light drive --trust-ca DIR/ca.pem --host-map 'example.org=127.0.0.1:8443'
package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"time"
)

func main() {
	options := parse()

	s, err := open(options.dir, options.record)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              options.listen,
		Handler:           s,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			GetCertificate: s.certificate,
			MinVersion:     tls.VersionTLS12,
		},
	}
	log.Printf("replay: %d answers kept, %s on %s", len(s.kept), s.mode(), options.listen)
	log.Fatal(server.ListenAndServeTLS("", ""))
}
