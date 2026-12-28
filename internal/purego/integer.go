package purego

import (
	"math/big"
	"strconv"
)

// Decimal strings are the wire format for GMP values. Bound expensive
// operations by input and output size before doing the calculation.
func integer(op string, b []byte, a []string) (any, error) {
	if len(a) != 1 || len(b) > 4096 || len(a[0]) > 4096 {
		return nil, invalid
	}
	if op == "import" {
		return new(big.Int).SetBytes(b).String(), nil
	}
	base := 10
	if op == "init" {
		n, err := strconv.Atoi(a[0])
		if err != nil || n != 0 && (n < 2 || n > 36) {
			return nil, invalid
		}
		base = n
	}
	x, ok := new(big.Int).SetString(string(b), base)
	if !ok {
		return nil, invalid
	}
	switch op {
	case "init":
		return x.String(), nil
	case "export":
		return codec.EncodeToString(x.Bytes()), nil
	case "strval":
		n, err := strconv.Atoi(a[0])
		if err != nil || n < 2 || n > 36 {
			return nil, invalid
		}
		return x.Text(n), nil
	case "fact":
		if !x.IsInt64() || x.Sign() < 0 || x.Int64() > 1000 {
			return nil, invalid
		}
		return new(big.Int).MulRange(1, x.Int64()).String(), nil
	}
	y, ok := new(big.Int).SetString(a[0], 10)
	if !ok {
		return nil, invalid
	}
	switch op {
	case "cmp":
		return x.Cmp(y), nil
	case "add":
		x.Add(x, y)
	case "sub":
		x.Sub(x, y)
	case "mul":
		x.Mul(x, y)
	case "pow":
		if !y.IsUint64() || y.Uint64() > 12000 || uint64(x.BitLen())*y.Uint64() > 12000 {
			return nil, invalid
		}
		x.Exp(x, y, nil)
	default:
		return nil, invalid
	}
	return x.String(), nil
}
