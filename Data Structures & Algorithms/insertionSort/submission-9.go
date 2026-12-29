// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func Clone[S ~[]E, E any](s S) S {
	if s == nil {
		return nil
	}
	return append(S{}, s...)
}

func insertionSort(pairs []Pair) [][]Pair {
	if len(pairs) == 0 {
		return nil
	}

	out := [][]Pair{pairs}
	tmp := Clone(pairs)

	for i := 1; i < len(pairs); i++ {
		last := tmp[i]
		prev := i - 1
		//  [2]
		// 3 2
		for prev >= 0 && tmp[prev].Key > last.Key {
			tmp[prev + 1] = tmp[prev]
			prev--
		}

		tmp[prev + 1] = last
		out = append(out, Clone(tmp))
	}

	return out
}
