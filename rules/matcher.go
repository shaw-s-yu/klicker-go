package rules

import (
	"fmt"

	"gocv.io/x/gocv"

	"github.com/shaw-s-yu/klicker-go/vision/capture"
	"github.com/shaw-s-yu/klicker-go/vision/detect"
)

// RuleMatch represents a rule that fired against a frame, with its resolved actions.
// ResolvedActions has the same length and order as the rule's Do, with any "center"
// click targets replaced by concrete (x, y) coordinates.
type RuleMatch struct {
	RuleName        string
	Match           *detect.Match
	ResolvedActions []Action
}

// MatchRules evaluates rules against frame and returns one RuleMatch per fired rule.
// Rules are evaluated in input order. A rule fires when its template is found
// in the frame at >= the rule's threshold.
func MatchRules(frame capture.Frame, rules []Rule) ([]RuleMatch, error) {
	results := make([]RuleMatch, 0)

	for _, rule := range rules {
		templateImg := gocv.IMRead(rule.When.Template, gocv.IMReadColor)
		if templateImg.Empty() {
			templateImg.Close()
			return nil, fmt.Errorf("could not load template %s for rule %q",
				rule.When.Template, rule.Name)
		}

		match, err := detect.FindTemplate(frame.Image, templateImg, rule.When.Threshold)
		templateImg.Close()

		if err != nil {
			return nil, err
		}
		if match == nil {
			continue
		}

		resolved := make([]Action, len(rule.Do))
		for i, action := range rule.Do {
			resolved[i] = resolveAction(action, match)
		}

		results = append(results, RuleMatch{
			RuleName:        rule.Name,
			Match:           match,
			ResolvedActions: resolved,
		})
	}

	return results, nil
}

func resolveAction(action Action, match *detect.Match) Action {
	if click, ok := action.(ClickAction); ok && click.Target.IsCenterString {
		centerX, centerY := match.Center()
		return ClickAction{
			Target: NewAbsoluteTarget(centerX, centerY),
			Button: click.Button,
		}
	}
	return action
}
