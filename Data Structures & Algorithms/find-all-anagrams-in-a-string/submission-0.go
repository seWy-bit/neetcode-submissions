func findAnagrams(s string, p string) []int {
	if len(p) > len(s) {
		return []int{}
	}

	sCount := make([]int, 26)
	pCount := make([]int, 26)

	for _, ch := range p {
		pCount[ch - 'a']++
	}

	for i := 0; i < len(p); i++ {
		sCount[s[i] - 'a']++
	}

	equal := func() bool {
		for i := 0; i < 26; i++ {
			if pCount[i] != sCount[i] {
				return false
			}
		}
		return true
	}

	res := []int{}
	if equal() {
		res = append(res, 0)
	}

	l := 0
	for r := len(p); r < len(s); r++ {
		sCount[s[l] - 'a']--
		sCount[s[r] - 'a']++
		l++

		if equal() {
			res = append(res, l)
		}
	}

	return res
}
