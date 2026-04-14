package q1

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func FindErrorNums(nums []int) []int {
	duplicate, mis := -1, -1

	for i := 0; i < len(nums); i++ {
		num := abs(nums[i]) - 1

		if nums[num] < 0 {
			duplicate = abs(nums[i])
		} else {
			nums[num] = -nums[num]
		}
	}

	for i := 0; i < len(nums); i++ {
		if nums[i] > 0 {
			mis = i + 1
			break
		}
	}

	return []int{duplicate, mis}
}
