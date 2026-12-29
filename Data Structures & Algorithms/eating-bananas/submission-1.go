import "slices"

func minEatingSpeed(piles []int, h int) int {
    low, high := 1, slices.Max(piles)
    for low < high {
        k := low + (high - low) / 2

        var hours int
        for _, p := range piles {
            hours += (p + k - 1) / k
        }

        if hours <= h {
            high = k
        } else {
            low = k + 1
        }
    }

    return low
}
