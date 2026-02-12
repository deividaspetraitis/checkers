package checkers

import "testing"

// TestNewRules tests initialization of new Rules
func TestNewRules(t *testing.T) {
	rules := NewRules(NewRuleIsCapturesMandatory(true))

	if ok := rules.Enabled(RuleCapturesMandatory); !ok {
		t.Fatalf("expected captures mandatory rule to be enabled, but got disabled")
	}
}

// TestRules_Enabled tests whether the rules are correctly reported as enabled or not
func TestRules_Enabled(t *testing.T) {
	tests := []struct {
		name  string
		rules Rules
		id    RuleName
		want  bool
	}{
		{
			name:  "Enabled rule",
			rules: NewRules(NewRuleIsCapturesMandatory(true)),
			id:    RuleCapturesMandatory,
			want:  true,
		},
		{
			name:  "Disabled rule",
			rules: NewRules(NewRuleIsCapturesMandatory(false)),
			id:    RuleCapturesMandatory,
			want:  false,
		},
		{
			name:  "Non-existing rule",
			rules: NewRules(),
			id:    RuleCapturesMandatory,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rules.Enabled(tt.id); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
