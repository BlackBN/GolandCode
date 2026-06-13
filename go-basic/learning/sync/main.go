package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mutex sync.Mutex
	conut int
}

func Increase(count *Counter) {
	count.mutex.Lock()
	defer count.mutex.Unlock()
	count.conut++
}

func main() {
	count := new(Counter)
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				Increase(count)
			}
		}()
	}
	wg.Wait()
	fmt.Println(count.conut)
}

type A struct {
	id   int64
	name string
}

func syncPool() {
	syncPool := sync.Pool{
		New: func() interface{} {
			return &A{name: "xujiayu"} // 创建新对象
		},
	}
	syncPool.Put(&A{id: 1, name: "cc"})
	syncPool.Put(&A{id: 2, name: "dd"})
	objA := syncPool.Get().(*A)
	fmt.Println(objA.name)
	objB := syncPool.Get().(*A)

	syncPool.Put(objA)
	fmt.Println(objB.name)
	objC := syncPool.Get().(*A)

	fmt.Println(objC.name)

}

func syncMap() {
	syncMap1 := sync.Map{}
	syncMap1.Store(1, "1")
	syncMap1.Store(2, "2")
	syncMap1.Store(3, "3")
	syncMap1.Store(4, "4")
	syncMap1.Store(5, "5")
	syncMap1.Store(6, "6")

	syncMap1.Load(1)
	syncMap1.Load(2)
	syncMap1.Load(1)
	syncMap1.Load(1)
	syncMap1.Load(1)

	syncMap1.Load(1)
	syncMap1.Load(1)
	syncMap1.Load(1)
	syncMap1.Load(1)
	syncMap1.Store(7, "7")
	syncMap1.Store(8, "8")
	syncMap1.Store(9, "9")
	syncMap1.Store(10, "10")
	syncMap1.Store(11, "11")
	syncMap1.Load(1)

	syncMap1.Load(11)
	syncMap1.Load(3)
	syncMap1.Load(8)
	syncMap1.Delete(1)

}
