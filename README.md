# 🐱 KittyShell - Futuristic CLI Shell

A comprehensive, feature-rich command-line shell written in Go. A sleek and powerful terminal experience with 30+ built-in commands and futuristic cat-themed aesthetic.

## Features

- 🎨 **Colorful Futuristic UI** - Cyan/magenta themed prompt with Unicode borders
- ⚡ **30+ Built-in Commands** - File operations, system info, utilities, and more
- 📁 **Complete File Management** - Create, copy, move, delete, and view files
- 🌳 **Directory Tree** - Beautiful tree visualization of directory structure
- 🔍 **Search & Filter** - Find files and grep through contents
- 📊 **Text Analysis** - Word count, line count, character count
- 🌐 **Network Tools** - Ping, IP configuration
- 📦 **Archive Support** - Zip and unzip files
- 📜 **Command History** - Keeps track of all commands
- 🔧 **System Integration** - Direct access to Windows commands

## Building

```bash
go build -o kittyshell.exe
```

## Running

```bash
./kittyshell.exe
```

## Command Categories

### 🧭 Navigation
| Command | Description |
|---------|-------------|
| `cd <path>` | Change directory |
| `pwd` | Print working directory |
| `ls` / `dir [path]` | List directory contents |
| `tree [path]` | Display directory tree with Unicode art |

### 📄 File Operations
| Command | Description |
|---------|-------------|
| `touch <file>` | Create a new file |
| `cat` / `type <file>` | Display file contents |
| `cp` / `copy <src> <dst>` | Copy files |
| `mv` / `move <src> <dst>` | Move/rename files |
| `rm <file>` | Delete file |
| `mkdir <dir>` | Create directory |
| `rmdir <dir>` | Remove empty directory |

### 🔧 Utilities
| Command | Description |
|---------|-------------|
| `echo <text>` | Print text to console |
| `find <path> [name]` | Search for files recursively |
| `grep <text> <file>` | Search text in file (case-insensitive) |
| `wc <file>` | Count lines, words, and characters |
| `history` | Show command history |

### 💻 System Information
| Command | Description |
|---------|-------------|
| `whoami` | Show current user and UID |
| `hostname` | Show computer name |
| `date` | Show current date |
| `time` | Show current time (HH:MM:SS) |
| `env` | Display all environment variables |
| `ipconfig` | Show network configuration |
| `tasklist` | List all running processes |

### 📦 Archives
| Command | Description |
|---------|-------------|
| `zip <dst> <files...>` | Create zip archive |
| `unzip` / `extract <file> [dst]` | Extract zip archive |

### 🌐 Network
| Command | Description |
|---------|-------------|
| `ping <host>` | Ping a host or IP address |

### 🛑 Process Management
| Command | Description |
|---------|-------------|
| `kill <pid>` | Terminate process by ID |

### 🎯 Other
| Command | Description |
|---------|-------------|
| `help` | Display comprehensive help menu |
| `clear` / `cls` | Clear the screen |
| `exit` / `quit` | Exit the shell |

## Examples

```bash
# Navigate and explore
cd ~/projects
ls
tree

# Create and manage files
touch README.md
echo "Hello KittyShell!" > hello.txt
cat hello.txt
cp hello.txt hello-backup.txt
mv hello-backup.txt backup/

# Search files
find . go
grep "main" main.go

# System info
whoami
hostname
ipconfig

# Text analysis
wc main.go

# Archive operations
zip backup.zip main.go README.md
unzip backup.zip extracted/

# View history
history
```

## Requirements

- Go 1.21 or higher
- Windows OS (currently optimized for Windows)
- PowerShell (for zip/unzip operations)

## Technical Details

- Uses `github.com/fatih/color` for colorized output
- Implements proper error handling for all operations
- Command history is maintained in memory during session
- Supports both forward and backward slash paths
- Graceful fallback to system commands if built-in command not found

## Future Enhancements

- [ ] Shell history persistence to file
- [ ] Autocomplete with TAB key
- [ ] Syntax highlighting
- [ ] Customizable themes
- [ ] Plugin system
- [ ] Command aliases
- [ ] Bash/Unix compatibility mode
- [ ] AI integration for smart suggestions

## License

MIT

