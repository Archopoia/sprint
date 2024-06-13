package sprint

func Payout(amount int, denominations []int) (payout []int) {
	// Sort the denominations in descending order manually
	for i := 0; i < len(denominations); i++ {
		for j := i + 1; j < len(denominations); j++ {
			if denominations[i] < denominations[j] {
				denominations[i], denominations[j] = denominations[j], denominations[i]
			}
		}
	}

	// Iterate through sorted denominations
	for _, denomination := range denominations {
		// While the amount is greater than or equal to the denomination
		for amount >= denomination {
			payout = append(payout, denomination) // Add the denomination to the payout
			amount -= denomination                // Subtract the denomination from the amount
		}
	}

	// If the amount is not zero, return an empty array (payout is not possible)
	if amount != 0 {
		return []int{}
	}

	return
}
