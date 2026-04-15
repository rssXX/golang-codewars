package q2

import "sort"

func SmallerNumbersThanCurrent(nums []int) []int {
	numsMap := make(map[int]int)

	sortNums := make([]int, len(nums))
	copy(sortNums, nums)
	sort.Ints(sortNums)

	for i := 0; i < len(sortNums); i++ {
		_, ok := numsMap[sortNums[i]]

		if ok {
			continue
		}

		numsMap[sortNums[i]] = i
	}

	result := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		val, ok := numsMap[nums[i]]

		if ok {
			result[i] = val
		}
	}

	return result
}
