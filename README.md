# 4get command-line interface

>I consider this a well done project, there is some thing left to do(see [To do](#to-do) but its usable)

Uhh, so this tool is just practice to handle http requests and JSON, it isn't very serious but you can still use it anyways

Maybe a easy way to setup the API for your shitty app/bot/whatever?

There is a mirror of this in github at https://github.com/4getdothaumea/4get-cli, the original is at https://git.haumea-sh.org/haumea/4get-cli

## How to use this

So, to use this is very simple, first you need to build it with go like:

> Make sure you have go installed in your system

```bash
go build -o 4get main.go
```

After that you just do

```bash
./4get setup
```

After that very simple setup you can just use it, to know the commands just run

```bash
./4get
```

## Issues
When clicking the issues section it will redirect you to https://github.com/4getdothaumea/4get-cli/issues , if you don't want to use github just send me an email at 4get.haumea@proton.me following [the template](template.md), just beware, I barely check that email

## AI Usage
See [PACT.md](PACT.md)

## To do

- [x]Implement cookie support for instances with captcha
- [ ]Implement support for different search engines(not just the default one)
- [ ]~~Render images when searching images~~ The kitty image protocol is so weird fuck that shit
- [x]Implement npt support
- [ ]Cache responses for 10 minutes
- [x]Make the output look nice
- [ ]Make a rewrite of 4get with Go and call it 4got
- [x]Make images|videos|news|music work
