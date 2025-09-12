package main

import (
	"booking-app/helper"
	"fmt"
)

type attendee struct {
	firstName string
	lastName string
	email string
	numberOfTickets uint
}

func main() {

	const totalTickets uint = 50
	var remainingTickets uint
	attendees := []attendee{}
	var printAttendees string

	remainingTickets = helper.CalculateRemainingTickets(totalTickets, remainingTickets)
	for {
		var userData attendee
		fmt.Println("Welcome to the booking App.")
		fmt.Println("Get your tickets to attend")

		fmt.Printf("Total Number of tickets: %d, Number of tickets Remaining: %d\n", totalTickets, remainingTickets)
		fmt.Println("Please Enter the following details to continue... ")

		fmt.Print("Enter First Name: ")
		fmt.Scan(&userData.firstName)

		fmt.Print("Enter Last Name: ")
		fmt.Scan(&userData.lastName)

		fmt.Print("Enter email Name: ")
		fmt.Scan(&userData.email)

		fmt.Print("Enter select number of tickets: ")
		fmt.Scan(&userData.numberOfTickets)
		fmt.Println()

		remainingTickets = helper.CalculateRemainingTickets(remainingTickets, userData.numberOfTickets)
		attendees = append(attendees, userData)

		fmt.Printf("Thank you for booking %s. Number of tickets remaining: %d\n", userData.firstName + " " + userData.lastName, remainingTickets)

		fmt.Println("Do you want to see all users? Type yes or no")
		fmt.Scan(&printAttendees)

		if(printAttendees == "yes" || printAttendees == "Yes"){
			for index, name := range attendees {
				fmt.Printf("Attendee %d, Name %s %s, email %s\n", index + 1, name.firstName, name.lastName, name.email)
			}
		}
		fmt.Println()

		if(remainingTickets == 0 ){
			println("All tickets sold")
			break
		}
	}
}
