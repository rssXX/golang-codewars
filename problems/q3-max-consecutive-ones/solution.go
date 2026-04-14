package q3_max_consecutive_ones

func FindMaxConsecutiveOnes(nums []int) int {
	result, max := 0, 0

	for _, n := range nums {
		if n == 1 {
			result++
		} else {
			result = 0
		}

		if result > max {
			max = result
		}
	}

	return max
}
