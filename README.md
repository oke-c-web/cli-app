# Conference Ticket Booking CLI

A command-line ticket booking system for a fictional conference, written in Go.

## What it does

- Prints the conference name and the number of tickets remaining
- Prompts for first name, last name, email address and number of tickets
- Validates each field: names longer than two characters, an email shaped like
  `user@example.com`, and a ticket count between 1 and the tickets remaining
- Deducts the booking from the ticket pool and prints the attendee list
- Rejects invalid input with a specific message and asks again

## Usage

```bash
go run .
```

## Project layout

```
cli-app/
├── main.go             the booking loop and the validation flow
└── helper/
    ├── greeting.go     welcome banner
    ├── userInput.go    reads and trims the four inputs
    ├── validation.go   name, email and ticket-count checks
    ├── bookingList.go  deducts tickets and appends the booking
    └── firstName.go    extracts first names for the attendee list
```

## Built with

Go, standard library only: `fmt`, `strings`.
