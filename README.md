# Reverse Proxy
An HTTP application-layer reverse proxy and load balancer built in Go

Features:
- Single entrypoint for incoming HTTP/HTTPS traffic
- TLS termination
- Request routing based on host/path/headers
- Per-path load balancing across upstream servers
- Round-Robin / Least Connections based routing with weights

![Traffic Flow Diagram](./media/reverse-proxy-diagram.png)

## Pending tasks

- Sort routes by length to match longest prefixes first
- Add strip-prefix function
- Add analytics module and serve dashboard