func QuickSort(pairs []Pair) []Pair {
    quicksort(pairs, 0, len(pairs)-1)
    return pairs
}

func quicksort(in []Pair, low, high int) {
    if low >= high {
        return
    }

    left := low
    for i := low; i < high; i++ {
        if in[i].Key < in[high].Key {
            in[left], in[i] = in[i], in[left]
            left++
        }
    }

    in[left], in[high] = in[high], in[left]
    quicksort(in, low, left-1)
    quicksort(in, left+1, high)
}