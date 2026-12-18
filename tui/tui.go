package tui

import (
	"fmt"
	"golang.org/x/term"
	"os"
)

// EnterTUI Switches to an alternative terminal or something like that temporary
func EnterTUI() {
	fmt.Print("\033[?1049h\033[2J\033[H")
}

// ExitTUI Exits the temporary terminal(or something like that) so any of those annoying reddit users don't say "Erm, if I want to clear my terminal I will do it myself, not want a program to clear my terminal" and if you are those type of users fuck you
func ExitTUI() {
	fmt.Print("\033[?1049l")
}

// GetTermSize Returns the width of the terminal and the height of the terminal, depends on golang.org/x/term
func GetTermSize() (width, height int, err error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return 0, 0, fmt.Errorf("stdin is not a terminal")
	}

	width, height, err = term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		return 0, 0, err
	}

	return width, height, nil
}
