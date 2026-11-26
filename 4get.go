package main

import (
	//"encoding/json"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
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

// Is this even good?
func actualHelp(subcommand string) {
	repetitiveShit := [5]string{"web", "images", "videos", "news", "music"}

	if subcommand == "vars" {
		fmt.Println("Right now there is no env vars but the planned ones are:")
		fmt.Println("GIVE_4GET_JSON=true will give the raw JSON given by the API")
	} else {
		fmt.Println("Not a valid subcommand to provide help, you idiot")
	}

	if subcommand == "setup" {
		fmt.Println("It lets you setup easily this shitty software")
	}
	for i := range 5 {
		if arg1 == "help" && arg2 == repetitiveShit[i] {
			subcommand = "repetitive"
		}
	}

	if subcommand == "repetitive" {
		fmt.Println(`The syntax is: 
	web|images|videos|news|music <query>
	It will give a nice looking output, if you use the env var GIVE_4GET_JSON=true (not added yet) 
	it will give the original JSON that the API gave
	`)

	}
}

// How the fuck am I going to do this json no worky last time :(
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

// MAIN THING, THIS COMMENT IS JUST SO I CAN SEE IT BECAUSE IM SO FUCKING BLIND
func main() {
	//This is NOT the default and should only be for test or if the user requests a self-signed certificate instance because this shit is dangerous as fuck
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	resp, err := http.Get("https://192.168.33.51/api/v1/web?s=roblox")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(body))
	//end of shitty test

	subcommands_arr := [8]string{"help", "web", "images", "music", "videos", "news", "setup", ""}
	var validSub bool

	if len(os.Args) > 1 {
		arg1 = os.Args[1]
		if len(os.Args) > 2 {
			arg2 = os.Args[2]
		}
	}

	for i := range 8 {
		if arg1 == subcommands_arr[i] {
			validSub = true
			break
		} else {
			validSub = false
		}
		if arg2 != "" {
			validSub = true
		}
	}

	if !validSub {
		fmt.Println("Not a valid subcommand you idiot")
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
	if arg1 == "help" && arg2 != "" {
		actualHelp(arg2)
		os.Exit(0)
	}

	if arg1 == "setup" {
		setup()
	}
}
