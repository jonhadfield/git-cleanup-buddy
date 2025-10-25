# git-cleanup-buddy

A powerful terminal UI tool for managing Git branches with ease. Intelligently identify and safely delete merged, stale, and remote-deleted branches with a modern, intuitive interface.

## ✨ Features

### Branch Management
- 🔍 **Smart Scanning** - Automatically categorizes branches into:
  - **Merged** - Branches already merged into base branch (green)
  - **Remote Deleted** - Local branches with deleted remotes (yellow)
  - **Stale** - Branches inactive for configurable days (orange)
  - **Protected** - Branches that cannot be deleted (red with 🔒)

### Safe Deletion
- 🛡️ **Protected Branch Safety** - Automatic protection for:
  - Current branch
  - Base branch (main/master)
  - Configured protected branches
- ✅ **Confirmation Dialogs** - Always confirm before deletion
- 🔄 **Real-time Updates** - UI refreshes automatically after operations
- 🚫 **Dry-Run Mode** - Preview what would be deleted without executing

### Bulk Operations
- ☑️ **Multi-Select** - Select multiple branches with Space key
- 🗑️ **Bulk Delete** - Delete all selected branches at once
- 📊 **Progress Feedback** - See success/failure counts for batch operations

### Advanced Features
- 🔎 **Search/Filter** - Quickly find branches by name
- 📈 **Sorting** - Sort by name, date, or author
- 🔄 **Live Refresh** - Re-scan repository without restarting
- 📋 **Branch Details** - View full commit information

### Configuration
- ⚙️ **JSON Config** - Persistent settings in `~/.git-cleanup-buddy.json`
- 🎨 **Color-Coded** - Visual indicators for branch categories
- ⌨️ **Keyboard-Driven** - Efficient navigation with shortcuts

## 🚀 Installation

### From Source
```bash
git clone https://github.com/hadfielj/git-cleanup-buddy.git
cd git-cleanup-buddy
go build -o git-cleanup-buddy ./cmd/git-cleanup-buddy
```

### Using Go Install
```bash
go install github.com/hadfielj/git-cleanup-buddy/cmd/git-cleanup-buddy@latest
```

## 📖 Usage

### Basic Usage
```bash
# Run in current git repository
git-cleanup-buddy

# Specify repository path
git-cleanup-buddy --repo /path/to/repo
```

### Command-Line Options
```bash
# Dry-run mode (preview without deleting)
git-cleanup-buddy --dry-run

# Custom base branch for merge detection
git-cleanup-buddy --base-branch develop

# Custom stale threshold (days)
git-cleanup-buddy --stale-days 90

# Combine options
git-cleanup-buddy --repo ~/projects/myapp --dry-run --stale-days 30
```

## ⚙️ Configuration

Config file location: `~/.git-cleanup-buddy.json`

The config file is created automatically on first run with sensible defaults:

```json
{
  "baseBranch": "main",
  "staleDays": 60,
  "protectedBranches": [
    "main",
    "master",
    "develop",
    "production"
  ],
  "ui": {
    "defaultSort": "date"
  }
}
```

### Configuration Options

- **baseBranch** - Branch to check merges against (default: auto-detect main/master)
- **staleDays** - Days before a branch is considered stale (default: 60)
- **protectedBranches** - List of branch names that cannot be deleted
- **ui.defaultSort** - Default sort mode: "name", "date", or "author"

**Note:** Command-line flags override config file values.

## ⌨️ Keyboard Shortcuts

### Navigation
- `↑/↓` or `j/k` - Navigate up/down
- `Tab` - Switch between sidebar and branch list
- `Enter` - Select category or show branch details

### Branch Operations
- `d` - Delete selected branch
- `Space` - Toggle selection checkbox
- `x` - Delete all selected branches

### View Controls
- `/` - Open search dialog
- `s` - Cycle sort mode (date → name → author → date)
- `r` - Refresh repository scan
- `q` - Quit application

### In Dialogs
- `Enter` - Confirm action
- `Esc` or `q` - Close dialog/cancel

## 🎨 UI Guide

### Main Screen Layout
```
┌─────────────────────────────────────────────────────────┐
│ git-cleanup-buddy [Repo: /path/to/repo] [DRY-RUN MODE] │
├──────────────┬──────────────────────────────────────────┤
│              │ ☐  Branch Name   │ Last Updated │ Author │
│ Categories   ├──────────────────────────────────────────┤
│              │ ☑  🔒 main       │ 2024-12-01   │ You    │
│ > All (15)   │ ☐  feature/login│ 2024-11-15   │ John   │
│   Merged (5) │ ☑  old-feature  │ 2024-10-01   │ Sarah  │
│   Remote     │                                           │
│   Deleted(3) │                                           │
│   Stale (7)  │                                           │
└──────────────┴──────────────────────────────────────────┘
```

### Color Legend
- 🟢 **Green** - Merged branches (safe to delete)
- 🟡 **Yellow** - Remote-deleted branches (likely safe)
- 🟠 **Orange** - Stale branches (review needed)
- 🔴 **Red** - Protected branches (cannot delete)
- 🔒 **Lock icon** - Protected branch indicator

## 🛠️ Development

### Project Structure
```
git-cleanup-buddy/
├── cmd/git-cleanup-buddy/   # Main entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── git/                 # Git operations
│   ├── models/              # Data structures
│   ├── scanner/             # Branch scanning & categorization
│   └── ui/                  # Terminal UI components
├── go.mod
└── README.md
```

### Building from Source
```bash
# Clone repository
git clone https://github.com/hadfielj/git-cleanup-buddy.git
cd git-cleanup-buddy

# Build
go build -o git-cleanup-buddy ./cmd/git-cleanup-buddy

# Run
./git-cleanup-buddy
```

### Dependencies
- **Standard Library** - Most functionality uses Go stdlib
- **[tview](https://github.com/rivo/tview)** - Terminal UI framework (only external dependency)

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

MIT License - see LICENSE file for details

## 🙏 Acknowledgments

- Built with [tview](https://github.com/rivo/tview) for the excellent TUI framework
- Inspired by the need for efficient Git branch management

## 📬 Support

If you encounter any issues or have suggestions, please [open an issue](https://github.com/hadfielj/git-cleanup-buddy/issues) on GitHub.
