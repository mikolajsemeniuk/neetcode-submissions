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

    var out [][]Pair
    
    in := make([]Pair, n)
    copy(in, pairs)
    out = append(out, in)

    sorted := make([]Pair, n)
    copy(sorted, pairs)

    for i := 1; i < n; i++ {
        tmp := sorted[i]
        j := i - 1

        for j >= 0 && tmp.Key < sorted[j].Key {
            sorted[j + 1] = sorted[j]
            j--
        }

        sorted[j + 1] = tmp
        state := make([]Pair, n)
        copy(state, sorted)
        out = append(out, state)
    }

    return out
}
