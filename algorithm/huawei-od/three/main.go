// 本题为考试单行多行输入输出规范示例，无需提交，不计分。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Group struct {
	list []int
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		text := input.Text()
		originStrArr := strings.Split(text, " ")
		input.Scan()
		text = input.Text()
		nowStrArr := strings.Split(text, " ")

		originArr := make([]int, len(originStrArr))
		nowArr := make([]int, len(nowStrArr))
		for i := 0; i < len(originStrArr); i++ {
			originArr[i], _ = strconv.Atoi(originStrArr[i])
			nowArr[i], _ = strconv.Atoi(nowStrArr[i])
		}
		originGroupArr := Gen(originArr)
		nowGroupArr := Gen(nowArr)
		time := 0
		for i := 0; i < len(originGroupArr); i++ {
			exist := false

			for j := 0; j < len(nowGroupArr); j++ {
				if originGroupArr[i].list[0] == nowGroupArr[j].list[0] && originGroupArr[i].list[1] == nowGroupArr[j].list[1] && originGroupArr[i].list[2] == nowGroupArr[j].list[2] {
					exist = true
					break
				}
			}
			if !exist {
				time++
			}
		}
		fmt.Println(time/2 + time%2 + 1)
	}
}

func Gen(arr []int) []*Group {
	originGroupArr := make([]*Group, 0)
	for i := 0; i < len(arr); i += 3 {
		group := &Group{
			list: make([]int, 0),
		}
		a := arr[i]
		b := arr[i+1]
		c := arr[i+2]
		if a > b {
			a, b = b, a
		}
		if b > c {
			b, c = c, b
		}
		if c > a {
			c, a = a, c
		}
		group.list = append(group.list, a)
		group.list = append(group.list, b)
		group.list = append(group.list, c)
		originGroupArr = append(originGroupArr, group)
	}
	return originGroupArr
}
