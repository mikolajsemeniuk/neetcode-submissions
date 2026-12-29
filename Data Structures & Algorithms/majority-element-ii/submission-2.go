func majorityElement(nums []int) []int {
	var a, b, countA, countB int

	for _, n := range nums {
		switch {
		case countA > 0 && n == a:
			countA++
		case countB > 0 && n == b:
			countB++
		case countA == 0:
			a, countA = n, 1
		case countB == 0:
			b, countB = n, 1
		default:
			countA--
			countB--
		}
	}

	countA, countB = 0, 0
	for _, n := range nums {
		if n == a {
			countA++
			continue
		} 
		
		if n == b {
			countB++
		}
	}

	var out []int
	if countA > len(nums)/3 {
		out = append(out, a)
	}
	
	if countB > len(nums)/3 {
		out = append(out, b)
	}

	return out
}