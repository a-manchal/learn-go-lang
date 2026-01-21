package main

import (
	"fmt"
)

func main() {
	i, j := 42, 2701

	p := &i         // point to i
	fmt.Println("Value of i = ",i) //prints the value of i
	fmt.Println("Value of *p = ",*p) // prints the value of i. P points to address of i. *p is the value of i
	fmt.Println("Value of p = ",p) // prints the address of i
	
	*p = 21         // set i through the pointer
	fmt.Println("We updated the value at the address stored in p. So the address doesn't change. Just the value of i & *p should change")
	fmt.Println("Value of i = ",i)
	fmt.Println("Value of *p = ",*p)
	fmt.Println("Value of p = ",p)

	p = &j         // point to j
	fmt.Println("p is now pointing to the address of j")
	fmt.Println("Value of j = ",j)
	fmt.Println("Value of *p = ",*p)
	fmt.Println("This should change from previous value.p = ",p)

	*p = *p / 37   // divide j through the pointer
	fmt.Println("We updated the value at the address stored in p. So the address doesn't change. Just the value of j & *p should change")
	fmt.Println("Value of j = ",j)
	fmt.Println("Value of *p = ",*p)
	fmt.Println("Value of p = ",p)
}
