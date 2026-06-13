package main

import (
	"fmt"
	"time"
)

func main() {
	// p := point.New(10, 20)
	// p.Change(11, 21)
	// fmt.Printf("%v\n", p)
	// p.Change2(12, 22)
	// fmt.Printf("%v\n", p)
	// var a point.Action = point.Person{}
	// fmt.Printf("%T\n", a)
	// a.Fight()
	c1 := make(chan int)
	c2 := make(chan int)
	go func() {
		time.Sleep(time.Second)
		fmt.Printf("receive from c1 : %d\n", <-c1)
	}()
	go func() {
		time.Sleep(time.Second)

		fmt.Printf("revceive from c2 : %d\n", <-c2)
	}()

	for {
		select {
		case c1 <- 1:
			time.Sleep(time.Second)
			fmt.Println("send c1")
		case c2 <- 2:

			fmt.Println("send c2")

		}
		time.Sleep(time.Second)
	}

}
