package helper


import "fmt"

func Greeting(conferenceName string,conferenceTicket int,remainingTicket int)  {
	
	fmt.Printf("WELCOME TO OUR %v CONFERENCE. WE HAVE %v TICKETS AND %v REMAINING.\n", conferenceName, conferenceTicket, remainingTicket)
	fmt.Println("GET YOUR OWN CONFERENCE TICKET NOW")

}
