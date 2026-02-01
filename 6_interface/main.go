package main

import "fmt"

type Shape interface {
	Area() float64
}

type Object interface {
	Name() string
	Shape
}

type Rectangle struct {
	width  float64
	height float64
}

func (r Rectangle) Area() float64 {
	return r.height * r.width
}

func (r Rectangle) Name() string {
	return "Rectangle"
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

type Square struct{
	side float64
}

func (s Square) Area() float64 {
	return s.side * s.side
}

func printObject(o Object){
	fmt.Printf("Area: %f, Name: %s", o.Area(), o.Name())
}

func main() {
	rectangle := Rectangle{width: 5, height: 3}
	// circle := Circle{Radius: 4}
	// square := Square{side:5.567}

	// shapes := []Shape{rectangle, circle, square}

	// for _, shape := range shapes {
	// 	fmt.Printf("Area: %f\n", shape.Area())
	// }
	printObject(rectangle)
}