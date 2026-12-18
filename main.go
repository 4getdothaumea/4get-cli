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
	"time"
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
		fmt.Println("GIVE_4GET_JSON=true will give the raw JSON given by the API.")
		fmt.Println()
		fmt.Println("COOKIE_4GET=INSERT_YOUR_PASS_COOKIE_HERE works for an instance which uses the captcha, so you use a cookie that already made the captcha, commonly with a single cookie you can make 100 requests in 24 hours, after that it will expire and you need to get a new one.")
		fmt.Println()
		fmt.Println("NEXT_PAGE_4GET=n n is the page you want to visit, mind you this is kind of slow since it requires to get the first npt, then the second one, so the bigger the number, the more time it will take(see https://git.haumea-sh.org/haumea/4get-cli/src/branch/main/docs/env_vars.md#4get_next_page-not-added-yet) sometimes servers also don't work gud and the other pages will not load")
		fmt.Println()
		fmt.Println("NPT_4GET=yournpthere is so you put a custom npt, useful if you are using GIVE_4GET_JSON")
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

// This just makes the setup, very basic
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

// A clanker made this
func fetchNextPage(typesearch string, instance string, npt string) ([]byte, error) {
	url := "https://" + instance + "/api/v1/" +
		typesearch + "?npt=" + npt

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// This could be a perfect example for https://suckless.org/sucks/
// The typesearch is the type that we want to search, for example web, thingtosearch is well, the thing to search
func searchweb(typesearch string, thingtosearch string) {
	customnpt := os.Getenv("NPT_4GET")
	nextpage := os.Getenv("NEXT_PAGE_4GET")
	var nextpageint int64
	if nextpage != "" {
		nextpageintif, err := strconv.ParseInt(nextpage, 10, 8)
		if err != nil {
			fmt.Fprint(os.Stderr, "Shit:", err)
		}
		nextpageint = nextpageintif
	}
	searchegs := [10]string{"ddg", "brave", "yandex", "google", "google_api", "google_cse", "yahoo_japan", "startpage", "mojeek", "default"}
	// If you ask "Why are you checking if the type is correct if its hardcoded into the if?" that is because so I don't fuck up the hardcoded thing
	cfg := loadConfig()
	give4getjson := os.Getenv("GIVE_4GET_JSON")
	israw := false
	if give4getjson != "" {
		panconqueso, err := strconv.ParseBool(give4getjson)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Something happened: ", err)
			os.Exit(1)
		}
		israw = panconqueso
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

	if israw {
		var thing string
		if customnpt == "" {
			thing = "https://" + cfg.Instancefourget + "/api/v1/" + typesearch + "?s=" + string(thingtosearch)
		} else {
			thing = "https://" + cfg.Instancefourget + "/api/v1/" + typesearch + "?npt=" + customnpt
		}

		resp, err := http.Get(thing)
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

	// GREAT I NEED TO HANDLE DIFFERENT JSONS BECAUSE I LOVE HANDLING JSONS PEOPLE EXPLAIN IT SO WELL
	if !israw {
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

		var results struct {
			Npt string `json:"npt"`
			Web []struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Url         string `json:"url"`
			} `json:"web"`
			Images []struct {
				Title  string `json:"title"`
				Url    string `json:"url"`
				Source []struct {
					Url string `json:"url"`
				} `json:"source"`
			} `json:"image"`
			Videos []struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Url         string `json:"url"`
				Views       int    `json:"views"`
				Duration    int    `json:"duration"`
				Author      struct {
					Name string `json:"name"`
					Url  string `json:"url"`
				}
			} `json:"video"`
			News []struct {
				Title       string `json:"title"`
				Author      string `json:"author"`
				Url         string `json:"url"`
				Description string `json:"description"`
				Date        int64  `json:"date"`
			} `json:"news"`
			Music []struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Url         string `json:"url"`
				Views       int    `json:"views"`
				Author      struct {
					Name string `json:"name"`
					Url  string `json:"url"`
				} `json:"author"`
			} `json:"song"`
		}
		if err := json.Unmarshal(body, &results); err != nil {
			fmt.Fprintln(os.Stderr, "Shit: ", err)
			os.Exit(1)
		}

		if nextpage == "" {
			switch typesearch {
			case "web":
				for _, item := range results.Web {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Description:\033[0;93m%s\033[0;93m\n\n", item.Title, item.Url, item.Description)
				}
			case "images":
				for _, item := range results.Images {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Source: \033[1;95m%s\033[1;95m\n\n", item.Title, item.Url, "https://"+cfg.Instancefourget+"/proxy?i="+item.Source[0].Url)
				}
			case "videos":
				for _, item := range results.Videos {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Duration: \033[0;92m%s\033[0;92m\033[0m seconds \n├Views: \033[100m\033[96m%s\033[96m\033[31m\033[0m\n└Author: \033[0;94m%s\033[0;94m\033[0m\n  └──URL: \033[0;97m%s\033[0;97m\n\n", item.Title, item.Url, item.Description, strconv.Itoa(item.Duration), strconv.Itoa(item.Views), item.Author.Name, item.Author.Url)
				}
			case "news":
				for _, item := range results.News {
					readable := time.Unix(item.Date, 0).UTC().Format(time.RFC1123)
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Author: \033[0;94m%s\033[0;94m\033[0m\n└Date: %s \n\n", item.Title, item.Url, item.Description, item.Author, readable)

				}
			case "music":
				for _, item := range results.Music {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Views: \033[100m\033[96m%s\033[96m\033[31m\033[0m\n└Author: \033[0;94m%s\033[0;94m\033[0m\n  └──URL: \033[0;97m%s\033[0;97m\n\n", item.Title, item.Url, item.Description, strconv.Itoa(item.Views), item.Author.Name, item.Author.Url)
				}
			default:
				fmt.Fprint(os.Stderr, "Not a valid type to search you idiot(don't worry this is fault of the developer that is retarded, not your fault, just report this bug)")
				os.Exit(1)
			}
		}

		for i := int64(0); i < nextpageint; i++ {
			if results.Npt == "" {
				fmt.Println("No more pages available.")
				break
			}

			body, err := fetchNextPage(
				typesearch,
				cfg.Instancefourget,
				results.Npt,
			)

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}

			if err := json.Unmarshal(body, &results); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			switch typesearch {
			case "web":
				for _, item := range results.Web {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Description:\033[0;93m%s\033[0;93m\n\n", item.Title, item.Url, item.Description)
				}
			case "images":
				for _, item := range results.Images {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n└Source: \033[1;95m%s\033[1;95m\n\n", item.Title, item.Url, "https://"+cfg.Instancefourget+"/proxy?i="+item.Source[0].Url)
				}
			case "videos":
				for _, item := range results.Videos {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Duration: \033[0;92m%s\033[0;92m\033[0m seconds \n├Views: \033[100m\033[96m%s\033[96m\033[31m\033[0m\n└Author: \033[0;94m%s\033[0;94m\033[0m\n  └──URL: \033[0;97m%s\033[0;97m\n\n", item.Title, item.Url, item.Description, strconv.Itoa(item.Duration), strconv.Itoa(item.Views), item.Author.Name, item.Author.Url)
				}
			case "news":
				for _, item := range results.News {
					readable := time.Unix(item.Date, 0).UTC().Format(time.RFC1123)
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Author: \033[0;94m%s\033[0;94m\033[0m\n└Date: %s \n\n", item.Title, item.Url, item.Description, item.Author, readable)

				}
			case "music":
				for _, item := range results.Music {
					fmt.Printf("\033[31;1;4m%s\033[0m\n├URL: \033[0;97m%s\033[0;97m\033[0m \n├Description: \033[0;93m%s\033[0;93m\033[0m\n├Views: \033[100m\033[96m%s\033[96m\033[31m\033[0m\n└Author: \033[0;94m%s\033[0;94m\033[0m\n  └──URL: \033[0;97m%s\033[0;97m\n\n", item.Title, item.Url, item.Description, strconv.Itoa(item.Views), item.Author.Name, item.Author.Url)
				}
			default:
				fmt.Fprint(os.Stderr, "Not a valid type to search you idiot(don't worry this is fault of the developer that is retarded, not your fault, just report this bug)")
				os.Exit(1)

			}

		}

		// ANSI is totally readable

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
		case "web", "music", "images", "news", "videos":
			if arg2 == "" {
				fmt.Println("Are you actually going to search something?")
			}
			if arg2 != "" {
				searchweb(arg1, arg2)
			}
		}
	}
}
