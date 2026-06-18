package rules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRules_ValidYAML(t *testing.T) {
	// Create temp directory for test
	tmpDir := t.TempDir()
	rulesFile := filepath.Join(tmpDir, "test-rules.yml")

	yaml := `version: 1
rules:
  - name: test-click
    when:
      template: button.png
      threshold: 0.9
    do:
      - click:
          target: center
          button: left
      - sleep: 0.5
  - name: test-keypress
    when:
      template: field.png
      threshold: 0.85
    do:
      - key_press: enter
`

	if err := os.WriteFile(rulesFile, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	rules, err := LoadRules(rulesFile)
	if err != nil {
		t.Fatalf("LoadRules failed: %v", err)
	}

	if len(rules) != 2 {
		t.Errorf("expected 2 rules, got %d", len(rules))
	}

	// Check first rule
	rule1 := rules[0]
	if rule1.Name != "test-click" {
		t.Errorf("expected name 'test-click', got %q", rule1.Name)
	}
	if rule1.When.Threshold != 0.9 {
		t.Errorf("expected threshold 0.9, got %f", rule1.When.Threshold)
	}
	if len(rule1.Do) != 2 {
		t.Errorf("expected 2 actions, got %d", len(rule1.Do))
	}

	// Check first action is click
	click, ok := rule1.Do[0].(ClickAction)
	if !ok {
		t.Errorf("expected ClickAction, got %T", rule1.Do[0])
	}
	if !click.Target.IsCenterString {
		t.Error("expected center target")
	}
	if click.Button != "left" {
		t.Errorf("expected button 'left', got %q", click.Button)
	}

	// Check second action is sleep
	sleep, ok := rule1.Do[1].(SleepAction)
	if !ok {
		t.Errorf("expected SleepAction, got %T", rule1.Do[1])
	}
	if sleep.Seconds != 0.5 {
		t.Errorf("expected 0.5 seconds, got %f", sleep.Seconds)
	}

	// Check second rule
	rule2 := rules[1]
	if rule2.Name != "test-keypress" {
		t.Errorf("expected name 'test-keypress', got %q", rule2.Name)
	}

	keyPress, ok := rule2.Do[0].(KeyPressAction)
	if !ok {
		t.Errorf("expected KeyPressAction, got %T", rule2.Do[0])
	}
	if keyPress.Key != "enter" {
		t.Errorf("expected key 'enter', got %q", keyPress.Key)
	}
}

func TestLoadRules_InvalidVersion(t *testing.T) {
	tmpDir := t.TempDir()
	rulesFile := filepath.Join(tmpDir, "bad-version.yml")

	yaml := `version: 99
rules: []
`

	if err := os.WriteFile(rulesFile, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadRules(rulesFile)
	if err == nil {
		t.Fatal("expected error for unsupported version")
	}

	if syntaxErr, ok := err.(*RuleSyntaxError); ok {
		if syntaxErr.Message == "" {
			t.Error("expected non-empty error message")
		}
	} else {
		t.Errorf("expected RuleSyntaxError, got %T", err)
	}
}

func TestLoadRules_MissingName(t *testing.T) {
	tmpDir := t.TempDir()
	rulesFile := filepath.Join(tmpDir, "no-name.yml")

	yaml := `version: 1
rules:
  - when:
      template: button.png
    do:
      - click: {target: center}
`

	if err := os.WriteFile(rulesFile, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadRules(rulesFile)
	if err == nil {
		t.Fatal("expected error for missing rule name")
	}
}

func TestLoadRules_InvalidThreshold(t *testing.T) {
	tmpDir := t.TempDir()
	rulesFile := filepath.Join(tmpDir, "bad-threshold.yml")

	yaml := `version: 1
rules:
  - name: test
    when:
      template: button.png
      threshold: 1.5
    do:
      - click: {target: center}
`

	if err := os.WriteFile(rulesFile, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadRules(rulesFile)
	if err == nil {
		t.Fatal("expected error for threshold > 1.0")
	}
}

func TestParseAction_AbsoluteTarget(t *testing.T) {
	tmpDir := t.TempDir()
	rulesFile := filepath.Join(tmpDir, "absolute.yml")

	yaml := `version: 1
rules:
  - name: test
    when:
      template: button.png
    do:
      - click:
          target: [100, 200]
          button: right
`

	if err := os.WriteFile(rulesFile, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	rules, err := LoadRules(rulesFile)
	if err != nil {
		t.Fatalf("LoadRules failed: %v", err)
	}

	click := rules[0].Do[0].(ClickAction)
	if click.Target.IsCenterString {
		t.Error("expected absolute target, got center")
	}
	if click.Target.X != 100 || click.Target.Y != 200 {
		t.Errorf("expected (100, 200), got (%d, %d)", click.Target.X, click.Target.Y)
	}
	if click.Button != "right" {
		t.Errorf("expected button 'right', got %q", click.Button)
	}
}
