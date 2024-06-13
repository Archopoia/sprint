package sprint


func Payout(amount int, denominations []int) (payout []int) {
	for i := 0; i < len(denominations); i++ {
		for amount >= denominations[i] {
			payout = append(payout, denominations[i])
			amount -= denominations[i]
		}
	}
	return
}
