package server

import (
	"fmt"
	"log"
	"net"
	"rtl_multi/common"

	rtl "github.com/jpoirier/gortlsdr"
)

// Server encapsulates the server mode logic, which reads from an RTL-SDR
// and broadcasts the samples to a multicast group.
type Server struct {
	cfg common.Config
}

// New creates a new Server instance.
func New(cfg common.Config) *Server {
	return &Server{cfg: cfg}
}

// Run starts the server operation. It sets up the SDR device and multicast
// connection, then enters a loop to read and broadcast samples.
func (s *Server) Run() error {
	// --- 1. Configure RTL-SDR Device ---
	dev, err := s.setupDevice()
	if err != nil {
		return fmt.Errorf("failed to setup RTL-SDR device: %w", err)
	}
	defer dev.Close()

	// --- 2. Configure Multicast UDP Sender ---
	conn, err := s.setupMulticast()
	if err != nil {
		return fmt.Errorf("failed to setup multicast: %w", err)
	}
	defer conn.Close()

	log.Printf("Broadcasting IQ samples from device %d to %s", s.cfg.DeviceIndex, s.cfg.McastAddr)
	log.Printf("-> Frequency: %.3f MHz, Sample Rate: %.3f MHz, Gain: %.1f dB", s.cfg.FreqMHz, s.cfg.SampleRateMHz, float64(s.cfg.Gain)/10.0)

	// --- 3. Read from SDR and Broadcast ---

	// **Define a safe UDP packet size, well under the typical 1500 byte MTU.**
	const maxUdpPayloadSize = 1400

	readBuffer := make([]byte, rtl.DefaultBufLength)
	for {
		bytesRead, err := dev.ReadSync(readBuffer, len(readBuffer))
		if err != nil {
			return fmt.Errorf("SDR read failed: %w", err)
		}

		if bytesRead > 0 {
			// **FIX: Loop through the buffer and send it in smaller chunks.**
			for i := 0; i < bytesRead; i += maxUdpPayloadSize {
				end := i + maxUdpPayloadSize
				if end > bytesRead {
					end = bytesRead
				}
				chunk := readBuffer[i:end]

				// Send the small chunk as one UDP packet.
				_, err := conn.Write(chunk)
				if err != nil {
					// Log the error but don't crash. Break the inner loop
					// to avoid spamming logs for a single failed read.
					log.Printf("WARN: failed to write to multicast socket: %v", err)
					break
				}
			}
		}
	}
}

// setupDevice finds, opens, and configures the RTL-SDR dongle.
func (s *Server) setupDevice() (*rtl.Context, error) {
	if rtl.GetDeviceCount() == 0 {
		return nil, fmt.Errorf("no RTL-SDR devices found")
	}
	log.Printf("Found %d RTL-SDR device(s). Using device %d.", rtl.GetDeviceCount(), s.cfg.DeviceIndex)

	dev, err := rtl.Open(s.cfg.DeviceIndex)
	if err != nil {
		return nil, fmt.Errorf("error opening device: %w", err)
	}

	// Configure frequency, sample rate, and gain.
	freqHz := int(s.cfg.FreqMHz * 1_000_000)
	if err := dev.SetCenterFreq(freqHz); err != nil {
		dev.Close()
		return nil, fmt.Errorf("SetCenterFreq failed: %w", err)
	}

	sampleRateHz := int(s.cfg.SampleRateMHz * 1_000_000)
	if err := dev.SetSampleRate(sampleRateHz); err != nil {
		dev.Close()
		return nil, fmt.Errorf("SetSampleRate failed: %w", err)
	}

	if s.cfg.Gain == 0 { // Auto gain
		if err := dev.SetTunerGainMode(false); err != nil {
			dev.Close()
			return nil, fmt.Errorf("SetTunerGainMode (auto) failed: %w", err)
		}
		log.Println("Tuner gain set to AUTO.")
	} else { // Manual gain
		if err := dev.SetTunerGainMode(true); err != nil {
			dev.Close()
			return nil, fmt.Errorf("SetTunerGainMode (manual) failed: %w", err)
		}
		if err := dev.SetTunerGain(s.cfg.Gain); err != nil {
			dev.Close()
			return nil, fmt.Errorf("SetTunerGain failed: %w", err)
		}
		log.Printf("Tuner gain set to MANUAL: %.1f dB", float64(s.cfg.Gain)/10.0)
	}

	if err := dev.ResetBuffer(); err != nil {
		dev.Close()
		return nil, fmt.Errorf("ResetBuffer failed: %w", err)
	}

	return dev, nil
}

// setupMulticast creates a UDP connection for sending multicast packets.
func (s *Server) setupMulticast() (*net.UDPConn, error) {
	addr, err := net.ResolveUDPAddr("udp", s.cfg.McastAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	// Dialing is used for sending-only connections.
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial UDP for multicast: %w", err)
	}

	return conn, nil
}