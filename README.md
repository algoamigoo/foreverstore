# foreverstore

A peer-to-peer distributed file storage system written in Go.

Nodes connect over TCP, form a mesh, and can store and retrieve files across the network. Files are stored using a content-addressable layout and encrypted with AES-CTR before being sent to peers. A node can serve a file from its local disk or fetch it from another peer when the file is not present locally.

## Features

- **Custom TCP transport** — Handles dialing, accepting connections, and message exchange between nodes.
- **Content-addressable storage (CAS)** — File paths are derived from a SHA-1 hash of the key, organized into nested directories.
- **AES-CTR encryption** — Payloads are encrypted with a randomly generated key before being written or streamed to peers.
- **Peer mesh** — Nodes bootstrap from a list of known addresses and maintain a map of connected peers.
- **Store and Get API** — Transparent local or network operations. Store writes locally and replicates to peers; Get serves from disk or requests the file from the network.

## Project Structure

```text
.
├── main.go                 # Entry point and demo that starts multiple nodes
├── server.go               # FileServer: orchestration, messaging, Store/Get logic
├── store.go                # On-disk content-addressable store
├── crypto.go               # Key generation, hashing, AES-CTR encrypt/decrypt helpers
├── crypto_test.go          # Encryption round-trip tests
├── store_test.go           # Store and path transform tests
├── Makefile                # Build, run, test targets
├── go.mod / go.sum
└── p2p/
    ├── transport.go        # Transport and Peer interfaces
    ├── tcp_transport.go    # TCP implementation of the transport
    ├── tcp_transport_test.go
    ├── message.go          # RPC envelope and stream constants
    ├── encoding.go         # Message decoders (default and gob)
    └── handshake.go        # Handshake function type and no-op implementation
```

## How It Works

### Storage

Files are stored under a root directory (derived from the listen address in the demo). Each key is transformed by `CASPathTransformFunc`:

1. The key is hashed with SHA-1.
2. The hex digest is split into fixed-size blocks (5 characters).
3. These blocks become nested path segments; the full hash is used as the filename.

Example path for a key:

```text
<root>/<node-id>/ec98b/e762b/dbaa4/3977c/b82fe/13522/5259c/68f08/ec98be762bdbaa43977cb82fe135225259c68f08
```

The store supports `Has`, `Write`, `Read`, `WriteDecrypt`, `Delete`, and `Clear`.

### Networking

The `p2p` package defines:

- **Peer** — Represents a remote node (wraps a `net.Conn` plus send and stream-close helpers).
- **Transport** — Interface for address, dial, listen/accept, consume messages, and close.
- **TCPTransport** — Concrete implementation that listens, accepts, dials, runs a handshake, and feeds decoded RPCs into a channel.

Messages use a simple framing scheme:

| Prefix byte | Meaning |
| --- | --- |
| `IncomingMessage` (`0x1`) | Control message (gob-encoded) |
| `IncomingStream` (`0x2`) | Binary stream (file payload) |

Control messages are of type `Message` with a polymorphic payload:

- `MessageStoreFile` — Announces that a file is about to be streamed (includes ID, key hash, size).
- `MessageGetFile` — Requests a file by ID and key hash.

### Store Flow

1. The originating node writes the file to local disk (via a tee so the data can also be streamed).
2. It broadcasts a `MessageStoreFile` to all connected peers.
3. It then sends an `IncomingStream` marker and streams the AES-CTR encrypted payload to every peer.
4. Peers write the received stream to their own store under the same ID and key.

### Get Flow

1. If the file exists locally, it is returned from disk.
2. Otherwise, the node broadcasts a `MessageGetFile`.
3. Peers that have the file respond by sending an `IncomingStream` marker, the file size, and the (encrypted) content.
4. The requesting node decrypts and writes the data to local disk, then returns a reader.

### Encryption

- A 32-byte key is generated with `crypto/rand`.
- AES-CTR is used. A random IV is prepended to the ciphertext.
- `copyEncrypt` and `copyDecrypt` stream data through the cipher without loading entire files into memory.
- Key hashing for message payloads uses MD5 (hex-encoded).

### Bootstrap

On start, a node listens on its address, then dials each non-empty address in its bootstrap list. Connected peers are registered via the transport's `OnPeer` callback and stored in a map protected by a mutex.

## Requirements

- Go 1.21 or later

## Build and Run

```bash
make build    # produces bin/fs
make run      # builds and runs the demo
```
