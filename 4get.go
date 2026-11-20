package main

import (
	"fmt"
)

func main() {
	subcommands := `
	  help [subcommand] Gives more information on how to use every subcommand
	  web	  	    Search something on the web, it will give a nice looking output
	  images  	    Search images on the web, it will give a nice looking output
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
	fmt.Println("	Subcommands:")
	fmt.Println(subcommands)
}
