package main

import (
	"errors"
	"fmt"
)

type student struct {
	firstname string
	lastname string
}

// func main(){
// 	// a:= 10

// 	// increment(&a)
// 	// fmt.Println(a)

// 	// s := student{
// 	// 	firstname: "Piyush",
// 	// 	lastname: "jha",
// 	// }

// 	// fmt.Println(s)
// 	// updateLastName(&s, "Jha")
// 	// fmt.Println(s)

// }

// func updateLastName(s *student, newLastName string){
// 	s.lastname = newLastName
// }

// func increment( x *int){
// 	*x++
// }

func main(){
	s := student{
		firstname: "piyush",
		lastname: "jha",
	}

	previousLastName, err := updateLastName(&s, "")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(previousLastName)

}

func updateLastName(s *student, newLastName string)(*string, error){
	if newLastName == ""{
		return nil, errors.New("empty new last name")
	}
	previous := s.lastname
	s.lastname = newLastName
	return &previous, nil
}