package leetcode

import "fmt"

// 1. 两数之和

func TwoSumOne(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

func TwoSumTwo(nums []int, target int) []int {
	hashTable := map[int]int{}
	for i, value := range nums {
		if j, ok := hashTable[target-value]; ok {
			return []int{i, j}
		} else {
			hashTable[value] = i
		}
	}
	return []int{}
}

// 2. 两数相加

type ListNode struct {
	Val  int
	Next *ListNode
}

func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	if l1 == nil && l2 == nil {
		return nil
	}
	if (l1 == nil) && l2 != nil {
		return l2
	}
	if (l2 == nil) && l1 != nil {
		return l1
	}

	value := (l1.Val + l2.Val) % 10
	flag := (l1.Val + l2.Val) / 10
	result := &ListNode{
		Val: value,
	}
	l3 := result
	l1 = l1.Next
	l2 = l2.Next

	for l1 != nil && l2 != nil {
		value = (l1.Val + l2.Val + flag) % 10
		flag = (l1.Val + l2.Val + flag) / 10
		l3.Next = &ListNode{
			Val: value,
		}
		l1 = l1.Next
		l2 = l2.Next
		l3 = l3.Next
	}
	for l1 != nil {
		value = (l1.Val + flag) % 10
		flag = (l1.Val + flag) / 10
		l3.Next = &ListNode{
			Val: value,
		}
		l3 = l3.Next
		l1 = l1.Next
	}

	for l2 != nil {
		value = (l2.Val + flag) % 10
		flag = (l2.Val + flag) / 10
		l3.Next = &ListNode{
			Val: value,
		}
		l3 = l3.Next
		l2 = l2.Next
	}
	if flag != 0 {
		l3.Next = &ListNode{
			Val: flag,
		}
	}
	return result
}

// 3. 无重复字符的最长子串
// / 暴力破解
func LengthOfLongestSubstring(s string) int {

	maxLen := 0
	for step := 1; step <= len(s); step++ {
		begin := 0
		end := begin + step
		for end <= len(s) {
			if !checkRepeat(s[begin:end]) {
				if end-begin > maxLen {
					maxLen = end - begin
					break
				}
			} else {
				begin += 1
				end += 1
			}
		}
	}

	return maxLen
}

func checkRepeat(s string) bool {
	fmt.Println(s)
	hashTable := map[rune]struct{}{}
	for _, b := range s {
		if _, ok := hashTable[b]; ok {
			return true
		} else {
			hashTable[b] = struct{}{}
		}
	}
	return false
}

// / 滑动窗口
func LengthOfLongestSubstringTwo(s string) int {
	// 用于判断字符是否重复，key 为 s 里的字符，value 为 s 里的字符的 index
	hashTable := map[byte]int{}
	// 滑动窗口左下标
	left, right, maxLen := 0, 0, 0
	// i 为滑动窗口右下标
	for right < len(s) {
		// 判断右下标指向的字符是否存在，存在的话则将左下标移到存在的字符的位置+1
		if _, ok := hashTable[s[right]]; ok && hashTable[s[right]]+1 >= left {
			left = hashTable[s[right]] + 1
		}
		// 继续存入当前字符
		hashTable[s[right]] = right
		// 每次右下标滑动，需要判断下当前子字符串的长度是否最长
		if right-left+1 > maxLen {
			maxLen = right - left + 1
		}
		right++
	}
	return maxLen
}

// 4.寻找两个正序数组的中位数

func FindMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	maxLen := len(nums1) + len(nums2)
	fmt.Printf("%d", maxLen)
	return 0
}

// 合并两个有序数组
func Merge(nums1 []int, m int, nums2 []int, n int) {
	p, q := m-1, n-1
	index := m + n - 1
	for q >= 0 {
		if p < 0 {
			for i := 0; i <= q; i++ {
				nums1[i] = nums2[i]
			}
			break
		}
		if nums1[p] >= nums2[q] {
			nums1[index] = nums1[p]
			p--
		} else {
			nums1[index] = nums2[q]
			q--
		}
		index--
	}

}

// 有界数组A,非零整数,一定规则遍历，a[0]起点，根据a[i]的值移动，当a[i]>0,尾端移动，a[i]<0,首端移动，移动的距离为a[i]的绝对值；
// 数组访问有几种结果。
// 按照正确的遍历顺序打印结果 index < 0

func SliceMove(array []int) {
	flag := 0
	for flag >= 0 && flag < len(array) {
		fmt.Println(array[flag])
		if array[flag] > 0 {
			a := flag + array[flag]
			if a < len(array) {
				flag = a
			} else {
				break
			}
		} else {
			b := array[flag]
			if b < 0 {
				b = 0 - b
			}
			a := flag - b
			if a >= 0 {
				flag = a
			} else {
				break
			}
		}
	}
}
