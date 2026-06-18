package engine

import (
	"github.com/shaw-s-yu/klicker-go/brain"
	"github.com/shaw-s-yu/klicker-go/instructions"
	"github.com/shaw-s-yu/klicker-go/operator"
	"github.com/shaw-s-yu/klicker-go/rules"
	"github.com/shaw-s-yu/klicker-go/vision"
	"github.com/shaw-s-yu/klicker-go/vision/capture"
)

// Tick processes a single frame against rules and executes fired actions.
// Direct rules-to-actions path; bypasses the brain. Kept for tests and for
// callers that already have rules and don't need planner indirection.
func Tick(frame capture.Frame, ruleList []rules.Rule, executor operator.ActionExecutor) ([]rules.RuleMatch, error) {
	fired, err := rules.MatchRules(frame, ruleList)
	if err != nil {
		return nil, err
	}

	for _, rm := range fired {
		for _, action := range rm.ResolvedActions {
			if err := executor.Execute(action); err != nil {
				return fired, err
			}
		}
	}

	return fired, nil
}

// Run processes every frame from source and returns per-frame fired rules
func Run(source capture.FrameSource, ruleList []rules.Rule, executor operator.ActionExecutor) ([][]rules.RuleMatch, error) {
	history := make([][]rules.RuleMatch, 0)

	for frame := range source.Frames() {
		fired, err := Tick(frame, ruleList, executor)
		if err != nil {
			frame.Close()
			return history, err
		}
		history = append(history, fired)
		frame.Close()
	}

	return history, nil
}

// RunSession runs the full perceive -> plan -> act loop.
// Each frame: optionally drain any new instructions, build an Observation
// (including a diff vs the previous frame), ask the planner what to do,
// and dispatch actions through the executor. All four are recorded in
// Memory for later inspection.
func RunSession(
	source capture.FrameSource,
	planner brain.Planner,
	executor operator.ActionExecutor,
	instructionSource instructions.InstructionSource,
) (*brain.Memory, error) {
	memory := brain.NewMemory()
	var prevFrame *capture.Frame

	for frame := range source.Frames() {
		// Drain instructions if available
		if instructionSource != nil {
			goal := instructionSource.Next()
			if goal != nil {
				memory.AddGoal(*goal)
			}
		}

		// Build observation with delta
		var delta *vision.Delta
		if prevFrame != nil {
			var err error
			delta, err = vision.FrameDiff(*prevFrame, frame, 10)
			if err != nil {
				frame.Close()
				if prevFrame != nil {
					prevFrame.Close()
				}
				return memory, err
			}
			prevFrame.Close()
		}

		observation := brain.Observation{
			Frame: frame,
			Delta: delta,
		}
		memory.AddObservation(observation)

		// Plan and execute
		plan := planner.Plan(observation, memory.Goals)
		memory.AddPlan(plan)

		for _, action := range plan.Actions {
			if err := executor.Execute(action); err != nil {
				frame.Close()
				return memory, err
			}
		}

		// Keep current frame as previous for next iteration
		prevCopy := frame
		prevFrame = &prevCopy
	}

	// Clean up last frame
	if prevFrame != nil {
		prevFrame.Close()
	}

	return memory, nil
}
