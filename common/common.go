package common

// Config holds the shared application configuration, populated from command-line flags.
type Config struct {
	// ClientMode determines if the application runs as a server or client.
	ClientMode bool

	// FreqMHz is the center frequency for the SDR in Megahertz.
	FreqMHz float64

	// SampleRateMHz is the sample rate for the SDR in Megahertz.
	SampleRateMHz float64

	// Gain is the tuner gain in tenths of a decibel. 0 means auto-gain.
	Gain int

	// DeviceIndex is the numerical index of the RTL-SDR device to use.
	DeviceIndex int

	// McastAddr is the UDP multicast address and port (e.g., "239.0.0.1:1234").
	McastAddr string

	// TCPAddr is the local TCP address and port for the client mode server (e.g., "127.0.0.1:1234").
	TCPAddr string
}
