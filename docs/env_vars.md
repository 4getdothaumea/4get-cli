# Environment variables

So, if you execute

```bash
./4get help vars
```

It will give this output:

```txt
GIVE_4GET_JSON=true will give the raw JSON given by the API.

4GET_COOKIE=INSERT_YOUR_PASS_COOKIE_HERE works for an instance which uses the captcha, so you use a cookie that already made the captcha, commonly with a single cookie you can make 100 requests in 24 hours, after that it will expire and you need to get a new one.

4GET_NEXT_PAGE=n n is the page you want to visit, mind you this is kind of slow since it requires to get the first npt, then the second one, so the bigger the number, the more time it will take(see https://git.haumea-sh.org/haumea/4get-cli/src/branch/main/docs/env_vars.md#4get_next_page-not-added-yet) sometimes servers also don't work gud and the other pages will not load
```

But I want to give more details and in markdown since in plain text it looks ugly lol

## GIVE_4GET_JSON
This one if its true as in the help thing it will give the raw JSON given by the API.

## 4GET_COOKIE(not added yet)
The value of this variable needs to be your cookie so if an instance haves a captcha you can use that cookie to request things, with a single cookie you can use it for 24 hours and expire or make 100 requests and expire, whatever comes first, you will need to get a new one after that. A cookie can look like: k58471._M1XOdexamplerkJRtt0qe, in firefox its very easy, you just turn on the dev tools with f12, go to storage and the pass cookie should appear there.

## 4GET_NEXT_PAGE(not added yet)
So, this is a weird one, so, you see, 4get to give more privacy to its users and make it harder for instances to see what their users are doing npt exists, it looks like: ddg1._rJ2hWmYSjpI2hsXWmYajJx and its basically this:

```txt
The first part of the token before the dot (ddg1) refers to an
array position on the serber's memory. The second part is an
encryption key used to decode the data at that position. This way,
it is impossible to supply invalid pagination data and it is
impossible for a 4get operator to peek at the private data of the
user after a request has been made.
```

And while this is good, it makes getting specific pages not hard, but tricky, so, for example, if I want to get the third page 4get.go needs to request the first page, then request the second page with the npt, and then the npt that the second page gives needs to be requested to actually get the third page, and because of that if a normal request takes 1-2 seconds when requesting the third page using the npt it can take around 4-6 seconds(it also depends on the instance and your internet, this is just an approximation)
