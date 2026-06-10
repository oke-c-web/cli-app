package main

import (
	"fmt"
	"strings"

)

func main()  {
	var (
		conferenceName = "LEARN2EARN"
		conferenceTicket = 204
		remainingTicket uint = 204

	)
	fmt.Printf("WELCOME TO OUR %v CONFERENCE IN THIS CONFERENCE WE HAVE %v TICKET TO BOOK AND IS REMAINING %v TICKET TO BOOK \n", conferenceName, conferenceTicket, remainingTicket)
	fmt.Println("GET YOUR OWN CONFERENCE TICKET NOW")
	for {

	   var (
		   firstName string 
		    lastName string
	        emailAddress string
	     	userTicket uint
			bookings = []string{} 
	    )

	   fmt.Println("ENTER YOUR FIRST NAME:")
	   fmt.Scan(&firstName)

	   fmt.Println("ENTER YOUR LAST NAME:")
	   fmt.Scan(&lastName)

	   fmt.Println("ENTER YOUR EMAIL ADDRESS:")
	   fmt.Scan(&emailAddress)

	   fmt.Println("HOW MANY TICKET ARE YOU BOOKING:")
	   fmt.Scan(&userTicket)

	   isvalidName := len(firstName) > 2 && len(lastName) > 2
	   isvalidEmail := strings.Contains(emailAddress, "@gmail.com")
	   isvalidTicket := userTicket <= 0 &&  userTicket <= remainingTicket


	   if isvalidName && isvalidEmail && isvalidTicket {
		   remainingTicket = remainingTicket - userTicket
		   bookings = append(bookings, firstName+" "+lastName)
		
		   fmt.Print("THANK YOU FOR BOOKING WITH US WE WILL SEND YOU AN EMAIL \n")
		   fmt.Printf("WE HAVE %v TICKET REMAINING \n", remainingTicket)
		   
		   firstNames := []string{}
		   for _, booking := range bookings {
			  names := strings.Fields(booking)
			  firstNames = append(firstNames, names[0])
		    }
		   fmt.Printf("THESE ARE ALL THE BOOKING:%v \n", firstNames)

		    if remainingTicket <= 0 {
			   fmt.Println("OUR CONFERENCE HAVE BEEN BOOKTE ALL SEE YOU NEXT YEAR")
			   break
		    }
	    }else {
			if !isvalidName {
				fmt.Println("INVALID FIRST NAME OR LAST NAME")
			}
			if !isvalidEmail {
				fmt.Println("INVALID EMAIL ADDRESS: your email do not '@gmail.com'")
			}
			if !isvalidTicket {
				fmt.Println("INVALID TICKET NEEDED")
			}
		}

	}

}

/*
package main

import (
	"fmt"
	"regexp"  // ← add this import
	"strings"
)

func main() {
	var (
		conferenceName        = "LEARN2EARN"
		conferenceTicket      = 204
		remainingTicket  int  = 204
	)

	fmt.Printf("WELCOME TO OUR %v CONFERENCE. WE HAVE %v TICKETS AND %v REMAINING.\n", conferenceName, conferenceTicket, remainingTicket)
	fmt.Println("GET YOUR OWN CONFERENCE TICKET NOW")

	for {
		var (
			firstName    string
			lastName     string
			emailAddress string
			userTicket   int
			bookings     = []string{}
		)

		fmt.Println("ENTER YOUR FIRST NAME:")
		fmt.Scan(&firstName)

		fmt.Println("ENTER YOUR LAST NAME:")
		fmt.Scan(&lastName)

		fmt.Println("ENTER YOUR EMAIL ADDRESS:")
		fmt.Scan(&emailAddress)

		fmt.Println("HOW MANY TICKETS ARE YOU BOOKING:")
		fmt.Scan(&userTicket)

		isValidName   := len(firstName) > 2 && len(lastName) > 2
		isValidTicket := userTicket > 0 && userTicket <= remainingTicket

		// ← Regex checks for: chars @ chars . chars
		emailRegex    := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		isValidEmail  := emailRegex.MatchString(emailAddress)

		if isValidName && isValidEmail && isValidTicket {
			remainingTicket -= userTicket
			bookings = append(bookings, firstName+" "+lastName)

			fmt.Printf("THANK YOU %v! WE WILL SEND A CONFIRMATION TO %v\n", firstName, emailAddress)
			fmt.Printf("WE HAVE %v TICKETS REMAINING\n", remainingTicket)

			firstNames := []string{}
			for _, booking := range bookings {
				names := strings.Fields(booking)
				firstNames = append(firstNames, names[0])
			}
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
*/