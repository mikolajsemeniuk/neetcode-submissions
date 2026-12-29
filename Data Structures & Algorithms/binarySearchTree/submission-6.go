type TreeMap struct {
    root *Node
}

type Node struct {
    key, val int
    left, right *Node
}

func NewTreeMap() *TreeMap {
    return &TreeMap{}
}

func (t *TreeMap) Insert(key, val int) {
    t.root = set(t.root, key, val)
}

func set(n *Node, key, val int) *Node {
    if n == nil {
        return &Node{key: key, val: val}
    }

    if key < n.key {
        n.left = set(n.left, key, val)
        return n
    }

    if key > n.key {
        n.right = set(n.right, key, val)
        return n
    }

    n.val = val
    return n
}

func (t *TreeMap) Get(key int) int {
    n := t.root
    if n == nil {
        return -1
    }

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

func (t *TreeMap) GetMin() int {
    n := t.root
    if n == nil {
        return -1
    }

    for n.left != nil {
        n = n.left
    }

    return n.val
}

func (t *TreeMap) GetMax() int {
    n := t.root
    if n == nil {
        return -1
    }

    for n.right != nil {
        n = n.right
    }

    return n.val
}

func (t *TreeMap) Remove(key int) {
    t.root = remove(t.root, key)
}

func remove(n *Node, key int) *Node {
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

func (t *TreeMap) GetInorderKeys() []int {
    var out []int
    
    var dfs func(n *Node)
    dfs = func(n *Node) {
        if n == nil {
            return
        }

        dfs(n.left)
        out = append(out, n.key)
        dfs(n.right)
    }

    dfs(t.root)
    return out
}
