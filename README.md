# 🐱 KittyShell - Modern Futuristic CLI Shell

A comprehensive, feature-rich command-line shell written in Go with modern Claude Code-inspired design. KittyShell combines sophisticated ANSI block art styling with powerful terminal UI design patterns to create a professional, visually appealing shell experience.

## ✨ Features

- 🎨 **Modern ANSI Block Art UI** - Claude Code-inspired professional design with box-drawing characters
- ⚡ **30+ Built-in Commands** - File operations, system info, utilities, and more
- 📊 **Styled Output** - Tables, panels, and formatted displays for all output
- 🎯 **Keyboard-First Design** - Efficient terminal navigation and interaction
- 📁 **Complete File Management** - Create, copy, move, delete, and view files
- 🌳 **Directory Tree Visualization** - Beautiful tree display of directory structure
- 🔍 **Advanced Search & Filter** - Find files and grep through contents with styled output
- 📈 **Rich Data Display** - Statistics, analytics, and formatted information
- 🌐 **Network Tools** - Ping, IP configuration management
- 📦 **Archive Support** - Zip and unzip file operations
- 📜 **Command History** - Track and display all executed commands
- 🔧 **System Integration** - Direct access to Windows command ecosystem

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

## Design Inspiration

KittyShell follows modern CLI design principles inspired by:
- **Claude Code CLI** - Professional box-drawing and styling with 3D beveled effects
- **Charm Bracelet** - Go's leading TUI/CLI framework (Bubble Tea, Lip Gloss)
- **Rich** - Python's approach to terminal styling and color management
- **Modern Terminal Applications** - Professional, user-friendly interfaces

### 3D Block Art Aesthetic

KittyShell uses a sophisticated 3D beveled design with:
- **Light-colored top borders** (▄▀) for highlight/beveled effect on all panels
- **Dark-colored bottom/shadow** (▄▀) for depth and shadow effects
- **Semantic color mapping**:
  - **Cyan** - Structure, borders, and framework
  - **Light Cyan** - Primary borders and 3D highlights
  - **Dark Cyan** - Inner padding for visual depth
  - **Green** - Success messages and files
  - **Yellow** - Data, statistics, and metadata
  - **Blue** - Headers, categories, and accents
  - **Magenta** - Directories and primary content
  - **Gray** - Shadow effects on bottom borders

The design emphasizes:
- **Visual Hierarchy** - Clear organization with 3D-styled boxes, separators, and sections
- **Depth Perception** - Beveled edges create a layered, modern aesthetic
- **Color Coding** - Semantic colors guide visual understanding
- **Progressive Disclosure** - Complex information revealed progressively
- **Keyboard Efficiency** - All features accessible via keyboard
- **Responsive Layout** - Adapts to terminal width while maintaining visual integrity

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

## Modern UI Examples

### Welcome Screen
```
╔═══════════════════════════════════════════════════════════════════╗
║ ███████████████████████████████████████████████████████           ║
║ ███  ██  ███  ████████  ███  ██   ██  █████   ███  ███           ║
║ ██   ██  ██    ██        ██   ████ ██  ██  ██  ██                ║
║ ██   ██  ██    ██████    ██   ██ ██ ██  █████   ███              ║
║ ██   ██  ██    ██        ██   ██  ███   ██  ██    ███            ║
║ ███████████████████████████████████████████████████████           ║
║                                                                   ║
║                 v1.0  ·  Futuristic CLI Shell                    ║
║                                                                   ║
╠═══════════════════════════════════════════════════════════════════╣
║ ▶ Press Ctrl+H for help  │  Type 'help' for commands             ║
╚═══════════════════════════════════════════════════════════════════╝
```

### File Listing
```
╭──────────────────────────────────────────────────────────────╮
│  TYPE  │  NAME                    │  SIZE                   │
├──────────────────────────────────────────────────────────────┤
│ DIR    │ projects/                │                         │
│ FILE   │ README.md                │ 2.5KB                   │
│ FILE   │ main.go                  │ 18.3KB                  │
╰──────────────────────────────────────────────────────────────╯
```

### Search Results
```
╔════════════════════════════════════════════════════════════════╗
║  Search results for: "function"                                ║
╠════════════════════════════════════════════════════════════════╣
║ [ 12]  func handleLS(parts []string) {
║ [ 45]  func handleGrep(parts []string) {
║ [ 89]  func printWelcome() {
╠════════════════════════════════════════════════════════════════╣
║  Found: 3                                                      ║
╚════════════════════════════════════════════════════════════════╝
```

### Prompt Design
```
╭─ ~/projects/kittyshell ─╮
╰→ 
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

