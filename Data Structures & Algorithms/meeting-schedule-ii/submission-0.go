/**
 * Definition of Interval:
 * type Interval struct {
 *    start int
 *    end   int
 * }
 */

func minMeetingRooms(intervals []Interval) int {
    n := len(intervals)
	starts := make([]int, n)
    ends := make([]int, n)
    for i, v := range intervals {
        starts[i] = v.start
        ends[i] = v.end
    }

    sort.Ints(starts)
    sort.Ints(ends)

	var rooms, out, i, j int
    for i < n {
        if starts[i] < ends[j] {
            rooms++
            i++
			out = max(out, rooms)
        } else {
            rooms--
            j++
        }
    }

    return out
}
