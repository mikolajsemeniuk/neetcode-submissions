func carFleet(target int, position []int, speed []int) int {
    n := len(position)
    keys := make([]int, n)
    for i := range keys {
        keys[i] = i
    }
    
    sort.Slice(keys, func(a, b int) bool {
        return position[keys[a]] > position[keys[b]]
    })

    var out int
    var last float64 = -1

    for _, i := range keys {
        time := float64(target-position[i]) / float64(speed[i])
        if time > last {
            out++
            last = time
        }
    }

    return out
}