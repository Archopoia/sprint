package sprint

func Payout(amount int, denominations []int) (payout []int) {
	// Loop through the denominations in a custom sorted order (descending)
	for i := len(denominations) - 1; i >= 0; i-- {
		// Set current denomination
		denomination := denominations[i]
		// While the amount is greater than or equal to the denomination
		for amount >= denomination {
			payout = append(payout, denomination) // Add the denomination to the payout
			amount -= denomination                 // Subtract the denomination from the amount
		}
	}

	// If the amount is not zero, return an empty array (payout is not possible).
	if amount != 0 {
		return []int{}
	}

	return
}
