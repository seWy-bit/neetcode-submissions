func subarraySum(nums []int, k int) int {
	res, curSum := 0, 0
	prefix := map[int]int{0: 1}

	for _, num := range nums {
		curSum += num
		diff := curSum - k
		res += prefix[diff]
		prefix[curSum]++
	}

	return res
}
