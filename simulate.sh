#!/bin/bash

# You can pass the number of nodes as an argument (e.g., ./simulate.sh 5)
# If no argument is passed, it defaults to 3.
NUM_NODES=${1:-3}
BASE_PORT=8080
PIDS=() # Array to store Process IDs for cleanup

echo "🔨 Building Gossip Node..."
go build -o gossip_node main.go

echo "🚀 Starting a cluster of $NUM_NODES nodes..."

for i in $(seq 1 $NUM_NODES); do
    PORT=$((BASE_PORT + i))
    
    if [ $i -eq 1 ]; then
        # The very first node has no seed
        echo "🟢 Starting Node $i on $PORT (Seed Node)"
        ./gossip_node -port $PORT &
    else
        # Subsequent nodes use the PREVIOUS node as their seed
        PREV_PORT=$((PORT - 1))
        SEED="localhost:$PREV_PORT"
        echo "🟢 Starting Node $i on $PORT (Seed: $SEED)"
        ./gossip_node -port $PORT -seeds $SEED &
    fi
    
    # Save the Process ID so we can kill it later
    PIDS+=($!)
    
    # Short pause to let the node spin up before starting the next one
    sleep 0.5 
done

# Function to cleanly kill all background processes on exit
cleanup() {
    echo ""
    echo "🛑 Shutting down cluster..."
    for pid in "${PIDS[@]}"; do
        kill $pid 2>/dev/null
    done
    rm -f gossip_node
    exit 0
}

# Catch Ctrl+C (SIGINT) and run the cleanup function
trap cleanup SIGINT

echo "====================================================="
echo "🌟 Cluster is running! Watch the terminal for output."
echo "Press Ctrl+C to stop the simulation."
echo "====================================================="

# Wait indefinitely so the script doesn't exit
wait