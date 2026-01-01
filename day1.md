---
title: Welcome To Go Course
author: Sujit Balasubramanian
---

Who I am
---

Hai Folks, I'm Sujit `Founding Software Engineer` @ Green Collar Agritech Solutions (greencollar.ai)

I love ❤️ building software!

# Handles
- Github: /sujitbalasubramanian
- LinkedIn: /sujitbalasubramanian
- Twitter: /SujitRBala

<!-- end_slide -->

Why Go
---

* `simple` - no oops and classes, simple as c.
* `high performance` - light-weight GC & can compile machine code.
* `strong concurrency` - built-in goroutines and channels support.
* `batteries included` - go comes with lots of useful libs built in.
* `industry usage` - used in infra tools, cli tools and backends.

<!-- end_slide -->

What We Going To Learn
---

- Day 1: Fundamentals
- Day 2: Concurrency and Http

<!-- end_slide -->

Best Resources To Learn Go
---

Initially
- Tour of Go
- Go by examples

Then 
- building a cli tool or api

<!-- end_slide -->

Let's Get Your Hands Dirty
---

Let's Install Go:

```sh
# Windows Users
winget --version
winget install GoLang.Go

# Ubuntu/Debian Users
sudo apt install golang-go

# Arch Users
sudo pacman -S go
```

Folks Don't want to install: https://go.dev/play

<!-- end_slide -->

Let's Print Hello World
---

Create hello.go

```go
package main

import "fmt"

func main() {
  fmt.Println("Hello 😀")
}
```

To execute run `go run hello.go` in cli.

No ; unicode support, look how beautiful it is.

<!-- end_slide -->

Packages
---

Every Go program is made up of packages. Program start running in package `main`.

```go
package main

import (
  "fmt"
  "math/rand"
)

func main() {
  fmt.Println("Guess:", rand.Intn(10))
}
```

This program is using the packages with import paths "fmt" and "math/rand".

By convention, the package name is the same as the last element of the import path. For instance, the "math/rand" package comprises files that begin with the statement package rand.

<!-- end_slide -->

Variables & Basic Types
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
// declaration
var name string
// initialization
name = "sujit"

// declaration & initialization
var age int = 21
var age = 21

// short variable declaration
name, age := "sujit", 21

// const
const s string = "i'm const"

// const are no type until it's given one
const n = 100

func main() {
	fmt.Println(n)
	fmt.Println(math.Sin(n))
}
```

<!-- column: 1 -->
```go
// data types
bool

string

int  int8  int16  int32  int64

uint uint8 uint16 uint32 uint64 uintptr

byte // normal char (uint8)

rune // Unicode char (int32)

float32 float64

complex64 complex128
```
<!-- reset_layout -->

<!-- end_slide -->

Type Inference, asseting and casting
---

```go
package main

import "fmt"

func main() {
  a := 42.0
  fmt.Printf("v is of type %T\n", a)
  
  b := int32(a)
  fmt.Printf("v is of type %T\n", b)
  
  var i interface{} = "hello"
  s, ok := i.(string)
  fmt.Println(s, ok) // Output: hello true

  f, ok := i.(float64)
  fmt.Println(f, ok) // Output: 0 false
  
  f := i.(float64) // will panic
}
```

<!-- end_slide -->

Control Flow - If else
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
// classical if
i := 9
if i > 0 && i < 10  {

}

// short if
if i:= 9; i < 10 {

} else {

}
```

<!-- column: 1 -->
```go
// if else ladder

a,b,c := 1,2,3

if a > b && a > c {

} else if b > c {

} else {

}
```

<!-- reset_layout -->

<!-- end_slide -->

Control Flow - Switch
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
switch os := runtime.GOOS; os {
  case "darwin":
    fmt.Println("macOS.")
  case "linux":
    fmt.Println("Linux.")
  default:
    // openbsd, windows...
    fmt.Printf("%s.\n", os)
}

