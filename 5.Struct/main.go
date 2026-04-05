package main

import "fmt"

// a Baseball struct with two fields 
type Baseball struct {
	mass int
	acceleration int
}

// a Football struct with no fields
type Football struct {

}

// a getForce method that accepts a "Baseball" type
func (b Baseball) getForce() int {
	return b.mass * b.acceleration
}

// a getForce method that accepts a "Football" type

func (f Football) getForce() int {
	return 50
}

// set up Force interface

type Force interface {
	getForce() int
}

func compareForce(a, b Force) bool {
	return a.getForce() > b.getForce()
}

func main() {
	b := Baseball{2, 20}
	f := Football{}

	// print out the output
	fmt.Println(compareForce(b, f))
}