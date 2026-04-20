package main

import (
	. "fmt"
)

func main() {

	var p, g, a_val int

	Scanf("g is %d and p is %d\n", &g, &p)
	Println("OK")

	Scanf("A is %d", &a_val)

	b_res := 1
	for i := 0; i < 15; i++ {
		b_res = (b_res * g) % p
	}

	a_res := 1
	for i := 0; i < 15; i++ {
		a_res = (a_res * a_val) % p
	}

	Printf("B is %d\n", b_res)
	Printf("A is %d\n", a_val)
	Printf("S is %d\n", a_res)

}
