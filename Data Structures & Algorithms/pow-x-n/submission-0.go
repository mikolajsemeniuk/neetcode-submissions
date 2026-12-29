func myPow(x float64, n int) float64 {
    N := int64(n)
    if N < 0 {
        x = 1 / x
        N = -N
    }

    out := 1.0
    for N > 0 {
        if N&1 == 1 {
            out *= x
        }
		
        x *= x
        N >>= 1
    }

    return out
}