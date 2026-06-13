// 本题为考试单行多行输入输出规范示例，无需提交，不计分。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		text := input.Text()
		strList := strings.Split(text, " ")

		arr := make([][]int, 66)
		for i := 0; i < 66; i++ {
			arr[i] = make([]int, 66)
		}
		for i := 0; i < len(strList); i = i + 2 {
			p, _ := strconv.Atoi(strList[i])
			q, _ := strconv.Atoi(strList[i+1])
			arr[p+1][q+1] = 1
		}
		fmt.Println(Write(arr))
	}
}

func Write(arr [][]int) string {
	strSlice := make([]string, 0)
	for i := 1; i < 65; i++ {
		for j := 1; j < 65; j++ {
			if arr[i][j] == 1 && JudgeNeedWrite(i, j, arr) {
				strSlice = append(strSlice, strconv.Itoa(i-1))
				strSlice = append(strSlice, strconv.Itoa(j-1))
			}
		}
	}
	return strings.Join(strSlice, " ")
}

func JudgeNeedWrite(p, q int, arr [][]int) bool {
	if arr[p-1][q-1] == 1 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 1 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 1 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 1 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 1 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 1 && arr[p+1][q] == 0 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 1 && arr[p+1][q+1] == 0 {
		return true
	}
	if arr[p-1][q-1] == 0 && arr[p-1][q] == 0 && arr[p-1][q+1] == 0 && arr[p][q-1] == 0 && arr[p][q+1] == 0 && arr[p+1][q-1] == 0 && arr[p+1][q] == 0 && arr[p+1][q+1] == 1 {
		return true
	}
	if arr[p][q+1] == 1 && arr[p+1][q] == 1 {
		return true
	}
	if arr[p][q-1] == 1 && arr[p+1][q] == 1 {
		return true
	}
	if arr[p][q-1] == 1 && arr[p-1][q] == 1 {
		return true
	}
	if arr[p][q+1] == 1 && arr[p-1][q] == 1 {
		return true
	}
	if arr[p][q+1] == 1 && (arr[p+1][q-1] == 1 || arr[p-1][q-1] == 1) {
		return true
	}
	if arr[p-1][q] == 1 && (arr[p+1][q-1] == 1 || arr[p+1][q+1] == 1) {
		return true
	}
	if arr[p][q-1] == 1 && (arr[p+1][q+1] == 1 || arr[p-1][q+1] == 1) {
		return true
	}
	if arr[p+1][q] == 1 && (arr[p-1][q+1] == 1 || arr[p-1][q-1] == 1) {
		return true
	}
	if arr[p-1][q-1] == 1 && arr[p-1][q+1] == 1 {
		return true
	}
	if arr[p-1][q-1] == 1 && arr[p+1][q-1] == 1 {
		return true
	}
	if arr[p+1][q-1] == 1 && arr[p+1][q+1] == 1 {
		return true
	}
	if arr[p-1][q+1] == 1 && arr[p+1][q+1] == 1 {
		return true
	}
	return false
}
