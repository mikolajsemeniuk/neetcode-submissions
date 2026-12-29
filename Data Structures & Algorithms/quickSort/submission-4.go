// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func QuickSort(pairs []Pair) []Pair {
    quicksort(pairs, 0, len(pairs) - 1)
    return pairs
}

func quicksort(p []Pair, low, high int) {
    if low >= high {
        return
    }

    i := low
    for j := low; j < high; j++ {
        if p[j].Key < p[high].Key {
            p[i], p[j] = p[j], p[i]
            i++
        } 
    }

    p[i], p[high] = p[high], p[i]
    quicksort(p, low, i - 1)
    quicksort(p, i + 1, high)
}