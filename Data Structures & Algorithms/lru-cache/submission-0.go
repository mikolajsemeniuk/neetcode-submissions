type node struct {
	key, val   int
	prev, next *node
}

type LRUCache struct {
	capacity   int
	cache      map[int]*node
	head, tail *node
}

func Constructor(capacity int) LRUCache {
	head, tail := &node{}, &node{}
	head.next = tail
	tail.prev = head
	cache := make(map[int]*node, capacity)

	return LRUCache{capacity: capacity, cache: cache, head: head, tail: tail}
}

func (c *LRUCache) remove(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) addToFront(n *node) {
	n.next = c.head.next
	n.prev = c.head
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRUCache) Get(key int) int {
	n, ok := c.cache[key]
	if !ok {
		return -1
	}

	c.remove(n)
	c.addToFront(n)

	return n.val
}

func (c *LRUCache) Put(key int, value int) {
	if n, ok := c.cache[key]; ok {
		n.val = value
		c.remove(n)
		c.addToFront(n)
		return
	}

	if len(c.cache) == c.capacity {
		lru := c.tail.prev
		c.remove(lru)
		delete(c.cache, lru.key)
	}

	n := &node{key: key, val: value}
	c.cache[key] = n
	c.addToFront(n)
}