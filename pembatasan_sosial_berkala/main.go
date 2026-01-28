package main

import (
	"fmt"
	"sort"
)

func main() {
	var n int
	fmt.Print("Input the number of families: ")
	fmt.Scan(&n)

	fmt.Print("Input the number of members in the family\n(separated by a space): ")
	
	families := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&families[i])
	}

	if len(families) != n {
		fmt.Println("Input must be equal with count of family")
		return
	}

	minBuses := calculateMinBuses(families)
	fmt.Printf("Minimum bus required is: %d\n", minBuses)
}

func calculateMinBuses(families []int) int {
	sort.Sort(sort.Reverse(sort.IntSlice(families)))

	buses := 0
	used := make([]bool, len(families))

	for i := 0; i < len(families); i++ {
		if used[i] {
			continue
		}
		buses++
		used[i] = true
		remainingCapacity := 4 - families[i]
		for j := i + 1; j < len(families); j++ {
			if !used[j] && families[j] <= remainingCapacity {
				used[j] = true
				break 
			}
		}
	}

	return buses
}