package main

import (
	"encoding/json"
	"fmt"
	//"io"
	//"net/http"
	"os"
)

type Forget struct {
	// I know sscert should be a boolean but gopls doesn't like it :(
	sscert   string `json:"false"`
	instance string `json:"instancelink"`
	searcheg string `json:"duckduckgo"`
}

func setup() {
	// Make the shitty variables
	sscertVar := "i"
	instanceVar := "like"
	searchegVar := "cats"
	fmt.Println("Does your instance haves a self-signed certificate? (y/n)")
	fmt.Scan(&sscertVar)
	fmt.Println("Where does the instance lives?(example: https://4get.ca)")
	fmt.Scan(&instanceVar)
	fmt.Println("What search engine do you want to use?(blank for default search engine of the instance)")
	fmt.Scan(&searchegVar)
	forget := Forget{
		sscert:   sscertVar,
		instance: instanceVar,
		searcheg: searchegVar,
	}
	jsonData, err := json.MarshalIndent(forget, "", "  ")
	if err != nil {
		panic(err)
	}
	err = os.WriteFile("setup-4get.json", jsonData, 0644)
	if err != nil {
		panic(err)
	}

}

func main() {
	// The arguments thing, its in the name you idiot
	arg1 := os.Args[1]
	//arg2 := os.Args[2]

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
	if arg1 == "setup" {
		setup()
	}
}
