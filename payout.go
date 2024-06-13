package sprint


func Payout(amount int, denominations []int) (payout []int) {
	for i := len(denominations) - 1; i >= 0; i-- {
		for amount >= denominations[i] {
			payout = append(payout, denominations[i])
			amount -= denominations[i]
		}
	}
	if amount != 0 {
		return []int{} // If amount is not zero, return an empty array
	}
	return
}
