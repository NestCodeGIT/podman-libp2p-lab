# Podman LibP2P Lab

A production-ready containerized LibP2P network setup using Podman for running decentralized peer-to-peer nodes.

## Architecture

![Architecture Diagram](architecture.svg)

This project demonstrates a simple LibP2P network with two nodes running in Podman containers connected via a custom network. An API server provides monitoring capabilities.

### Components

- **Node1 & Node2**: LibP2P nodes implemented in Go, each with unique peer IDs and multi-address support
- **API Server**: REST API for monitoring node status
- **Podman Network**: Isolated network (`dev-net`) for inter-container communication

## Features

- ✅ Containerized LibP2P nodes
- ✅ Automatic peer discovery
- ✅ Multi-protocol support (TCP, QUIC, WebRTC, WebTransport)
- ✅ REST API for monitoring
- ✅ Graceful shutdown handling
- ✅ Production-ready Dockerfiles

## Prerequisites

- Podman
- Go 1.26+
- Linux (with systemd for user services)

## Quick Start

1. **Create Podman network:**
   ```bash
   podman network create dev-net
   ```

2. **Build the node image:**
   ```bash
   podman build -t localhost/libp2p-node .
   ```

3. **Run the nodes:**
   ```bash
   podman run -d --name node1 --network dev-net -v "$(pwd)/node1:/app" localhost/libp2p-node
   podman run -d --name node2 --network dev-net -v "$(pwd)/node2:/app" localhost/libp2p-node
   ```

4. **Start the API server:**
   ```bash
   cd api && go run main.go
   ```

5. **Check node status:**
   ```bash
   curl http://localhost:8080/status
   ```

## Project Structure

```
podman-libp2p-lab/
├── Dockerfile              # Multi-stage build for LibP2P nodes
├── go.mod                  # Go module dependencies
├── go.sum
├── readme.md               # This file
├── api/
│   ├── main.go            # REST API server
│   ├── go.mod
│   └── Dockerfile
├── node1/
│   ├── main.go            # LibP2P node implementation
│   ├── config.json        # Node configuration
│   ├── go.mod
│   └── go.sum
└── node2/
    ├── main.go
    ├── config.json
    ├── go.mod
    └── go.sum
```

## API Endpoints

- `GET /status` - Returns the status of all nodes

Example response:
```json
[
  {"name": "node1", "status": "Up 2 minutes"},
  {"name": "node2", "status": "Up 2 minutes"}
]
```

## Configuration

Each node has a `config.json` file:

```json
{
  "node": "node1",
  "port": 4001,
  "protocol": "libp2p",
  "security": "noise",
  "peerDiscovery": true
}
```

## Development

### Building Locally

```bash
# Build nodes
cd node1 && go build -o node main.go
cd ../node2 && go build -o node main.go

# Build API
cd api && go build -o api main.go
```

### Running Tests

```bash
go test ./...
```

## Deployment

### Using Docker Compose (Alternative)

Create a `docker-compose.yml`:

```yaml
version: '3.8'
services:
  node1:
    build: .
    networks:
      - dev-net
    volumes:
      - ./node1:/app
  node2:
    build: .
    networks:
      - dev-net
    volumes:
      - ./node2:/app
  api:
    build: ./api
    ports:
      - "8080:8080"
networks:
  dev-net:
    driver: bridge
```

Then run:
```bash
docker-compose up -d
```

## Monitoring

- Check container logs: `podman logs node1`
- Monitor network: `podman network inspect dev-net`
- API health check: `curl localhost:8080/status`

## Security Considerations

- Nodes run with minimal privileges
- Isolated Podman network
- No external ports exposed by default
- Configurable security protocols (Noise, TLS)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT License - see LICENSE file for details.

## Technologies Used

- **LibP2P**: Decentralized networking library
- **Go**: Programming language
- **Podman**: Container runtime
- **Alpine Linux**: Minimal container base image