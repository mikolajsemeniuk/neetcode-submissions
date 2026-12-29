func isHappy(n int) bool {
    slow, fast := n, next(n)
    for fast != 1 && slow != fast {
        slow = next(slow)
        fast = next(next(fast))
    }

    return fast == 1
}

func next(v int) int {
	var out int
	for ; v > 0; v /= 10 {
		d := v % 10
		out += d * d
	}

	return out
}