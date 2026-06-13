package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type MyMap struct {
	data map[int]int
	sync.Mutex
	keyChanMap map[int]chan struct{}
}

func NewMyMap() *MyMap {
	return &MyMap{
		data:       make(map[int]int),
		keyChanMap: map[int]chan struct{}{},
	}
}

func (m *MyMap) Put(k, v int) {
	m.Lock()
	defer m.Unlock()
	m.data[k] = v

	ch, ok := m.keyChanMap[k]
	if !ok {
		return
	}

	close(ch)
}

func (m *MyMap) Get(k int, maxWaitingDuration time.Duration) (int, error) {
	m.Lock()
	value, ok := m.data[k]
	if ok {
		m.Unlock()
		return value, nil
	}
	ch, ok := m.keyChanMap[k]
	if !ok {
		ch = make(chan struct{})
		m.keyChanMap[k] = ch
	}
	ctx, cancel := context.WithTimeout(context.Background(), maxWaitingDuration)
	defer cancel()

	m.Unlock()

	select {
	case <-ctx.Done():
		return -1, ctx.Err()
	case <-ch:

	}
	m.Lock()
	value = m.data[k]
	m.Unlock()
	return value, nil
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)

	// ch := make(chan int, 2)
	go func() {
		// for i := range ch {
		// 	fmt.Println(i)
		// }
		keyChanMap := make(map[int]chan int)
		keyChanMap[1] = make(chan int, 2)
		//keyChanMap[2] = make(chan int, 2)
		keyChanMap[1] <- 4
		//keyChanMap[2] <- 5
		//close(keyChanMap[1])
		for key, value := range keyChanMap {
			fmt.Printf("%d, %p\n", key, value)
			// for value2 := range value {
			// 	fmt.Println(value2)
			// }
			value2 := <-value
			fmt.Println(value2)
			fmt.Println(time.Now())
			value2 = <-value
			fmt.Println(value2)
		}
		wg.Done()
	}()
	// ch <- 2
	// ch <- 3
	// go func(ch chan int) {
	// 	// var ch2 chan int
	// 	// ch2 <- 3
	// 	ch <- 3
	// 	fmt.Println("send ok")
	// 	wg.Done()
	// }(ch)
	//time.Sleep(3 * time.Second)
	//<-ch
	fmt.Println(time.Now())

	wg.Wait()

}
