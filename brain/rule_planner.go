package brain

import (
	"fmt"

	"github.com/shaw-s-yu/klicker-go/instructions"
	"github.com/shaw-s-yu/klicker-go/rules"
)

// RulePlanner is a Planner driven by an explicit YAML-defined rule set.
// Goals are stored in the rationale but do not affect planning yet —
// that integration is the job of LearningPlanner.
type RulePlanner struct {
	rules []rules.Rule
}

// NewRulePlanner creates a planner from a rule set
func NewRulePlanner(ruleList []rules.Rule) *RulePlanner {
	return &RulePlanner{
		rules: ruleList,
	}
}

// Plan implements the Planner interface
func (rp *RulePlanner) Plan(observation Observation, goals []instructions.Goal) ActionPlan {
	fired, err := rules.MatchRules(observation.Frame, rp.rules)
	if err != nil {
		// In production, this would log the error; for now, return empty plan
		return ActionPlan{
			Actions:   []rules.Action{},
			Rationale: fmt.Sprintf("error matching rules: %v", err),
		}
	}

	// Flatten all actions from fired rules
	actions := make([]rules.Action, 0)
	for _, rm := range fired {
		actions = append(actions, rm.ResolvedActions...)
	}

	rationale := fmt.Sprintf("%d rule(s) fired", len(fired))
	if len(goals) > 0 {
		rationale += fmt.Sprintf("; %d goal(s) tracked", len(goals))
	}

	return ActionPlan{
		Actions:   actions,
		Rationale: rationale,
	}
}
