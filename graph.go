package main

import (
	"strings"
	graph "wolf.local/lab/packages/wolf-graph"
)

func (c Case) graph(event string) (graph.Graph, bool) {
	g := graph.Graph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
	if event == "" {
		for _, n := range c.Entities {
			g.Nodes = append(g.Nodes, graph.Node{ID: n.ID, Label: n.Name, Kind: n.Kind})
		}
		for _, r := range c.Relationships {
			g.Edges = append(g.Edges, graph.Edge{From: r.From, To: r.To, Type: r.Type})
		}
		g.Layout()
		return g, true
	}
	names := map[string]string{}
	for _, n := range c.Entities {
		names[n.ID] = n.Name
	}
	for _, x := range c.Events {
		if x.ID == event {
			for i, f := range []Feature{x.Adversary, x.Capability, x.Infrastructure, x.Victim} {
				role := []string{"adversary", "capability", "infrastructure", "victim"}[i]
				parts := make([]string, 0, len(f.Entities))
				for _, id := range f.Entities {
					parts = append(parts, names[id])
				}
				label := strings.Join(parts, ", ")
				if label == "" {
					label = "?"
				}
				g.Nodes = append(g.Nodes, graph.Node{ID: role, Label: label, Kind: role, X: []uint32{512, 864, 160, 512}[i], Y: []uint32{54, 288, 288, 522}[i]})
			}
			for _, p := range [][2]int{{0, 1}, {0, 2}, {1, 2}, {1, 3}, {2, 3}} {
				g.Edges = append(g.Edges, graph.Edge{From: g.Nodes[p[0]].ID, To: g.Nodes[p[1]].ID, Type: "diamond-adjacency"})
			}
			return g, true
		}
	}
	return g, false
}
