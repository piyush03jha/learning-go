package main

import "fmt"

func main() {
	var intPtr *int
	age := 10
	intPtr = &age
	fmt.Println(intPtr)
	
	//dereferencing
	fmt.Println(*intPtr)

	name := "Piyush jha"
	namePtr := &name
	fmt.Println(namePtr)
	fmt.Println(*namePtr)
	
}