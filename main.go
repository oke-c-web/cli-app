
package main

import (
	"fmt"
	"conference/helper"
	
)

var (
		conferenceName        = "LEARN2EARN"
		conferenceTicket      = 204
		remainingTicket  int  = 204
		bookings     = []string{}
	)

func main() {
	helper.Greeting(conferenceName,conferenceTicket,remainingTicket)

	for {

		firstName,lastName, emailAddress,userTicket := helper.GetUserInput()

		isValidName, isValidTicket, isValidEmail := helper.GetValidate(firstName,lastName,userTicket,emailAddress,remainingTicket)

		if isValidName && isValidEmail && isValidTicket {

			remainingTicket,bookings := helper.GetBookingList(userTicket,firstName,lastName,bookings,remainingTicket)

			fmt.Printf("THANK YOU %v! WE WILL SEND A CONFIRMATION TO %v\n", firstName, emailAddress)
			fmt.Printf("WE HAVE %v TICKETS REMAINING\n", remainingTicket)

			 firstNames := helper.GetFirstName(bookings)

			 fmt.Printf("ALL BOOKINGS SO FAR: %v\n", firstNames)

			if remainingTicket <= 0 {
				fmt.Println("ALL TICKETS SOLD OUT! SEE YOU NEXT YEAR.")
				break
			}
		} else {
			if !isValidName {
				fmt.Println("INVALID NAME: first and last name must be more than 2 characters")
			}
			if !isValidEmail {
				fmt.Println("INVALID EMAIL: must follow format like user@example.com")
			}
			if !isValidTicket {
				fmt.Println("INVALID TICKET: must be between 1 and", remainingTicket)
			}
		}
	}

}
 

