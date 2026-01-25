package main

import (
	"strconv"
)

// Sprintf()
// supports %x for string,
// %i for integer,
// %f for float and
// %% for printing %
func Sprintf(basestr string, args ...any) string {
	var out []byte
	currentArgIdx := 0

	for i := 0; i < len(basestr); i++ {
		currentChar := basestr[i]
		if currentChar == '%' {
			if i+1 >= len(basestr) {
				panic("% in the end")
			}
			if len(args) < currentArgIdx {
				panic("error: argument not give for %i")
			}
			nextChar := basestr[i+1]
			switch nextChar {
			case 'i':
				if currentArg, ok := args[currentArgIdx].(int); ok {
					str := strconv.Itoa(currentArg)
					out = append(out, str...)
				} else {
					panic("you give some other type, give int")
				}
				currentArgIdx++
			case 'f':
				if currentArg, ok := args[currentArgIdx].(float64); ok {
					str := strconv.FormatFloat(currentArg, 'f', 6, 64)
					out = append(out, str...)
				} else {
					panic("you give some other type, give float")
				}
				currentArgIdx++
			case 's':
				if currentArg, ok := args[currentArgIdx].(string); ok {
					out = append(out, currentArg...)
				} else {
					panic("you give some other type, give string")
				}
				currentArgIdx++
			case '%':
				out = append(out, currentChar)
			default:
				out = append(out, currentChar, nextChar)
			}
			i++
		} else {
			out = append(out, currentChar)
		}
	}

	return string(out)
}

// func main() {
// 	name, age, mark := "sujit", 21, 50.0
//
// 	out := Sprintf("hai %s you age is %i mark is %f %%", name, age, mark)
// 	fmt.Println(out)
// }
