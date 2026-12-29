type SegmentTree struct {
	tree []int
	n int
}

func NewSegmentTree(nums []int) *SegmentTree {
	n := len(nums)
	tree := make([]int, n * 4)
	out := &SegmentTree{tree, n}
	out.build(nums, 0, 0, n - 1)

	return out
}

func (t *SegmentTree) build(nums []int, node, start, end int) {
	if start == end {
		t.tree[node] = nums[start]
		return
	}

	mid := start + (end - start) / 2
	left := 2 * node + 1
	right := 2 * node + 2
	
	t.build(nums, left, start, mid)
	t.build(nums, right, mid + 1, end)

	t.tree[node] = t.tree[left] + t.tree[right]
}

func (t *SegmentTree) Update(index, val int) {
	t.update(0, 0, t.n - 1, index, val)
}

func (t *SegmentTree) update(node, start, end, index, val int) {
	if start == end {
		t.tree[node] = val
		return
	}

	mid := start + (end - start) / 2
	left := 2 * node + 1
	right := 2 * node + 2
	
	if index <= mid {
		t.update(left, start, mid, index, val)
	} else {
		t.update(right, mid + 1, end, index, val)
	}

	t.tree[node] = t.tree[left] + t.tree[right]
}

func (t *SegmentTree) Query(L, R int) int {
	return t.query(0, 0, t.n - 1, L, R)
}

// Case 1:
// [left right]
//                [start, end]
//
// Case 2:
//                  [left right]
//     [start, end]
//
// Case 3:
//   [left................right]
//          [start, end]
// 
func (t *SegmentTree) query(node, start, end, left, right int) int {
	if right < start || end < left {
		return 0
	}

	if left <= start && end <= right {
		return t.tree[node]
	}

	mid := start + (end - start) / 2
	leftChild := 2 * node + 1
	rightChild := 2 * node + 2

	leftSum := t.query(leftChild, start, mid, left, right)
	rightSum := t.query(rightChild, mid + 1, end, left, right)

	return leftSum + rightSum
}
