type UnionFind struct {
    groups []int
    size int
}

func NewUnionFind(n int) *UnionFind {
    groups := make([]int, n)
    for i := range n {
        groups[i] = i
    }

    return &UnionFind{groups, n}
}

func (u *UnionFind) Find(x int) int {
    if u.groups[x] != x {
        u.groups[x] = u.Find(u.groups[x])
    }

    return u.groups[x]
}

func (u *UnionFind) IsSameComponent(x, y int) bool {
    return u.Find(x) == u.Find(y)
}

func (u *UnionFind) Union(x, y int) bool {
    r1, r2 := u.Find(x), u.Find(y)
    if r1 == r2 {
        return false
    }

    u.groups[r1] = r2
    u.size--
    return true
}

func (u *UnionFind) GetNumComponents() int {
    return u.size
}
