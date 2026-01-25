package main

func sway_v(a, b int) {
	t := a
	a = b
	b = t
}

func sway_r(a, b *int) {
	t := *a
	*a = *b
	*b = t
}

// func main() {
// 	a, b := 1, 2
//
// 	sway_v(a, b)
// 	fmt.Println("pass by value:", a, b)
//
// 	sway_r(&a, &b)
// 	fmt.Println("pass by reference:", a, b)
// }
