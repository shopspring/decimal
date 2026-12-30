package decimal_test

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

func ExampleDecimal_StringFixed_thousandsSeparator() {
	format := func(d decimal.Decimal) string {
		// Round first because rounding can add a digit to the integer part.
		parts := strings.SplitN(d.StringFixed(2), ".", 2)
		whole := parts[0]

		var out strings.Builder
		if whole[0] == '-' {
			out.WriteByte('-')
			whole = whole[1:]
		}
		for i := range whole {
			if i > 0 && (len(whole)-i)%3 == 0 {
				out.WriteByte(',')
			}
			out.WriteByte(whole[i])
		}
		out.WriteByte('.')
		out.WriteString(parts[1])
		return out.String()
	}

	fmt.Println(format(decimal.New(429496745, -2)))
	fmt.Println(format(decimal.New(-123450, -2)))
	fmt.Println(format(decimal.New(999995, -3)))

	// Output:
	// 4,294,967.45
	// -1,234.50
	// 1,000.00
}
