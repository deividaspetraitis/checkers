package checkers

import "maps"

// RuleName represents a type for identifying a rule
type RuleName string

// Rule describes a rule contract for defining specific game rules
// each encapsulating its properties and whether it is enabled or not
type Rule interface {
	Name() RuleName
	Enabled() bool
}

// Rules describes list of enforced rules for the game
type Rules struct {
	rules map[RuleName]Rule
}

// NewRules constructs a new set of game rules
func NewRules(r ...Rule) Rules {
	m := make(map[RuleName]Rule, len(r))
	for _, rule := range r {
		m[rule.Name()] = rule
	}
	return Rules{rules: m}
}

// Enabled reports whether given rule is enabled
// or not.
// In case rule set does not contain given rule
// it's reported as being NOT enabled
func (r Rules) Enabled(id RuleName) bool {
	rule, ok := r.rules[id]
	if !ok {
		return false
	}
	return rule.Enabled()
}

// Rules returns all rules in the set
func (r Rules) Rules() map[RuleName]Rule {
	rules := make(map[RuleName]Rule, len(r.rules))
	maps.Copy(rules, r.rules)
	return rules
}

// Empty reports whether the rules set is empty or not
func (r Rules) Empty() bool {
	return len(r.rules) == 0
}

// RuleCapturesMandatory represents captures mandatory rule name
const RuleCapturesMandatory RuleName = "captures_mandatory"

// RuleIsCapturesMandatory represents captures mandatory rule
// enforcing players to make a capture move if any available
type RuleIsCapturesMandatory bool

// NewRuleIsCapturesMandatory constructs and returns new instance of RuleIsCapturesMandatory
func NewRuleIsCapturesMandatory(mandatory bool) Rule {
	return RuleIsCapturesMandatory(mandatory)
}

// Name returns rule name
func (r RuleIsCapturesMandatory) Name() RuleName {
	return RuleCapturesMandatory
}

// Enabled reports whether captures mandatory rule is enforced or not
func (r RuleIsCapturesMandatory) Enabled() bool {
	return bool(r)
}
