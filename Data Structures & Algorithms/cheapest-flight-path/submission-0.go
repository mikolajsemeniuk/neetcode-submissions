import "slices"

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	const inf = math.MaxInt32

	dist := make([]int, n)
	for i := range dist {
		dist[i] = inf
	}
	dist[src] = 0

	for i := 0; i <= k; i++ {
		next := slices.Clone(dist)

		for _, f := range flights {
			from, to, price := f[0], f[1], f[2]
			if dist[from] == inf {
				continue
			}

			if dist[from]+price < next[to] {
				next[to] = dist[from] + price
			}
		}
		
		dist = next
	}

	if dist[dst] == inf {
		return -1
	}

	return dist[dst]
}