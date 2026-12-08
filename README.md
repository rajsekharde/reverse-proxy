# Reverse Proxy
An HTTP application-layer reverse proxy and load balancer built in Go

Features:
- Single entrypoint for incoming HTTP/HTTPS traffic
- TLS termination
- Request routing based on host/path/headers
- Per-path load balancing across upstream servers
- Round-Robin / Least Connections based routing with weights

![Traffic Flow Diagram](./media/reverse-proxy-diagram.png)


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

- Add strip-prefix function
- Add analytics module and serve dashboard