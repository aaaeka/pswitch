package main

import (
	"bufio"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"path/filepath"
	"strings"
)

type model struct {
	choices []string // Paths that we wanna go to
	cursor  int      // which to-do list item our cursor is pointing at
}

var finalSelected string

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config/pswitch/directories")
	return configDir, nil
}

func initialModel() model {
	configPath, err := getConfigPath()
	if err != nil {
		panic(err)
	}

	file, err := os.Open(configPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	choices := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		test := scanner.Text()
		choices = append(choices, test)
	}

	return model{
		// Our to-do list is a grocery list
		choices: choices,
	}
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "l":
			finalSelected = m.choices[m.cursor]
			return m, tea.Quit
		}

	}

	return m, nil
}

func (m model) View() string {
	s := "Which project?\n\n"

	for i, choice := range m.choices {

		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		s += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	configPath, err := getConfigPath()
	if err != nil {
		panic(err)
	}
	s += fmt.Sprintf("\nProjects are stored at %s\n", configPath)

	return s
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithOutput(os.Stderr))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
		return
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	fmt.Println(strings.Replace(strings.Trim(finalSelected, " "), "~", homeDir, 1))
}
