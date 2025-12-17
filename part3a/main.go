package main

import (
	"encoding/json"
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

type server struct {
	n *maelstrom.Node
	nums []int
}

func (s *server) broadcast(msg maelstrom.Message) error {
	var body map[string]any
	if err := json.Unmarshal(msg.Body, &body); err != nil {
		return err
	}

	if num, ok := body["message"].(float64); ok {
		s.nums = append(s.nums, int(num))

		s.n.Reply(msg, map[string]any {
			"type": "broadcast_ok",
		})
	}

	return nil
}

func (s *server) read(msg maelstrom.Message) error {
	s.n.Reply(msg, map[string]any {
		"type": "read_ok",
		"messages": s.nums,
	})

	return nil
}

func (s *server) topology(msg maelstrom.Message) error {
	s.n.Reply(msg, map[string]any {
		"type": "topology_ok",
	})

	return nil
}

func main() {
	n := maelstrom.NewNode()
	s := &server{n: n}

	n.Handle("broadcast", s.broadcast)
	n.Handle("read", s.read)
	n.Handle("topology", s.topology)

	if err := n.Run(); err != nil {
		log.Fatal(err)
	}
}
