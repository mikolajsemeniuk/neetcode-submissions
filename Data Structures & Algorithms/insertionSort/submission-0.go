// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {
	n := len(pairs)
	if n == 0 {
		return [][]Pair{}
	}

	out := make([][]Pair, 0, n)

	in := make([]Pair, n)
	copy(in, pairs)
	out = append(out, in)

	sorted := make([]Pair, n)
	copy(sorted, pairs)

	for i := 1; i < n; i++ {
		key := sorted[i].Key
		val := sorted[i].Value
		j := i - 1

		for j >= 0 && sorted[j].Key > key {
			sorted[j + 1] = sorted[j]
			j--
		}

		sorted[j + 1] = Pair{Key: key, Value: val}
		state := make([]Pair, n)
		copy(state, sorted)
		out = append(out, state)
	}

	return out
}
