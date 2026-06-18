# Python to Go Porting Notes

This document describes the translation decisions made when porting klicker from Python to Go.

## Language Feature Mappings

### Python → Go Equivalents

| Python | Go | Notes |
|--------|-----|-------|
| `Protocol` | `interface` | Go interfaces are structural |
| `@dataclass(frozen=True)` | `struct` | Immutability via value semantics |
| `tuple[Action, ...]` | `[]Action` | Go slices, pass-by-value for immutability |
| `Path` | `string` | Go uses string paths, `filepath` package for ops |
| `None` | `nil` / `*Type` | Use pointers for optional values |
| `numpy.ndarray` | `gocv.Mat` | OpenCV Mat, requires explicit cleanup |
| `raise ValueError` | `return error` | Explicit error returns |
| `Iterator[Frame]` | `<-chan Frame` | Go channels for iterators |
| `def frames(self)` | `Frames() <-chan Frame` | Methods start uppercase (exported) |
| `property` | `func (f *Frame) Width() int` | Methods for computed properties |

### Module Structure

**Python:**
```python
src/klicker/
  rules/
    __init__.py
    schema.py
    loader.py
```

**Go:**
```go
rules/
  schema.go      // types
  loader.go      // parsing
  matcher.go     // matching logic
```

No `__init__.py` needed; Go packages are directories.

## Type System Differences

### Optional Values

**Python:**
```python
delta: Delta | None = None
```

**Go:**
```go
Delta *vision.Delta  // nil means None
```

### Union Types / Sum Types

**Python:**
```python
Action = Union[ClickAction, SleepAction, KeyPressAction]
```

**Go:**
```go
type Action interface {
    isAction()  // Marker method
}

type ClickAction struct { ... }
func (ClickAction) isAction() {}
```

Marker interfaces enable closed sum types.

### Generic Sequences

**Python:**
```python
def plan(self, goals: Sequence[Goal]) -> ActionPlan:
```

**Go:**
```go
func (rp *RulePlanner) Plan(goals []instructions.Goal) ActionPlan {
```

Go uses concrete slice types (`[]T`) instead of generics for simple cases.

## Memory Management

### NumPy Arrays vs GoCV Mats

**Python:**
```python
frame = cv2.imread("file.png")
# GC handles cleanup automatically
```

**Go:**
```go
frame := gocv.IMRead("file.png", gocv.IMReadColor)
defer frame.Close()  // MUST explicitly close
```

**Critical difference:** GoCV Mats are not managed by Go's GC. Forgetting `Close()` causes memory leaks.

### Ownership Transfer

**Python:**
```python
def frames(self) -> Iterator[Frame]:
    for path in self._paths:
        yield Frame(image=cv2.imread(str(path)), sequence=i)
        # Caller owns the numpy array now
```

**Go:**
```go
func (f *FixtureFrameSource) Frames() <-chan Frame {
    ch := make(chan Frame)
    go func() {
        for i, path := range f.paths {
            img := gocv.IMRead(path, gocv.IMReadColor)
            ch <- Frame{Image: img, Sequence: i}
            // Caller MUST close img when done
        }
        close(ch)
    }()
    return ch
}
```

Rule: **channel receiver owns the Mat and must close it.**

## Error Handling

### Exceptions → Errors

**Python:**
```python
def load_rules(path: Path) -> list[Rule]:
    with path.open() as f:
        data = yaml.safe_load(f)  # May raise
    return _parse_document(data)  # May raise
```

**Go:**
```go
func LoadRules(path string) ([]Rule, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    // ... parse ...
    return rules, nil
}
```

Every failure point returns `(result, error)` tuple.

### Custom Exceptions

**Python:**
```python
class RuleSyntaxError(ValueError):
    pass

raise RuleSyntaxError("bad rule")
```

**Go:**
```go
type RuleSyntaxError struct {
    Message string
}

func (e *RuleSyntaxError) Error() string {
    return e.Message
}

return &RuleSyntaxError{Message: "bad rule"}
```

Implements `error` interface via `Error()` method.

## Concurrency

### Iterators → Channels

**Python:**
```python
def frames(self) -> Iterator[Frame]:
    for path in self._paths:
        yield Frame(...)
```

**Go:**
```go
func (f *FixtureFrameSource) Frames() <-chan Frame {
    ch := make(chan Frame)
    go func() {
        defer close(ch)
        for _, path := range f.paths {
            ch <- Frame{...}
        }
    }()
    return ch
}
```

Goroutine + channel replaces generator.

### Thread Safety

Python's GIL serializes access; Go has no GIL. In current implementation:
- Each `RunSession` processes frames sequentially
- No shared mutable state between goroutines
- Channel semantics provide sync

Future live mode with multiple region watchers will need:
- `sync.Mutex` for shared state
- Or: per-region goroutines with isolated state

