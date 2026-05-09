package main

import (
	"fmt"
	"strings"
)

func AskForWeightAndHeight() (int, float64) {
	var weight int
	var height float64

	fmt.Println("Enter your weight:")
	fmt.Scanln(&weight)

	fmt.Println("Enter your height:")
	fmt.Scanln(&height)

	return weight, height
}

// Calculate the BMI
func CalculateBMI(weight int, height float64) float64 {
	return float64(weight) / (height * height)
}

// Print the BMI
func PrintBMI(BMI float64) {
	fmt.Println("Your BMI is:", BMI)
}

// Entry point for the functions
func functions() {
	fmt.Println(strings.Repeat("=", 10) + "Functions" + strings.Repeat("=", 10))
	weight, height := AskForWeightAndHeight()
	BMI := CalculateBMI(weight, height)
	PrintBMI(BMI)
}
