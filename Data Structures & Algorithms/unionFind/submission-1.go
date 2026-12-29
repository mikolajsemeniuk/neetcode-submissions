type UnionFind struct {
    parents []int
    count int
}

func NewUnionFind(n int) *UnionFind {
    out := &UnionFind{make([]int, n), n}
    for i := range n {
        out.parents[i] = i
    }

    return out
}

func (u *UnionFind) Find(x int) int {
    if u.parents[x] != x {
        u.parents[x] = u.Find(u.parents[x])
    }

    return u.parents[x]
}

func (u *UnionFind) IsSameComponent(x, y int) bool {
    return u.Find(x) == u.Find(y)
}

func (u *UnionFind) Union(x, y int) bool {
    r1, r2 := u.Find(x), u.Find(y)
    if r1 == r2 {
        return false
    }

    u.parents[r2] = r1
    u.count--
    return true
}

func (u *UnionFind) GetNumComponents() int {
    return u.count
}
