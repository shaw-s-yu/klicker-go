# klicker-go File Index

Complete guide to all files in this repository.

## 📚 Documentation (Start Here)

| File | Purpose | Read When |
|------|---------|-----------|
| **[QUICKSTART.md](QUICKSTART.md)** | 5-minute getting started guide | First time user |
| **[README.md](README.md)** | Project overview, features, usage | Understanding what klicker-go does |
| **[SETUP.md](SETUP.md)** | Detailed installation guide | Installing dependencies |
| **[ARCHITECTURE.md](ARCHITECTURE.md)** | Design deep-dive | Contributing or understanding internals |
| **[PORTING_NOTES.md](PORTING_NOTES.md)** | Python→Go translation guide | Coming from Python version |
| **[TRANSLATION_SUMMARY.md](TRANSLATION_SUMMARY.md)** | Complete porting summary | Verifying parity with Python |

## 🏗️ Build System

| File | Purpose |
|------|---------|
| **[go.mod](go.mod)** | Go dependencies |
| **[Makefile](Makefile)** | Build automation (build, test, clean) |
| **[.gitignore](.gitignore)** | Git ignore rules |

## 💻 Source Code

### CLI Entry Point
```
cmd/klicker/
└── main.go                 # CLI commands (run, prompt), flag parsing
```

### Engine (Main Loop)
```
engine/
└── engine.go               # Tick(), Run(), RunSession()
```

### Brain (Planning)
```
brain/
├── base.go                 # Planner interface, Observation, ActionPlan
├── rule_planner.go         # YAML-driven planner implementation
└── memory.go               # Session state tracking
```

### Vision (Perception)
```
vision/
├── capture/
│   ├── base.go            # FrameSource interface
│   └── fixture.go         # PNG-based frame source (tests)
├── detect/
│   └── template.go        # OpenCV template matching
└── diff.go                 # Frame differencing
```

### Rules (Automation Logic)
```
rules/
├── schema.go               # Rule, Trigger, Action types
├── loader.go               # YAML parsing
├── matcher.go              # Template matching + action resolution
└── loader_test.go          # Unit tests
```

### Operator (Action Execution)
```
operator/
├── base.go                 # ActionExecutor interface
└── recorded.go             # Dry-run recorder (for tests)
```

### Instructions (User Input)
```
instructions/
├── base.go                 # InstructionSource interface, Goal
└── cli_prompt.go           # Interactive prompt
```

## 📝 Examples

```
examples/
└── simple-rules.yml        # Sample automation rules
```

## 📊 Package Dependency Graph

```
cmd/klicker (main.go)
    ↓
├── engine/
│   ├── brain/
│   │   ├── instructions/
│   │   └── rules/
│   ├── operator/
│   │   └── rules/
│   └── vision/
│       ├── vision/capture/
│       └── vision/detect/
│
├── rules/
│   └── vision/detect/
│
└── instructions/
```

**No circular dependencies** - clean architecture

## 🧪 Testing

| File | Tests |
|------|-------|
| `rules/loader_test.go` | Rule loading, YAML parsing, error cases |

**Run all tests:**
```bash
make test
```

**Add more tests:**
```bash
# Create <package>/<file>_test.go
touch vision/diff_test.go
touch engine/engine_test.go
```

## 🔧 Key Files Explained

### `rules/schema.go`
- **What:** Data structures for rules, triggers, actions
- **Why:** Defines the domain model
- **Key types:** `Rule`, `Trigger`, `ClickAction`, `SleepAction`, `KeyPressAction`

### `rules/loader.go`
- **What:** YAML file → Rule objects
- **Why:** User-authored rules need parsing
- **Key functions:** `LoadRules()`, `parseRule()`, `parseTrigger()`

### `rules/matcher.go`
- **What:** Rule matching against frames
- **Why:** Core automation logic
- **Key functions:** `MatchRules()`, `resolveAction()`

### `vision/detect/template.go`
- **What:** OpenCV template matching
- **Why:** Find UI elements in screenshots
- **Key functions:** `FindTemplate()` (wraps `gocv.MatchTemplate`)

### `vision/diff.go`
- **What:** Frame-to-frame change detection
- **Why:** Detect UI state changes
- **Key functions:** `FrameDiff()` (pixel delta + bounding box)

