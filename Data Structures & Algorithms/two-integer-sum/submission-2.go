func twoSum(nums []int, target int) []int {
    res := make([]int, 0, 2)
	seen := make(map[int]int)

	for i, num := range nums {
		need := target - num
		if _, ok := seen[need]; ok {
			res = append(res, seen[need])
			res = append(res, i)
			break
		} else {
			seen[num] = i
		}
	}

	return res
}
