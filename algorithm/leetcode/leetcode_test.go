package leetcode

import "testing"

func TestTwoSum(t *testing.T) {
	nums := []int{1, 2, 3, 3, 4, 4, 5}
	target := 2

	results := TwoSumTwo(nums, target)
	t.Logf("%v", results)
}

func TestLengthOfLongestSubstring(t *testing.T) {
	t.Logf("test：%d", LengthOfLongestSubstringTwo("pwwkew"))
}
