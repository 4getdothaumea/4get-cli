package main

import (
	//"encoding/json"
	"fmt"
	//"io"
	//"net/http"
	"os"
)

// The arguments things, is in the name you idiot
var arg1 string
var arg2 string

func shitty_help() {
	if arg2 != "help" {
		// Shitty help
		subcommands := `
    help [subcommand]                   Gives more information on how to use every subcommand
    web|images|videos|news|music        Search something on the web (nice looking output)
    vars                                Use 'help vars' to see all env vars
    setup                               Setup your instance and default search engine
	`
		fmt.Println(`
    ▄███                         ██     
   █▀ ██    ▄███▄██   ▄████▄   ███████  
 ▄█▀  ██   ██▀  ▀██  ██▄▄▄▄██    ██     
 ████████  ██    ██  ██▀▀▀▀▀▀    ██     
      ██   ▀██▄▄███  ▀██▄▄▄▄█    ██▄▄▄  
      ▀▀    ▄▀▀▀ ██    ▀▀▀▀▀      ▀▀▀▀  
            ▀████▀▀                    
			`)
		fmt.Println(" Subcommands:")
		fmt.Println(subcommands)

	}
}

//func actualHelp(subcommand string)

func setup() {
	// Make the shitty variables
	sscertVar := "i"
	instanceVar := "like"
	searchegVar := "cats"
	fmt.Print("Does your instance haves a self-signed certificate? (y/n)")
	fmt.Scanln(&sscertVar)
	fmt.Print("Where does the instance lives?(example: https://4get.ca)")
	fmt.Scanln(&instanceVar)
	fmt.Print("What search engine do you want to use?(blank for default search engine of the instance)")
	fmt.Scanln(&searchegVar)

}

func main() {

	if len(os.Args) > 1 {
		arg1 = os.Args[1]
		if len(os.Args) > 2 {
			arg2 = os.Args[2]
		}
	}

	if arg1 == "" || arg1 == "help" {
		shitty_help()
	} else {
		fmt.Println("That is not a valid argument")
		os.Exit(1)
	}
	if arg1 == "help" && arg2 == "help" {
		fmt.Println("Are you stupid? This commands doesn't need any explanation")
		fmt.Println("Go fuck yourself")
	}
	if arg1 == "setup" {
		setup()
	}
}
