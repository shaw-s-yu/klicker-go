# klicker-go

Go port of [klicker](https://github.com/shaw-s-yu/klicker) - a screen-watch + rule-based action engine.

This is a direct translation of the Python implementation, maintaining the same architecture and logic.

## Architecture

Four top-level packages, each owning one phase of the perceive → think → act loop:

```
klicker-go/
  instructions/   #1 input — how the user tells klicker what to do
  vision/         #3 perception — pixels -> structured observations
  brain/          #2 cognition — observations + goals -> action plans
  operator/       #4 execution — actions out to the world
  rules/          data layer used by brain.RulePlanner
  engine/         RunSession orchestrates the loop
  cmd/            CLI commands (run, prompt)
```

## Dependencies

- **GoCV** (`gocv.io/x/gocv`) - OpenCV bindings for Go
- **Cobra** (`github.com/spf13/cobra`) - CLI framework
- **yaml.v3** (`gopkg.in/yaml.v3`) - YAML parsing

## Installation

### 1. Install OpenCV

**macOS:**
```bash
brew install opencv
```

**Ubuntu/Debian:**
```bash
sudo apt-get install libopencv-dev
```

### 2. Build klicker-go

```bash
go mod download
go build -o klicker ./cmd/klicker
```

## Usage

### Run fixture mode (headless)

```bash
./klicker run --frame tests/fixtures/frame1.png --rules my-rules.yml
```

Output: JSON history of per-frame fired rules and actions.

### Interactive prompt (skeleton)

```bash
./klicker prompt
```

## Rule Format

Same as Python version:

```yaml
version: 1
rules:
  - name: click-start-button
    when:
      template: path/to/button.png
      threshold: 0.9
    do:
      - click:
          target: center
          button: left
      - sleep: 0.5
```

## Development

### Run tests

```bash
go test ./...
```

### Project structure

- `rules/` - Schema, loader, matcher (YAML → Rule objects → template matching)
- `vision/` - Frame capture (base protocols + fixture implementation) and image processing (template detection, frame diff)
- `brain/` - Planner protocol, RulePlanner, Memory
- `operator/` - ActionExecutor protocol, RecordedExecutor
- `instructions/` - InstructionSource protocol, CLIPromptSource
- `engine/` - Main loop orchestration (RunSession)
- `cmd/klicker/` - CLI entry point

## Differences from Python version

- Go uses interfaces instead of Python's Protocol
- Image data uses GoCV's `gocv.Mat` instead of NumPy arrays
- Error handling is explicit with Go's error return pattern
- Immutability via value types and read-only patterns (no `frozen=True` needed)

## Status

✅ **Complete parity with Python v1 skeleton:**
- Rule loading from YAML
- Template matching via OpenCV
- Fixture frame source
- Recorded executor (dry-run)
- RulePlanner
- Memory tracking
- CLI `run` and `prompt` commands

⚠️ **Not yet implemented (same as Python):**
- Live screen capture (mss equivalent)
- Live operator (robotgo for mouse/keyboard)
- Learning planner
- Memory persistence

## License

Same as [klicker](https://github.com/shaw-s-yu/klicker)
