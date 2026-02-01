package main

import "fmt"

func printValue(value any) {
	fmt.Println(value)
}

func checkType(value interface{}){
	switch value := value.(type){
	case int:
		fmt.Println("type is an int:", value)
	case string:
		fmt.Println("type is an string:", value)
	case float64:
		fmt.Println("type is an float64:", value)
	default:
		fmt.Println("unknown type")
	}
}

func main() {
	mixedSlice := []interface{}{43, "hello world", "Piyush Jha", 45.684584, false, true}

	for _, value := range mixedSlice {
		printValue(value)
	}

	//type assertion

	var emptyInterface any
	emptyInterface = "hello world"

	if str, ok := emptyInterface.(string); ok {
		fmt.Println(str)
	}

	//type switch

	checkType(43)
	checkType("Piyush Jha")
	checkType(true)

	//nil value

	var a * int
	var i interface{}

	fmt.Println(a == nil)
	fmt.Println(i == nil)

	i = a

	fmt.Println( i == nil)
}