# klicker-go Architecture

This document describes the architecture of klicker-go, a Go port of the Python klicker project.

## Design Principles

1. **Interface-based design** - All major components use Go interfaces for dependency injection
2. **Clean separation of concerns** - Four distinct phases in the automation loop
3. **Testability** - Interfaces allow mocking and fixture-based testing
4. **Memory safety** - Explicit management of GoCV Mat resources
5. **Error handling** - Explicit error returns, no panics in library code

## Package Overview

```
klicker-go/
├── cmd/klicker/          # CLI entry point
├── engine/               # Main loop orchestration
├── brain/                # Planning and memory
│   ├── base.go          # Planner interface, Observation, ActionPlan
│   ├── rule_planner.go  # YAML-driven planner
│   └── memory.go        # Session state tracking
├── vision/               # Perception
│   ├── capture/         # Frame sources
│   │   ├── base.go     # FrameSource interface
│   │   └── fixture.go  # File-based frame source
│   ├── detect/          # Template matching
│   │   └── template.go
│   └── diff.go          # Frame differencing
├── rules/                # Rule system
│   ├── schema.go        # Data structures
│   ├── loader.go        # YAML parsing
│   └── matcher.go       # Template matching + action resolution
├── operator/             # Action execution
│   ├── base.go          # ActionExecutor interface
│   └── recorded.go      # Dry-run recorder
└── instructions/         # User input
    ├── base.go          # InstructionSource interface
    └── cli_prompt.go    # Interactive prompt

```

## Data Flow

### The Tick Loop

```
┌─────────────────────────────────────────────────────────┐
│                    RunSession                            │
│                                                          │
│  ┌──────────┐    ┌──────────┐    ┌─────────┐           │
│  │ Frame    │───▶│ Vision   │───▶│ Brain   │           │
│  │ Source   │    │ (detect  │    │ (plan)  │           │
│  └──────────┘    │  diff)   │    └─────────┘           │
│                  └──────────┘         │                 │
│                                       ▼                 │
│                  ┌──────────┐    ┌─────────┐           │
│                  │ Memory   │◀───│Operator │           │
│                  │          │    │ (exec)  │           │
│                  └──────────┘    └─────────┘           │
└─────────────────────────────────────────────────────────┘
```

### Detailed Flow

1. **Frame Capture** (`vision/capture`)
   - `FrameSource.Frames()` yields `Frame` objects
   - Each `Frame` wraps a `gocv.Mat` with sequence number
   - Fixture mode: loads PNGs from disk
   - Live mode (future): screen capture via screenshot library

2. **Frame Diff** (`vision/diff.go`)
   - Compares current frame with previous
   - Returns `Delta` with changed pixel count and bounding box
   - First frame has `Delta = nil`

3. **Observation** (`brain/base.go`)
   - Combines `Frame` + `Delta`
   - Represents "what the system sees right now"

4. **Planning** (`brain/`)
   - `Planner.Plan(observation, goals) -> ActionPlan`
   - `RulePlanner`: matches templates, fires rules
   - Future `LearningPlanner`: ML-based decision making

5. **Rule Matching** (`rules/matcher.go`)
   - Loads template images
   - Runs OpenCV template matching
   - Returns `RuleMatch` with resolved actions
   - "center" targets → absolute (x,y) coordinates

6. **Execution** (`operator/`)
   - `ActionExecutor.Execute(action)`
   - `RecordedExecutor`: appends to list (dry-run)
   - Future `LiveExecutor`: robotgo mouse/keyboard

7. **Memory** (`brain/memory.go`)
   - Records all goals, observations, plans, actions
   - No persistence yet (RAM-only)
   - Future: sliding window, disk backing

## Key Interfaces

### FrameSource
```go
type FrameSource interface {
    Frames() <-chan Frame
    Close() error
}
```

Decouples frame origin from processing. Implementations:
- `FixtureFrameSource` - PNGs from disk
- (Future) `LiveFrameSource` - screen capture
- (Future) `VideoFrameSource` - video file

### Planner
```go
type Planner interface {
    Plan(observation Observation, goals []Goal) ActionPlan
}
```

Decouples decision logic from execution. Implementations:
- `RulePlanner` - YAML rules
- (Future) `LearningPlanner` - ML policy

### ActionExecutor
```go
type ActionExecutor interface {
    Execute(action Action) error
}
```

Decouples planning from side effects. Implementations:
- `RecordedExecutor` - list recorder
- (Future) `LiveExecutor` - robotgo

### InstructionSource
```go
type InstructionSource interface {
    Next() *Goal
}
```

