package operator

import "github.com/shaw-s-yu/klicker-go/rules"

// RecordedExecutor is an ActionExecutor that appends actions to an in-memory list.
// Used by the engine in --dry-run mode and by tests.
type RecordedExecutor struct {
	Executed []rules.Action
}

// NewRecordedExecutor creates a new recorded executor
func NewRecordedExecutor() *RecordedExecutor {
	return &RecordedExecutor{
		Executed: make([]rules.Action, 0),
	}
}

// Execute implements ActionExecutor by recording the action
func (r *RecordedExecutor) Execute(action rules.Action) error {
	r.Executed = append(r.Executed, action)
	return nil
}
