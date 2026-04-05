package main

import "fmt"


type Car struct {
	make string
	year uint16
	used bool
	
}

func main() {
	car1 := Car{make: "Toyota", year: 1989, used: true}
	car2 := Car{make: "Volkswagen", year: 2013, used: false}
	
	fmt.Println(car1)
	fmt.Println(car2)
    fmt.Println(car1.make)
	fmt.Println(car2.used)
}
