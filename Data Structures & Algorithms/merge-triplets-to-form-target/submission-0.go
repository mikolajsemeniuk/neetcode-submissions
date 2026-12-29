func mergeTriplets(triplets [][]int, target []int) bool {
    var out [3]bool

    for _, v := range triplets {
        if v[0] > target[0] || v[1] > target[1] || v[2] > target[2] {
            continue
        }

        for i := range 3 {
            if v[i] == target[i] {
                out[i] = true
            }
        }
    }

    return out[0] && out[1] && out[2]
}