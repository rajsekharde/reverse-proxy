# Reverse Proxy
An application-layer reverse proxy and load balancer built in Go

Features:
- Single entrypoint for incoming HTTP/HTTPS traffic
- TLS termination
- Request routing based on host/path/headers
- Per-path load balancing across upstream servers
- Round-Robin / Least Connections based routing with weights
- Admin server with a live analytics dashboard

![Traffic Flow Diagram](./media/reverse-proxy-diagram.png)

## How it works

- Config data is loaded from proxy-config.yml and a router is created using specified prefixes and target URLs.
- Proxy and admin HTTP servers run on separate goroutines
- Main thread blocks and listens on a channel for errors and handles interrupt signals 
- Analytics collector runs in a goroutine and stores analytics
- Target status recorder runs in a goroutine and saves running status of target servers using TCP dial
- Admin server streams live analytics snapshots every second using Server-Sent-Events (SSE)

## Running the application

Build the binary:
```bash
make build

# stores the output binary: bin/reverse-proxy
```

Run the binary:
```bash
bin/reverse-proxy
```

Run the project:
```bash
make run
```


## Pending tasks

- Add load balancing
- Add strip-prefix function
- Test app under load from generated http requests
- TLS termination