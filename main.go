package main

import (
	"fmt"
	"strings"
)

func main()  {
	var (
		conferenceName = "LEARN2EARN"
		conferenceTicket = 204
		remainingTicket = 204
		bookings = []string {}
	)

	fmt.Printf("WELCOME TO OUR %v CONFERENCE IN THIS CONFERENCE WE HAVE %v NUMBER OF TICKET AND %v NUMBER IS REMAINING \n", conferenceName, conferenceTicket, remainingTicket)
	fmt.Print("GET YOUR OWN TICKET NOW \n")

	for {

	 var (
	    firstName string
		lastName string
		emailAdress string
		userTicket int
	 )

	 fmt.Print("ENTER YOUR FIRST NAME: \n ")
	 fmt.Scan(&firstName)

	 fmt.Print("ENTER YOUR LAST NAME: \n")
	 fmt.Scan(&lastName)

	 fmt.Print("ENTER YOUR EMAIL ADRESS: \n")
	 fmt.Scan(&emailAdress)

	 fmt.Print("HOW MANY TICKET ARE YOU BOOKING : \n")
	 fmt.Scan(&userTicket)

	 if  userTicket <= remainingTicket {

		remainingTicket = remainingTicket - userTicket
		bookings = append(bookings, firstName+" "+lastName)

		fmt.Print("THANK YOU FOR BOOKING WE US YOU WILL RECVE AN EMAIL FROM US \n")
		fmt.Printf("WE HAVE %v TICKET REMAINING \n", remainingTicket)

		var firstNames = []string{}
		for _, booking := range bookings {
			names := strings.Fields(booking)
			firstNames = append(firstNames, names[0])
		}
		fmt.Printf("THESE ARE ALL THE BOOKING LIST:  %v \n", firstNames)

		if remainingTicket == 0 {
			fmt.Print("OUR CONFERENCE TICKET HAVE BEEN BOOKET ALL SEE YOU NEXT YEAR \n")
			break
		}
	 }else{
		fmt.Print("INVALID TICKET NEEDED \n")
	 }

	}
}
