package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

)


type State map[string]int

type GossipNode struct {
	ID 		string
	Peers 	map[string]bool // for O(1) lookup
	State 	State
	mu 		sync.Mutex
}

func NewNode(address string, seedlist []string) *GossipNode {
	peers := make(map[string]bool)

	for _ , seed := range seedlist {
		if seed != address  && seed != "" {
			peers[seed] = true
		}
	}

	return &GossipNode{
		ID : address,
		Peers : peers,
		State : make(State),
	}
}

func (node *GossipNode) startGossip(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		node.mu.Lock()

		node.State[node.ID] = int(time.Now().UnixMilli())


		if len(node.Peers) == 0 {
			node.mu.Unlock() 
			continue
		}

		peerlist := make([]string,0,len(node.Peers))

		for peer := range node.Peers {
			peerlist = append(peerlist,peer)
		}

		targetPeer :=  make([]string,0)
		for i := 0; i < 3 && len(peerlist) > 0 && len(targetPeer) < 3; i++ {
			index := rand.Intn(len(peerlist))
			targetPeer = append(targetPeer, peerlist[index])
			peerlist = append(peerlist[:index], peerlist[index+1:]...)	
		}

		stateCopy := make(State)
		for k,v := range node.State {
			stateCopy[k] = v
		}
		
		node.mu.Unlock()
		go node.sendGossip(targetPeer, stateCopy)


	}
 
}


func (node *GossipNode) sendGossip(peers []string, state State) {

	for _,peer := range peers  {
		log.Printf("[%s] Gossiping State to [%s]...", node.ID, peer)

		body,_ := json.Marshal(state)
		url := fmt.Sprintf("http://%s/gossip", peer)
		
		client := http.Client{Timeout: 2 * time.Second}

		resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
		if err != nil {
			log.Printf("[%s] Error sending gossip to [%s]: %v", node.ID, peer, err)
			continue
		} else {
			log.Printf("[%s] Gossip sent to [%s] with status: %d", node.ID, peer, resp.StatusCode)
		}

		resp.Body.Close()
	}
}


func (node *GossipNode) recieveGossip(w http.ResponseWriter, r *http.Request) {
	var incomingState State
	if err := json.NewDecoder(r.Body).Decode(&incomingState); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	node.mu.Lock()
	defer node.mu.Unlock()

	for k,v := range incomingState {
		
		if k == node.ID {
			continue
		}
		
		if !node.Peers[k] {
			node.Peers[k] = true
			log.Printf("[%s] New peer discovered: %s", node.ID, k)
		}
		

		localheartbeat, localExists := node.State[k]
		if !localExists || v > localheartbeat {
			node.State[k] = v
			log.Printf("[%s] Updated state for peer %s: %d", node.ID, k, v)
		}
	}

	w.WriteHeader(http.StatusOK)
}	


func main() {
	fmt.Print("Node has started")


	port := flag.String("port","8000","Port to run the node on")
	seeds := flag.String("seeds","","Comma separated list of seed nodes")

	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	address := "localhost:" + *port
	seedlist := strings.Split(*seeds, ",")

	node := NewNode(address, seedlist)

	go node.startGossip(2 * time.Second)


	go func()  {
		for {
			node.mu.Lock()
			log.Printf("[%s] Current State | peers known: %d | values: %v", node.ID, len(node.State), node.State)
			node.mu.Unlock()
			time.Sleep(5 * time.Second)
		}
	}()


	http.HandleFunc("/gossip",node.recieveGossip)
	log.Printf("Node started on %s with seeds: %v", address, seedlist)
	if err := http.ListenAndServe(":"+*port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}


}