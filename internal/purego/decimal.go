package purego

import (
	"math/big"
	"strconv"
	"strings"
)

// Limit both input precision and scale. Do not accept exponents or fractions
// from untrusted callers via big.Rat.SetString.
func number(s string) *big.Rat {
	if len(s) > 4096 {
		return nil
	}
	unsigned := strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
	if strings.Trim(unsigned, "0123456789.") != "" {
		return nil
	}
	v, _ := new(big.Rat).SetString(s)
	return v
}

func decimal(op, s string, a []string) (any, error) {
	if len(a) != 2 {
		return nil, invalid
	}
	scale, err := strconv.Atoi(a[1])
	if err != nil || scale < 0 || scale > 4096 {
		return nil, invalid
	}
	x, y := number(s), number(a[0])
	if x == nil || y == nil {
		return nil, invalid
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	trunc := func(v *big.Rat) *big.Int {
		z := new(big.Int).Mul(v.Num(), factor)
		return z.Quo(z, v.Denom())
	}
	switch op {
	case "comp":
		return trunc(x).Cmp(trunc(y)), nil
	case "add":
		x.Add(x, y)
	case "sub":
		x.Sub(x, y)
	case "mul":
		x.Mul(x, y)
	case "div", "mod":
		if y.Sign() == 0 {
			return nil, invalid
		}
		q := new(big.Rat).Quo(x, y)
		if op == "div" {
			x = q
		} else {
			i := new(big.Int).Quo(q.Num(), q.Denom())
			x.Sub(x, q.Mul(q.SetInt(i), y))
		}
	default:
		return nil, invalid
	}
	z := trunc(x)
	if scale == 0 {
		return z.String(), nil
	}
	sign := ""
	if z.Sign() < 0 {
		sign = "-"
		z.Abs(z)
	}
	digits := z.String()
	digits = strings.Repeat("0", max(0, scale+1-len(digits))) + digits
	i := len(digits) - scale
	return sign + digits[:i] + "." + digits[i:], nil
}
