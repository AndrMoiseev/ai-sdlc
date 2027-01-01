package setup

import "testing"

func TestDetektSettingWeaker(t *testing.T) {
	const active = "naming.VariableMaxLength.active"
	for _, test := range []struct {
		key                  string
		current, recommended any
		weaker               bool
	}{
		{active, false, true, true},
		{active, true, true, false},
		{active, true, false, false},
		{active, false, false, false},
		{variableNameLimit, 48, 64, false},
		{variableNameLimit, 64, 64, false},
		{variableNameLimit, 80, 64, true},
	} {
		if got := detektSettingWeaker(test.key, test.current, test.recommended); got != test.weaker {
			t.Errorf("%s with current %v and recommended %v: weaker = %t, want %t",
				test.key, test.current, test.recommended, got, test.weaker)
		}
	}
}
