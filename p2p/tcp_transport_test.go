package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTCPTransport(t *testing.T) {
	opts := TCPTransportOpts{
		ListenAddr:    ":4000",
		HandshakeFunc: NoHandshakeFunc,
		Decoder:       DefaultDecoder{},
	}

	tr := NewTCPTransport(opts)

	assert.Equal(t, opts.ListenAddr, tr.ListenAddr)
	assert.NotNil(t, tr.HandshakeFunc)
	assert.NotNil(t, tr.Decoder)
}
