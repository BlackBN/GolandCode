package main

import "fmt"

func main() {
	// nums1 := []int{1, 2, 3, 0, 0, 0}
	// nums2 := []int{2, 5, 6}
	nums1 := []int{32, 2, 33, 3, 4, 45, 5, 6, 6, 7}
	k := removeElement(nums1, 6)
	fmt.Println(k)
}

func removeElement(nums []int, val int) int {

	index := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] != val {
			nums[index] = nums[i]
			index++
		}
	}

	return index
}
