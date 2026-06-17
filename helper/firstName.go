package helper

import (
	"strings"
	
)


func GetFirstName(bookings []string) []string {
	
			firstNames := []string{}
			for _, booking := range bookings {
				names := strings.Fields(booking)
				firstNames = append(firstNames, names[0])
			}
			
			return firstNames
}
