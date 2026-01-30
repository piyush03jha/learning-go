package main

import "fmt"

// type Person struct {
// 	Name string
// 	Age  int
// }

// type Circle struct {
// 	Radius float64
// }

// func (c Circle) Area() float64{
// 	return 3.14*c.Radius*c.Radius
// }

// func (p Person) GetDetails() string {
// 	return fmt.Sprintf("Name: %s, Age: %d", p.Name, p.Age)
// }

type Rectangle struct {
	Length float64
	Width float64
}

func (r Rectangle) Area() float64 {
	return r.Length*r.Width
}

func main() {
	rect := Rectangle{Length:5.0,Width:5.0}
	fmt.Println(rect.Area())


}