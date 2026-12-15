package main

import (
	"flag"
	"log"
)

type options struct {
	dir    string
	record bool
	listen string
}

func parse() options {
	var o options
	flag.StringVar(&o.dir, "dir", "", "the folder the answers and the certificate authority are kept in")
	flag.BoolVar(&o.record, "record", false, "forward to the real hosts and keep their answers")
	flag.StringVar(&o.listen, "listen", "127.0.0.1:8443", "where to listen")
	flag.Parse()
	if o.dir == "" {
		log.Fatal("replay: -dir is needed")
	}
	return o
}
