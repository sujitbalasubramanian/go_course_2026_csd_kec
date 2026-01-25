package main

import (
	"fmt"
	"gcls/student"
)

func main() {
	s, err := student.New("Sujit", "21ADR053", 7, "1234567890")

	if err != nil {
		fmt.Println(err)
		panic("Student Creation Failed")
	}

	fmt.Println(s.Name)

	s.Disp()
	err = s.UpdatePhone("9789697088")
	if err != nil {
		fmt.Println(err)
		panic("Student Update Failed")
	}
	fmt.Println()
	s.Disp()

	//
	// fmt.Println(s.Name)
	// // fmt.Println(s.phone)
	//
}
