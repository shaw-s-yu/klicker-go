package brain

import (
	"github.com/shaw-s-yu/klicker-go/instructions"
	"github.com/shaw-s-yu/klicker-go/rules"
)

// Memory is an in-memory store of a session's goals, observations, and actions.
// Skeleton implementation — no persistence and no eviction. A future version would
// back this with a file or a database and add a sliding window for the deltas/observations feed.
type Memory struct {
	Goals        []instructions.Goal
	Observations []Observation
	Plans        []ActionPlan
	Actions      []rules.Action
}

// NewMemory creates a new empty memory
func NewMemory() *Memory {
	return &Memory{
		Goals:        make([]instructions.Goal, 0),
		Observations: make([]Observation, 0),
		Plans:        make([]ActionPlan, 0),
		Actions:      make([]rules.Action, 0),
	}
}

// AddGoal records a new goal
func (m *Memory) AddGoal(goal instructions.Goal) {
	m.Goals = append(m.Goals, goal)
}

// AddObservation records a new observation
func (m *Memory) AddObservation(observation Observation) {
	m.Observations = append(m.Observations, observation)
}

// AddPlan records a new action plan
func (m *Memory) AddPlan(plan ActionPlan) {
	m.Plans = append(m.Plans, plan)
	m.Actions = append(m.Actions, plan.Actions...)
}
