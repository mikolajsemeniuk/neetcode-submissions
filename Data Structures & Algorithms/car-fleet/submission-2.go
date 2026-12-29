func carFleet(target int, position []int, speed []int) int {
    n := len(position)
    keys := make([]int, n)
    for i := range n {
        keys[i] = i
    }

    sort.Slice(keys, func(x, y int) bool {
        return position[keys[x]] > position[keys[y]]
    })

    var out int
    var last float64 = -1
    for _, i := range keys {
        time := float64(target - position[i]) / float64(speed[i])
        if time > last {
            last = time
            out++
        }
    }

    return out
}
