package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/ghthor/confetty/confetti"
	"github.com/ghthor/confetty/fireworks"
)

func main() {
	var err error
	var model tea.Model
	if len(os.Args) > 1 && os.Args[1] == "fireworks" {
		model = fireworks.InitialModel()
	} else {
		model = confetti.InitialModel()
	}
	p := tea.NewProgram(model)
	_, err = p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
