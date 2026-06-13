package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ArrCount struct {
	value int
	count int
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		text := input.Text()
		strList := strings.Split(text, ",")
		arr := make([]int, len(strList))
		for i, valueStr := range strList {
			valueInt, err := strconv.Atoi(valueStr)
			if err == nil {
				arr[i] = valueInt
			}
		}
		fmt.Println(strings.Join(QuickSort(GetSlice(arr)), ","))
	}
}

func GetSlice(arr []int) []*ArrCount {
	arrCountList := make([]*ArrCount, 0)
	for _, key := range arr {
		index, ok := JudgeExist(key, arrCountList)
		if !ok {
			arrCountList = append(arrCountList, &ArrCount{value: key, count: 1})
		} else {
			arrCountList[index].count = arrCountList[index].count + 1
		}
	}
	return arrCountList
}

func JudgeExist(key int, arrCountList []*ArrCount) (index int, exist bool) {
	for i, arrCount := range arrCountList {
		if arrCount.value == key {
			return i, true
		}
	}
	return 0, false
}

func QuickSort(arrCountList []*ArrCount) []string {
	length := len(arrCountList)
	sortArr := make([]string, length)
	index := 0
	for index < length {
		sortKey := 0
		max := 0
		arrIndex := 0
		for i, arrCount := range arrCountList {
			if arrCount == nil {
				continue
			}
			if arrCount.count > max {
				max = arrCount.count
				sortKey = arrCount.value
				arrIndex = i
			}
		}
		arrCountList[arrIndex] = nil
		sortArr[index] = strconv.Itoa(sortKey)
		index++
	}
	return sortArr
}
