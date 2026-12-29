type SegmentTree struct {
	tree []int
	n    int
}

func NewSegmentTree(nums []int) *SegmentTree {
	n := len(nums)
    tree := make([]int, 4*n)
	t := &SegmentTree{tree: tree, n: n}
	t.build(nums, 0, 0, n-1)

	return t
}

func (t *SegmentTree) build(nums []int, node, start, end int) {
	if start == end {
		t.tree[node] = nums[start]
		return
	}

	mid := (start + end) / 2
	left := 2*node + 1
	right := 2*node + 2
	
	t.build(nums, left, start, mid)
	t.build(nums, right, mid+1, end)
	
	t.tree[node] = t.tree[left] + t.tree[right]
}

func (t *SegmentTree) Update(index, val int) {
	t.update(0, 0, t.n-1, index, val)
}

func (t *SegmentTree) update(node, start, end, index, val int) {
	if start == end {
		t.tree[node] = val
		return
	}

	mid := (start + end) / 2
	leftChild := 2*node + 1
	rightChild := 2*node + 2
	
	if index <= mid {
		t.update(leftChild, start, mid, index, val)
	} else {
		t.update(rightChild, mid+1, end, index, val)
	}
	
	t.tree[node] = t.tree[leftChild] + t.tree[rightChild]
}

func (t *SegmentTree) Query(L, R int) int {
	return t.query(0, 0, t.n-1, L, R)
}

func (t *SegmentTree) query(node, start, end, L, R int) int {
	if R < start || end < L {
		return 0
	}
	
	if L <= start && end <= R {
		return t.tree[node]
	}
	
	mid := (start + end) / 2
	leftChild := 2*node + 1
	rightChild := 2*node + 2
	
	leftSum := t.query(leftChild, start, mid, L, R)
	rightSum := t.query(rightChild, mid+1, end, L, R)
	
	return leftSum + rightSum
}