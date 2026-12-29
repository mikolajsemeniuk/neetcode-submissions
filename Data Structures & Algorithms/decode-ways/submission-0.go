func numDecodings(s string) int {
	n := len(s)
	if n == 0 || s[0] == '0' {
		return 0
	}

	prev2 := 1
	prev1 := 1

	for i := 2; i <= n; i++ {
		var curr int
		if s[i-1] != '0' {
			curr += prev1
		}

		digit := (int(s[i-2]-'0'))*10 + int(s[i-1]-'0')
		if digit >= 10 && digit <= 26 {
			curr += prev2
		}

		prev2 = prev1
		prev1 = curr
	}

	return prev1
}