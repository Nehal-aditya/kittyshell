# 🐱 KittyShell - Futuristic CLI Shell

A minimal, futuristic command-line shell written in Go. Perfect for a sleek terminal experience with built-in command execution and a cat-themed aesthetic.

## Features

- 🎨 **Colorful Futuristic UI** - Cyan/magenta themed prompt and output
- ⚡ **Command Execution** - Run Windows commands seamlessly
- 📁 **Directory Navigation** - Built-in `cd`, `pwd`, `ls`/`dir`
- 🎯 **Intuitive Prompt** - Shows current directory with custom styling
- 🆘 **Help System** - Type `help` for available commands

## Building

```bash
go build -o kittyshell.exe
```

## Running

```bash
./kittyshell.exe
```

## Available Commands

| Command | Description |
|---------|-------------|
| `help` | Show help message |
| `clear` / `cls` | Clear screen |
| `cd <path>` | Change directory |
| `pwd` | Print working directory |
| `ls` / `dir` | List directory contents |
| `time` | Show current time |
| `exit` / `quit` | Exit the shell |
| Any Windows command | Execute directly |

## Requirements

- Go 1.21 or higher
- Windows OS (uses Windows-specific commands)

## Future Enhancements

- [ ] Shell history
- [ ] Autocomplete
- [ ] Syntax highlighting
- [ ] Custom themes
- [ ] Plugin system
- [ ] AI integration

## License

MIT
