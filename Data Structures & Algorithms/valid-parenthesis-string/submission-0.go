func checkValidString(s string) bool {
    var lo, hi int
    for _, c := range s {
        switch c {
        case '(':
            lo++
            hi++
        case ')':
            lo--
            hi--
        case '*':
            lo--
            hi++
        }
        
		if hi < 0 {
            return false
        }

        if lo < 0 {
            lo = 0
        }
    }

    return lo == 0
}
