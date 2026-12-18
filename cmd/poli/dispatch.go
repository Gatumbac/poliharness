package main

type mode int

const (
	modeCLI mode = iota
	modeTUI
	modePlain
)

func selectMode(args []string, input, output bool, term string) mode {
	if len(args) == 1 && args[0] == "--plain" {
		return modePlain
	}
	if len(args) != 0 || !input || !output {
		return modeCLI
	}
	if term == "" || term == "dumb" {
		return modePlain
	}
	return modeTUI
}
