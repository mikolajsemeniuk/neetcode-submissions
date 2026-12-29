type Graph struct {
    adj map[int]map[int]struct{}
}

func NewGraph() *Graph {
    return &Graph{adj: make(map[int]map[int]struct{})}
}

func (g *Graph) AddEdge(src, dst int) {
    if _, ok := g.adj[src]; !ok {
        g.adj[src] = make(map[int]struct{})
    }
    
    if _, ok := g.adj[dst]; !ok {
        g.adj[dst] = make(map[int]struct{})
    }
    
    g.adj[src][dst] = struct{}{}
}

func (g *Graph) RemoveEdge(src, dst int) bool {
    neighbors, ok := g.adj[src]
    if !ok {
        return false
    }
    
    if _, ok := neighbors[dst]; !ok {
        return false
    }
    
    delete(neighbors, dst)
    return true
}

func (g *Graph) HasPath(src, dst int) bool {
    if src == dst {
        return true
    }

    visited := make(map[int]struct{})
    stack := []int{src}
    for len(stack) > 0 {
        n := len(stack) - 1
        cur := stack[n]
        stack = stack[:n]
        if _, seen := visited[cur]; seen {
            continue
        }
        
        visited[cur] = struct{}{}
        for next := range g.adj[cur] {
            if next == dst {
                return true
            }
            if _, seen := visited[next]; !seen {
                stack = append(stack, next)
            }
        }
    }

    return false
}