Decouples user input from main loop. Implementations:
- `CLIPromptSource` - stdin
- (Future) `WebsocketSource` - remote control
- (Future) `ScriptSource` - batch automation

## Action Types

All implement the `Action` interface (marker interface):

```go
type ClickAction struct {
    Target ClickTarget  // "center" or absolute (x,y)
    Button string       // "left", "right", "middle"
}

type SleepAction struct {
    Seconds float64
}

type KeyPressAction struct {
    Key string
}
```

## Memory Management

### GoCV Mat Lifecycle

`gocv.Mat` objects must be explicitly closed to prevent memory leaks:

```go
// Bad - leaks memory
frame := gocv.IMRead("file.png", gocv.IMReadColor)
// ... use frame ...
// LEAK: Mat not closed

// Good - explicit cleanup
frame := gocv.IMRead("file.png", gocv.IMReadColor)
defer frame.Close()
```

**Ownership rules:**
1. Frame creator owns the Mat
2. `FrameSource.Frames()` channel yields frames; consumer must close
3. Engine calls `frame.Close()` after processing each tick
4. Template Mats are created and closed within `MatchRules()`

## Error Handling

### Strategy
- Return `error` as last value in multi-return functions
- No panics in library code (only in truly unrecoverable situations)
- Use typed errors (`RuleSyntaxError`) for parseable failures
- Wrap errors with context: `fmt.Errorf("context: %w", err)`

### Example
```go
rules, err := rules.LoadRules(path)
if err != nil {
    if syntaxErr, ok := err.(*rules.RuleSyntaxError); ok {
        // Handle parse error specifically
        fmt.Fprintf(os.Stderr, "Rule syntax error: %s\n", syntaxErr.Message)
    }
    return err
}
```

## Testing Strategy

### Unit Tests
Each package has `_test.go` files testing:
- Rule loading and parsing
- Template matching (with fixture images)
- Frame differencing
- Action resolution

### Integration Tests
Engine tests use:
- `FixtureFrameSource` with test PNGs
- `RecordedExecutor` to capture actions
- Assertion on expected firing sequence

### No Display Required
All tests run headless via:
- Fixture frames instead of live capture
- Recorded executor instead of live input
- OpenCV headless (no GUI dependencies)

## Future Extensions

### Live Mode (Phase 1 from TODO.md)
```go
// vision/capture/live.go
type LiveFrameSource struct {
    region image.Rectangle
    fps    int
}

// operator/live.go
type LiveExecutor struct {
    robot *robotgo.RobotGo
}
```

### Learning Planner (Phase 4)
```go
// brain/learning_planner.go
type LearningPlanner struct {
    policy *ml.Policy
    memory *Memory
}

func (lp *LearningPlanner) Plan(obs Observation, goals []Goal) ActionPlan {
    // Use goals to condition policy
    // Learn from memory history
}
```

### Memory Persistence
```go
// brain/json_memory.go
type JSONMemory struct {
    *Memory
    path string
}

func (jm *JSONMemory) Save() error
func LoadMemory(path string) (*JSONMemory, error)
```

## Performance Considerations

### Bottlenecks
1. **OpenCV template matching** - O(WH) per template
   - Mitigation: region scoping (Phase 3 #13)
   - Mitigation: multi-template match caching

2. **Frame diff computation** - O(pixels)
   - Already optimized: grayscale conversion + threshold
   - Future: GPU acceleration via GoCV CUDA

3. **Memory growth** - unbounded Memory append
   - Future: sliding window (keep last N observations)

### Optimizations Applied
- Channel-based frame streaming (vs loading all to memory)
- Explicit Mat cleanup (prevents CV memory leaks)
- Reuse of `gocv.Mat` storage where possible

## Comparison to Python Version

| Aspect | Python | Go |
|--------|--------|-----|
| **Dependencies** | numpy, opencv-python, click | GoCV, Cobra |
| **Concurrency** | GIL limits | Native goroutines |
| **Memory** | GC, refcounting | GC + explicit Mat cleanup |
| **Interfaces** | Protocol (typing) | Built-in interface |
| **Errors** | Exceptions | Explicit returns |
| **Immutability** | `frozen=True` dataclasses | Value types, const patterns |
| **Packaging** | pip, uv | go build |
| **Speed** | ~baseline | ~2-5x faster (CV-bound) |

## Code Style

- Follow `gofmt` formatting
- Use `golangci-lint` for static analysis
- Constructors: `NewXxx()` functions
- Interfaces: minimal, composable
- Errors: wrap with context
- Comments: package docs, exported symbols
