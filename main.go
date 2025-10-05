package main

import (
	"flag"
	"log"
	"rtl_multi/client"
	"rtl_multi/common"
	"rtl_multi/server"
)

func main() {
	// Initialize a configuration struct from the common package.
	cfg := common.Config{}

	// --- Define Command-Line Flags ---
	// Mode selection
	flag.BoolVar(&cfg.ClientMode, "client", false, "Run in client mode (multicast subscriber to local TCP server)")

	// Server-specific flags
	flag.Float64Var(&cfg.FreqMHz, "freq", 145.1, "SDR center frequency in MHz (server mode)")
	flag.Float64Var(&cfg.SampleRateMHz, "samplerate", 2.048, "SDR sample rate in MHz (server mode)")
	flag.IntVar(&cfg.Gain, "gain", 0, "SDR tuner gain in tenths of a dB (0 for auto, server mode)")
	flag.IntVar(&cfg.DeviceIndex, "device", 0, "SDR device index (server mode)")

	// Common flags
	flag.StringVar(&cfg.McastAddr, "mcast-addr", "239.10.20.30:1234", "Multicast group address and port")

	// Client-specific flags
	flag.StringVar(&cfg.TCPAddr, "tcp-addr", "127.0.0.1:1234", "Local TCP server address (client mode)")

	flag.Parse()

	// --- Start Application in Selected Mode ---
	if cfg.ClientMode {
		log.Println("Starting RTL_MULTI in CLIENT mode.")
		c := client.New(cfg)
		if err := c.Run(); err != nil {
			log.Fatalf("Client mode failed: %v", err)
		}
	} else {
		log.Println("Starting RTL_MULTI in SERVER mode.")
		s := server.New(cfg)
		if err := s.Run(); err != nil {
			log.Fatalf("Server mode failed: %v", err)
		}
	}
}
