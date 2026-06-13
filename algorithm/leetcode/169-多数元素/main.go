package main

import "fmt"

func main() {
	// nums1 := []int{1, 2, 3, 0, 0, 0}
	// nums2 := []int{2, 5, 6}
	nums1 := []int{32, 2, 33, 3, 4, 45, 5, 6, 6, 7}
	k := majorityElement(nums1)
	fmt.Println(k)
}

func majorityElement(nums []int) int {
	valueCountMap := make(map[int]int)
	for _, num := range nums {
		count, ok := valueCountMap[num]
		if ok {
			valueCountMap[num] = count + 1
		} else {
			valueCountMap[num] = 1
		}

	}
	maxCount, result := 0, 0
	for value, count := range valueCountMap {
		if count > maxCount {
			maxCount = count
			result = value
		}
	}

	return result
}

//摩尔投票法
func majorityElement2(nums []int) int {
	value, count := nums[0], 1
	for i := 1; i < len(nums); i++ {
		if nums[i] == value {
			count++
		} else {
			count--

			if count == 0 {
				value = nums[i]
				count = 1
			}

		}
	}
	return value
}
