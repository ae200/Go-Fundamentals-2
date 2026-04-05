package main 

import (
	"fmt"
	
)

type Student struct {
	id uint16
	name string
}

type Classroom struct {
	id uint16
	capacity uint8
	subject string
	studentList []Student
}

func main() {
	c1 := Classroom{
		id:       23, 
		capacity: 120, 
		subject:  "Biology", 
		studentList: []Student{
			{
				id: 10,
                name: "Mikel",
			},
			{
				id: 12,
                name: "Dolar",
			},
		},
	}

	c2 := new(Classroom)
	c2.id =   50 
	c2.capacity = 200 
	c2.subject =  "Chemistry" 
	c2.studentList = []Student{
		{
			id: 16,
            name: "Florence",
		},
		{
			id: 22,
            name: "Dolly",
		},
	}
	fmt.Println(c1)
	fmt.Println(c2)

}