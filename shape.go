package main

import (
	"fmt"
	"math"
)

type geometry interface {
	area() float64
}

type rect struct {
	width, height float64
}
type circle struct {
	radius float64
}

type square struct {
	side float64
}

func (s square) area() float64 {
	return s.side * s.side
}

func (r rect) area() float64 {
	return r.width * r.height
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func isNotBoxy(g geometry) bool {
	if _, ok := g.(circle); ok {
		return true
	}

	return false
}

func measure(g geometry) {
	fmt.Println(g.area())
}
func main() {
	s := square{side: 10}
	measure(s)
	if isNotBoxy(s) {
		fmt.Println("not boxy")
	} else {
		fmt.Println("s boxy")
	}

	r := rect{width: 3, height: 4}
	measure(r)
	if isNotBoxy(r) {
		fmt.Println("not boxy")
	} else {
		fmt.Println("r boxy")
	}

	c := circle{radius: 5}
	measure(c)
	if isNotBoxy(c) {
		fmt.Println("c not boxy")
	}
}
