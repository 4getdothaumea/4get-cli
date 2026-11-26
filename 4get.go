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

func repetitiveHelp() {
	fmt.Println(`The syntax is: 
	web|images|videos|news|music <query>
	It will give a nice looking output, if you use the env var GIVE_4GET_JSON=true (not added yet) 
	it will give the original JSON that the API gave
	`)
}

func actualHelp(subcommand string) {
	if subcommand == "vars" {
		fmt.Println("Right now there is no env vars but the planned ones are:")
		fmt.Println("GIVE_4GET_JSON=true will give the raw JSON given by the API")
	}
	if subcommand == "setup" {
		fmt.Println("It lets you setup easily this shitty software")
	}
}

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
	repetitiveShit := [5]string{"web", "images", "videos", "news", "music"}

	if len(os.Args) > 1 {
		arg1 = os.Args[1]
		if len(os.Args) > 2 {
			arg2 = os.Args[2]
		}
	}

	if arg1 == "" {
		shitty_help()
		os.Exit(0)
	}
	if arg1 == "help" && arg2 == "" {
		fmt.Println("So... This might be a surprise for you but you gotta use this to learn how a subcommand works")
		os.Exit(0)
	}
	if arg1 == "help" && arg2 == "help" {
		fmt.Println("Are you stupid? This command doesn't need any explanation")
		fmt.Println("Go fuck yourself")
		os.Exit(0)
	}
	if arg1 == "help" && arg2 == "vars" {
		actualHelp(arg2)
		os.Exit(0)
	}
	if arg1 == "help" && arg2 == "setup" {
		actualHelp(arg2)
		os.Exit(0)
	}
	for i := 0; i < 5; i++ {
		if arg1 == "help" && arg2 == repetitiveShit[i] {
			repetitiveHelp()
		}
	}
	if arg1 == "setup" {
		setup()
	}
}
