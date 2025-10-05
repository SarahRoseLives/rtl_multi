package client

import (
	"fmt"
	"log"
	"net"
	"rtl_multi/common"
)

// Client encapsulates the client mode logic. It listens for multicast packets
// and serves them via a local TCP server that mimics rtl_tcp.
type Client struct {
	cfg common.Config
}

// New creates a new Client instance.
func New(cfg common.Config) *Client {
	return &Client{cfg: cfg}
}

// Run starts the TCP listener. For each incoming connection, it spawns a
// goroutine to handle the multicast-to-TCP bridge.
func (c *Client) Run() error {
	listener, err := net.Listen("tcp", c.cfg.TCPAddr)
	if err != nil {
		return fmt.Errorf("failed to start TCP listener on %s: %w", c.cfg.TCPAddr, err)
	}
	defer listener.Close()

	log.Printf("rtl_tcp compatible server listening on %s", c.cfg.TCPAddr)
	log.Printf("Connect your SDR software to this address.")

	for {
		tcpConn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting TCP connection: %v", err)
			continue // Don't crash the server, just wait for the next connection.
		}
		// Handle each client in its own goroutine to allow multiple simultaneous clients.
		go c.handleTCPConnection(tcpConn)
	}
}

// handleTCPConnection manages a single TCP client session.
func (c *Client) handleTCPConnection(tcpConn net.Conn) {
	clientAddr := tcpConn.RemoteAddr().String()
	log.Printf("Client connected: %s", clientAddr)
	defer log.Printf("Client disconnected: %s", clientAddr)
	defer tcpConn.Close()

	// --- 1. Subscribe to Multicast Group ---
	mcastConn, err := c.subscribeToMulticast()
	if err != nil {
		log.Printf("Error subscribing to multicast for client %s: %v", clientAddr, err)
		return
	}
	defer mcastConn.Close()

	// --- 2. Send rtl_tcp Handshake Header ---
	// This 12-byte header identifies the device to the SDR software.
	// Magic: "RTL0", Tuner: R820T (type 3), Reserved: 0
	header := [12]byte{'R', 'T', 'L', '0', 0, 0, 0, 3, 0, 0, 0, 0}
	if _, err := tcpConn.Write(header[:]); err != nil {
		log.Printf("Error sending rtl_tcp header to %s: %v", clientAddr, err)
		return
	}

	// --- 3. Bridge Multicast UDP to TCP ---
	log.Printf("Bridging multicast from %s to client %s", c.cfg.McastAddr, clientAddr)

	// Create a buffer for UDP packets. 2048 is a safe size.
	udpBuffer := make([]byte, 2048)
	var totalBytes int64

	for {
		// Read one packet from the multicast socket.
		n, _, err := mcastConn.ReadFromUDP(udpBuffer)
		if err != nil {
			log.Printf("Error reading from multicast for %s: %v", clientAddr, err)
			break // Stop bridging on read error.
		}

		if n > 0 {
			// Write the received packet to the TCP client.
			written, err := tcpConn.Write(udpBuffer[:n])
			if err != nil {
				// This usually means the client disconnected.
				log.Printf("Error writing to TCP client %s: %v", clientAddr, err)
				break // Stop bridging on write error.
			}
			totalBytes += int64(written)
		}
	}
	log.Printf("Bridge to %s closed (transferred %d bytes).", clientAddr, totalBytes)
}

// subscribeToMulticast joins the multicast group to receive IQ data.
func (c *Client) subscribeToMulticast() (*net.UDPConn, error) {
	addr, err := net.ResolveUDPAddr("udp", c.cfg.McastAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address '%s': %w", c.cfg.McastAddr, err)
	}

	// ListenMulticastUDP with a nil interface will attempt to join the
	// group on all available network interfaces.
	conn, err := net.ListenMulticastUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on multicast group %s on any interface: %w", c.cfg.McastAddr, err)
	}

	log.Printf("Subscribed to multicast group %s", c.cfg.McastAddr)
	return conn, nil
}
