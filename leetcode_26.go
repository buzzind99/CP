func removeDuplicates(nums []int) int {
	k := 0
	for _, num := range nums {
		if k == 0 || nums[k-1] != num {
			nums[k] = num
			k++
		}
	}

	return k
}
