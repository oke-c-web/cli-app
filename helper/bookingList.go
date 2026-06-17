package helper



func GetBookingList(userTicket int, firstName string, lastName string,bookings []string, remainingTicket int) (int,[]string) {
	remainingTicket -= userTicket
	bookings = append(bookings, firstName+" "+lastName)
	return remainingTicket,bookings
}
