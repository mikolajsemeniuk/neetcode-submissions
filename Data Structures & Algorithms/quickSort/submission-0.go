// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }
func QuickSort(pairs []Pair) []Pair {
	quicksort(pairs, 0, len(pairs) - 1)
	return pairs
}

func quicksort(in []Pair, low, high int) {
	if low >= high {
		return
	}

	p := pivot(in, low, high)
	quicksort(in, low, p - 1)
	quicksort(in, p + 1, high)
}  

// i<->j
// 4 7 2 9 3
func pivot(p []Pair, low, high int) int {
	i, j := low, low
	for ; j < high; j++ {
		if p[j].Key < p[high].Key {
			p[i], p[j] = p[j], p[i]
			i++
		}
	}

	// Adjust the pivot
	p[high], p[i] = p[i], p[high]
	return i
}