t := time.Now()
switch {
  case t.Hour() < 12:
    fmt.Println("Good morning!")
  case t.Hour() < 17:
    fmt.Println("Good afternoon.")
  default:
    fmt.Println("Good evening.")
}
```

<!-- column: 1 -->
```go
func whatAmI(i interface{}) {
  switch t := i.(type) {
  case bool:
      fmt.Println("I'm a bool")
  case int:
      fmt.Println("I'm an int")
  default:
      fmt.Printf("Don't know type %T\n", t)
  }
}

func main() {
  whatAmI(true)
  whatAmI(1)
}
```

<!-- reset_layout -->

<!-- end_slide -->

Loops
---
types of loops in go `for` and that's it. `while` is not there in go?

Yeah, `for` is `while` in Go

```go
// classic for loop
for i := 0; i <= 5; i++ {
  fmt.Println(i)
}

// classic while loop
for i != 5 {
  if i%2 == 0 {
    continue
  }
  i--
}

// infinite loop
for {
  break
}
```

<!-- end_slide -->

Let's Practice
---

Build a guess game
```sh
guess (1-10) >> 1
Wrong guess try again!
guess (1-10) >> 9
Hurray, You found the number!
```

self-learning: how to get input in go?

<!-- end_slide -->

Functions
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
// classic function examples
func add(a int, b int) int {
  return a + b
}
fmt.Println(add(10, 20))

// multi return function
func swap(x, y string) (string, string) {
	return y, x
}
a, b := swap("hello", "world")
fmt.Println(a, b)

// named returns
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}
fmt.Println(split(17))
```

<!-- column: 1 -->
```go
// recursive function
func factorial(n int) int {
    if n == 0 {
        return 1
    }
    return n * factorial(n-1)
}
fmt.Println(factorial(5))

// anonymous function
func main() {
  greet := func(name string) {
      fmt.Printf("Hello, %s!\n", name)
  }
  greet("Alice")
}
```

<!-- reset_layout -->

<!-- end_slide -->

Functions - continued
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import "fmt"

func counter() func() int {
    count := 0 // The variable 'count' is enclosed by the returned function
    return func() int {
        count++
        return count
    }
}

func main() {
  c1 := counter()
  fmt.Println(c1()) // Output: 1
  fmt.Println(c1()) // Output: 2

  c2 := counter()
  fmt.Println(c2()) // Output: 1 (c2 has its own 'count' variable)
}
```

<!-- column: 1 -->
```go
package main

import "fmt"

func sum(nums ...int) int {
    total := 0
    for _, num := range nums {
        total += num
    }
    return total
}

func main() {
  nums := []int{1,2,3}
  fmt.Println(sum(nums...))
}
```

<!-- reset_layout -->

<!-- end_slide -->

Strings and Runes
---

Note: strings are immutable in go
```go
package main

import "fmt"

func main() {
	s := "Hello, 世界"
	fmt.Println("Bytes:", len(s)) // Output: Bytes: 13

	fmt.Print("Bytes in hex: ")
	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i])
	}
	fmt.Println()

	fmt.Println("Runes:")
	for idx, rv := range s {
		fmt.Printf("Rune: %c, Index: %d, Unicode: %#U\n", rv, idx, rv)
	}
}
```

<!-- end_slide -->

Let's Practice
---

Build a sprintf function and write a test case using Go's testing library.

self-learning: how to create a new string with buffer in go?

<!-- end_slide -->

Array
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import "fmt"

func main() {
    var a [5]int
    fmt.Println(a)
    
    a[4] = 100
    fmt.Println(a)
    fmt.Println("idx 4:", a[4])
    fmt.Println("len:", len(a))

    b := [5]int{1, 2, 3, 4, 5}
    fmt.Println("dcl:", b)

    b = [...]int{1, 2, 3, 4, 5}
    fmt.Println("dcl:", b)

    b = [...]int{100, 3: 400, 500}
    fmt.Println("idx:", b)
}
```

