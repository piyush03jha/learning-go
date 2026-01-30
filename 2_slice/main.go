package main

import "fmt"

func main(){
	//nil slice
	var a []int
	fmt.Println(a == nil)

	//empty slice
	var b = []int{}
	fmt.Println(b == nil)

	//another way of initalizing slices
	c := []int{1,2,3,4,5}
	fmt.Println(c)

	c = []int{5, 3:20, 50}
	fmt.Println(c)

	d := make([]int,6)
	fmt.Println(d)
	fmt.Println(len(d))
	fmt.Println(cap(d))

	e := make([]int, 5, 30)
	fmt.Println(len(e))
	fmt.Println(cap(e))
}
