func generateParenthesis(n int) []string {
    var out []string
    
	buf := make([]byte, 0, 2*n)
    var fn func(open, closed int)
    fn = func(open, closed int) {
        if len(buf) == 2*n {
            out = append(out, string(buf))
            return
        }

        if open < n {
            buf = append(buf, '(')
            fn(open+1, closed)
            buf = buf[:len(buf)-1]
        }

        if closed < open {
            buf = append(buf, ')')
            fn(open, closed+1)
            buf = buf[:len(buf)-1]
        }
    }

    fn(0, 0)

    return out
}