package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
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
		fmt.Println("GIVE_4GET_JSON=true will give the raw JSON given by the API.\n")
		fmt.Println("4GET_COOKIE=INSERT_YOUR_PASS_COOKIE_HERE works for an instance which uses the captcha, so you use a cookie that already made the captcha, commonly with a single cookie you can make 100 requests in 24 hours, after that it will expire and you need to get a new one.\n")
		fmt.Println("4GET_NEXT_PAGE=n n is the page you want to visit, mind you this is kind of slow since it requires to get the first npt, then the second one, so the bigger the number, the more time it will take(see https://4get.ca/api.txt#:~:text=Get%20the%20next%20page%20of%20results) sometimes servers also don't work gud and the other pages will not load\n")
		os.Exit(0)
	}

	if subcommand == "setup" {
		fmt.Println("It lets you setup easily this shitty software")
		os.Exit(0)
	}
	for i := range 5 {
		if arg2 == repetitiveShit[i] {
			subcommand = "repetitive"
		}
	}

	if subcommand == "repetitive" {
		fmt.Println(`The syntax is: 
	web|images|videos|news|music <query>
	It will give a nice looking output, if you use the env var GIVE_4GET_JSON=true
	it will give the original JSON that the API gave
	`)
		os.Exit(0)
	} else {
		fmt.Println("Not a valid subcommand to provide help you idiot")
		os.Exit(1)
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
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("This is how the configuration looks like:")
	fmt.Println(string(prettyconfig))
	user := os.Getenv("USER")
	configdir := "/home/" + user + "/.config/4get/"
	if err := os.MkdirAll(configdir, os.ModePerm); err != nil {
		fmt.Fprintln(os.Stderr, "Something happened when creating config: ", err)
		os.Exit(1)
	}
	configlocation := configdir + "config.json"
	err = os.WriteFile(configlocation, prettyconfig, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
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
		fmt.Fprintln(os.Stderr, "config.json no worky: ", err)
		os.Exit(1)
	}
	return cfg
}

// Apocalipsis virtual
// This could be a perfect example for https://suckless.org/sucks/
func searchweb(typesearch string, thingtosearch string) {
	searchegs := [10]string{"ddg", "brave", "yandex", "google", "google_api", "google_cse", "yahoo_japan", "startpage", "mojeek", "default"}
	// If you ask "Why are you checking if the type is correct if its hardcoded into the if?" that is because so I don't fuck up the hardcoded thing
	validTypes := [5]string{"web", "images", "videos", "news", "music"}
	cfg := loadConfig()
	envraw := os.Getenv("GIVE_4GET_JSON")
	israw := false
	if envraw != "" {
		panconqueso, err := strconv.ParseBool(envraw)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened: ", err)
			os.Exit(1)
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
				fmt.Fprintln(os.Stderr, "Your search engine is not supported or does not exists")
				os.Exit(1)
			}
		}
	}

	if israw && validtype {
		resp, err := http.Get("https://" + cfg.Instancefourget + "/api/v1/" + typesearch + "?s=" + string(thingtosearch))
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened when requesting the thing to the api: ", err)
			os.Exit(1)
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened: ", err)
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, body, "", "   "); err != nil {
			fmt.Fprintln(os.Stderr, "Shit didn't work: ", err)
			os.Exit(1)
		}
		fmt.Println(pretty.String())
	}
	if !israw && validtype {
		// Un hombre se ha tirado de un puente, no se habia enterado que existe la muerte
		resp, err := http.Get("https://" + cfg.Instancefourget + "/api/v1/" + typesearch + "?s=" + string(thingtosearch))
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened when requesting the thing to the api: ", err)
			os.Exit(1)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened: ", err)
			os.Exit(1)
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, body, "", "   "); err != nil {
			fmt.Fprintln(os.Stderr, "Shit didn't work: ", err)
			os.Exit(1)
		}
		var result map[string]json.RawMessage
		if err := json.Unmarshal(body, &result); err != nil {
			fmt.Fprintln(os.Stderr, "Very bad: ", err)
			os.Exit(1)
		}

		var results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
			Related     string `json:"related"`
		}
		if err := json.Unmarshal(result["web"], &results); err != nil {
			fmt.Fprintln(os.Stderr, "Shit: ", err)
		}

		// ANSI is totally readable
		for _, item := range results {
			fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Description:\033[0;93m%s\033[0;93m\n\n", item.Title, item.URL, item.Description)
		}
	}
}

func main() {
	subcommands_arr := [8]string{"help", "web", "images", "music", "videos", "news", "setup", ""}
	var validSub bool

	// For anyone new in golang try to learn it, this is to make sure we don't extract the arguments if they are empty or else golang will panic
	if len(os.Args) > 1 {
		arg1 = os.Args[1]
		if len(os.Args) > 2 {
			arg2 = os.Args[2]
		}
	}

	// We make sure the subcommand is valid so any retarded guy doesn't fuck up the thing and like,	doesn't say "erm your software doesn't work" and its just a subcommand that is not typed correctly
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
		shitty_help()
	}

	args := os.Args[1:]

	if len(args) == 0 {
		shitty_help()
	}
	if len(args) != 0 {
		switch args[0] {
		case "help":
			if arg2 == "" {
				fmt.Println("So... This might be a surprise for you but you gotta use this to learn how a subcommand works")
			} else {
				actualHelp(arg2)
			}
		case "setup":
			setup()
		}
	}

	searchtheweb := [5]string{"web", "images", "videos", "news", "music"}

	for i := range searchtheweb {

		if arg1 == searchtheweb[i] && arg2 != "" {
			searchweb(searchtheweb[i], strings.ReplaceAll(arg2, " ", "%20"))
		}
		if arg1 == searchtheweb[i] && arg2 == "" {
			fmt.Println("Are you actually going to search something?")
		}
	}

}
