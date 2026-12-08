func merge(intervals [][]int) [][]int {
    sort.Slice(intervals, func(i,j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	res := [][]int{intervals[0]}

	for _, cur := range intervals[1:] {
		last := res[len(res)-1]
		if cur[0] <= last[1] {
			if cur[1] > last[1] {
				last[1] = cur[1]
			}
		} else {
			res = append(res, cur)
		}
	}

	return res
}
