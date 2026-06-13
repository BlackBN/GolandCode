package main

import (
	"fmt"
	"unsafe"
)

func main() {
	// l := Constructor(2)
	// l.Put(1, 1)
	// l.Put(2, 2)
	// fmt.Println(l.accLink)
	// var i interface{}
	// var a *string = nil
	// i = a
	// if i == nil {
	// 	fmt.Println("i is nil")
	// } else {
	// 	fmt.Println("i is not nil")
	// }
	// var slice1 = []int{1, 2, 3, 4}
	// fmt.Println(slice1, len(slice1), cap(slice1))
	// var a = [5]int{1, 2, 3, 4, 5}
	// s1 := a[1:3]
	// fmt.Println(s1, len(s1), cap(s1)) // [2 3] 2 4

	// s2 := a[2:3:3]
	// fmt.Println(s2, len(s2), cap(s2)) // [3] 3 3

	// s2[0] = 8       // 注意：由于 s1 和 s2 底层的数组为同一个，所以修改 s2 也会影响 s1
	// fmt.Println(a)  // [1,2,8,4,5]
	// fmt.Println(s1) // [2,8]
	// fmt.Println(s2) // [8,4,5]
	// var aSlice []int
	// bSlice := []int{}
	// fmt.Println(aSlice == nil)
	// fmt.Println(bSlice == nil)
	//a := []int{1, 2, 3, 4, 5, 6}

	type W struct {
		a       byte
		d       byte
		e       byte
		g       byte
		j       byte
		ss      byte
		ssss    byte
		sssa    byte
		sssd    byte
		b       int32
		ddd     byte
		c       int64
		dfasdfa string
	}

	var w *W
	fmt.Println(unsafe.Sizeof(w)) //4 or 8
	fmt.Println(unsafe.Sizeof(*w))
	fmt.Println(unsafe.Sizeof(w.b))
	fmt.Println(unsafe.Sizeof(w.dfasdfa))

	fmt.Println(unsafe.Offsetof(w.b))
	fmt.Println(unsafe.Offsetof(w.sssd))
	fmt.Println(unsafe.Offsetof(w.ddd))
	aslice := make([]int, 0, 6)
	aslice = append(aslice, 1)
	aslice = append(aslice, 3)
	fmt.Printf("%p\n", &aslice)
	fmt.Println(aslice)
	changeSlice(aslice)
	fmt.Println(aslice)
	bMap := map[int]int{}
	bMap[0] = 1
	bMap[2] = 3
	bMap[6] = 9
	fmt.Println(bMap)
	changeMap(bMap)

}

func changeSlice(a []int) {
	a = append(a, 10)
	a = append(a, 10)
	fmt.Println(a)
	// a[0] = 980
	// a = append(a, 10)
	// a = append(a, 10)
	// a = append(a, 10)
	// a = append(a, 10)
	// a[0] = 90
	// fmt.Println(a)
}

func changeMap(b map[int]int) {
	b[1] = 3
	for key, _ := range b {
		if key == 6 {
			b[key] = 10
		}
	}
	fmt.Println(b)
}

type LRUCache struct {
	len     int
	items   map[int]int
	accLink []int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		len:     capacity,
		items:   make(map[int]int),
		accLink: make([]int, capacity),
	}
}

func (n *LRUCache) Get(key int) int {
	value, ok := n.items[key]
	if !ok {
		return -1
	}
	n.leastAcc(key)

	return value
}

func (n *LRUCache) Put(key int, value int) {
	_, ok := n.items[key]
	if ok {
		n.items[key] = value
		n.leastAcc(key)
		return
	}
	if n.len == len(n.items) {
		delete(n.items, n.accLink[n.len-1])
	}
	n.leastAcc(key)
	n.items[key] = value
}

func (n *LRUCache) leastAcc(key int) {
	index := 0
	for i := 0; i < len(n.accLink); i++ {
		if n.accLink[i] == key {
			index = i
			break
		}
	}
	if index == 0 {
		n.accLink[index] = key
		return
	}
	for i := index; i > 0; i-- {
		n.accLink[i] = n.accLink[i-1]
	}
	n.accLink[0] = key
}

/**
 * Your LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
// func findN(LRU *LRU, index int) int {
// 	length := 0
// 	copyLRU := LRU
// 	for copyLRU.next != nil {
// 		length++
// 		copyLRU = copyLRU.next
// 	}
// 	num := LRU.num
// 	for i := 0; i < (length - index + 1); i++ {
// 		if LRU.next == nil {
// 			return LRU.num
// 		}
// 		num = LRU.num
// 		LRU = LRU.next
// 	}
// 	return num
// }
