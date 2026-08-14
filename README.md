# Gossip Protocol Simulation

This repository contains a simple implementation of a gossip protocol in Go. The protocol is used to propagate state information (in this case, heartbeats) across a cluster of nodes in a decentralized manner.

## Gossip Protocol Algorithm

The gossip protocol implemented here works as follows:

1. **State Maintenance**: Each node maintains a `State`, which is a key-value mapping where the key is a node's ID (its address) and the value is a UNIX epoch timestamp in milliseconds representing the last known heartbeat of that node.
2. **Periodic Gossiping**: Every 2 seconds, a node updates its own heartbeat timestamp to the current time. It then randomly selects up to 3 known peers from its peer list.
3. **State Transmission**: The node sends its entire state dictionary to the selected peers via an HTTP POST request to their `/gossip` endpoint.
4. **State Reconciliation**: When a node receives a gossip payload, it iterates through the incoming state. For each node ID in the payload:
   - If the node ID is new, it is added to the local peer list.
   - If the incoming heartbeat timestamp is greater than the locally known timestamp for that node, the local state is updated with the newer timestamp.

This ensures that information about all nodes and their latest heartbeats eventually propagates through the entire network, even if nodes only communicate with a small random subset of peers at a time.

```mermaid
graph TD
    A[Update Local Heartbeat] --> B[Select up to 3 Random Peers]
    B --> C[Send Local State via HTTP POST /gossip]
    
    D[Receive Incoming Gossip State] --> E{Is Peer New?}
    E -- Yes --> F[Add to Peer List]
    E -- No --> G{Is Incoming Timestamp > Local Timestamp?}
    F --> G
    G -- Yes --> H[Update Local State with New Timestamp]
    G -- No --> I[Ignore]
```

## Program Flow

```mermaid
graph LR
    A[main.go Starts] --> B[Parse Flags]
    B --> C[Create GossipNode]
    C --> D[Start HTTP Server on /gossip]
    C --> E[Start Gossip Routine]
    C --> F[Start Logging Routine]
    E -. Every 2s .-> G[Gossip to Peers]
    F -. Every 5s .-> H[Log State]
```

The application logic in `main.go` follows these steps:

1. **Initialization**: The program reads command-line flags for the port to listen on (`-port`) and a comma-separated list of seed nodes to connect to initially (`-seeds`).
2. **Node Creation**: A `GossipNode` instance is created, initialized with the provided address and seed peers.
3. **Background Processes**:
   - A goroutine is launched to handle the periodic gossiping (selecting peers and sending HTTP requests).
   - Another goroutine is launched to log the node's current state and known peers every 5 seconds for observability.
4. **HTTP Server**: An HTTP server is started on the specified port, exposing the `/gossip` endpoint to receive incoming state payloads from other nodes.

## Setup and Running

### Prerequisites

- Go (1.16 or higher recommended)
- Bash (for running the simulation script)

### Using the Simulation Script

The easiest way to test the protocol is using the provided `simulate.sh` script, which automatically builds the binary and spins up a cluster of nodes.

To run a cluster with the default of 3 nodes:

```bash
./simulate.sh
```

To run a cluster with a specific number of nodes (e.g., 5 nodes):

```bash
./simulate.sh 5
```

The script will compile the Go code into a `gossip_node` binary, start the specified number of nodes on sequential ports starting from 8081, and link each node to the previous one as a seed. To stop the simulation, press `Ctrl+C`, and the script will gracefully terminate all node processes.

### Running Manually

You can also start nodes manually to observe how they interact or to simulate a custom network topology.

1. Start the first node (seed node):
   ```bash
   go run main.go -port 8000
   ```

2. Start a second node, pointing to the first node as a seed:
   ```bash
   go run main.go -port 8001 -seeds localhost:8000
   ```

3. Start a third node, pointing to the second (or first) node:
   ```bash
   go run main.go -port 8002 -seeds localhost:8001
   ```

## Playing Around

Once the cluster is running, watch the terminal output. You will observe the following behaviors:

- **State Updates**: You will see logs indicating nodes gossiping their state to peers.
- **Peer Discovery**: Watch as nodes discover peers they were not directly seeded with. For example, in a 3-node linear setup (Node 3 seeds from Node 2, Node 2 seeds from Node 1), Node 3 will eventually discover Node 1 via gossip from Node 2.
- **Convergence**: Over time, you will notice that the `known peers` count for every node reaches the total number of nodes in the cluster, demonstrating that the network state has converged.
