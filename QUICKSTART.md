# klicker-go Quickstart

Get klicker-go running in 5 minutes.

## 1. Prerequisites (One-Time Setup)

### Install Go
```bash
brew install go  # macOS
# or
sudo apt install golang-go  # Ubuntu
```

### Install OpenCV
```bash
brew install opencv  # macOS
# or
sudo apt-get install libopencv-dev  # Ubuntu
```

## 2. Build klicker-go

```bash
cd ~/klicker-go
go mod download
make build
```

✅ Binary created: `./klicker`

## 3. Run Your First Automation

### Create test files:

**rules.yml:**
```yaml
version: 1
rules:
  - name: example
    when:
      template: button.png
      threshold: 0.9
    do:
      - click: {target: center}
```

**Get fixtures:**
```bash
# Take screenshot → save as frame1.png
# Take screenshot of a button → save as button.png
```

### Run:
```bash
./klicker run --frame frame1.png --rules rules.yml
```

**Output:** JSON with matched rules and actions

## 4. Common Commands

```bash
# Run with multiple frames
./klicker run --frame f1.png --frame f2.png --rules rules.yml

# Interactive prompt
./klicker prompt

# Run tests
make test

# Format code
make fmt

# Build for all platforms
make build-all
```

## 5. Example Rules

### Click button when visible
```yaml
version: 1
rules:
  - name: click-ok
    when:
      template: ok-button.png
      threshold: 0.9
    do:
      - click: {target: center, button: left}
```

### Multi-step workflow
```yaml
version: 1
rules:
  - name: login
    when:
      template: login-btn.png
      threshold: 0.85
    do:
      - click: {target: center}
      - sleep: 0.5
      - key_press: tab
      - key_press: enter
```

### Absolute positioning
```yaml
version: 1
rules:
  - name: click-coords
    when:
      template: marker.png
      threshold: 0.9
    do:
      - click: {target: [100, 200], button: right}
```

## 6. Troubleshooting

### "cannot find package gocv"
```bash
# Ensure OpenCV installed
pkg-config --modversion opencv4

# Re-download
go mod download
```

### "template not found"
```bash
# Check paths relative to rules.yml location
ls button.png  # Must exist
```

### Build fails
```bash
# Clean and rebuild
make clean
make build
```

## 7. Next Steps

- Read [README.md](README.md) for full documentation
- See [ARCHITECTURE.md](ARCHITECTURE.md) for design details
- Check [examples/](examples/) for more rule files
- Compare with Python version at [github.com/shaw-s-yu/klicker](https://github.com/shaw-s-yu/klicker)

## 8. File Locations

```
~/klicker-go/
├── klicker              ← Binary (after make build)
├── rules.yml            ← Your rules
├── frame1.png           ← Test screenshot
├── button.png           ← Template to match
└── Makefile             ← Build commands
```

## Quick Reference

| Task | Command |
|------|---------|
| Build | `make build` |
| Test | `make test` |
| Run | `./klicker run --frame X.png --rules Y.yml` |
| Help | `./klicker --help` |
| Clean | `make clean` |

That's it! 🚀
