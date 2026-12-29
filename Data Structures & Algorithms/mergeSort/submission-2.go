// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func mergeSort(pairs []Pair) []Pair {
    n := len(pairs)
    if n < 2 {
        return pairs
    }

    mid := n / 2
    left := mergeSort(pairs[:mid])
    right := mergeSort(pairs[mid:])

    return merge(left, right)
}

func merge(left, right []Pair) []Pair {
    n, m := len(left), len(right)
    i, j := 0, 0

    var out []Pair
    for i < n && j < m {
        if left[i].Key <= right[j].Key {
            out = append(out, left[i])
            i++
        } else {
            out = append(out, right[j])
            j++
        }
    }

    out = append(out, left[i:]...)
    out = append(out, right[j:]...)

    return out
}