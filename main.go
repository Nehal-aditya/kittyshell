package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

var (
	cyan    = color.New(color.FgCyan, color.Bold).SprintFunc()
	magenta = color.New(color.FgMagenta).SprintFunc()
	green   = color.New(color.FgGreen).SprintFunc()
	yellow  = color.New(color.FgYellow).SprintFunc()
	red     = color.New(color.FgRed).SprintFunc()
	blue    = color.New(color.FgBlue).SprintFunc()
)

var commandHistory []string
var historyIndex = -1

func main() {
	printWelcome()
	runShell()
}

func printWelcome() {
	fmt.Println()
	fmt.Println(cyan("╔════════════════════════════════════════╗"))
	fmt.Println(cyan("║") + magenta("   🐱 KittyShell - Futuristic CLI   ") + cyan("║"))
	fmt.Println(cyan("║") + magenta("        Welcome, Commander!         ") + cyan("║"))
	fmt.Println(cyan("╚════════════════════════════════════════╝"))
	fmt.Println()
}

func runShell() {
	reader := bufio.NewReader(os.Stdin)

	for {
		printPrompt()

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(red("Error reading input"))
			continue
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		handleCommand(input)
	}
}

func printPrompt() {
	wd, _ := os.Getwd()
	shortPath := shortenPath(wd)
	fmt.Print(cyan("kitty") + magenta("@") + green(shortPath) + magenta(" ❯ "))
}

func shortenPath(path string) string {
	if len(path) > 30 {
		parts := strings.Split(path, "\\")
		if len(parts) > 0 {
			return "~\\" + parts[len(parts)-1]
		}
	}
	return path
}

func handleCommand(input string) {
	commandHistory = append(commandHistory, input)

	parts := strings.FieldsFunc(input, func(r rune) bool {
		return r == ' '
	})
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]

	switch cmd {
	case "exit", "quit":
		printExit()
		os.Exit(0)
	case "help":
		printHelp()
	case "clear", "cls":
		clearScreen()
	case "cd":
		handleCD(parts)
	case "pwd":
		wd, _ := os.Getwd()
		fmt.Println(green(wd))
	case "ls", "dir":
		handleLS(parts)
	case "time":
		fmt.Println(cyan(time.Now().Format("2006-01-02 15:04:05")))
	case "echo":
		handleEcho(parts)
	case "mkdir":
		handleMkdir(parts)
	case "rmdir":
		handleRmdir(parts)
	case "rm":
		handleRm(parts)
	case "cp", "copy":
		handleCopy(parts)
	case "mv", "move":
		handleMove(parts)
	case "touch":
		handleTouch(parts)
	case "cat", "type":
		handleCat(parts)
	case "whoami":
		handleWhoami()
	case "hostname":
		handleHostname()
	case "date":
		fmt.Println(cyan(time.Now().Format("Monday, January 2, 2006")))
	case "env":
		handleEnv()
	case "find":
		handleFind(parts)
	case "grep":
		handleGrep(parts)
	case "history":
		handleHistory()
	case "wc":
		handleWc(parts)
	case "tree":
		handleTree(parts)
	case "unzip", "extract":
		handleUnzip(parts)
	case "zip":
		handleZip(parts)
	case "ping":
		handlePing(parts)
	case "ipconfig":
		executeCommand("cmd", "/c", "ipconfig")
	case "tasklist":
		executeCommand("cmd", "/c", "tasklist")
	case "kill":
		handleKill(parts)
	default:
		executeShellCommand(input)
	}
}

func handleCD(parts []string) {
	if len(parts) < 2 {
		home, _ := os.UserHomeDir()
		os.Chdir(home)
		return
	}
	err := os.Chdir(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
	}
}

func executeShellCommand(input string) {
	cmd := exec.Command("cmd", "/c", input)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			fmt.Println(red("Error: command not found - " + input))
		}
	}
}

func executeCommand(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func clearScreen() {
	cmd := exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
	printWelcome()
}

func printHelp() {
	fmt.Println()
	fmt.Println(cyan("╔═══════════════════════════════════════════════════════════════╗"))
	fmt.Println(cyan("║") + magenta("                  KittyShell - Command Reference                  ") + cyan("║"))
	fmt.Println(cyan("╚═══════════════════════════════════════════════════════════════╝"))
	fmt.Println()

	categories := map[string][]struct {
		cmd  string
		desc string
	}{
		"Navigation": {
			{"cd <path>", "Change directory"},
			{"pwd", "Print working directory"},
			{"ls/dir [path]", "List directory contents"},
			{"tree [path]", "Display directory tree"},
		},
		"File Operations": {
			{"touch <file>", "Create a new file"},
			{"cat/type <file>", "Display file contents"},
			{"cp/copy <src> <dst>", "Copy files"},
			{"mv/move <src> <dst>", "Move files"},
			{"mkdir <dir>", "Create directory"},
			{"rmdir <dir>", "Remove empty directory"},
			{"rm <file>", "Delete file"},
		},
		"Utilities": {
			{"echo <text>", "Print text"},
			{"find <path> <name>", "Search for files"},
			{"grep <text> <file>", "Search in file"},
			{"wc <file>", "Count lines/words/chars"},
			{"history", "Show command history"},
		},
		"System Info": {
			{"whoami", "Show current user"},
			{"hostname", "Show computer name"},
			{"date", "Show current date"},
			{"time", "Show current time"},
			{"env", "Show environment variables"},
			{"ipconfig", "Show IP configuration"},
			{"tasklist", "List running processes"},
		},
		"Archives": {
			{"zip <dst> <files>", "Create zip archive"},
			{"unzip/extract <file>", "Extract zip archive"},
		},
		"Network": {
			{"ping <host>", "Ping a host"},
		},
		"Process": {
			{"kill <pid>", "Terminate process by ID"},
		},
		"Other": {
			{"help", "Show this help message"},
			{"clear/cls", "Clear screen"},
			{"exit/quit", "Exit the shell"},
		},
	}

	for category, commands := range categories {
		fmt.Println(blue("▶ " + category))
		for _, c := range commands {
			fmt.Printf("  %s%-30s%s %s\n", magenta("["), yellow(c.cmd), magenta("]"), green(c.desc))
		}
		fmt.Println()
	}
}

func printExit() {
	fmt.Println()
	fmt.Println(cyan("╔════════════════════════════════════════╗"))
	fmt.Println(cyan("║") + magenta("   Thanks for using KittyShell! 👋    ") + cyan("║"))
	fmt.Println(cyan("╚════════════════════════════════════════╝"))
	fmt.Println()
}