<!-- column: 1 -->
```go
package main

import "fmt"

func main() {
    var twoD [2][3]int
    for i := range 2 {
        for j := range 3 {
            twoD[i][j] = i + j
        }
    }
    fmt.Println("2d: ", twoD)

    twoD = [2][3]int{
        {1, 2, 3},
        {1, 2, 3},
    }
    fmt.Println("2d: ", twoD)
}
```

<!-- reset_layout -->

<!-- end_slide -->

Slices
---

Unlike arrays, slices are typed only by the elements they contain (not the number of elements). An uninitialized slice equals to nil and has length 0.

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import (
    "fmt"
    "slices"
)

func main() {
    var s []string
    fmt.Println(s, s == nil, len(s) == 0)

    s = make([]string, 3)
    fmt.Println(s, len(s), cap(s))

    s[0], s[1], s[2] = "a", "b", "c"
    fmt.Println(s, s[2])
    fmt.Println("len:", len(s))
    
    s = append(s, "d", "e")
    fmt.Println("apd:", s)
    
    c := make([]string, len(s))
    copy(c, s)
```

<!-- column: 1 -->
```go
    fmt.Println("cpy:", c)
    
    // l = s[:5] or l = s[2:]
    l := s[2:5]
    fmt.Println("sl1:", l)

    t := []string{"g", "h", "i"}
    t2 := []string{"g", "h", "i"}
    if slices.Equal(t, t2) {
        fmt.Println("t == t2")
    }

    twoD := make([][]int, 3)
    for i := range 3 {
        innerLen := i + 1
        twoD[i] = make([]int, innerLen)
        for j := range innerLen {
            twoD[i][j] = i + j
        }
    }
    fmt.Println("2d: ", twoD)
}
```

<!-- reset_layout -->

<!-- end_slide -->

Let's Practice
---

Build a function that takes a slice of integers and returns:
- the sum
- the average
- the minimum and maximum values

```go
func stats(nums []int) (sum, min, max int, avg float64)
```

Bonus: Handle empty slice edge case gracefully.

<!-- end_slide -->

Maps
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import (
    "fmt"
    "maps"
)

func main() {
    m := make(map[string]int)

    m["k1"] = 7
    m["k2"] = 13

    fmt.Println("map:", m)

    v1 := m["k1"]
    fmt.Println("v1:", v1)

    fmt.Println("len:", len(m))
```

<!-- column: 1 -->
```go
    delete(m, "k2")
    fmt.Println("map:", m)
    
    clear(m)
    fmt.Println("map:", m)

    _, prs := m["k2"]
    fmt.Println("prs:", prs)

    n := map[string]int{"foo": 1, "bar": 2}
    fmt.Println("map:", n)

    n2 := map[string]int{"foo": 1, "bar": 2}
    if maps.Equal(n, n2) {
        fmt.Println("n == n2")
    }
}
```

<!-- reset_layout -->

<!-- end_slide -->

Let's Practice
---

Build a word frequency counter:
- Input: a string of text
- Output: a map with words as keys and their counts as values

```go
func wordCount(text string) map[string]int

// Example:
// wordCount("hello world hello") => {"hello": 2, "world": 1}
```

Hint: Use `strings.Fields()` to split text into words.

<!-- end_slide -->

String Functions
---

```go
package main

import (
    "fmt"
    s "strings"
)

func main() {
    var p = fmt.Println
    p("Contains:  ", s.Contains("test", "es"))
    p("Count:     ", s.Count("test", "t"))
    p("HasPrefix: ", s.HasPrefix("test", "te"))
    p("HasSuffix: ", s.HasSuffix("test", "st"))
    p("Index:     ", s.Index("test", "e"))
    p("Join:      ", s.Join([]string{"a", "b"}, "-"))
    p("Repeat:    ", s.Repeat("a", 5))
    p("Replace:   ", s.Replace("foo", "o", "0", -1))
    p("Replace:   ", s.Replace("foo", "o", "0", 1))
    p("Split:     ", s.Split("a-b-c-d-e", "-"))
    p("ToLower:   ", s.ToLower("TEST"))
    p("ToUpper:   ", s.ToUpper("test"))
}
```

