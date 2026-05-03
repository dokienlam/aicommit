package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	cReset  = "\033[0m"
	cBold   = "\033[1m"
	cDim    = "\033[2m"
	cRed    = "\033[31m"
	cGreen  = "\033[32m"
	cYellow = "\033[33m"
	cBlue   = "\033[34m"
	cMag    = "\033[35m"
	cCyan   = "\033[36m"
)

func colorize(s, color string) string {
	if !isTTY() {
		return s
	}
	return color + s + cReset
}

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

type Action int

const (
	ActionPick Action = iota
	ActionEdit
	ActionRegen
	ActionCancel
)

type Choice struct {
	Action  Action
	Message string
	Index   int
}

func PickMessage(suggestions []string, in io.Reader, out io.Writer) (Choice, error) {
	if len(suggestions) == 0 {
		return Choice{Action: ActionCancel}, errors.New("no suggestions")
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, colorize("? Pick a commit message:", cBold))
	for i, s := range suggestions {
		fmt.Fprintf(out, "  %s %s\n", colorize(fmt.Sprintf("%d)", i+1), cCyan), s)
	}
	fmt.Fprintln(out, colorize("  e) edit one manually", cDim))
	fmt.Fprintln(out, colorize("  r) regenerate", cDim))
	fmt.Fprintln(out, colorize("  q) cancel", cDim))
	fmt.Fprint(out, colorize("> ", cBold))

	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return Choice{Action: ActionCancel}, err
	}
	choice := strings.ToLower(strings.TrimSpace(line))

	switch choice {
	case "", "1":
		return Choice{Action: ActionPick, Message: suggestions[0], Index: 0}, nil
	case "q", "quit", "exit", "n", "no":
		return Choice{Action: ActionCancel}, nil
	case "r", "regen", "regenerate":
		return Choice{Action: ActionRegen}, nil
	case "e", "edit":
		idx := 0
		if len(suggestions) > 1 {
			fmt.Fprintf(out, "Edit which (1-%d, default 1)? ", len(suggestions))
			ln, _ := reader.ReadString('\n')
			if n, err := strconv.Atoi(strings.TrimSpace(ln)); err == nil && n >= 1 && n <= len(suggestions) {
				idx = n - 1
			}
		}
		edited, err := EditInEditor(suggestions[idx])
		if err != nil {
			return Choice{Action: ActionCancel}, err
		}
		if strings.TrimSpace(edited) == "" {
			return Choice{Action: ActionCancel}, errors.New("empty message after edit")
		}
		return Choice{Action: ActionEdit, Message: edited, Index: idx}, nil
	}

	if n, err := strconv.Atoi(choice); err == nil && n >= 1 && n <= len(suggestions) {
		return Choice{Action: ActionPick, Message: suggestions[n-1], Index: n - 1}, nil
	}
	fmt.Fprintln(out, colorize("invalid choice", cRed))
	return PickMessage(suggestions, in, out)
}

func EditInEditor(initial string) (string, error) {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	tmp, err := os.CreateTemp("", "aicommit-*.txt")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(initial); err != nil {
		return "", err
	}
	tmp.Close()

	cmd := exec.Command(editor, tmp.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func PrintHeader(provider, model, style, lang string) {
	fmt.Print(colorize("✦ ", cMag))
	fmt.Print(colorize("aicommit", cBold))
	fmt.Printf(" %s %s %s %s\n",
		colorize(provider, cCyan),
		colorize(model, cDim),
		colorize("·", cDim),
		colorize(style+"/"+lang, cDim),
	)
}

func PrintSpinnerLine(msg string) {
	fmt.Println(colorize("⠋ "+msg, cYellow))
}

func PrintSuccess(msg string) {
	fmt.Println(colorize("✓ "+msg, cGreen))
}

func PrintError(err error) {
	fmt.Fprintln(os.Stderr, colorize("✗ "+err.Error(), cRed))
}
