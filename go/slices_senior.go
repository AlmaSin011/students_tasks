package main

import "fmt"

func main() {
    s := []int{1, 2, 3, 4}

    a := s[:2]
    b := append(a, 5)

    fmt.Println(s)
    fmt.Println(a)
    fmt.Println(b)
}

package main

import "fmt"

func main() {
    s := make([]int, 3, 4)

    s[0] = 1
    s[1] = 2
    s[2] = 3

    a := append(s, 4)

    b := append(s, 5)

    fmt.Println(a)
    fmt.Println(b)
}



func removeFirst(s []int) []int {
    return s[1:]
}
Когда это безопасно?
Когда возникает memory leak (точнее, удержание памяти)?
Как избежать удержания большого массива в памяти?


package main

import "fmt"

func main() {
    s := []int{1, 2, 3}

    a := s[:2]

    a = append(a, 100)

    a = append(a, 200)

    fmt.Println(s)
    fmt.Println(a)
}

Что находится в памяти 
a := make([]int, 3, 5)

b := a[:2]

c := append(b, 10)

d := append(c, 20)
