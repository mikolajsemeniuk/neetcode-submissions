import "slices"

func partition(s string) [][]string {
    n := len(s)
    pal := make([][]bool, n)
    for i := range pal {
        pal[i] = make([]bool, n)
    }

    for i := n - 1; i >= 0; i-- {
        for j := i; j < n; j++ {
            if s[i] == s[j] && (j-i < 2 || pal[i+1][j-1]) {
                pal[i][j] = true
            }
        }
    }

    var out [][]string
    var path []string
    var fn func(start int)
    fn = func(start int) {
        if start == n {
            out = append(out, slices.Clone(path))
            return
        }

        for end := start; end < n; end++ {
            if pal[start][end] {
                path = append(path, s[start:end+1])
                fn(end + 1)
                path = path[:len(path)-1]
            }
        }
    }

    fn(0)

    return out
}