package main

import "fmt"

func main() {
	nums := []int{7, 2, 4, 1}
	fmt.Println(maxProfit1(nums))
}

func maxProfit1(prices []int) int {
	minPrice, maxProfit := prices[0], 0
	for i := 1; i < len(prices); i++ {
		if prices[i] < minPrice {
			minPrice = prices[i]
		} else {
			if prices[i]-minPrice > maxProfit {
				maxProfit = prices[i] - minPrice
			}
		}
	}
	return maxProfit
}

func maxProfit2(prices []int) int {
	maxProfit := 0
	for i := 0; i < len(prices)-1; i++ {
		for j := i; j < len(prices); j++ {
			if prices[j] > prices[i] && prices[j]-prices[i] > maxProfit {
				maxProfit = prices[j] - prices[i]
			}
		}
	}
	return maxProfit
}
