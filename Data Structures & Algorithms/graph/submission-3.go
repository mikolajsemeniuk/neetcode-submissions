type Graph struct {
    edges map[int]map[int]struct{}
}

func NewGraph() *Graph {
    edges := map[int]map[int]struct{}{}
    return &Graph{edges}
}

func (g *Graph) AddEdge(src, dst int) {
    if _, ok := g.edges[src]; !ok {
        g.edges[src] = map[int]struct{}{}
    }

    if _, ok := g.edges[src]; !ok {
        g.edges[dst] = map[int]struct{}{}
    }

    g.edges[src][dst] = struct{}{}
}

func (g *Graph) RemoveEdge(src, dst int) bool {
    neighbors, ok := g.edges[src]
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

    visited := map[int]struct{}{}
    stack := []int{src}
    for len(stack) > 0 {
        n := len(stack) - 1
        edge := stack[n]
        stack = stack[:n]

        if _, seen := visited[edge]; seen {
            continue
        }

        visited[edge] = struct{}{}
        for next := range g.edges[edge] {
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
