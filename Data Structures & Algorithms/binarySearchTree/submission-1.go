type TreeMap struct {
    root *node
}

type node struct {
    key, val    int
    left, right *node
}

func NewTreeMap() *TreeMap {
    return &TreeMap{}
}

func (tm *TreeMap) Insert(key, val int) {
    tm.root = insert(tm.root, key, val)
}

func insert(n *node, key, val int) *node {
    if n == nil {
        return &node{key: key, val: val}
    }
    
    if key < n.key {
        n.left = insert(n.left, key, val)
        return n
    }
    
    if key > n.key {
        n.right = insert(n.right, key, val)
        return n
    }

    n.val = val
    return n
}

func (tm *TreeMap) Get(key int) int {
    n := tm.root
    for n != nil {
        if key < n.key {
            n = n.left
            continue
        }
        
        if key > n.key {
            n = n.right
            continue
        }
        
        return n.val
    }

    return -1
}

func (tm *TreeMap) GetMin() int {
    n := tm.root
    if n == nil {
        return -1
    }
    
    for n.left != nil {
        n = n.left
    }

    return n.val
}

func (tm *TreeMap) GetMax() int {
    n := tm.root
    if n == nil {
        return -1
    }

    for n.right != nil {
        n = n.right
    }

    return n.val
}

func (tm *TreeMap) Remove(key int) {
    tm.root = remove(tm.root, key)
}

func remove(n *node, key int) *node {
    if n == nil {
        return nil
    }
    
    if key < n.key {
        n.left = remove(n.left, key)
        return n
    }
    
    if key > n.key {
        n.right = remove(n.right, key)
        return n
    }
    
    if n.left == nil {
        return n.right
    }
    
    if n.right == nil {
        return n.left
    }

    next := n.right
    for next.left != nil {
        next = next.left
    }

    n.key, n.val = next.key, next.val
    n.right = remove(n.right, next.key)
    
    return n
}

func (tm *TreeMap) GetInorderKeys() []int {
    var out []int
    var dfs func(n *node)
    
    dfs = func(n *node) {
        if n == nil {
            return
        }

        dfs(n.left)
        out = append(out, n.key) // <- było n.val
        dfs(n.right)
    }

    dfs(tm.root)
    return out
}