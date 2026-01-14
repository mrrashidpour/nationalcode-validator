package nationalcode

import "unicode"

// IsValid بررسی می‌کند کد ملی معتبر است یا خیر
// پیاده‌سازی مطابق الگوریتم رسمی (معادل نسخه PHP)
func IsValid(code string) bool {

	// بررسی اینکه دقیقاً ۱۰ رقم عددی باشد
	if len(code) != 10 {
		return false
	}

	for _, r := range code {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	// جلوگیری از کدهای تکراری (0000000000 تا 9999999999)
	for i := '0'; i <= '9'; i++ {
		allSame := true
		for j := 0; j < 10; j++ {
			if rune(code[j]) != i {
				allSame = false
				break
			}
		}
		if allSame {
			return false
		}
	}

	// محاسبه مجموع وزنی ۹ رقم اول
	sum := 0
	for i := 0; i < 9; i++ {
		sum += (10 - i) * int(code[i]-'0')
	}

	ret := sum % 11
	parity := int(code[9] - '0')

	// شرط نهایی دقیقاً مشابه PHP
	if (ret < 2 && ret == parity) || (ret >= 2 && 11-parity == ret) {
		return true
	}

	return false
}
