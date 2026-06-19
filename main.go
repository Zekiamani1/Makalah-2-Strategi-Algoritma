package main

import "fmt"

func main() {
	fmt.Println("DLP solver")

	var modulus int64
	fmt.Print("modulus: ")
	if _, err := fmt.Scan(&modulus); err != nil {
		fmt.Println("Invalid input")
		return
	}
	if modulus <= 1 {
		fmt.Println("modulus must be greater than 1")
		return
	}

	var target int64
	fmt.Print("target: ")
	if _, err := fmt.Scan(&target); err != nil {
		fmt.Println("Invalid input")
		return
	}
	if gcd(target, modulus) != 1 {
		fmt.Println("target is not a unit modulo modulus")
		return
	}

	var generatorCount int
	fmt.Print("number of generators: ")
	if _, err := fmt.Scan(&generatorCount); err != nil {
		fmt.Println("Invalid input")
		return
	}
	if generatorCount <= 0 {
		fmt.Println("generator count must be positive")
		return
	}

	generators := make([]int64, generatorCount)
	for i := 0; i < generatorCount; i++ {
		fmt.Printf("generator %d: ", i+1)
		if _, err := fmt.Scan(&generators[i]); err != nil {
			fmt.Println("Invalid input")
			return
		}
		if gcd(generators[i], modulus) != 1 {
			fmt.Printf("generator %d is not a unit modulo modulus\n", i+1)
			return
		}
	}

	result, found := solveDLP(target, generators, modulus)
	if !found {
		fmt.Println("solution not found")
		return
	}

	fmt.Println("solution found")
	fmt.Print("exponents: ")
	for i, exponent := range result.exponents {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("x%d=%d", i+1, exponent)
	}
	fmt.Println()
	fmt.Println("path:")
	current := int64(1)
	fmt.Printf("start: %d\n", current)
	for i, step := range result.path {
		fmt.Printf("%d. multiply by %d -> %d\n", i+1, generators[step.generatorIndex], step.value)
	}
}