<!-- end_slide -->

Pointers
---

```go
package main

import "fmt"

func zeroval(ival int) {
    ival = 0
}

func zeroptr(iptr *int) {
    *iptr = 0
}

func main() {
    i := 1
    fmt.Println("initial:", i)

    zeroval(i)
    fmt.Println("zeroval:", i)

    zeroptr(&i)
    fmt.Println("zeroptr:", i)

    fmt.Println("pointer:", &i)
}
```

<!-- end_slide -->

Let's Practice
---

Build a function that swaps two integers using pointers:

```go
func swap(a, b *int)

// Usage:
func main() {
    x, y := 10, 20
    swap(&x, &y)
    fmt.Println(x, y) // Output: 20 10
}
```

<!-- end_slide -->

Range Overs Built-in Types
---

```go
package main

import "fmt"

func main() {

    nums := []int{2, 3, 4}
    
    for idx, num := range nums {
      fmt.Println(idx, num)
    }

    kvs := map[string]string{"a": "apple", "b": "banana"}
    for k, v := range kvs {
        fmt.Printf("%s -> %s\n", k, v)
    }

    for k := range kvs {
        fmt.Println("key:", k)
    }

    for i, c := range "go" {
        fmt.Println(i, c)
    }
}
```

<!-- end_slide -->

Errors
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import (
	"fmt"
	"math"
	"errors"
)

func f(arg int) (int, error) {
    if arg == 42 {
        return -1, errors.New("can't work with 42")
    }
    return arg + 3, nil
}

func main() {
  for _, i := range []int{7, 42} {
    if r, e := f(i); e != nil {
        fmt.Println("f failed:", e)
    } else {
        fmt.Println("f worked:", r)
    }
  }
}
```

<!-- column: 1 -->
```go
// custom errors
type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string {
	return fmt.Sprintf("cannot sqrt negative number: %v", float64(e))
}

func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, ErrNegativeSqrt(x)
	}
	return math.Sqrt(x), nil
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(Sqrt(-2))
}
```

<!-- reset_layout -->

<!-- end_slide -->

Struct and Struct Methods
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package person

import "fmt"

type Person struct {
    Name    string // Public field (uppercase)
    Age     int    // Public field (uppercase)
    ssn     string // Private field (lowercase), only accessible within the 'person' package
}

func NewPerson(name string, age int, socialSecurity string) *Person {
    return &Person{
        Name: name,
        Age:  age,
        ssn:  socialSecurity,
    }
}

func (p *Person) PrintSSN() {
    // Accessible within the same package
    fmt.Printf("SSN: %s\n", p.ssn) 
}
```

<!-- column: 1 -->
```go
package main

import (
    "fmt"
    "lgo/person"
)

func main() {
    p := person.NewPerson("John Doe", 30, "123-45-678")

    fmt.Println(p.Name)
    // Compile error: ssn is private/unexported
    // fmt.Println(p.ssn) 

    p.PrintSSN()
}
```

<!-- reset_layout -->

<!-- end_slide -->

Interfaces
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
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

func (r rect) area() float64 {
    return r.width * r.height
}
```

<!-- column: 1 -->
```go
func (c circle) area() float64 {
    return math.Pi * c.radius * c.radius
}

func measure(g geometry) {
    fmt.Println(g.area())
}

func detectCircle(g geometry) {
    if _, ok := g.(circle); ok {
        fmt.Println("it's circle")
    }
}

func main() {
    r := rect{width: 3, height: 4}
    measure(r)
    detectCircle(r)
    
    c := circle{radius: 5}
    measure(c)
    detectCircle(c)
}
```

<!-- reset_layout -->

<!-- end_slide -->

Let's Practice
---

Create a `Shape` interface with `area()` and `perimeter()` methods.
Implement it for `Rectangle`, `Circle`, and `Triangle`.

```go
type Shape interface {
    area() float64
    perimeter() float64
}

