package helper

func CalculateRemainingTickets(totalTickets, selectedTickets uint) uint{
	var result = totalTickets - selectedTickets
	return result
}