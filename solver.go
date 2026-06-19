package main

import "math/big"

type Step struct {
	generatorIndex int
	value          int64
}

type SearchResult struct {
	exponents []int
	path      []Step
}

func multiplyModulo(left int64, right int64, modulus int64) int64 {
	product := new(big.Int).Mul(big.NewInt(left), big.NewInt(right))
	product.Mod(product, big.NewInt(modulus))
	return product.Int64()
}

func solveDLP(target int64, generators []int64, modulus int64) (SearchResult, bool) {
	exponents := make([]int, len(generators))
	path := []Step{}
	visited := map[int64]bool{}
	return dfs(target, modulus, generators, 1, exponents, path, visited)
}

func dfs(target int64, modulus int64, generators []int64, current int64, exponents []int, path []Step, visited map[int64]bool) (SearchResult, bool) {
	if current == target {
		return SearchResult{
			exponents: copyInts(exponents),
			path:      copySteps(path),
		}, true
	}
	if visited[current] {
		return SearchResult{}, false
	}
	visited[current] = true
	for i, generator := range generators {
		nextValue := multiplyModulo(current, generator, modulus)
		exponents[i]++
		path = append(path, Step{
			generatorIndex: i,
			value:          nextValue,
		})
		result, found := dfs(target, modulus, generators, nextValue, exponents, path, visited)
		if found {
			return result, true
		}
		path = path[:len(path)-1]
		exponents[i]--
	}
	return SearchResult{}, false
}

func checkSolution(target int64, generators []int64, modulus int64, exponents []int) bool {
	modulusBig := big.NewInt(modulus)
	value := big.NewInt(1)
	for i, generator := range generators {
		if exponents[i] < 0 {
			return false
		}
		powered := new(big.Int).Exp(big.NewInt(generator), big.NewInt(int64(exponents[i])), modulusBig)
		value.Mul(value, powered)
		value.Mod(value, modulusBig)
	}
	target %= modulus
	if target < 0 {
		target += modulus
	}
	return value.Int64() == target
}

func copyInts(values []int) []int {
	copied := make([]int, len(values))
	copy(copied, values)
	return copied
}

func copySteps(values []Step) []Step {
	copied := make([]Step, len(values))
	copy(copied, values)
	return copied
}

func gcd(left int64, right int64) int64 {
	if left < 0 {
		left = -left
	}
	if right < 0 {
		right = -right
	}
	for right != 0 {
		left, right = right, left%right
	}
	return left
}
