package main

import (
	"bufio"
	"fmt"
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
	cyan      = color.New(color.FgCyan, color.Bold).SprintFunc()
	lightCyan = color.New(color.FgCyan).SprintFunc()
	darkCyan  = color.New(color.FgBlack, color.BgCyan).SprintFunc()
	magenta   = color.New(color.FgMagenta).SprintFunc()
	green     = color.New(color.FgGreen).SprintFunc()
	yellow    = color.New(color.FgYellow).SprintFunc()
	red       = color.New(color.FgRed).SprintFunc()
	blue      = color.New(color.FgBlue).SprintFunc()
	white     = color.New(color.FgWhite).SprintFunc()
	gray      = color.New(color.FgBlack, color.Bold).SprintFunc()
)

var commandHistory []string

func main() {
	printWelcome()
	runShell()
}

func printWelcome() {
	fmt.Println()
	// 3D beveled top border with highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))

	// 3D logo section with beveled sides
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("▄▄") + cyan("███████████████████████████████████████████████████████") + white("▄▄") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("██") + cyan("███  ██  ███  ████████  ███  ██   ██  █████   ███  ███") + white("██") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("██") + cyan("██   ██  ██    ██        ██   ████ ██  ██  ██  ██      ") + white("██") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("██") + cyan("██   ██  ██    ██████    ██   ██ ██ ██  █████   ███    ") + white("██") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("██") + cyan("██   ██  ██    ██        ██   ██  ███   ██  ██    ███  ") + white("██") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + white("▀▀") + cyan("███████████████████████████████████████████████████████") + white("▀▀") + darkCyan(" ") + lightCyan("║\n"))

	// Info section with 3D depth
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("                                                               ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("                 v1.0  ·  Futuristic CLI Shell                  ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("                                                               ") + darkCyan(" ") + lightCyan("║\n"))

	// 3D separator with beveled edges
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))

	// Instructions with highlight
	fmt.Print(lightCyan("║") + darkCyan(" ") + cyan(" ▶ Press Ctrl+H for help  │  Type 'help' for commands           ") + darkCyan(" ") + lightCyan("║\n"))

	// 3D beveled bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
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
	// 3D beveled prompt with light blocks for highlight
	fmt.Print(lightCyan("╭") + white("▀") + lightCyan("─") + white("▀") + cyan(" ") + green(shortPath) + cyan(" ") + white("▀") + lightCyan("─") + white("▀") + lightCyan("╮\n"))
	fmt.Print(lightCyan("╰") + white("▄") + lightCyan("→ "))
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
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println(red("Error: " + err.Error()))
			return
		}
		if err := os.Chdir(home); err != nil {
			fmt.Println(red("Error: " + err.Error()))
		}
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
	if err := cmd.Run(); err != nil {
		fmt.Println(red("Error: " + err.Error()))
	}
}

func clearScreen() {
	cmd := exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		fmt.Println(red("Error: " + err.Error()))
	}
	printWelcome()
}

func printHelp() {
	fmt.Println()
	// 3D top border with highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + magenta("                       COMMAND REFERENCE                          ") + darkCyan(" ") + lightCyan("║\n"))
	// 3D separator
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))
	fmt.Println()

	categories := map[string][]struct {
		cmd  string
		desc string
	}{
		"NAVIGATION": {
			{"cd <path>", "Change directory"},
			{"pwd", "Print working directory"},
			{"ls/dir [path]", "List directory contents"},
			{"tree [path]", "Display directory tree"},
		},
		"FILE OPERATIONS": {
			{"touch <file>", "Create a new file"},
			{"cat/type <file>", "Display file contents"},
			{"cp/copy <src> <dst>", "Copy files"},
			{"mv/move <src> <dst>", "Move files"},
			{"mkdir <dir>", "Create directory"},
			{"rmdir <dir>", "Remove empty directory"},
			{"rm <file>", "Delete file"},
		},
		"UTILITIES": {
			{"echo <text>", "Print text"},
			{"find <path> <name>", "Search for files"},
			{"grep <text> <file>", "Search in file"},
			{"wc <file>", "Count lines/words/chars"},
			{"history", "Show command history"},
		},
		"SYSTEM INFO": {
			{"whoami", "Show current user"},
			{"hostname", "Show computer name"},
			{"date", "Show current date"},
			{"time", "Show current time"},
			{"env", "Show environment variables"},
			{"ipconfig", "Show IP configuration"},
			{"tasklist", "List running processes"},
		},
		"ARCHIVES": {
			{"zip <dst> <files>", "Create zip archive"},
			{"unzip/extract <file>", "Extract zip archive"},
		},
		"NETWORK": {
			{"ping <host>", "Ping a host"},
		},
		"PROCESS": {
			{"kill <pid>", "Terminate process by ID"},
		},
		"OTHER": {
			{"help", "Show this help message"},
			{"clear/cls", "Clear screen"},
			{"exit/quit", "Exit the shell"},
		},
	}

	for category, commands := range categories {
		fmt.Print(lightCyan("║") + darkCyan(" ") + blue("▌ "+category) + lightCyan("\n"))
		for _, c := range commands {
			fmt.Printf("%s%s%s%-30s %s%s\n", lightCyan("║"), darkCyan(" "), yellow(c.cmd), "", green(c.desc), lightCyan(""))
		}
		fmt.Println()
	}
	// 3D separator with highlight
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("  💡 Pro tip: Use Ctrl+C to cancel any command safely           ") + darkCyan(" ") + lightCyan("║\n"))
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
	fmt.Println()
}

