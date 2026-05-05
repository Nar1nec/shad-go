//go:build !solution

package hotelbusiness

import "sort"

type Guest struct {
	CheckInDate  int
	CheckOutDate int
}

type Load struct {
	StartDate  int
	GuestCount int
}

func ComputeLoad(guests []Guest) []Load {
	deltaMap := make(map[int]int)

	for _, guest := range guests {
		deltaMap[guest.CheckInDate]++
		deltaMap[guest.CheckOutDate]--
	}

	keys := make([]int, 0, len(deltaMap))

	for k := range deltaMap {
		keys = append(keys, k)
	}

	sort.Ints(keys)

	var result []Load
	currentLoad := 0
	for _, day := range keys {
		currentLoad += deltaMap[day]
		if (len(result) == 0) || (currentLoad != result[len(result) - 1].GuestCount) {
			result = append(result, Load{day, currentLoad})
		}
	}
	return result
}
