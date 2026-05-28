package main

import (
	"fmt"
	"strings"
)

func main() {
	var conferecseName = "Go_conferecse"
	const conferecseTicket = 50
	var remaningTicket uint= 50
	bookings := []string{}

	fmt.Printf("Welcome to our: %v \n", conferecseName)
	fmt.Printf("In this our: %v we have %v: ticket to booke \n", conferecseName, conferecseTicket)
	fmt.Printf("And %vticket is remaninng \n", remaningTicket)
	fmt.Print("Get your ticket for the conferecse \n")
    
	for {

	var firstName string
	var lastName string
	var email string
	var Ticket uint

	fmt.Println("FIRST NAME:")
	fmt.Scan(&firstName)

	fmt.Println("LAST NAME:")
	fmt.Scan(&lastName)

	fmt.Println("YOUR EMAIL:")
	fmt.Scan(&email)

	fmt.Println("HOW MANY TICKET:")
	fmt.Scan(&Ticket)
	remaningTicket = remaningTicket - Ticket
	bookings = append(bookings,firstName+" "+lastName)

	fmt.Printf("THANK YOU FOR BOOKING WITH  US SIR/MA %v %v \n", firstName,lastName)
	fmt.Print("See you in the conferencse \n")
	fmt.Printf("%v ticket is remaninig for the %v \n", remaningTicket, conferecseName)

	firstNames := []string{}
	for _, booking := range bookings {
		names := strings.Fields(booking)
		firstNames =append(firstNames, names[0])
	}
	fmt.Printf("These is the first name on the booking list : %v\n", firstNames)
	}

}


