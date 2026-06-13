package main

import (
	"fmt"
	"sync"
)

func main() {
	// var testMap map[int]string
	// fmt.Println(testMap == nil)
	// groups := map[string]bool{"": true}
	// groups["aaa"] = false
	// fmt.Printf("%v\n", groups)
	testMap := make(map[int]string, 17)
	fmt.Println(testMap)
	testSlice := []int{1, 2, 2, 3}
	fmt.Println(testSlice)

	words := []string{"Go", "语言", "高性能", "编程"}
	for i, s := range words {
		words = append(words, "test")
		fmt.Println(i, s)
	}
	for i := range words {
		fmt.Println(i, words[i])
	}

	ch := make(chan string)
	go func() {
		ch <- "知道"
		ch <- "不知道"
		close(ch)
	}()
	for c := range ch {
		fmt.Println(c)
	}
	fmt.Println(calculate1())
	fmt.Println(calculate2())
}

func calculate1() int {
	count := 0
	wait := sync.WaitGroup{}
	mutex := sync.Mutex{}

	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() {
			mutex.Lock()
			defer mutex.Unlock()
			for i := 0; i < 10000; i++ {
				count++
			}
			wait.Done()
		}()

	}
	wait.Wait()
	return count
}

func calculate2() int {
	count := 0
	ch := make(chan struct{}, 2)
	mutex := sync.Mutex{}
	go func() {
		for i := 0; i < 10000; i++ {
			mutex.Lock()
			count++
			mutex.Unlock()

		}
		ch <- struct{}{}
	}()
	go func() {
		for i := 0; i < 10000; i++ {
			mutex.Lock()
			count--
			mutex.Unlock()
		}
		ch <- struct{}{}
	}()

	<-ch
	<-ch
	close(ch)
	return count
}
