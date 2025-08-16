<div align="center">

# 🤖 gcommit

### AI-Powered Git Commit Message Generator

_Transform your git workflow with intelligent, beautiful commit messages_

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue?style=for-the-badge)](LICENSE)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-yellow?style=for-the-badge&logo=conventionalcommits)](https://conventionalcommits.org)

</div>

---

## 🌟 What is gcommit?

**gcommit** is a revolutionary AI-powered Git commit assistant that analyzes your staged changes and generates beautiful, conventional commit messages using Google Gemini. Say goodbye to generic commit messages and hello to meaningful, descriptive commits that tell the story of your code.

### ✨ Key Features

🤖 **AI-Powered Intelligence**

- Leverages Google Gemini to understand your code changes
- Generates contextually aware commit messages
- Learns from your codebase patterns and conventions

🎨 **Beautiful Terminal Experience**

- Stunning ASCII art banner and colorized output
- Interactive file selection with status indicators
- Smooth animations and progress indicators
- Professional UI components powered by Charm

📝 **Conventional Commits Standard**

- Automatically follows conventional commit format
- Supports gitmoji for expressive commit messages
- Includes proper subject, body, and footer sections
- Maintains consistent commit history

🔍 **Smart Code Analysis**

- Analyzes file types, change patterns, and scope
- Detects features, bug fixes, refactoring, and more
- Understands project context and dependencies
- Filters files using `.gcommitignore` patterns

⚡ **Developer-Friendly Features**

- Interactive mode for reviewing and editing messages
- Dry-run mode for testing without committing
- Graceful error handling with helpful guidance
- Configurable API key management
- Verbose mode for debugging

## 🚀 Installation

### Prerequisites

- Go 1.21 or higher
- Git installed and configured
- Google Gemini API key ([Get one here](https://makersuite.google.com/app/apikey))

### 📦 Quick Install

```bash
# Clone and build
git clone https://github.com/yourusername/gcommit.git
cd gcommit
go build -o gcommit.exe .

# Or install directly
go install github.com/yourusername/gcommit@latest
```

### 🔑 API Key Setup

1. **Get your Google Gemini API Key**

   - Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
   - Click "Create API Key"
   - Copy your new API key

2. **Configure gcommit** (choose your preferred method):

   **Option A: Environment Variable (Recommended)**

   ```bash
   # Windows
   set GEMINI_API_KEY=your-api-key-here

   # Linux/macOS
   export GEMINI_API_KEY=your-api-key-here
   ```

   **Option B: Command Line Flag**

   ```bash
   gcommit --api-key your-api-key-here
   ```

   **Option C: Configuration File**

   ```bash
   gcommit config set api-key your-api-key-here
   ```

### 🎯 Quick Start

```bash
# 1. Make some changes to your code
echo "console.log('Hello, World!');" > hello.js

# 2. Stage your changes
git add .

# 3. Let gcommit work its magic
gcommit
```

That's it! gcommit will analyze your changes and generate a beautiful commit message.

## 📖 Usage Guide

### 🎮 Interactive Mode (Default)

When you run `gcommit`, you'll experience a beautiful interactive workflow:

1. **File Selection** - Choose which files to stage with colorized status indicators
2. **AI Analysis** - Watch as gcommit analyzes your changes with a smooth spinner
3. **Message Review** - See the generated commit message in a beautiful box
4. **Final Decision** - Choose to use, edit, regenerate, or cancel

```bash
gcommit  # Interactive mode with full experience
```

### 🚀 Command Line Options

| Flag                | Description                     | Example               |
| ------------------- | ------------------------------- | --------------------- |
| `-k, --api-key`     | Google Gemini API key           | `gcommit -k your-key` |
| `-d, --dry-run`     | Generate without committing     | `gcommit --dry-run`   |
| `-i, --interactive` | Enable/disable interactive mode | `gcommit -i=false`    |
| `-v, --verbose`     | Show detailed output            | `gcommit --verbose`   |
| `-h, --help`        | Show help message               | `gcommit --help`      |

### 💡 Usage Examples

**🔍 Preview Mode (Safe Testing)**

```bash
# See what gcommit would generate without making any commits
gcommit --dry-run --verbose
```

**⚡ Quick Commit**

```bash
# Skip interactive review (use with caution)
gcommit --interactive=false
```

**🛠️ Development & Debugging**

```bash
# Get detailed information about the process
gcommit --verbose --dry-run
```

**🔑 One-time API Key**

```bash
# Use API key without setting environment variable
gcommit --api-key your-gemini-api-key-here
```

### 📋 Typical Workflow

```bash
# 1. Make your code changes
vim src/main.go

# 2. Stage the files you want to commit
git add src/main.go

# 3. Run gcommit
gcommit

# 4. Review the generated message
# ✨ Interactive prompt appears with options:
#   ✅ Use as-is
#   ✏️  Edit message
#   🔄 Regenerate
#   ❌ Cancel

# 5. Confirm and commit!
```

## 🎯 How gcommit Works

<div align="center">

```mermaid
graph TD
    A[📁 Stage Files] --> B[🔍 Analyze Changes]
    B --> C[🤖 AI Processing]
    C --> D[📝 Generate Message]
    D --> E[✨ Interactive Review]
    E --> F[✅ Commit]

    style A fill:#e1f5fe
    style B fill:#f3e5f5
    style C fill:#e8f5e8
    style D fill:#fff3e0
    style E fill:#fce4ec
    style F fill:#e0f2f1
```

</div>

### 🔄 The Magic Behind the Scenes

1. **🔍 Smart Analysis**

   - Examines your staged git diff line by line
   - Identifies file types, patterns, and change scope
   - Detects features, bug fixes, refactoring, and more

2. **🤖 AI Processing**

   - Sends context-rich prompts to Google Gemini
   - Leverages advanced language models for understanding
   - Generates human-like, contextually aware messages

3. **📝 Message Generation**

   - Follows conventional commit standards automatically
   - Includes proper subject, body, and footer sections
   - Uses your git user signature for authenticity

4. **✨ Interactive Experience**
   - Beautiful terminal UI with colors and animations
   - Review, edit, or regenerate options
   - Graceful error handling and helpful guidance

## 📝 Commit Message Examples

gcommit generates messages following the [Conventional Commits](https://www.conventionalcommits.org/) specification with gitmoji support:

### 🎨 Generated Message Structure

```
🎉 feat(auth): implement OAuth2 authentication system

Add comprehensive OAuth2 authentication flow supporting Google and GitHub
providers. This includes token validation, user profile fetching, and
session management.

Changes made:
- Implement OAuth2 flow with Google and GitHub providers
- Add token validation and refresh mechanisms
- Create user profile fetching and caching
- Add session management with secure storage

Signed-off-by: Your Name <your.email@example.com>
```

### 🏷️ Supported Commit Types

| Type       | Emoji | Description      | Example                                        |
| ---------- | ----- | ---------------- | ---------------------------------------------- |
| `feat`     | ✨    | New features     | `✨ feat(api): add user authentication`        |
| `fix`      | 🐛    | Bug fixes        | `🐛 fix(auth): resolve token expiration issue` |
| `docs`     | 📝    | Documentation    | `📝 docs(readme): update installation guide`   |
| `style`    | 🎨    | Code formatting  | `🎨 style(css): improve button styling`        |
| `refactor` | ♻️    | Code refactoring | `♻️ refactor(utils): simplify date helpers`    |
| `test`     | 🧪    | Testing          | `🧪 test(auth): add unit tests for login`      |
| `chore`    | 🔧    | Maintenance      | `🔧 chore(deps): update dependencies`          |
| `perf`     | ⚡    | Performance      | `⚡ perf(api): optimize database queries`      |
| `ci`       | 🚀    | CI/CD            | `🚀 ci(github): add automated testing`         |
| `build`    | 📦    | Build system     | `📦 build(webpack): update configuration`      |

## 🏗️ Architecture & Project Structure

<div align="center">

```
📦 gcommit/
├── 🚀 main.go                    # Application entry point
├── 📋 go.mod                     # Go module & dependencies
├── 🎯 .gcommitignore            # Files to exclude from analysis
├── 📖 README.md                  # This beautiful documentation
│
├── 🎮 cmd/                       # Command-line interface
│   ├── root.go                  # Main command & workflow orchestration
│   └── config.go                # Configuration management commands
│
└── 🔧 internal/                  # Core application logic
    ├── 🤖 ai/                   # AI integration layer
    │   └── gemini.go            # Google Gemini API client
    ├── 🎨 banner/               # Beautiful ASCII art & branding
    │   └── banner.go            # Terminal banners & visual elements
    ├── ⚙️  config/              # Configuration management
    │   └── config.go            # Settings & API key handling
    ├── 📁 git/                  # Git operations & analysis
    │   └── git.go               # Git commands & diff analysis
    ├── 🚫 ignore/               # File filtering system
    │   └── ignore.go            # .gcommitignore pattern matching
    ├── 💭 prompt/               # AI prompt engineering
    │   └── prompt.go            # Intelligent prompt generation
    └── ✨ ui/                   # Terminal user interface
        └── ui.go                # Interactive components & styling
```

</div>

### 🧩 Component Overview

- **🎮 CLI Layer**: Cobra-powered command interface with beautiful help and error handling
- **🤖 AI Integration**: Smart Google Gemini integration with context-aware prompting
- **🎨 UI Components**: Charm-powered terminal UI with colors, spinners, and interactive forms
- **📁 Git Operations**: Comprehensive git analysis including diffs, status, and commit operations
- **🚫 Smart Filtering**: `.gcommitignore` support for excluding files from analysis
- **⚙️ Configuration**: Flexible API key and settings management

## 🤝 Contributing

We welcome contributions! Here's how you can help make gcommit even better:

### 🛠️ Development Setup

```bash
# 1. Fork and clone the repository
git clone https://github.com/yourusername/gcommit.git
cd gcommit

# 2. Install dependencies
go mod download

# 3. Set up your development environment
export GEMINI_API_KEY=your-development-api-key

# 4. Run in development mode
go run . --help

# 5. Test your changes
go run . --dry-run --verbose
```

### 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Test specific package
go test ./internal/git/
```

### 📝 Contribution Guidelines

1. **🐛 Bug Reports**: Use GitHub issues with detailed reproduction steps
2. **✨ Feature Requests**: Describe the use case and expected behavior
3. **🔧 Pull Requests**:
   - Fork the repo and create a feature branch
   - Write tests for new functionality
   - Ensure all tests pass
   - Update documentation as needed
   - Follow conventional commit messages (practice what we preach!)

### 🎯 Areas for Contribution

- **🌐 Language Support**: Add support for more programming languages
- **🎨 UI Enhancements**: Improve terminal interface and user experience
- **🤖 AI Improvements**: Enhance prompt engineering and message quality
- **📊 Analytics**: Add commit message quality metrics
- **🔌 Integrations**: Support for other AI providers or git hosting platforms

## 🔧 Configuration & Advanced Usage

### 📁 .gcommitignore File

Create a `.gcommitignore` file in your repository root to exclude files from analysis:

```gitignore
# Exclude compiled binaries
*.exe
*.dll
*.so

# Exclude log files
*.log
logs/

# Exclude large assets
*.zip
*.tar.gz
*.png
*.jpg

# Exclude specific files
config/secrets.json
.env
```

### ⚙️ Configuration Management

```bash
# Set API key in config file
gcommit config set api-key your-api-key-here

# View current configuration
gcommit config get api-key

# Reset configuration
gcommit config reset
```

### 🎨 Customization Options

gcommit supports different commit message styles:

- **GitmojiStyle** (default): Includes emojis and detailed formatting
- **ConventionalStyle**: Clean conventional commits without emojis
- **DetailedStyle**: Extended descriptions with comprehensive context

## 🐛 Troubleshooting & FAQ

<details>
<summary><strong>🔑 "API key required" error</strong></summary>

**Solution:**

- Set environment variable: `export GEMINI_API_KEY=your-key`
- Use command flag: `gcommit --api-key your-key`
- Configure permanently: `gcommit config set api-key your-key`

</details>

<details>
<summary><strong>👤 "Git user identity not configured" error</strong></summary>

**Solution:**

```bash
git config --global user.name "Your Name"
git config --global user.email "you@example.com"
```

</details>

<details>
<summary><strong>📁 "Not a git repository" error</strong></summary>

**Solution:**

- Ensure you're in a git repository: `git status`
- Initialize git if needed: `git init`
- Clone an existing repo: `git clone <url>`

</details>

<details>
<summary><strong>📝 "No staged changes found" error</strong></summary>

**Solution:**

- Stage your changes: `git add .` or `git add <specific-files>`
- Check status: `git status`
- Use dry-run to test: `gcommit --dry-run`

</details>

<details>
<summary><strong>🌐 AI generation fails or times out</strong></summary>

**Solution:**

- Check internet connection
- Verify API key validity at [Google AI Studio](https://makersuite.google.com/app/apikey)
- Check API quota and billing
- Try with `--verbose` for detailed error information
- Use `--dry-run` to test without committing

</details>

### 🆘 Getting Help

If you need assistance:

1. **📖 Check Documentation**: Review this README thoroughly
2. **🔍 Enable Verbose Mode**: Run `gcommit --verbose --dry-run` for detailed output
3. **🐛 Report Issues**: Open a [GitHub issue](https://github.com/yourusername/gcommit/issues) with:
   - Operating system and version
   - Go version (`go version`)
   - Full command you ran
   - Complete error message
   - Steps to reproduce

## 📄 License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments & Credits

- **[Google Gemini](https://ai.google.dev/)** - Powering our AI capabilities
- **[Cobra](https://github.com/spf13/cobra)** - Elegant CLI framework
- **[Charm](https://charm.sh/)** - Beautiful terminal UI components
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** - Terminal styling magic
- **[Huh](https://github.com/charmbracelet/huh)** - Interactive forms and prompts
- **[Conventional Commits](https://www.conventionalcommits.org/)** - Commit message standards
- **[Gitmoji](https://gitmoji.dev/)** - Expressive commit emojis

## 🌟 Star History

If you find gcommit useful, please consider giving it a star! ⭐

<div align="center">

---

**Made with ❤️, 🤖 AI, and lots of ☕**

_Transform your git workflow • One commit at a time_

**[⭐ Star on GitHub](https://github.com/yourusername/gcommit)** • **[🐛 Report Issues](https://github.com/yourusername/gcommit/issues)** • **[💡 Request Features](https://github.com/yourusername/gcommit/issues/new)**

</div>