func printExit() {
	fmt.Println()
	// 3D top border with highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("                                                               ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("              Thank you for using KittyShell! 👋                 ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("                                                               ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("           Your session productivity stats:                    ") + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("           Commands executed: "+strconv.Itoa(len(commandHistory))) + yellow(strings.Repeat(" ", 32)) + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("                                                               ") + darkCyan(" ") + lightCyan("║\n"))
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
	fmt.Println()
}

// File and Directory Handlers

func handleLS(parts []string) {
	path := "."
	if len(parts) > 1 {
		path = parts[1]
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}

	fmt.Println()
	// 3D top border with beveled highlight
	fmt.Print(lightCyan("╭") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╮\n"))
	fmt.Print(lightCyan("│") + darkCyan(" ") + magenta("  TYPE") + darkCyan(" ") + lightCyan("│") + magenta("  NAME") + darkCyan("                    ") + lightCyan("│") + magenta("  SIZE") + darkCyan("          ") + lightCyan("│\n"))
	// 3D separator
	fmt.Print(lightCyan("├") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("┤\n"))

	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("%s%s %s %-45s%s %s\n", lightCyan("│"), darkCyan(" "), blue("DIR "), magenta(entry.Name()+"/"), darkCyan(" "), lightCyan("│"))
		} else {
			info, _ := entry.Info()
			sizeStr := yellow(formatSize(info.Size()))
			fmt.Printf("%s%s %s %-45s%s %s\n", lightCyan("│"), darkCyan(" "), green("FILE"), entry.Name(), sizeStr, lightCyan("│"))
		}
	}
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╰") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╯\n"))
	fmt.Println()
}

func handleEcho(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: echo requires text"))
		return
	}
	text := strings.Join(parts[1:], " ")
	fmt.Println(text)
}

func handleMkdir(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: mkdir requires a directory name"))
		return
	}
	err := os.Mkdir(parts[1], 0755)
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Created directory: " + parts[1]))
}

func handleRmdir(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: rmdir requires a directory name"))
		return
	}
	err := os.Remove(parts[1])
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Removed directory: " + parts[1]))
}

func handleRm(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: rm requires a filename"))
		return
	}
	err := os.Remove(parts[1])
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Deleted file: " + parts[1]))
}

func handleCopy(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("ERROR: copy requires source and destination"))
		return
	}
	src, dst := parts[1], parts[2]

	data, err := os.ReadFile(src)
	if err != nil {
		fmt.Println(red("ERROR reading source: " + err.Error()))
		return
	}

	err = os.WriteFile(dst, data, 0644)
	if err != nil {
		fmt.Println(red("ERROR writing destination: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Copied: " + src + " → " + dst))
}

func handleMove(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("ERROR: move requires source and destination"))
		return
	}
	src, dst := parts[1], parts[2]

	err := os.Rename(src, dst)
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Moved: " + src + " → " + dst))
}

func handleTouch(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: touch requires a filename"))
		return
	}

	file, err := os.Create(parts[1])
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Println(red("ERROR: " + err.Error()))
		}
	}()
	fmt.Println(green("✓ Created file: " + parts[1]))
}

func handleCat(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: cat requires a filename"))
		return
	}

	data, err := os.ReadFile(parts[1])
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(string(data))
}

func handleWhoami() {
	user, err := user.Current()
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(cyan("User: " + user.Username))
	fmt.Println(cyan("UID:  " + user.Uid))
}

func handleHostname() {
	hostname, err := os.Hostname()
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(cyan("Hostname: " + hostname))
}

func handleEnv() {
	envVars := os.Environ()
	fmt.Println()
	for _, env := range envVars {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			fmt.Printf("  %s%s%s = %s\n", magenta("["), yellow(parts[0]), magenta("]"), cyan(parts[1]))
		}
	}
	fmt.Println()
}

func handleFind(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: find requires a path"))
		return
	}

	path := parts[1]
	pattern := ""
	if len(parts) > 2 {
		pattern = parts[2]
	}

	fmt.Println()
	if err := filepath.WalkDir(path, func(filePath string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if pattern == "" || strings.Contains(filePath, pattern) {
			if d.IsDir() {
				fmt.Printf("  %s %s\n", cyan("DIR"), magenta(filePath))
			} else {
				fmt.Printf("  %s %s\n", cyan("FILE"), filePath)
			}
		}
		return nil
	}); err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
	}
	fmt.Println()
}

