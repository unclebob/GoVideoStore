package GoVideoStore

type ChildrensRental struct{}

func (rentalType ChildrensRental) determineAmount(daysRented int) float64 {
	return 1.5 + float64(max(0, daysRented-3))*1.5
}

func (rentalType ChildrensRental) determinePoints(daysRented int) int {
	return 1
}
