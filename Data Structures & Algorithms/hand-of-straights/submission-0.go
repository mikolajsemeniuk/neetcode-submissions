func isNStraightHand(hand []int, groupSize int) bool {
    if len(hand)%groupSize != 0 {
        return false
    }

    count := map[int]int{}
    for _, card := range hand {
        count[card]++
    }

    keys := make([]int, 0, len(count))
    for card := range count {
        keys = append(keys, card)
    }
    sort.Ints(keys)

    for _, start := range keys {
        need := count[start]
        if need == 0 {
            continue
        }

        for card := start; card < start+groupSize; card++ {
            if count[card] < need {
                return false
            }
			
            count[card] -= need
        }
    }

    return true
}