func handleGrep(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("ERROR: grep requires text and filename"))
		return
	}

	searchText := parts[1]
	filePath := parts[2]

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}

	lines := strings.Split(string(data), "\n")
	fmt.Println()
	// 3D top border with beveled highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + magenta("  Search results for: \""+searchText+"\"") + darkCyan(" ") + lightCyan("║\n"))
	// 3D separator
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))

	found := 0
	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(searchText)) {
			found++
			fmt.Printf("%s%s %s%-3d%s  %s%s\n", lightCyan("║"), darkCyan(" "), blue("["), i+1, blue("]"), yellow(line), lightCyan(""))
		}
	}

	if found == 0 {
		fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("No matches found") + darkCyan(" ") + lightCyan("║\n"))
	}

	// 3D separator with highlight
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("  Found: "+strconv.Itoa(found)) + darkCyan(" ") + lightCyan("║\n"))
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
	fmt.Println()
}

func handleHistory() {
	fmt.Println()
	// 3D top border with beveled highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + magenta("                    COMMAND HISTORY                         ") + darkCyan(" ") + lightCyan("║\n"))
	// 3D separator
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))

	if len(commandHistory) == 0 {
		fmt.Print(lightCyan("║") + darkCyan(" ") + yellow("No commands in history") + darkCyan(" ") + lightCyan("║\n"))
	} else {
		for i, cmd := range commandHistory {
			num := fmt.Sprintf("%3d", i+1)
			fmt.Printf("%s%s %s  %s%s\n", lightCyan("║"), darkCyan(" "), blue(num), cyan(cmd), lightCyan(""))
		}
	}

	// 3D separator with highlight
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + green("  Total: "+strconv.Itoa(len(commandHistory))+" commands") + darkCyan(" ") + lightCyan("║\n"))
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
	fmt.Println()
}

func handleWc(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: wc requires a filename"))
		return
	}

	data, err := os.ReadFile(parts[1])
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}

	lines := strings.Split(string(data), "\n")
	words := strings.Fields(string(data))
	chars := len(data)

	fmt.Println()
	// 3D top border with beveled highlight
	fmt.Print(lightCyan("╔") + white("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╗\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + magenta("  File: "+parts[1]) + darkCyan(" ") + lightCyan("║\n"))
	// 3D separator
	fmt.Print(lightCyan("╠") + white("▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀") + lightCyan("╣\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + cyan("  Lines  : ") + yellow(fmt.Sprintf("%-6d", len(lines))) + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + cyan("  Words  : ") + yellow(fmt.Sprintf("%-6d", len(words))) + darkCyan(" ") + lightCyan("║\n"))
	fmt.Print(lightCyan("║") + darkCyan(" ") + cyan("  Chars  : ") + yellow(fmt.Sprintf("%-6d", chars)) + darkCyan(" ") + lightCyan("║\n"))
	// 3D bottom border with shadow
	fmt.Print(lightCyan("╚") + gray("▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄") + lightCyan("╝\n"))
	fmt.Println()
}

func handleTree(parts []string) {
	path := "."
	if len(parts) > 1 {
		path = parts[1]
	}

	fmt.Println()
	printTreeDir(path, 0)
	fmt.Println()
}

func printTreeDir(path string, depth int) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}

	for i, entry := range entries {
		indent := strings.Repeat("  ", depth)
		isLast := i == len(entries)-1
		prefix := "├─"
		if isLast {
			prefix = "└─"
		}

		if entry.IsDir() {
			fmt.Printf("%s%s %s/\n", indent, prefix, magenta(entry.Name()))
			nextPath := filepath.Join(path, entry.Name())
			printTreeDir(nextPath, depth+1)
		} else {
			fmt.Printf("%s%s %s\n", indent, prefix, cyan(entry.Name()))
		}
	}
}

func handleZip(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("ERROR: zip requires destination and files"))
		return
	}
	dst := parts[1]
	files := parts[2:]

	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Compress-Archive -Path %s -DestinationPath %s`,
			strings.Join(files, ","), dst))
	err := cmd.Run()
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Archive created: " + dst))
}

func handleUnzip(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: unzip requires a filename"))
		return
	}

	src := parts[1]
	dst := "."
	if len(parts) > 2 {
		dst = parts[2]
	}

	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Expand-Archive -Path %s -DestinationPath %s`, src, dst))
	err := cmd.Run()
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Archive extracted to: " + dst))
}

func handlePing(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: ping requires a hostname"))
		return
	}
	executeCommand("cmd", "/c", "ping", parts[1])
}

func handleKill(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("ERROR: kill requires a process ID"))
		return
	}
	cmd := exec.Command("taskkill", "/PID", parts[1], "/F")
	err := cmd.Run()
	if err != nil {
		fmt.Println(red("ERROR: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Process terminated: " + parts[1]))
}

func formatSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	size := float64(bytes)
	unitIndex := 0

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	return fmt.Sprintf("%.1f%s", size, units[unitIndex])
}
