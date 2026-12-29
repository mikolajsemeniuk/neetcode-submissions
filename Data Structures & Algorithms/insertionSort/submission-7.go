func Clone[S ~[]E, E any](s S) S {
	if s == nil {
		return nil
	}
	return append(S{}, s...)
}

func insertionSort(pairs []Pair) [][]Pair {
	n := len(pairs)
	if n == 0 {
		return nil
	}

	out := [][]Pair{pairs}
	state := Clone(pairs)

	for i := 1; i < n; i++ {
		last := state[i]
		prev := i - 1

		for prev >= 0 && state[prev].Key > last.Key {
			state[prev + 1] = state[prev]
			prev--
		}

		state[prev + 1] = last
		out = append(out, Clone(state))
	}

	return out
}
