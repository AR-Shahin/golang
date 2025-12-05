package main

import (
	"fmt"
)

func print(data any) {
	fmt.Println(data)
}

func sum(a, b float64) float64 {
	return a + b
}

func intSeq() func() int {
    i := 0
    return func() int {
        i++
        return i
    }
}


type Person struct {
	name string
	age int
	skills []Skill 
}
type Skill struct {
	name string
	level int
}

func (s *Skill) change(){
	fmt.Println("change skill:", s.name)
}
func main() {


	s := Skill{name: "Go", level: 5}
	s.change()
}