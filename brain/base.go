package brain

import (
	"github.com/shaw-s-yu/klicker-go/instructions"
	"github.com/shaw-s-yu/klicker-go/rules"
	"github.com/shaw-s-yu/klicker-go/vision"
	"github.com/shaw-s-yu/klicker-go/vision/capture"
)

// Observation represents everything the brain knows about the current moment.
// Delta is nil on the very first observation (no previous frame to compare against).
type Observation struct {
	Frame capture.Frame
	Delta *vision.Delta
}

// ActionPlan is a planner's response to one observation
type ActionPlan struct {
	Actions   []rules.Action
	Rationale string
}

// Planner turns observations and goals into action plans
type Planner interface {
	Plan(observation Observation, goals []instructions.Goal) ActionPlan
}
