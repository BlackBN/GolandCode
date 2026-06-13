package main

import (
	"fmt"
)

func main() {
	// nums1 := []int{1, 2, 3, 0, 0, 0}
	// nums2 := []int{2, 5, 6}
	nums1 := []int{32, 2, 33, 3, 4, 45, 5, 6, 6, 7}
	k := removeDuplicates(nums1)
	fmt.Println(k)
}
func removeDuplicates(nums []int) int {
	index, flag, time := 1, nums[0], 1
	for i := 1; i < len(nums); i++ {
		if nums[i] != flag {
			nums[index] = nums[i]
			index++
			flag = nums[i]
			time = 1
		} else if nums[i] == flag && time < 2 {
			nums[index] = nums[i]
			index++
			time++
		}
	}
	return index
}
