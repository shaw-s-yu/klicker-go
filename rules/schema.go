package rules

import "path/filepath"

// Trigger defines the condition under which a rule fires.
// For v1, the only supported trigger is a template match.
type Trigger struct {
	Template  string  // Path to template PNG file
	Threshold float64 // Match score threshold (0.0-1.0)
}

// Action is the interface for all action types
type Action interface {
	isAction()
}

// ClickAction represents a mouse click
type ClickAction struct {
	Target ClickTarget
	Button string // "left", "right", or "middle"
}

func (ClickAction) isAction() {}

// ClickTarget can be either "center" or absolute coordinates
type ClickTarget struct {
	IsCenterString bool   // true if target is "center"
	Center         string // "center" literal
	X              int    // absolute X coordinate
	Y              int    // absolute Y coordinate
}

// NewCenterTarget creates a target pointing to match center
func NewCenterTarget() ClickTarget {
	return ClickTarget{
		IsCenterString: true,
		Center:         "center",
	}
}

// NewAbsoluteTarget creates a target at specific coordinates
func NewAbsoluteTarget(x, y int) ClickTarget {
	return ClickTarget{
		IsCenterString: false,
		X:              x,
		Y:              y,
	}
}

// SleepAction represents a pause
type SleepAction struct {
	Seconds float64
}

func (SleepAction) isAction() {}

// KeyPressAction represents a keyboard input
type KeyPressAction struct {
	Key string
}

func (KeyPressAction) isAction() {}

// Rule represents a single automation rule
type Rule struct {
	Name string
	When Trigger
	Do   []Action
}

// ResolveTemplatePath makes template paths absolute relative to base directory
func (r *Rule) ResolveTemplatePath(baseDir string) {
	if !filepath.IsAbs(r.When.Template) {
		r.When.Template = filepath.Join(baseDir, r.When.Template)
	}
}
