type node struct {
	key, val    int
	left, right *node
}

type TreeMap struct {
	root *node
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
	} else if key > n.key {
		n.right = insert(n.right, key, val)
	} else {
		n.val = val
	}

	return n
}

func (tm *TreeMap) Get(key int) int {
	n := tm.root
	for n != nil {
		if key < n.key {
			n = n.left
		} else if key > n.key {
			n = n.right
		} else {
			return n.val
		}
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

func remove(n *node, key int) *node {
	if n == nil {
		return nil
	}
	if key < n.key {
		n.left = remove(n.left, key)
	} else if key > n.key {
		n.right = remove(n.right, key)
	} else {
		if n.left == nil {
			return n.right
		}
		if n.right == nil {
			return n.left
		}
		succ := n.right
		for succ.left != nil {
			succ = succ.left
		}
		n.key, n.val = succ.key, succ.val
		n.right = remove(n.right, succ.key)
	}
	return n
}

func (tm *TreeMap) GetInorderKeys() []int {
	res := []int{}
	var dfs func(*node)
	dfs = func(n *node) {
		if n == nil {
			return
		}
		dfs(n.left)
		res = append(res, n.key)
		dfs(n.right)
	}
	dfs(tm.root)
	return res
}