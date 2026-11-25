package model

// ComponentFault is a current component fault, separate from historical events.
type ComponentFault struct {
	Component string
	Severity  string
	Code      int
}
