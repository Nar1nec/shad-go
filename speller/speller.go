//go:build !solution

package speller

import "strings"

var units = map[int64]string{
	0: "zero",
	1: "one",
	2: "two",
	3: "three",
	4: "four",
	5: "five",
	6: "six",
	7: "seven",
	8: "eight",
	9: "nine",
}

var dozens = map[int64]string{
	10: "ten",
	11: "eleven",
	12: "twelve",
	13: "thirteen",
	14: "fourteen",
	15: "fifteen",
	16: "sixteen",
	17: "seventeen",
	18: "eighteen",
	19: "nineteen",
}

var doubleDigits = map[int64]string{
	20: "twenty",
	30: "thirty",
	40: "forty",
	50: "fifty",
	60: "sixty",
	70: "seventy",
	80: "eighty",
	90: "ninety",
}

func Spell(n int64) string {

	if n == 0 {
		return "zero"
	}

	var result strings.Builder

	if n < 0 {
		result.WriteString("minus ")
		n = -n
	}

	unitsGroup := n % 1000
	thousandsGroup := n / 1000 % 1000
	millionsGroup := n / 1_000_000 % 1000
	billionsGroup := n / 1_000_000_000


	
	if billion_number := spellThreeDigits(billionsGroup); billion_number != "" {
		result.WriteString(billion_number + " billion ")
	}

	if million_number := spellThreeDigits(millionsGroup); million_number != "" {
		result.WriteString(million_number + " million ")
	}

	if thousands_number := spellThreeDigits(thousandsGroup); thousands_number != "" {
		result.WriteString(thousands_number + " thousand ")
	}

	if units_number := spellThreeDigits(unitsGroup); units_number != "" {
		result.WriteString(units_number)
	}

	return strings.TrimSpace(result.String())
}

func spellThreeDigits(n int64) string {

	if n == 0 {
		return ""
	}

	if n >= 0 && n <= 9 {
		return units[n]
	}

	if n >= 10 && n <= 19 {
		return dozens[n] 
	}

	if n >= 20 && n <= 99 {
		if unit := n % 10; unit != 0 {
			return doubleDigits[((n / 10) * 10)] + "-" + units[n % 10]
		}
		return doubleDigits[((n / 10) * 10)]
	}

	return units[n / 100] + " hundred " + spellThreeDigits(n % 100)

}
