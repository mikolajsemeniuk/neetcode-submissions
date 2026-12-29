import "slices"

type Graph struct {
    neighbors map[int][]int
}

func NewGraph() *Graph {
    return &Graph{map[int][]int{}}
}

func (g *Graph) AddEdge(src, dst int) {
    if !slices.Contains(g.neighbors[src], dst) {
        g.neighbors[src] = append(g.neighbors[src], dst)
    }
}

func (g *Graph) RemoveEdge(src, dst int) bool {
    list, ok := g.neighbors[src]
    if !ok {
        return false
    }

    i := slices.Index(list, dst)
    if i == -1 {
        return false
    }

    g.neighbors[src] = append(g.neighbors[src][:i], g.neighbors[src][i + 1:]...)
    return true
}

func (g *Graph) HasPath(src, dst int) bool {
    seen := make(map[int]bool)
    seen[src] = true

    queue := slices.Clone(g.neighbors[src])
    head := 0
    for head < len(queue) {
        visit := queue[head]
        head++
        if seen[visit] {
            continue
        }

        seen[visit] = true
        if visit == dst { 
            return true 
        }

        queue = append(queue, g.neighbors[visit]...)
    }

    return false
}
