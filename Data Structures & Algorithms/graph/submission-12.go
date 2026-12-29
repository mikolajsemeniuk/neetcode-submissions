import "slices"

type Graph struct {
    edges map[int][]int
}

func NewGraph() *Graph {
    return &Graph{edges: map[int][]int{}}
}

func (g *Graph) AddEdge(src, dst int) {
    if !slices.Contains(g.edges[src], dst) {
        g.edges[src] = append(g.edges[src], dst)
    }
}

func (g *Graph) RemoveEdge(src, dst int) bool {
    list, ok := g.edges[src]
    if !ok {
        return false
    }

    i := slices.Index(list, dst)
    if i == -1 {
        return false
    }

    g.edges[src] = slices.Delete(list, i, i + 1)
    return true
}

func (g *Graph) HasPath(src, dst int) bool {
    seen := map[int]struct{}{}
    queue := slices.Clone(g.edges[src])
    for i := 0; i < len(queue); i++ {
        item := queue[i]
        if _, ok := seen[item]; ok {
            continue
        }

        seen[item] = struct{}{}
        if item == dst {
            return true
        }

        queue = append(queue, g.edges[item]...)
    }

    return false
}
