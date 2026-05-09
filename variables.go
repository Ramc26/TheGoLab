package main

import (
	"fmt"
	"strings"
)

func variables() {
	fmt.Println(strings.Repeat("=", 10) + "Variables" + strings.Repeat("=", 10))

	var name string = "Ram"  // string variable
	var age int = 27         // int variable
	var height float64 = 1.8 // float64 variable
	weight := 78             // int variable: short hand declaration

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)

	BMI := float64(weight) / (height * height) // Data type conversion from int to float64 : float64(int variable) gives float64 value
	fmt.Println("BMI:", BMI)

	if age > 18 && BMI > 25 {
		fmt.Printf("%s is an adult and has a BMI of %f", name, BMI)
	} else {
		fmt.Printf("%s is not an adult and has a BMI of %f", name, BMI)
	}

	var isStudent bool = true // boolean variable : true or false

	if isStudent {
		fmt.Printf("%s is a student\n", name)
	} else {
		fmt.Printf("%s is not a student\n", name)
	}

	fmt.Println(len(name)) // length of the string but in bytes as Go uses UTF-8 encoding

}
