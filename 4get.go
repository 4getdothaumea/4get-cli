package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// The arguments things, is in the name you idiot
var arg1 string
var arg2 string
var sscertVar string
var sscertVarBool bool
var instanceVar string
var searchegVar string

type configtofourget struct {
	SelfSigned      bool   `json:"selfSigned"`
	Instancefourget string `json:"instancefourget"`
	Searcheg        string `json:"searcheg"`
}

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
		if arg2 == repetitiveShit[i] {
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
	// For setup
	fmt.Print("Does your instance haves a self-signed certificate? (y/n): ")
	fmt.Scanln(&sscertVar)
	if strings.ToLower(sscertVar) == "y" {
		sscertVarBool = true
	}
	if strings.ToLower(sscertVar) == "n" {
		sscertVarBool = false
	}
	fmt.Print("Where does the instance lives?(example: 4get.ca): ")
	fmt.Scanln(&instanceVar)
	fmt.Print("What search engine do you want to use?(blank for default search engine of the instance): ")
	fmt.Scanln(&searchegVar)
	if searchegVar == "" {
		searchegVar = "default"
	}

	if searchegVar != "" {
		searchegVar = strings.ToLower(searchegVar)
	}

	// The actual setup
	config := configtofourget{sscertVarBool, instanceVar, searchegVar}
	prettyconfig, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("This is how the configuration looks like:")
	fmt.Println(string(prettyconfig))
	user := os.Getenv("USER")
	configdir := "/home/" + user + "/.config/4get/"
	if err := os.MkdirAll(configdir, os.ModePerm); err != nil {
		log.Fatal("Something happened when creating config: ", err)
	}
	configlocation := configdir + "config.json"
	err = os.WriteFile(configlocation, prettyconfig, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func loadConfig() configtofourget {
	user := os.Getenv("USER")
	configdir := "/home/" + user + "/.config/4get/"
	configlocation := configdir + "config.json"

	var cfg configtofourget
	raw, err := os.ReadFile(configlocation)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatal("config.json no worky: ", err)
	}
	return cfg
}

func searchweb(typesearch string, thingtosearch string) {
	searchegs := [10]string{"duckduckgo", "brave", "yandex", "google", "google_api", "google_cse", "yahoo_japan", "startpage", "mojeek", "default"}
	validTypes := [5]string{"web", "images", "videos", "news", "music"}
	cfg := loadConfig()
	envraw := os.Getenv("GIVE_4GET_JSON")
	israw := false
	if envraw != "" {
		panconqueso, err := strconv.ParseBool(envraw)
		if err != nil {
			log.Fatal("Something happened: ", err)
		}
		israw = panconqueso
	}

	var validtype bool

	for i := range validTypes {
		if typesearch == validTypes[i] {
			validtype = true
		}
	}

	if cfg.SelfSigned {
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	for i := range 10 {
		if cfg.Searcheg != searchegs[i] {
			if i == 10 {
				log.Fatal("Your search engine is not supported or does not exists")
			}
		}
	}

	if israw && validtype {
		resp, err := http.Get("https://" + cfg.Instancefourget + "/api/v1/web?s=" + string(thingtosearch))
		if err != nil {
			log.Fatal("Something happened when requesting the thing to the api: ", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal("Something happened: ", err)
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, body, "", "   "); err != nil {
			log.Fatal("Shit didn't work: ", err)
		}
		fmt.Println(pretty.String())
	}
	if !israw && validtype {
		resp, err := http.Get("https://" + cfg.Instancefourget + "/api/v1/web?s=" + string(thingtosearch))
		if err != nil {
			log.Fatal("Something happened when requesting the thing to the api: ", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal("Something happened: ", err)
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, body, "", "   "); err != nil {
			log.Fatal("Shit didn't work: ", err)
		}
		var result map[string]json.RawMessage
		if err := json.Unmarshal(body, &result); err != nil {
			log.Fatal("Very bad: ", err)
		}

		var results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
			Related     string `json:"related"`
		}
		if err := json.Unmarshal(result["web"], &results); err != nil {
			log.Fatal("Shit: ", err)
		}

		for _, item := range results {
			fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Description:\033[0;93m%s\033[0;93m\n\n", item.Title, item.URL, item.Description)
		}
	}
}

// MAIN THING, THIS COMMENT IS JUST SO I CAN SEE IT BECAUSE IM SO FUCKING BLIND
func main() {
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
	if arg1 == "web" && arg2 == "" {
		fmt.Println("Are you actually going to search something?")
	}
	if arg1 == "web" && arg2 != "" {
		searchweb("web", arg2)
	}
}
