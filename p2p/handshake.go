package p2p

// HandshakeFunc is
type HandshakeFunc func(Peer) error

func NoHandshakeFunc(Peer) error { return nil }
