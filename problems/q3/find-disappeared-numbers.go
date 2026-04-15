package q3

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

func FindDisappearedNumbers(nums []int) []int {
	for i := 0; i < len(nums); i++ {
		num := abs(nums[i]) - 1

		if nums[num] > 0 {
			nums[num] = -nums[num]
		}
	}

	result := []int{}
	for i := 0; i < len(nums); i++ {
		if nums[i] > 0 {
			result = append(result, i+1)
		}
	}

	return result
}
