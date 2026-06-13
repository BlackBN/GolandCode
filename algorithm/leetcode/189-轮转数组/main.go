package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	Reverse(nums, 0, 4)
	fmt.Println(nums)
}
func rotate1(nums []int, k int) {
	length := len(nums)
	k = k % length

	newNums := make([]int, length)
	index := 0
	for i := length - k; i < length; i++ {
		newNums[index] = nums[i]
		index++
	}
	for i := 0; i < length-k; i++ {
		newNums[index] = nums[i]
		index++
	}
	for i, num := range newNums {
		nums[i] = num
	}
}

func rotate2(nums []int, k int) {
	length := len(nums)
	k = k % length
	Reverse(nums, 0, length-1)
	Reverse(nums, 0, k-1)
	Reverse(nums, k, length-1)
}

func Reverse(nums []int, i, j int) {
	for i < j {
		nums[i], nums[j] = nums[j], nums[i]
		i++
		j--
	}
}