## Testing Differences

### Pytest → Go testing

**Python:**
```python
def test_load_rules():
    rules = load_rules("test.yml")
    assert len(rules) == 2
    assert rules[0].name == "click"
```

**Go:**
```go
func TestLoadRules(t *testing.T) {
    rules, err := LoadRules("test.yml")
    if err != nil {
        t.Fatalf("LoadRules failed: %v", err)
    }
    if len(rules) != 2 {
        t.Errorf("expected 2 rules, got %d", len(rules))
    }
    if rules[0].Name != "click" {
        t.Errorf("expected name 'click', got %q", rules[0].Name)
    }
}
```

Differences:
- `assert` → `t.Errorf()` / `t.Fatalf()`
- Fixtures via `t.TempDir()`
- Run with `go test ./...`

## Dependency Changes

### Python Dependencies

```toml
dependencies = [
    "numpy==1.26.4",
    "opencv-python-headless==4.10.0.84",
    "pyyaml==6.0.2",
    "click==8.1.7",
]
```

### Go Dependencies

```go
require (
    gocv.io/x/gocv v0.35.0           // OpenCV bindings
    gopkg.in/yaml.v3 v3.0.1          // YAML parsing
    github.com/spf13/cobra v1.8.0    // CLI framework
)
```

**Installation:**
- Python: `uv sync` or `pip install`
- Go: `go mod download` (after installing OpenCV system library)

## CLI Framework

### Click → Cobra

**Python:**
```python
@click.group()
def main():
    """klicker: screen automation"""

@main.command("run")
@click.option("--frame", multiple=True)
def run_command(frame):
    ...
```

**Go:**
```go
var rootCmd = &cobra.Command{
    Use:   "klicker",
    Short: "screen automation",
}

var runCmd = &cobra.Command{
    Use:   "run",
    RunE:  runCommand,
}

func init() {
    runCmd.Flags().StringSliceVar(&frames, "frame", ...)
    rootCmd.AddCommand(runCmd)
}
```

Both support subcommands, flags, help generation.

## Serialization

### Python dataclasses → JSON

**Python:**
```python
from dataclasses import asdict
json.dumps(asdict(obj))
```

**Go:**
```go
// Manual serialization
func serializeAction(action Action) map[string]interface{} {
    switch a := action.(type) {
    case ClickAction:
        return map[string]interface{}{
            "click": map[string]interface{}{
                "target": ...,
                "button": a.Button,
            },
        }
    // ...
    }
}
```

Go doesn't have reflection-based `asdict()`. Options:
1. Manual serialization (used here)
2. JSON tags + `json.Marshal()` (works for flat structs)
3. Code generation (overkill for this project)

## Performance Characteristics

| Operation | Python | Go | Notes |
|-----------|--------|-----|-------|
| **Startup time** | ~50-200ms | ~5-20ms | Go binary, no interpreter |
| **Template match** | ~10-50ms | ~10-50ms | OpenCV-bound, similar |
| **Frame diff** | ~5-15ms | ~5-15ms | OpenCV-bound |
| **Rule matching** | ~1ms | ~0.2ms | Go type dispatch faster |
| **Memory footprint** | ~50-100MB | ~20-40MB | No interpreter overhead |

## Migration Path

### Adding a New Feature

**Step 1:** Add to Python version first
- Validate design with tests
- Get user feedback
- Refine API

**Step 2:** Port to Go
- Translate types (schema.go)
- Translate logic (loader.go, matcher.go)
- Port tests
- Verify parity with Python

### Keeping in Sync

- Python is **reference implementation**
- Go follows Python design decisions
- Breaking changes documented in both READMEs

## Known Limitations

### Python Features Not Ported

1. **`LearningPlanner`** - Not implemented (raises `NotImplementedError` in Python too)
2. **Live capture/executor** - Stub only (same as Python v1 skeleton)
3. **Memory persistence** - RAM-only (same as Python)

### Go-Specific Additions

1. **Makefile** - Build automation (Python uses `uv` commands)
2. **Explicit Mat cleanup** - Required for GoCV
3. **Channel-based iteration** - More idiomatic than iterator protocol

## Best Practices for Future Ports

1. **Start with types** - Port `schema.go` first, defines data model
2. **Pure logic next** - `loader.go`, `matcher.go` have no I/O dependencies
3. **I/O last** - `capture/`, `operator/` interact with system
4. **Test at every step** - Port tests alongside code
5. **Maintain parity** - Same behavior, not same implementation

## References

- Python source: `github.com/shaw-s-yu/klicker`
- GoCV docs: `gocv.io`
- Cobra docs: `github.com/spf13/cobra`
- Go idioms: `github.com/golang/go/wiki/CodeReviewComments`
