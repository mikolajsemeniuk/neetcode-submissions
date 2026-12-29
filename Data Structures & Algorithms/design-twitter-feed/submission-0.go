type maxHeap []item

func (h maxHeap) Len() int            { return len(h) }
func (h maxHeap) Less(i, j int) bool  { return h[i].time > h[j].time }
func (h maxHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *maxHeap) Push(v any) { *h = append(*h, v.(item)) }
func (h *maxHeap) Pop() any {
	tmp := *h
	out := tmp[len(tmp)-1]
	*h = tmp[:len(tmp)-1]
	return out
}

type item struct {
	time   int
	id     int
	userId int
	idx    int
}

type tweet struct {
	id   int
	time int
}

type Twitter struct {
	time    int
	tweets  map[int][]tweet
	follows map[int]map[int]struct{}
}

func Constructor() Twitter {
	return Twitter{
		tweets:  map[int][]tweet{},
		follows: map[int]map[int]struct{}{},
	}
}

func (t *Twitter) PostTweet(userId int, tweetId int) {
	t.time++
	t.tweets[userId] = append(t.tweets[userId], tweet{tweetId, t.time})
}

func (t *Twitter) GetNewsFeed(userId int) []int {
	h := &maxHeap{}

	addLatest := func(id int) {
		if v := t.tweets[id]; len(v) > 0 {
			last := len(v) - 1
			*h = append(*h, item{v[last].time, v[last].id, id, last})
		}
	}

	addLatest(userId)

	for f := range t.follows[userId] {
		if f != userId {
			addLatest(f)
		}
	}

	heap.Init(h)
	
	out := make([]int, 0, 10)
	for h.Len() > 0 && len(out) < 10 {
		top := heap.Pop(h).(item)
		out = append(out, top.id)
		if top.idx > 0 {
			prev := t.tweets[top.userId][top.idx-1]
			heap.Push(h, item{prev.time, prev.id, top.userId, top.idx - 1})
		}
	}

	return out
}

func (t *Twitter) Follow(followerId int, followeeId int) {
	if followerId == followeeId {
		return
	}

	if t.follows[followerId] == nil {
		t.follows[followerId] = make(map[int]struct{})
	}

	t.follows[followerId][followeeId] = struct{}{}
}

func (t *Twitter) Unfollow(followerId int, followeeId int) {
	if set, ok := t.follows[followerId]; ok {
		delete(set, followeeId)
	}
}