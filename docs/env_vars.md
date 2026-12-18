# Environment variables

I want to give more details and in markdown since in plain text it looks ugly lol

## GIVE_4GET_JSON
This one if its true as in the help thing it will give the raw JSON given by the API.

## 4GET_COOKIE(not added yet)
The value of this variable needs to be your cookie so if an instance haves a captcha you can use that cookie to request things, with a single cookie you can use it for 24 hours and expire or make 100 requests and expire, whatever comes first, you will need to get a new one after that. A cookie can look like: k58471._M1XOdexamplerkJRtt0qe, in firefox its very easy, you just turn on the dev tools with f12, go to storage and the pass cookie should appear there.

## NPT_4GET
Give a custom NPT to make 4get-cli handle it

## GIVE_ME_NPT_4GET
When true it gives the npt at the end, useful if you want to see the next page with NPT_4GET
