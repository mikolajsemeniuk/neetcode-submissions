type Graph struct {
    adj map[int]map[int]bool
}

func NewGraph() *Graph {
    return &Graph{adj: map[int]map[int]bool{}}
}

func (g *Graph) AddEdge(src, dst int) {
    if _, ok := g.adj[src]; !ok {
        g.adj[src] = make(map[int]bool)
    }
    
    if _, ok := g.adj[dst]; !ok {
        g.adj[dst] = make(map[int]bool)
    }

    g.adj[src][dst] = true
}

func (g *Graph) RemoveEdge(src, dst int) bool {
    neighbors, ok := g.adj[src]
    if !ok {
        return false
    }
    
    if !neighbors[dst] {
        return false
    }

    delete(neighbors, dst)
    return true
}

func (g *Graph) HasPath(src, dst int) bool {
    if src == dst {
        return true
    }

    visited := make(map[int]bool)
    stack := []int{src}
    for len(stack) > 0 {
        n := len(stack) - 1
        cur := stack[n]
        stack = stack[:n]
        if visited[cur] {
            continue
        }

        visited[cur] = true
        for next := range g.adj[cur] {
            if next == dst {
                return true
            }

            if !visited[next] {
                stack = append(stack, next)
            }
        }
    }
    return false
}