### `brain/rule_planner.go`
- **What:** Observation → ActionPlan conversion
- **Why:** Decides what to do based on what's seen
- **Key functions:** `Plan()` (matches rules, builds action list)

### `engine/engine.go`
- **What:** Main automation loop
- **Why:** Orchestrates perceive → think → act cycle
- **Key functions:** `RunSession()`, `Run()`, `Tick()`

### `cmd/klicker/main.go`
- **What:** CLI interface
- **Why:** User-facing commands
- **Commands:** `run` (fixture mode), `prompt` (interactive)

## 📦 External Dependencies

### Direct (in go.mod)
- **gocv.io/x/gocv** - OpenCV bindings for Go
- **gopkg.in/yaml.v3** - YAML parsing
- **github.com/spf13/cobra** - CLI framework

### System (install separately)
- **OpenCV 4.x** - Computer vision library
- **Go 1.21+** - Go compiler

## 🗂️ File Size Reference

```
Total lines by package:
- rules/        ~450 lines (schema, loader, matcher, tests)
- vision/       ~250 lines (capture, detect, diff)
- brain/        ~150 lines (planner, memory)
- engine/       ~110 lines (main loop)
- cmd/klicker/  ~180 lines (CLI)
- operator/     ~30 lines (executor interface)
- instructions/ ~70 lines (prompt source)

Total: ~1,240 lines of Go code
Total: ~600 lines of documentation
```

## 🎯 Common Tasks → Files to Edit

| Task | Files to Modify |
|------|-----------------|
| Add new action type | `rules/schema.go`, `rules/loader.go`, `operator/` |
| Change rule schema | `rules/schema.go`, `rules/loader.go`, examples/ |
| Improve template matching | `vision/detect/template.go` |
| Add live screen capture | Create `vision/capture/live.go` |
| Add live mouse/keyboard | Create `operator/live.go` |
| Change CLI flags | `cmd/klicker/main.go` |
| Modify planning logic | `brain/rule_planner.go` |
| Add tests | Create `<package>/<file>_test.go` |

## 🚀 Build Outputs

After `make build`:
```
./klicker                   # Main binary (current platform)
```

After `make build-all`:
```
bin/
├── klicker-darwin-amd64    # Intel Mac
├── klicker-darwin-arm64    # Apple Silicon Mac
├── klicker-linux-amd64     # Linux x86_64
└── klicker-windows-amd64.exe
```

## 📖 Reading Order for New Contributors

1. **[QUICKSTART.md](QUICKSTART.md)** - Get it running
2. **[README.md](README.md)** - Understand features
3. **[rules/schema.go](rules/schema.go)** - Core data types
4. **[engine/engine.go](engine/engine.go)** - Main loop
5. **[ARCHITECTURE.md](ARCHITECTURE.md)** - Full design
6. **[PORTING_NOTES.md](PORTING_NOTES.md)** - If coming from Python

## 🔍 Finding Specific Functionality

| Looking for | File |
|-------------|------|
| YAML parsing | `rules/loader.go` |
| Template matching | `vision/detect/template.go` |
| Frame difference | `vision/diff.go` |
| Rule firing | `rules/matcher.go` |
| Main loop | `engine/engine.go` |
| CLI commands | `cmd/klicker/main.go` |
| Data types | `rules/schema.go`, `brain/base.go` |
| Memory tracking | `brain/memory.go` |
| Tests | `rules/loader_test.go` |

## 📝 Documentation Standards

All exported functions/types have doc comments:
```go
// LoadRules parses a YAML rule file into Rule objects.
// Template paths are resolved relative to the rule file's directory.
func LoadRules(path string) ([]Rule, error)
```

Package docs at top of each package's main file.

## 🧭 Navigation Tips

### By functionality:
- **Input:** `instructions/`, `vision/capture/`
- **Processing:** `vision/detect/`, `vision/diff.go`, `brain/`, `rules/`
- **Output:** `operator/`, `brain/memory.go`
- **Orchestration:** `engine/`
- **Interface:** `cmd/klicker/`

### By abstraction level:
- **High-level:** `cmd/klicker/`, `engine/`
- **Mid-level:** `brain/`, `rules/`
- **Low-level:** `vision/`, `operator/`, `instructions/`

---

**Total files:** 25 Go files + 6 markdown docs + 1 example + build files

**Complete architecture** from CLI to OpenCV, ready to run!
