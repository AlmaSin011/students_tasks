package main

import "fmt"

func main() {
    s := []int{1, 2, 3}

    t := s

    t[0] = 100

    fmt.Println(s)
    fmt.Println(t)
}

package main

import "fmt"

func main() {
    s := []int{1, 2, 3}

    fmt.Println(len(s), cap(s))

    s = append(s, 4)

    fmt.Println(len(s), cap(s))
}

package main

import "fmt"

func main() {
    a := make([]int, 2, 4)

    a[0] = 1
    a[1] = 2

    b := append(a, 3)

    b[0] = 100

    fmt.Println(a)
    fmt.Println(b)
}

package main

import "fmt"

func change(s []int) {
    s[0] = 999
}

func main() {
    s := []int{1, 2, 3}

    change(s)

    fmt.Println(s)
}


package main

import "fmt"

func change(s []int) {
    s = append(s, 4)
}

func main() {
    s := []int{1, 2, 3}

    change(s)

    fmt.Println(s)
}

package main

import "fmt"

func change(s []int) {
    s = append(s, 4)
    s[0] = 999
}

func main() {
    s := make([]int, 3, 10)

    s[0] = 1
    s[1] = 2
    s[2] = 3

    change(s)

    fmt.Println(s)
}

package main

import "fmt"

func main() {
    s := []int{1, 2, 3, 4, 5}

    a := s[:2]
    b := s[1:4]

    b[0] = 100

    fmt.Println(s)
    fmt.Println(a)
    fmt.Println(b)
}

package main

import "fmt"

func main() {
    s := make([]int, 3, 5)

    s[0] = 1
    s[1] = 2
    s[2] = 3

    a := s[:2]

    a = append(a, 100)

    fmt.Println(s)
    fmt.Println(a)
}

func getUsers() []User {
    users := loadMillionUsers()

    return users[:10]
}

