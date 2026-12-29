type TreeMap struct {
    root *Node
}

type Node struct {
    key int
    val int
    left *Node
    right *Node
}

func NewTreeMap() *TreeMap {
    return &TreeMap{}
}

func (tm *TreeMap) Insert(key, val int) {
    tm.root = insert(tm.root, key, val)
}

func insert(n *Node, key, val int) *Node {
    if n == nil {
        return &Node{key: key, val: val}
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
    if tm.root == nil {
        return -1
    }

    n := tm.root
    for n.left != nil {
        n = n.left
    }

    return n.val
}

func (tm *TreeMap) GetMax() int {
    if tm.root == nil {
        return -1
    }

    n := tm.root
    for n.right != nil {
        n = n.right
    }

    return n.val
}

func (tm *TreeMap) Remove(key int) {
    tm.root = remove(tm.root, key)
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

func (tm *TreeMap) GetInorderKeys() []int {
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

    dfs(tm.root)

    return out
}
