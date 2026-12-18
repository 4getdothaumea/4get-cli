module 4get

require 4get/tui v0.0.0

require (
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
)

replace 4get/tui => ./tui

go 1.27.5
