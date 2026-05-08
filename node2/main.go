package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	libp2p "github.com/libp2p/go-libp2p"
)

type Config struct {
	Node          string `json:"node"`
	Port          int    `json:"port"`
	Protocol      string `json:"protocol"`
	Security      string `json:"security"`
	PeerDiscovery bool   `json:"peerDiscovery"`
}

func main() {
	configFile := "/app/config.json"
	config := Config{Node: "node2"} // default

	if data, err := os.ReadFile(configFile); err == nil {
		json.Unmarshal(data, &config)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	host, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/4002"))
	if err != nil {
		log.Fatal(err)
	}
	defer host.Close()

	fmt.Printf("%s started\n", config.Node)
	fmt.Println("Peer ID:", host.ID())
	fmt.Println("Addresses:", host.Addrs())

	// Wait for interrupt signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Printf("Shutting down %s...\n", config.Node)
		cancel()
	}()

	<-ctx.Done()
}
