package rules

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const SupportedVersion = 1

// RuleSyntaxError is raised when a rule file cannot be parsed
type RuleSyntaxError struct {
	Message string
}

func (e *RuleSyntaxError) Error() string {
	return e.Message
}

// ruleDocument represents the top-level YAML structure
type ruleDocument struct {
	Version int                 `yaml:"version"`
	Rules   []map[string]interface{} `yaml:"rules"`
}

// LoadRules parses a YAML rule file into a list of Rule objects.
// Template paths are resolved relative to the rule file's directory.
func LoadRules(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var doc ruleDocument
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("YAML parse error: %w", err)
	}

	baseDir := filepath.Dir(path)
	return parseDocument(&doc, baseDir)
}

func parseDocument(doc *ruleDocument, baseDir string) ([]Rule, error) {
	if doc.Version != SupportedVersion {
		return nil, &RuleSyntaxError{
			Message: fmt.Sprintf("unsupported rule schema version: %d", doc.Version),
		}
	}

	if doc.Rules == nil {
		return nil, &RuleSyntaxError{Message: "`rules` must be a list"}
	}

	rules := make([]Rule, 0, len(doc.Rules))
	for _, rawRule := range doc.Rules {
		rule, err := parseRule(rawRule, baseDir)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

func parseRule(raw map[string]interface{}, baseDir string) (Rule, error) {
	name, ok := raw["name"].(string)
	if !ok || name == "" {
		return Rule{}, &RuleSyntaxError{Message: "rule `name` must be a non-empty string"}
	}

	whenRaw, ok := raw["when"].(map[string]interface{})
	if !ok {
		return Rule{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `when` must be a mapping", name),
		}
	}

	trigger, err := parseTrigger(whenRaw, name, baseDir)
	if err != nil {
		return Rule{}, err
	}

	doRaw, ok := raw["do"].([]interface{})
	if !ok || len(doRaw) == 0 {
		return Rule{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `do` must be a non-empty list", name),
		}
	}

	actions, err := parseActions(doRaw, name)
	if err != nil {
		return Rule{}, err
	}

	return Rule{
		Name: name,
		When: trigger,
		Do:   actions,
	}, nil
}

func parseTrigger(raw map[string]interface{}, ruleName, baseDir string) (Trigger, error) {
	templateStr, ok := raw["template"].(string)
	if !ok || templateStr == "" {
		return Trigger{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `when.template` must be a non-empty string", ruleName),
		}
	}

	template := templateStr
	if !filepath.IsAbs(template) {
		template = filepath.Join(baseDir, template)
	}

	threshold := 0.9
	if thresholdRaw, exists := raw["threshold"]; exists {
		switch v := thresholdRaw.(type) {
		case float64:
			threshold = v
		case int:
			threshold = float64(v)
		default:
			return Trigger{}, &RuleSyntaxError{
				Message: fmt.Sprintf("rule %q: `when.threshold` must be a number in [0, 1]", ruleName),
			}
		}
	}

	if threshold < 0.0 || threshold > 1.0 {
		return Trigger{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `when.threshold` must be a number in [0, 1]", ruleName),
		}
	}

	return Trigger{
		Template:  template,
		Threshold: threshold,
	}, nil
}

func parseActions(raw []interface{}, ruleName string) ([]Action, error) {
	actions := make([]Action, 0, len(raw))

	for _, item := range raw {
		actionMap, ok := item.(map[string]interface{})
		if !ok || len(actionMap) != 1 {
			return nil, &RuleSyntaxError{
				Message: fmt.Sprintf("rule %q: each action must be a single-key mapping", ruleName),
			}
		}

		for kind, body := range actionMap {
			action, err := parseAction(kind, body, ruleName)
			if err != nil {
				return nil, err
			}
			actions = append(actions, action)
		}
	}

	return actions, nil
}

func parseAction(kind string, body interface{}, ruleName string) (Action, error) {
	switch kind {
	case "click":
		return parseClick(body, ruleName)
	case "sleep":
		return parseSleep(body, ruleName)
	case "key_press":
		return parseKeyPress(body, ruleName)
	default:
		return nil, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: unknown action kind %q", ruleName, kind),
		}
	}
}

func parseClick(body interface{}, ruleName string) (ClickAction, error) {
	bodyMap, ok := body.(map[string]interface{})
	if !ok {
		return ClickAction{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `click` body must be a mapping", ruleName),
		}
	}

	target := NewCenterTarget()
	if targetRaw, exists := bodyMap["target"]; exists {
		if targetStr, ok := targetRaw.(string); ok && targetStr == "center" {
			target = NewCenterTarget()
		} else if targetList, ok := targetRaw.([]interface{}); ok && len(targetList) == 2 {
			x, xOk := targetList[0].(int)
			y, yOk := targetList[1].(int)
			if !xOk || !yOk {
				return ClickAction{}, &RuleSyntaxError{
					Message: fmt.Sprintf("rule %q: `click.target` must be \"center\" or [x, y]", ruleName),
				}
			}
			target = NewAbsoluteTarget(x, y)
		} else {
			return ClickAction{}, &RuleSyntaxError{
				Message: fmt.Sprintf("rule %q: `click.target` must be \"center\" or [x, y]", ruleName),
			}
		}
	}

	button := "left"
	if buttonRaw, exists := bodyMap["button"]; exists {
		if buttonStr, ok := buttonRaw.(string); ok {
			if buttonStr != "left" && buttonStr != "right" && buttonStr != "middle" {
				return ClickAction{}, &RuleSyntaxError{
					Message: fmt.Sprintf("rule %q: `click.button` must be one of left/right/middle", ruleName),
				}
			}
			button = buttonStr
		}
	}

	return ClickAction{
		Target: target,
		Button: button,
	}, nil
}

func parseSleep(body interface{}, ruleName string) (SleepAction, error) {
	var seconds float64

	switch v := body.(type) {
	case float64:
		seconds = v
	case int:
		seconds = float64(v)
	case map[string]interface{}:
		if secondsRaw, exists := v["seconds"]; exists {
			switch s := secondsRaw.(type) {
			case float64:
				seconds = s
			case int:
				seconds = float64(s)
			default:
				return SleepAction{}, &RuleSyntaxError{
					Message: fmt.Sprintf("rule %q: `sleep` body must be a number or a mapping with `seconds`", ruleName),
				}
			}
		} else {
			return SleepAction{}, &RuleSyntaxError{
				Message: fmt.Sprintf("rule %q: `sleep` body must be a number or a mapping with `seconds`", ruleName),
			}
		}
	default:
		return SleepAction{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `sleep` body must be a number or a mapping with `seconds`", ruleName),
		}
	}

	if seconds < 0 {
		return SleepAction{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `sleep.seconds` must be >= 0", ruleName),
		}
	}

	return SleepAction{Seconds: seconds}, nil
}

func parseKeyPress(body interface{}, ruleName string) (KeyPressAction, error) {
	var key string

	switch v := body.(type) {
	case string:
		key = v
	case map[string]interface{}:
		if keyRaw, exists := v["key"]; exists {
			if keyStr, ok := keyRaw.(string); ok {
				key = keyStr
			} else {
				return KeyPressAction{}, &RuleSyntaxError{
					Message: fmt.Sprintf("rule %q: `key_press` body must be a string or mapping with `key`", ruleName),
				}
			}
		} else {
			return KeyPressAction{}, &RuleSyntaxError{
				Message: fmt.Sprintf("rule %q: `key_press` body must be a string or mapping with `key`", ruleName),
			}
		}
	default:
		return KeyPressAction{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `key_press` body must be a string or mapping with `key`", ruleName),
		}
	}

	if key == "" {
		return KeyPressAction{}, &RuleSyntaxError{
			Message: fmt.Sprintf("rule %q: `key_press.key` must be non-empty", ruleName),
		}
	}

	return KeyPressAction{Key: key}, nil
}
