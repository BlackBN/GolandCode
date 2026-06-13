package array

import (
	"fmt"
	"sort"
	"strings"
)

// 给你一个包含 n 个整数的数组 nums，
// 判断 nums 中是否存在三个元素 a，b，c ，使得 a + b + c = 0 ？
// 请你找出所有和为 0 且不重复的三元组。
// 注意：答案中不可以包含重复的三元组。

// 示例 1：

// 输入：nums = [-1,0,1,2,-1,-4]
// 输出：[[-1,-1,2],[-1,0,1]]
// 示例 2：

// 输入：nums = []
// 输出：[]
// 示例 3：

// 输入：nums = [0]
// 输出：[]

// 三数之和 暴力输出
func threeSum(nums []int) [][]int {
	threeMap := make(map[[3]int]bool)
	result := make([][]int, 0)
	if len(nums) < 3 {
		return result
	}
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			for k := j + 1; k < len(nums); k++ {
				if nums[i]+nums[j]+nums[k] == 0 {
					sortT := sortThree(nums[i], nums[j], nums[k])
					if _, ok := threeMap[sortT]; !ok {
						threeMap[sortT] = true
					}

				}
			}
		}
	}
	for k, _ := range threeMap {
		data := []int{k[0], k[1], k[2]}
		result = append(result, data)
	}
	return result
}

// 三数之和
func threeSum2(nums []int) [][]int {
	threeMap := make(map[[3]int]bool)
	result := make([][]int, 0)
	if len(nums) < 3 {
		return result
	}
	sort.Ints(nums)

	for i := 0; nums[i] < 1 && i < len(nums)-2; i++ {
		left, right := i+1, len(nums)-1
		target := 0 - nums[i]
		for left < right {
			sum := nums[left] + nums[right]
			if sum == target {
				sortT := sortThree(nums[i], nums[left], nums[right])
				if _, ok := threeMap[sortT]; !ok {
					threeMap[sortT] = true
				}
				left++
			} else if sum < target {
				left++
			} else {
				right--
			}
		}
	}
	for k := range threeMap {
		result = append(result, []int{k[0], k[1], k[2]})
	}
	return result
}

func sortThree(a, b, c int) [3]int {
	if a > b {
		a, b = b, a
	}
	if a > c {
		a, c = c, a
	}
	if b > c {
		b, c = c, b
	}
	return [3]int{a, b, c}
}

// 最长子字符串
func lengthOfLongestSubstring(s string) int {
	var maxLen int
	hashSet := make(map[uint8]bool)
	for i := 0; i < len(s); i++ {
		for j := i; j < len(s); j++ {
			_, ok := hashSet[s[j]]
			if ok {
				for k := i; k < j; k++ {
					delete(hashSet, s[k])
				}
				break
			} else {
				hashSet[s[j]] = true
			}
			hashSetLen := len(hashSet)
			if hashSetLen > maxLen {
				maxLen = hashSetLen
			}
		}
	}
	return maxLen
}

// Z字变换
func convert(s string, numRows int) string {
	if numRows == 1 {
		return s
	}
	space := make([][]byte, numRows)
	x := 0
	isAdd := false
	for i := 0; i < len(s); i++ {
		space[x] = append(space[x], s[i])
		if x == (numRows-1) || x == 0 {
			isAdd = !isAdd
		}
		if isAdd {
			x++
		} else {
			x--
		}
	}
	var builder strings.Builder
	for _, innerSpace := range space {
		for _, value := range innerSpace {
			s := int(value)
			if s != 0 {
				builder.WriteString(string(s))
			}
		}
	}
	return builder.String()
}

func squares() func() int {
	var x int
	return func() int {
		x++
		var y int = 10

		return x*x + y
	}
}

func outer(x int) func() {
	f := squares
	f()
	var y int
	y++
	return func() {
		y++
		fmt.Printf("x :%d, y : %d\n", x, y)
	}
}

// 沐琳 web3 一面算法题
// 给定一个字符串，找出第一个不重复的字符
func find(str string) string {
	countMap := map[byte]int{}
	for _, s := range str {
		_, ok := countMap[byte(s)]
		if !ok {
			countMap[byte(s)] = 1
		} else {
			countMap[byte(s)] += 1
		}
	}
	for _, s := range str {
		if countMap[byte(s)] == 1 {
			return string(s)
		}
	}
	return ""
}
