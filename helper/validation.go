package helper

import "regexp"


func GetValidate(firstName string,lastName string, userTicket int, emailAddress string, remainingTicket int) (bool,bool,bool) {

		isValidName   := len(firstName) > 2 && len(lastName) > 2
		isValidTicket := userTicket > 0 && userTicket <= remainingTicket

		// ← Regex checks for: chars @ chars . chars
		emailRegex    := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		isValidEmail  := emailRegex.MatchString(emailAddress)

		return isValidName,isValidTicket,isValidEmail

	
}
