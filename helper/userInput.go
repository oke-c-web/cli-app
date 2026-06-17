package helper

import "fmt"



func GetUserInput() (string,string,string,int) {
	
		var (
			firstName    string
			lastName     string
			emailAddress string
			userTicket   int
			
		)

		fmt.Println("ENTER YOUR FIRST NAME:")
		fmt.Scan(&firstName)

		fmt.Println("ENTER YOUR LAST NAME:")
		fmt.Scan(&lastName)

		fmt.Println("ENTER YOUR EMAIL ADDRESS:")
		fmt.Scan(&emailAddress)

		fmt.Println("HOW MANY TICKETS ARE YOU BOOKING:")
		fmt.Scan(&userTicket)

		return firstName,lastName,emailAddress,userTicket
}
