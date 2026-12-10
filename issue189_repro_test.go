package decimal

import "testing"

// Issue #189: feeMin.Div(feeAmt).Mul(fee) printed 0.03999999999999999975
// where the exact rational chain feeMin/feeAmt*fee is 0.04.
//
// Root cause, not a rounding bug in DivRound: 4/2.95 = 80/59 is
// non-terminating (the reduced denominator has the prime factor 59), so
// no finite-precision Div result q can satisfy q*0.0295 == 0.04 exactly;
// that equality would require q == 80/59. Div remains correctly rounded
// to DivisionPrecision digits, and the inexactness is inherent.
//
// What Div must not do is round away a quotient that does terminate
// exactly just because it needs more than DivisionPrecision fractional
// digits: e.g. 123456789/10^18 and 1/131072 (= 1/2^17). Div now returns
// the exact quotient for terminating cases (up to maxExactDivPlaces
// fractional digits) and otherwise behaves exactly as before.
func TestIssue189_DivMulChain(t *testing.T) {
	fee, _ := NewFromString("0.0295")
	feeMin, _ := NewFromString("4")
	feeAmt, _ := NewFromString("2.95")

	// The #189 quotient is correctly rounded to DivisionPrecision (16)
	// digits after the decimal point; its product with fee is therefore
	// necessarily 0.03999999999999999975, not 0.04.
	q := feeMin.Div(feeAmt)
	if want, _ := NewFromString("1.3559322033898305"); !q.Equal(want) {
		t.Errorf("4/2.95 Div = %s, want correctly rounded %s", q, want)
	}
	if got, want := q.Mul(fee).String(), "0.03999999999999999975"; got != want {
		t.Errorf("(4/2.95)*0.0295 = %s, want %s (inherent: 80/59 does not terminate)", got, want)
	}

	// The terminating sibling chain is exact, as reported in #189.
	if s := feeMin.Mul(fee.Div(feeAmt)).String(); s != "0.04" {
		t.Errorf("feeMin*(fee/feeAmt) = %s, want 0.04", s)
	}
}

// Terminating quotients needing more than DivisionPrecision fractional
// digits must come back exact from Div, not rounded at 16 places.
func TestIssue189_DivExactTerminating(t *testing.T) {
	cases := []struct{ num, denom, want string }{
		{"123456789", "1000000000000000000", "0.000000000123456789"}, // 18 dp
		{"1", "131072", "0.00000762939453125"},                       // 1/2^17, 17 dp
		{"1", "65536", "0.0000152587890625"},                         // 1/2^16, 16 dp
		{"3", "8", "0.375"},
		{"1", "40", "0.025"},
		{"-1", "131072", "-0.00000762939453125"},
		{"1", "-131072", "-0.00000762939453125"},
		{"0", "131072", "0"},
	}
	for _, tc := range cases {
		num, _ := NewFromString(tc.num)
		denom, _ := NewFromString(tc.denom)
		want, _ := NewFromString(tc.want)
		got := num.Div(denom)
		if !got.Equal(want) {
			t.Errorf("%s/%s Div = %s, want exact %s", tc.num, tc.denom, got, want)
		}
		// Cross-check exactness: quotient times divisor reproduces dividend.
		if !got.Mul(denom).Equal(num) {
			t.Errorf("%s/%s Div = %s is not exact", tc.num, tc.denom, got)
		}
	}
}

// Non-terminating quotients keep today's correctly-rounded behaviour.
func TestIssue189_DivNonTerminatingUnchanged(t *testing.T) {
	cases := []struct{ num, denom, want string }{
		{"1", "3", "0.3333333333333333"},
		{"2", "3", "0.6666666666666667"},
		{"1", "7", "0.1428571428571429"},
		{"10000", "3", "3333.3333333333333333"},
	}
	for _, tc := range cases {
		num, _ := NewFromString(tc.num)
		denom, _ := NewFromString(tc.denom)
		want, _ := NewFromString(tc.want)
		if got := num.Div(denom); !got.Equal(want) {
			t.Errorf("%s/%s Div = %s, want %s", tc.num, tc.denom, got, want)
		}
	}
}
