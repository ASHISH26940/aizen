package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	ColorReset  = "\033[0m"
	ColorDim    = "\033[2m"
	ColorBold   = "\033[1m"
	ColorCyan   = "\033[36m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorRed    = "\033[31m"
)

type SelectOption struct {
	Label string
	Value string
	Hint  string
}

func IsInteractiveTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return (info.Mode() & os.ModeCharDevice) != 0
}

func PromptLine(label string) (string, error) {
	if strings.TrimSpace(label) != "" {
		fmt.Printf("%s%s?%s %s", ColorCyan, ColorBold, ColorReset, label)
	}

	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(text), nil
}

func PromptPassword(label string) (string, error) {
	if strings.TrimSpace(label) != "" {
		fmt.Printf("%s%s?%s %s", ColorCyan, ColorBold, ColorReset, label)
	}

	// Disable echo
	oldState, err := unix.IoctlGetTermios(int(os.Stdin.Fd()), unix.TCGETS)
	if err != nil {
		return "", err
	}

	newState := *oldState
	newState.Lflag &^= unix.ECHO

	if err := unix.IoctlSetTermios(int(os.Stdin.Fd()), unix.TCSETS, &newState); err != nil {
		return "", err
	}

	defer func() {
		_ = unix.IoctlSetTermios(int(os.Stdin.Fd()), unix.TCSETS, oldState)
		fmt.Println() // move to next line after input
	}()

	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(text), nil
}

func Select(label string, options []SelectOption) (SelectOption, error) {
	oldState, err := makeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return SelectOption{}, err
	}
	defer restore(int(os.Stdin.Fd()), oldState)

	selected := 0
	lines := 0

	render := func() {
		if lines > 0 {
			fmt.Printf("\033[%dA", lines)
			fmt.Print("\033[J")
		}

		fmt.Printf("%s%s?%s %s\n", ColorCyan, ColorBold, ColorReset, label)
		for i, option := range options {
			cursor := " "
			color := ColorDim
			if i == selected {
				cursor = "›"
				color = ColorGreen + ColorBold
			}

			fmt.Printf("  %s%s%s %s", color, cursor, ColorReset, option.Label)
			if option.Hint != "" {
				fmt.Printf(" %s%s%s", ColorDim, option.Hint, ColorReset)
			}
			fmt.Print("\n")
		}

		fmt.Printf("%sUse ↑ ↓ to move, Enter or Space to select.%s\n", ColorDim, ColorReset)
		lines = len(options) + 2
	}

	render()

	for {
		key, err := readKey()
		if err != nil {
			return SelectOption{}, err
		}

		switch key {
		case "up":
			if selected > 0 {
				selected--
			} else {
				selected = len(options) - 1
			}
			render()
		case "down":
			if selected < len(options)-1 {
				selected++
			} else {
				selected = 0
			}
			render()
		case "enter", "space":
			fmt.Print("\033[J")
			fmt.Printf("%s%s?%s %s %s%s%s\n", ColorCyan, ColorBold, ColorReset, label, ColorGreen, options[selected].Label, ColorReset)
			return options[selected], nil
		}
	}
}

func makeRaw(fd int) (*unix.Termios, error) {
	oldState, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return nil, err
	}

	newState := *oldState
	newState.Iflag &^= unix.ICRNL | unix.INLCR | unix.IXON
	newState.Lflag &^= unix.ECHO | unix.ICANON | unix.ISIG | unix.IEXTEN
	newState.Cc[unix.VMIN] = 1
	newState.Cc[unix.VTIME] = 0

	if err := unix.IoctlSetTermios(fd, unix.TCSETS, &newState); err != nil {
		return nil, err
	}

	return oldState, nil
}

func restore(fd int, state *unix.Termios) {
	if state != nil {
		_ = unix.IoctlSetTermios(fd, unix.TCSETS, state)
	}
}

func readKey() (string, error) {
	var buf [3]byte

	n, err := os.Stdin.Read(buf[:1])
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", nil
	}

	switch buf[0] {
	case '\r', '\n':
		return "enter", nil
	case ' ':
		return "space", nil
	case 27:
		if _, err := os.Stdin.Read(buf[1:3]); err != nil {
			return "", err
		}
		if buf[1] == '[' {
			switch buf[2] {
			case 'A':
				return "up", nil
			case 'B':
				return "down", nil
			}
		}
	}

	return "", nil
}