func printShapeInfo(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.area(), s.perimeter())
}
```

<!-- end_slide -->

Generics
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import "fmt"

// Generic constraint
type Number interface {
    int | int64 | float64
}

// Generics function
func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}

// Generic struct
type Stack[T any] struct {
    items []T
}

```

<!-- column: 1 -->
```go
func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func main() {
    // Using generic function
    nums := []int{1, 2, 3}
    fmt.Println(Sum(nums)) // 6

    // Using generic struct
    stack := Stack[string]{}
    stack.Push("hello")
    stack.Push("world")
    fmt.Println(stack.Pop()) // world true
}
```

<!-- reset_layout -->

<!-- end_slide -->

Enums
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

```go
package main

import "fmt"

type ServerState int

const (
    StateIdle ServerState = iota
    StateConnected
    StateError
    StateRetrying
)

var stateName = map[ServerState]string{
    StateIdle:      "idle",
    StateConnected: "connected",
    StateError:     "error",
    StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
    return stateName[ss]
}
```

<!-- column: 1 -->
```go
func transition(s ServerState) ServerState {
    switch s {
    case StateIdle:
        return StateConnected
    case StateConnected, StateRetrying:
        return StateIdle
    case StateError:
        return StateError
    default:
        panic(fmt.Errorf("unknown state: %s", s))
    }
}

func main() {
    ns := transition(StateIdle)
    fmt.Println(ns)
}

// string enums
type EventName string

const (
    NEW_USER       EventName = "NEW_USER"
    DIRECT_MESSAGE EventName = "DIRECT_MESSAGE"
    DISCONNECT     EventName = "DISCONNECT"
)
```

<!-- reset_layout -->

<!-- end_slide -->

Command Line Arguments
---

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    argsWithProg := os.Args
    argsWithoutProg := os.Args[1:]

    arg := os.Args[3]

    fmt.Println(argsWithProg)
    fmt.Println(argsWithoutProg)
    fmt.Println(arg)
}
```

<!-- end_slide -->

Panic - Defer - Recover
---

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->
```go
package main

import "fmt"

func main() {
    // defer executes in LIFO order
    defer fmt.Println("1st defer")
    defer fmt.Println("2nd defer")
    
    fmt.Println("main function")
    // Output:
    // main function
    // 2nd defer
    // 1st defer
}
```

```go
// Common use: cleanup resources
func readFile() {
    f, _ := os.Open("file.txt")
    defer f.Close() // Ensures file is closed
    
    // Read file...
}
```

<!-- column: 1 -->
```go
func mayPanic() {
    panic("something went wrong!")
}

func safeCall() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from:", r)
        }
    }()
    
    mayPanic()
    fmt.Println("This won't execute")
}

func main() {
    safeCall()
    fmt.Println("Program continues...")
    // Output:
    // Recovered from: something went wrong!
    // Program continues...
}
```

<!-- reset_layout -->

<!-- end_slide -->

Let's Practice
---

Create a simple calculator that:
1. Takes command line arguments: `./calc 10 + 5`
2. Supports: +, -, *, /
3. Uses `panic` for division by zero
4. Uses `recover` to handle the panic gracefully

```sh
./calc 10 + 5
Result: 15

./calc 10 / 0
Error: division by zero
```

<!-- end_slide -->

Summary of Assignments
---

1. Guess Game (using input)
2. Sprintf function with testing
3. Slice statistics (sum, avg, min, max)
4. Word frequency counter
5. Pointer swap function
6. Shape interface implementation
7. CLI Calculator with error handling

See you in Day 2: Concurrency and HTTP!

<!-- end_slide -->

<!-- jump_to_middle -->

Thank you for attending Day 1!
---
