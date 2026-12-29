func findItinerary(tickets [][]string) []string {
    graph := make(map[string][]string)
    for _, t := range tickets {
        graph[t[0]] = append(graph[t[0]], t[1])
    }
    
    for from := range graph {
        sort.Sort(sort.Reverse(sort.StringSlice(graph[from])))
    }

    var out []string
    var fn func(airport string)
    fn = func(airport string) {
        for len(graph[airport]) > 0 {
            next := graph[airport][len(graph[airport])-1]
            graph[airport] = graph[airport][:len(graph[airport])-1]
            fn(next)
        }

        out = append(out, airport)
    }

    fn("JFK")

    for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
        out[i], out[j] = out[j], out[i]
    }

    return out
}