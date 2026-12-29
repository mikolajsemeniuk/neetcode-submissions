type UnionFind struct {
    parent []int  // parent[i] = parent node of i
    rank   []int  // rank for union by rank optimization
    count  int    // number of components
}

func NewUnionFind(n int) *UnionFind {
    parent := make([]int, n)
    rank := make([]int, n)
    
    // Each element is its own parent (isolated component)
    for i := 0; i < n; i++ {
        parent[i] = i
        rank[i] = 0
    }
    
    return &UnionFind{
        parent: parent,
        rank:   rank,
        count:  n,
    }
}

func (u *UnionFind) Find(x int) int {
    // If x is not its own parent, find the root recursively
    if u.parent[x] != x {
        // Path compression - directly point to root for faster future lookups
        u.parent[x] = u.Find(u.parent[x])
    }

    return u.parent[x]
}

func (u *UnionFind) IsSameComponent(x, y int) bool {
    // Check if both elements have the same root
    return u.Find(x) == u.Find(y)
}

func (u *UnionFind) Union(x, y int) bool {
    rootX := u.Find(x)
    rootY := u.Find(y)
    
    // Already in the same component
    if rootX == rootY {
        return false
    }
    
    // Union by rank - attach smaller tree under larger tree
    if u.rank[rootX] < u.rank[rootY] {
        u.parent[rootX] = rootY
        u.count--
        return true
    } 
    
    if u.rank[rootX] > u.rank[rootY] {
        u.parent[rootY] = rootX
        u.count--
        return true
    }

    // Equal ranks - attach one under the other and increase rank
    u.parent[rootY] = rootX
    u.rank[rootX]++
    u.count-- 
    return true
}

func (uf *UnionFind) GetNumComponents() int {
    return uf.count
}