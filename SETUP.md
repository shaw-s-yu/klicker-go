# klicker-go Setup Guide

Complete setup instructions for building and running klicker-go.

## Prerequisites

### 1. Install Go

**macOS:**
```bash
brew install go
```

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install golang-go
```

**Other platforms:** Download from https://go.dev/dl/

Verify installation:
```bash
go version  # Should show 1.21 or higher
```

### 2. Install OpenCV

klicker-go uses GoCV which requires OpenCV to be installed on your system.

**macOS:**
```bash
brew install opencv
```

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install libopencv-dev
```

**Fedora/RHEL:**
```bash
sudo dnf install opencv-devel
```

**Windows:**
Follow instructions at https://gocv.io/getting-started/windows/

Verify OpenCV installation:
```bash
pkg-config --modversion opencv4
```

### 3. Set Up Go Environment

Add to your `~/.bashrc` or `~/.zshrc`:
```bash
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
```

## Installation

### Option 1: Build from Source (Recommended)

```bash
# Clone the repository
cd ~/klicker-go  # Or wherever you cloned it

# Download dependencies
go mod download

# Build the binary
make build

# Verify build
./klicker --help
```

### Option 2: Install to GOPATH

```bash
cd ~/klicker-go
make install

# Binary now available as 'klicker' in PATH
klicker --help
```

## Quick Start

### 1. Create Test Fixtures

Create a simple test setup:

```bash
mkdir -p test-project/templates
cd test-project
```

Create `rules.yml`:
```yaml
version: 1
rules:
  - name: example-rule
    when:
      template: templates/button.png
      threshold: 0.9
    do:
      - click:
          target: center
          button: left
```

Add a template PNG (screenshot of a button) to `templates/button.png`.

### 2. Run Fixture Mode

```bash
# Create a test frame (screenshot)
# Save it as frame1.png

# Run klicker
klicker run --frame frame1.png --rules rules.yml
```

Expected output: JSON with matched rules and actions.

### 3. Try Interactive Prompt

```bash
klicker prompt
```

Type instructions and see them echoed back. Type `quit` or press Ctrl-D to exit.

## Development Setup

### Install Development Tools

```bash
# Install test coverage tool
go install golang.org/x/tools/cmd/cover@latest

# Install linter (optional)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Run Tests

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Run tests in a specific package
go test ./rules -v

# Run a specific test
go test ./rules -run TestLoadRules_ValidYAML -v
```

### Code Quality

```bash
# Format code
make fmt

# Run linter (if installed)
make lint
```

## Building for Multiple Platforms

```bash
# Build for all platforms
make build-all

# Results in bin/:
# - klicker-darwin-amd64 (Intel Mac)
# - klicker-darwin-arm64 (Apple Silicon Mac)
# - klicker-linux-amd64
# - klicker-windows-amd64.exe
```

## Troubleshooting

### "package gocv.io/x/gocv: cannot find package"

**Cause:** GoCV not installed or OpenCV not found.

**Fix:**
```bash
# Ensure OpenCV is installed
pkg-config --modversion opencv4

# Retry download
go mod download
```

### "ld: library not found for -lopencv_core"

**Cause:** OpenCV libraries not in linker path.

**Fix (macOS):**
```bash
export CGO_CPPFLAGS="-I/opt/homebrew/include"
export CGO_LDFLAGS="-L/opt/homebrew/lib"
```

Add to `~/.zshrc` for persistence.

**Fix (Linux):**
```bash
export PKG_CONFIG_PATH=/usr/local/lib/pkgconfig:$PKG_CONFIG_PATH
sudo ldconfig
```

### "could not load template ... for rule"

**Cause:** Template PNG not found or path is wrong.

**Fix:**
- Check template path in `rules.yml` is relative to rules file
- Verify PNG exists: `ls templates/button.png`
- Use absolute paths if needed

### Tests Fail with "fixture frame not found"

**Cause:** Test is looking for fixture PNGs that don't exist.

**Fix:**
```bash
# Create test fixtures directory
mkdir -p tests/fixtures

# Add test PNG files to tests/fixtures/
```

### Memory Leak / High Memory Usage

**Cause:** GoCV Mats not being closed.

**Fix:**
- Check all `gocv.Mat` variables have `defer mat.Close()`
- Review frame handling in engine loop
- Use `go test -memprofile=mem.out` to diagnose

## Project Structure After Setup

```
~/klicker-go/
├── bin/                  # Cross-compiled binaries (after make build-all)
├── cmd/klicker/          # CLI entry point
├── engine/               # Main loop
├── brain/                # Planning logic
├── vision/               # Computer vision
├── rules/                # Rule system
├── operator/             # Action execution
├── instructions/         # User input
├── examples/             # Sample rules files
├── tests/                # Test files (if added)
│   └── fixtures/        # Test PNGs
├── klicker               # Main binary (after make build)
├── go.mod                # Go dependencies
├── Makefile              # Build automation
└── README.md             # Documentation
```

## Usage Examples

### Example 1: Simple Click Automation

**rules.yml:**
```yaml
version: 1
rules:
  - name: click-ok
    when:
      template: ok-button.png
      threshold: 0.9
    do:
      - click: {target: center}
```

**Run:**
```bash
klicker run --frame screenshot.png --rules rules.yml
```

### Example 2: Multi-Action Workflow

**rules.yml:**
```yaml
version: 1
rules:
  - name: login-flow
    when:
      template: login-button.png
      threshold: 0.85
    do:
      - click: {target: center}
      - sleep: 0.5
      - key_press: tab
      - sleep: 0.2
      - key_press: enter
```

### Example 3: Multiple Frames

```bash
klicker run \
  --frame frame1.png \
  --frame frame2.png \
  --frame frame3.png \
  --rules automation.yml
```

## Next Steps

1. **Read ARCHITECTURE.md** - Understand the codebase structure
2. **Read PORTING_NOTES.md** - Learn about Python → Go translation
3. **Explore examples/** - See sample rule files
4. **Write custom rules** - Automate your own workflows
5. **Contribute** - Port Phase 1-3 features from TODO.md

## Getting Help

- **Go documentation:** `go doc <package>` (e.g., `go doc ./rules`)
- **GoCV examples:** https://gocv.io/
- **Python version:** https://github.com/shaw-s-yu/klicker
- **Issues:** File bugs at your repository

## Performance Tips

1. **Use lower thresholds carefully** - More false positives = slower
2. **Crop regions** - Smaller search areas = faster matching (Phase 3 feature)
3. **Close Mats** - Always defer frame.Close() to prevent leaks
4. **Profile if slow:**
   ```bash
   go test -cpuprofile=cpu.out ./...
   go tool pprof cpu.out
   ```

## Docker Build (Optional)

Create `Dockerfile`:
```dockerfile
FROM golang:1.21 AS builder

RUN apt-get update && apt-get install -y libopencv-dev

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o klicker ./cmd/klicker

FROM ubuntu:22.04
RUN apt-get update && apt-get install -y libopencv-dev
COPY --from=builder /app/klicker /usr/local/bin/

ENTRYPOINT ["klicker"]
```

Build:
```bash
docker build -t klicker-go .
docker run --rm klicker-go --help
```
