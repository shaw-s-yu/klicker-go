package operator

import "github.com/shaw-s-yu/klicker-go/rules"

// ActionExecutor executes (or records) an action from a fired rule
type ActionExecutor interface {
	Execute(action rules.Action) error
}
