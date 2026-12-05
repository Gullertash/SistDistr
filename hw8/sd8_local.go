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
	ID        int
	X         int
	IsPrimary bool
	Inbound   chan Message
	Peers     map[int]chan Message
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

		isPrimary := (i == 0)

		nodes[i] = &Node{
			ID:        i,
			X:         0,
			IsPrimary: isPrimary,
			Inbound:   nodeChannels[i],
			Peers:     peersMap,
		}

		go nodes[i].Run(n)
	}

	for i := 0; i < m; i++ {
		var opType string
		if _, err := fmt.Scan(&opType); err != nil {
			break
		}

		if opType == "R" {
			var id int
			fmt.Scan(&id)
			replyChan := make(chan int, 1)
			nodeChannels[id] <- Message{
				Type:      "READ",
				ReplyChan: replyChan,
			}
			val := <-replyChan
			fmt.Println(val)

		} else if opType == "W" {
			var id, val int
			fmt.Scan(&id, &val)
			replyChan := make(chan int, 1)
			nodeChannels[id] <- Message{
				Type:      "WRITE",
				Val:       val,
				Sender:    id,
				ReplyChan: replyChan,
			}
			<-replyChan

		} else if opType == "SYNC" {
			replyChan := make(chan int, 1)
			for j := 0; j < n; j++ {
				nodeChannels[j] <- Message{
					Type:      "CHECK_SYNC",
					ReplyChan: replyChan,
				}
			}
			for j := 0; j < n; j++ {
				<-replyChan
			}
		}
	}
}

func (node *Node) Run(n int) {
	for msg := range node.Inbound {
		switch msg.Type {

		case "READ":
			msg.ReplyChan <- node.X

		case "WRITE":
			if node.IsPrimary {
				node.X = msg.Val
				msg.ReplyChan <- 1
			} else {
				go func(m Message) {
					for _, peerChan := range node.Peers {
						ackChan := make(chan int, 1)
						peerChan <- Message{
							Type:      "TRANSFER_PRIMARY",
							Sender:    node.ID,
							Val:       m.Val,
							ReplyChan: ackChan,
						}
						if <-ackChan == 1 {
							break
						}
					}
					node.IsPrimary = true
					node.X = m.Val
					m.ReplyChan <- 1
				}(msg)
			}

		case "TRANSFER_PRIMARY":
			if node.IsPrimary {
				node.IsPrimary = false
			}
			msg.ReplyChan <- 1

		case "CHECK_SYNC":
			if node.IsPrimary {
				for j := 0; j < n; j++ {
					if j != node.ID {
						ackChan := make(chan int, 1)
						node.Peers[j] <- Message{
							Type:      "SYNC_UPDATE",
							Val:       node.X,
							ReplyChan: ackChan,
						}
						<-ackChan
					}
				}
			}
			msg.ReplyChan <- 1

		case "SYNC_UPDATE":
			node.X = msg.Val
			msg.ReplyChan <- 1
		}
	}
}
