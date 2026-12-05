package main

import (
	"fmt"
)

type Message struct {
	Type      string
	Val       int
	Sender    int
	ReplyChan chan int
}

type Node struct {
	ID      int
	X       int
	Inbound chan Message
	Peers   map[int]chan Message
}

func main() {
	var n, m int
	if _, err := fmt.Scan(&n, &m); err != nil {
		return
	}

	nodeChannels := make([]chan Message, n)
	for i := 0; i < n; i++ {
		nodeChannels[i] = make(chan Message, 1000)
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		peersMap := make(map[int]chan Message)
		for j := 0; j < n; j++ {
			if i != j {
				peersMap[j] = nodeChannels[j]
			}
		}

		nodes[i] = &Node{
			ID:      i,
			X:       0,
			Inbound: nodeChannels[i],
			Peers:   peersMap,
		}

		go nodes[i].Run(n)
	}

	for i := 0; i < m; i++ {
		var opType string
		var id int
		if _, err := fmt.Scan(&opType); err != nil {
			break
		}

		if opType == "R" {
			fmt.Scan(&id)
			replyChan := make(chan int, 1)
			nodeChannels[id] <- Message{
				Type:      "READ",
				ReplyChan: replyChan,
			}
			val := <-replyChan
			fmt.Println(val)

		} else if opType == "W" {
			var val int
			fmt.Scan(&id, &val)
			replyChan := make(chan int, 1)
			nodeChannels[id] <- Message{
				Type:      "WRITE",
				Val:       val,
				Sender:    id,
				ReplyChan: replyChan,
			}
			<-replyChan
		}
	}
}

func (node *Node) Run(n int) {
	for msg := range node.Inbound {
		switch msg.Type {

		case "READ":
			msg.ReplyChan <- node.X

		case "WRITE":
			if node.ID != 0 {
				
				go func(m Message) {
					replyChan := make(chan int, 1)
					node.Peers[0] <- Message{
						Type:      "REDIRECT_WRITE",
						Val:       m.Val,
						ReplyChan: replyChan,
					}
					<-replyChan
					m.ReplyChan <- 1
				}(msg)
			} else {
				node.ExecutePrimaryWrite(msg.Val, n)
				msg.ReplyChan <- 1
			}

		case "REDIRECT_WRITE":
			node.ExecutePrimaryWrite(msg.Val, n)
			msg.ReplyChan <- 1

		case "UPDATE":
			node.X = msg.Val
			msg.ReplyChan <- 1
		}
	}
}

func (node *Node) ExecutePrimaryWrite(val int, n int) {
	node.X = val

	for j := 1; j < n; j++ {
		ackChan := make(chan int, 1)
		node.Peers[j] <- Message{
			Type:      "UPDATE",
			Val:       val,
			ReplyChan: ackChan,
		}
		<-ackChan
	}
}
