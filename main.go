package main

import (
	"flag"
	"log"

	"github.com/Prashantbhati7/TCP-echo-server/config"
	"github.com/Prashantbhati7/TCP-echo-server/server"
)

func setUpFlag(){
	flag.StringVar(&config.Host, "host", config.Host, "Host to bind to")
	flag.IntVar(&config.Port, "port", 7379, "Port to bind to")
	flag.Parse()
}

func main(){
	setUpFlag()
	log.Printf("Starting TCP server on %s:%d", config.Host, config.Port)
	server.RunSyncTCPServer();
}