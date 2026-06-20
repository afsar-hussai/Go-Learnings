package main

import (
	"fmt"
)

type Employee struct {
	name   string
	id     int
	salary float32
}

// type Customer struct {
// 	requirement string
// 	salary      int
// }

func (e *Employee) isEligible(amt float32) bool {
	if e.salary < amt {
		e.salary = amt
		return true
	}
	return false

}

func main() {
	fmt.Println("Program Starts here ........")

	emp1 := Employee{
		name:   "ashu",
		id:     234,
		salary: 24500.23,
	}
	fmt.Printf("Orginal salary is: %.2f\n", emp1.salary)
	amount := float32(30500.45)
	eligible := emp1.isEligible(amount)
	fmt.Printf("is %.2f greater? %t\n", amount, eligible)
	fmt.Printf("new salary is %.2f", emp1.salary)

	// Wrong use
	// cust1 := Customer{requirement: "Something", salary: 24345}

	// fmt.Printf("Customer salary is: %d\nisEligible: %t", cust1.salary, cust1.isEligible())

}
