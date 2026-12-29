// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {
	if len(pairs) == 0 {
		return nil
	}

	out := [][]Pair{pairs}
	tmp := slices.Clone(pairs)

	for i := 1; i < len(pairs); i++ {
		last := tmp[i]
		prev := i - 1
		for prev >= 0 && tmp[prev].Key > last.Key {
			tmp[prev + 1] = tmp[prev]
			prev--
		}

		tmp[prev + 1] = last
		out = append(out, slices.Clone(tmp))
	}

	return out
}
