package domain

import (
	"encoding/json"
	"testing"
)

func TestMoneyFixedPointRoundTrip(t *testing.T) {
	cases := []struct {
		input string
		paise int64
		want  string
	}{
		{input: "0", paise: 0, want: "0.00"},
		{input: "0.05", paise: 5, want: "0.05"},
		{input: "120.50", paise: 12050, want: "120.50"},
		{input: "120.5", paise: 12050, want: "120.50"},
		{input: "120.500", paise: 12050, want: "120.50"},
	}
	for _, tc := range cases {
		var m Money
		if err := json.Unmarshal([]byte(`"`+tc.input+`"`), &m); err != nil {
			t.Fatalf("unmarshal %q: %v", tc.input, err)
		}
		if m.Paise != tc.paise {
			t.Fatalf("%q: paise=%d want %d", tc.input, m.Paise, tc.paise)
		}
		if m.String() != tc.want {
			t.Fatalf("%q: String()=%q want %q", tc.input, m.String(), tc.want)
		}
		encoded, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("marshal %q: %v", tc.input, err)
		}
		if string(encoded) != `"`+tc.want+`"` {
			t.Fatalf("%q: marshal=%s want %q", tc.input, encoded, tc.want)
		}
	}
}

func TestMoneyRejectsInvalidValues(t *testing.T) {
	inputs := []string{"", "-1.00", "+1.00", "1.234", "1e3", "abc", "1 000.00"}
	for _, input := range inputs {
		var m Money
		if err := json.Unmarshal([]byte(`"`+input+`"`), &m); err == nil {
			t.Fatalf("accepted invalid money %q", input)
		}
	}
}

func TestIsOrderable(t *testing.T) {
	if !IsOrderable("approved", "online", true, true, 1, false) {
		t.Fatal("approved online product with stock should be orderable")
	}
	cases := [][5]any{
		{"pending_review", "online", true, true, 1},
		{"approved", "offline", true, true, 1},
		{"approved", "online", false, true, 1},
		{"approved", "online", true, false, 1},
		{"approved", "online", true, true, 0},
	}
	for i, tc := range cases {
		approval, _ := tc[0].(string)
		online, _ := tc[1].(string)
		categoryActive, _ := tc[2].(bool)
		manual, _ := tc[3].(bool)
		available, _ := tc[4].(int)
		if IsOrderable(approval, online, categoryActive, manual, available, false) {
			t.Fatalf("case %d: product should not be orderable", i)
		}
	}
	if IsOrderable("approved", "online", true, true, 1, true) {
		t.Fatal("soft-deleted product must not be orderable")
	}
}
