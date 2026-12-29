func sortArray(n []int) []int {
    for i := 1; i < len(n); i++ {
		last := n[i]
		prev := i - 1
		for prev >= 0 && n[prev] > last {
			n[prev + 1] = n[prev]
			prev--
		}

		n[prev + 1] = last
	}

	return n
}
