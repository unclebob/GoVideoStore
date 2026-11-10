package GoVideoStore

type RegularRental struct{}

func (rentalType RegularRental) determineAmount(daysRented int) float64 {
	return 2.0 + float64(max(0, daysRented-2))*1.5
}

func (rentalType RegularRental) determinePoints(daysRented int) int {
	return 1
}
