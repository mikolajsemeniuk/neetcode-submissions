type CountSquares struct {
	cnt    map[[2]int]int
	byX    map[int]map[int]int
}

func Constructor() CountSquares {
	return CountSquares{
		cnt: map[[2]int]int{},
		byX: map[int]map[int]int{},
	}
}

func (s *CountSquares) Add(point []int) {
	x, y := point[0], point[1]
	s.cnt[[2]int{x, y}]++
	if s.byX[x] == nil {
		s.byX[x] = map[int]int{}
	}

	s.byX[x][y]++
}

func (s *CountSquares) Count(point []int) int {
	x, y := point[0], point[1]
	var out int
	for y2, c1 := range s.byX[x] {
		d := y2 - y
		if d < 0 {
			d = -d
		}
		
		if d == 0 {
			continue
		}
		
		out += c1 * s.cnt[[2]int{x + d, y}] * s.cnt[[2]int{x + d, y2}]
		out += c1 * s.cnt[[2]int{x - d, y}] * s.cnt[[2]int{x - d, y2}]
	}

	return out
}