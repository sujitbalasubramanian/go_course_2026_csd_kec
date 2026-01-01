package main

import (
	"fmt"
	"strconv"
)

// Sprintf()
// supports %x for string, %i for integer, %f for float and %% for printing %
func Sprintf(baseStr string, args ...interface{}) string {
	var out []byte
	currArgIdx := 0

	for i := 0; i < len(baseStr); i++ {
		currChar := baseStr[i]
		if currChar == '%' {
			if len(baseStr) < i+1 {
				panic("% in the end please fix")
			}
			switch nextChar := baseStr[i+1]; nextChar {
			case 'x':
				if currArgIdx > len(args) {
					panic("out of bound")
				}
				if s, ok := args[currArgIdx].(string); ok {
					out = append(out, s...)
				}
				currArgIdx++
				i++
			case 'i':
				if currArgIdx > len(args) {
					panic("out of bound")
				}
				if i, ok := args[currArgIdx].(int); ok {
					out = append(out, strconv.Itoa(i)...)
				}
				currArgIdx++
				i++
			case 'f':
			case '%':
			default:
				panic("unsupported formatter")
			}
		} else {
			out = append(out, currChar)
		}
	}

	return string(out)
}

func main() {
	name, age := "sujit", 21
	out := Sprintf("hai %x you age is %i", name, age)
	fmt.Println(out)
}
