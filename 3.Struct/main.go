package main

import (
	"fmt"
	"strconv"
)

// This "Car" struct is a typed collection of three fields, each with a different type
type Car struct {
    make string
    year uint16
    used bool
}

func (c Car) describe() string {
	used := ""

	if c.used {
		used = "a used car"
	} else {
		used = "a new car"
	}

	return "This " + strconv.Itoa(int(c.year)) + " " + c.make + " is " + used

}

func main() {
	car1 := Car{make: "Toyota", year: 1989, used: true}
	car2 := Car{make: "Volkswagen", year: 2013, used: false}

	fmt.Println(car1.describe())
	fmt.Println(car1.year)
    fmt.Println(car2.describe())
	fmt.Println(car2.make)
}