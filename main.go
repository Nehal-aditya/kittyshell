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

// File and Directory Handlers

func handleLS(parts []string) {
	path := "."
	if len(parts) > 1 {
		path = parts[1]
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}

	fmt.Println()
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("  %s%-40s%s\n", cyan("[DIR]"), magenta(entry.Name()), "")
		} else {
			info, _ := entry.Info()
			fmt.Printf("  %s%-40s%s %s\n", green("[FILE]"), entry.Name(), yellow(formatSize(info.Size())), "")
		}
	}
	fmt.Println()
}

func handleEcho(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: echo requires text"))
		return
	}
	text := strings.Join(parts[1:], " ")
	fmt.Println(cyan(text))
}

func handleMkdir(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: mkdir requires a directory name"))
		return
	}
	err := os.Mkdir(parts[1], 0755)
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Directory created: " + parts[1]))
}

func handleRmdir(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: rmdir requires a directory name"))
		return
	}
	err := os.Remove(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Directory removed: " + parts[1]))
}

func handleRm(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: rm requires a filename"))
		return
	}
	err := os.Remove(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ File deleted: " + parts[1]))
}

func handleCopy(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("Error: copy requires source and destination"))
		return
	}
	src, dst := parts[1], parts[2]

	data, err := os.ReadFile(src)
	if err != nil {
		fmt.Println(red("Error reading source: " + err.Error()))
		return
	}

	err = os.WriteFile(dst, data, 0644)
	if err != nil {
		fmt.Println(red("Error writing destination: " + err.Error()))
		return
	}
	fmt.Println(green("✓ File copied: " + src + " → " + dst))
}

func handleMove(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("Error: move requires source and destination"))
		return
	}
	src, dst := parts[1], parts[2]

	err := os.Rename(src, dst)
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ File moved: " + src + " → " + dst))
}

func handleTouch(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: touch requires a filename"))
		return
	}

	file, err := os.Create(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	defer file.Close()
	fmt.Println(green("✓ File created: " + parts[1]))
}

func handleCat(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: cat requires a filename"))
		return
	}

	data, err := os.ReadFile(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(string(data))
}

func handleWhoami() {
	user, err := user.Current()
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(cyan("User: " + user.Username))
	fmt.Println(cyan("UID: " + user.Uid))
}

func handleHostname() {
	hostname, err := os.Hostname()
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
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
		fmt.Println(red("Error: find requires a path"))
		return
	}

	path := parts[1]
	pattern := ""
	if len(parts) > 2 {
		pattern = parts[2]
	}

	fmt.Println()
	filepath.WalkDir(path, func(filePath string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if pattern == "" || strings.Contains(filePath, pattern) {
			if d.IsDir() {
				fmt.Printf("  %s %s\n", cyan("[DIR]"), filePath)
			} else {
				fmt.Printf("  %s %s\n", green("[FILE]"), filePath)
			}
		}
		return nil
	})
	fmt.Println()
}

func handleGrep(parts []string) {
	if len(parts) < 3 {
		fmt.Println(red("Error: grep requires text and filename"))
		return
	}

	searchText := parts[1]
	filePath := parts[2]

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}

	lines := strings.Split(string(data), "\n")
	fmt.Println()
	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(searchText)) {
			fmt.Printf("  %s Line %d: %s\n", green("✓"), i+1, yellow(line))
		}
	}
	fmt.Println()
}

func handleHistory() {
	fmt.Println()
	for i, cmd := range commandHistory {
		fmt.Printf("  %s%-4d%s %s\n", magenta("["), i+1, magenta("]"), cyan(cmd))
	}
	fmt.Println()
}

func handleWc(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: wc requires a filename"))
		return
	}

	data, err := os.ReadFile(parts[1])
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}

	lines := strings.Split(string(data), "\n")
	words := strings.Fields(string(data))
	chars := len(data)

	fmt.Println()
	fmt.Printf("  %sLines%s   : %s\n", cyan("["), cyan("]"), yellow(strconv.Itoa(len(lines))))
	fmt.Printf("  %sWords%s   : %s\n", cyan("["), cyan("]"), yellow(strconv.Itoa(len(words))))
	fmt.Printf("  %sChars%s   : %s\n", cyan("["), cyan("]"), yellow(strconv.Itoa(chars)))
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
		fmt.Println(red("Error: zip requires destination and files"))
		return
	}
	dst := parts[1]
	files := parts[2:]

	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Compress-Archive -Path %s -DestinationPath %s`,
			strings.Join(files, ","), dst))
	err := cmd.Run()
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Archive created: " + dst))
}

func handleUnzip(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: unzip requires a filename"))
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
		fmt.Println(red("Error: " + err.Error()))
		return
	}
	fmt.Println(green("✓ Archive extracted to: " + dst))
}

func handlePing(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: ping requires a hostname"))
		return
	}
	executeCommand("cmd", "/c", "ping", parts[1])
}

func handleKill(parts []string) {
	if len(parts) < 2 {
		fmt.Println(red("Error: kill requires a process ID"))
		return
	}
	cmd := exec.Command("taskkill", "/PID", parts[1], "/F")
	err := cmd.Run()
	if err != nil {
		fmt.Println(red("Error: " + err.Error()))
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
