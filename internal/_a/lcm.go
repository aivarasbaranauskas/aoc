package _a

func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func GCDe(a, b int) (int, int, int) {
	if a == 0 {
		return b, 0, 1
	}
	gcd, xPrime, yPrime := GCDe(b%a, a)
	return gcd, yPrime - (b/a)*xPrime, xPrime
}

func Inverse(a, m int) int {
	gcd, x, _ := GCDe(a, m)
	if gcd != 1 || m == 0 {
		panic("bad inverse")
	}
	return (m + (x % m)) % m
}

func LCM(x ...int) int {
	result := x[0]

	for i := 1; i < len(x); i++ {
		result = result * x[i] / GCD(result, x[i])
	}

	return result
}
