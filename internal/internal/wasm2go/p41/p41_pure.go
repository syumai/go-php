package p41

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p40"
	"unsafe"
)

func Fn36(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e == 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = 1
		*(*int32)(unsafe.Add(a, _consts[1])) = 28034796
		g = 0
		*(*int32)(unsafe.Add(a, _consts[2])) = g
		*(*int32)(unsafe.Add(a, _consts[3])) = 8388608
		*(*int32)(unsafe.Add(a, _consts[4])) = 8388608
		c = 28034796
		*(*int32)(unsafe.Add(a, _consts[5])) = c
		*(*int32)(unsafe.Add(a, _consts[6])) = c
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*int32)(unsafe.Add(a, _consts[8])) = h
		*(*int32)(unsafe.Add(a, _consts[9])) = 8388608
		m.StepsLeft = b - 1
		Fn7005(m)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn41(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, c, i, f, d, g, j, k, l, n int32
	var o int64
	_, _ = i, j
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	i = Fn48(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	o = *(*int64)(unsafe.Add(b, uint32(c)+8))
	m.G0 = c + e
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = base.I32_wrap_i64(o)
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(f+d) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a - 1
	j = Fn50(m, l0, 8581403)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6906(m, l0, f, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = n + d
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn44(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	var h int64
	c = int32(*(*int8)(unsafe.Add(b, uint32(l1)+11)))
	if c < 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l1)))
		f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		m.StepsLeft = a - 1
		Fn6909(m, l0, e, f)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return l0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a
	return l0
}
func Fn46(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto b
	}
	if c == 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	f = base.I64_extend_i32_u(c)<<32 | base.I64_extend_i32_u(d)
	goto a
}
func Fn49(m *base.Module, l0 int32) int64 {
	c := m.StepsLeft
	a := m.M
	var e, d, i, j int64
	var k, b, f, g, l, h int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	f = b + 8
	*(*int64)(unsafe.Add(a, uint32(f))) = e
	d = e
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 63 < uint64(d) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(h&127)<<(uint(d)%64) | i
	if h < 0 {
		d = d + 7
		goto b
	}
c:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	m.StepsLeft = c
	return j
a:
	goto c
}
func Fn61(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn6896(m, l1, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6906(m, l0, e, g)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var h, f, i, d, a, g, j, e int32
	h = 0
	f = *(*int32)(unsafe.Add(c, _consts[10]))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if i != 1 {
		goto c
	}
	if l0 != f {
		e = h
		goto a
	}
c:
	d = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a = *(*int32)(unsafe.Add(c, uint32(d)+8))
	g = base.B2i32(a == 0)
	if a == 0 {
		e = g
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if j != 1 {
		d = a
		goto b
	}
	if a == f {
		d = a
		goto b
	}
	e = g
a:
	m.StepsLeft = b
	return e
}
func Fn116(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	f = Fn5239(m, 11253036, e, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn121(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, f, g, j, k, h, l, n, e int32
	d = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn118(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = g
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return e
e:
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn3113(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741823 < uint32(k) {
		d = c
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn150(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c < 8 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = c << 2
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[11]))) = l0
	goto a
}
func Fn154(m *base.Module, l0 int32, l1 int32) float64 {
	e := m.M
	var c, f, d int32
	var a, b float64
	c = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	a = base.F64_reinterpret_i64(base.I64_extend_i32_u(c&2146435072+-54525952) << 32)
	f = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	if f == 0 {
		b = a
	} else {
		d = int32(uint32(c)>>20) & 2047
		if 106 < uint32(d) {
			b = a
		} else {
			b = base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-d<<20)<<32))
		}
	}
	return b
}
func Fn160(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h int32
	b = l0 + -4
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(1) << (uint(d) % 32)
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 8 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn7238(m, b)
	a = m.M
	c = m.StepsLeft
c:
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	if l0 != h {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
d:
	m.StepsLeft = c
	return
a:
	goto c
b:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = b
	goto a
}
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, e, f int32
	m.StepsLeft = a - 1
	d = Fn163(m, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = d + b
		f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
		*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(f)
		if f == 0 {
			break
		}
		b = b + 1
		continue
		break
	}
	if l1 == 0 {
	} else {
		*(*int32)(unsafe.Add(c, uint32(l1))) = e
	}
	m.StepsLeft = a
	return d
}
func Fn168(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	c = Fn7236(m, 44)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[13])) = 0
	*(*int32)(unsafe.Add(b, _consts[14])) = c
	*(*int32)(unsafe.Add(b, _consts[15])) = c
	m.StepsLeft = a - 1
	Fn5199(m, c, 128, 4, 1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, g, f, n, o, p, q, r, e, s, t, h int32
	var i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	d = c + 15
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	g = Fn5196(m, l, l0, l1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto d
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
d:
	if l2 == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	e = p
b:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.G0 = c + 16
	if e != 0 {
		goto e
	}
	h = s
f:
	if t != 0 {
		goto g
	}
	i = 0
h:
	m.StepsLeft = b
	return i
c:
	if d == 0 {
		goto i
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
i:
	e = 0
	goto b
a:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = q
	goto b
e:
	h = e
	goto f
g:
	i = h
	goto h
}
func Fn210(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h, i, j, k, l, n int32
	_ = h
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[17]))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, _consts[18]))
	l = *(*int32)(unsafe.Add(b, uint32(k)+88))
	m.StepsLeft = a - 1
	Fn3555(m, i, j, l, l0+48)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn235(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	e = *(*int32)(unsafe.Add(c, _consts[19]))
	m.StepsLeft = a - 1
	Fn5258(m, e, 25, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, k, h, d, b, i, l, e, n, j int32
	f = 1
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if g&f != 0 {
		j = f
		goto b
	}
	if g&4 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	m.StepsLeft = a
	return base.B2i32(k == l1)
b:
	m.StepsLeft = a
	return j
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	b = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = base.B2i32(b != 0)
	if b == h {
		e = i
		goto a
	}
	if b == 0 {
		e = i
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+8))
	b = l
	goto f
g:
	j = e
	goto b
h:
	n = *(*int32)(unsafe.Add(c, uint32(d)+8))
	d = n
	goto d
a:
	goto g
e:
	if d != l1 {
		goto h
	}
	e = 1
	goto a
}
func Fn247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, d, n, i, e, A, f, N, O, P, Q, R, S, T, U int32
	var g, V, B, o, W, C, p, X, D, q, Y, E, r, Z, F, s int32
	var aa, G, H, ab, t, I, ac, J, K, l, ad, u, ae, af, v, ag int32
	var L, ah, h, j, ai, aj, ak, al, am, an, ao, ap, k, aq, ar, as int32
	var at, au, c, w, x int32
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	d = 5381
	n = y
	i = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l0 + n
	A = l1 + i
	if uint32(A) < 8 {
		goto n
	}
	f = 33
	N = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	d = (((((((d*f+N)*f+O)*f+P)*f+Q)*f+R)*f+S)*f+T)*f + U
	n = n + 8
	i = i + -8
	goto m
o:
	m.StepsLeft = b - 1
	L = Fn248(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto p
	}
	if L != 0 {
		x = L
		goto e
	}
	if l1&-2 != 4 {
		x = 0
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 != 4 {
		goto q
	}
	j = 0
	if h == 78 {
		goto r
	}
	if h == 84 {
		goto b
	}
	if h == 116 {
		goto b
	}
	if h != 110 {
		c = j
		goto a
	}
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ai|32 != 117 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aj|32 != 108 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ak|32 != 108 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	w = al
f:
	x = w
e:
	m.StepsLeft = b
	return x
s:
	if v == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b
	return ag
n:
	g = l0 - i
	switch A {
	default:
		t = d
	case 1:
		goto t
	case 2:
		F = d
		s = g
		goto g
	case 3:
		goto u
	case 4:
		D = d
		q = g
		goto h
	case 5:
		goto v
	case 6:
		B = d
		o = g
		goto i
	case 7:
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+12))
	J = I + (ac|t)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto z
	}
	v = 0
A:
	goto s
j:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	t = G*33 + ab
	goto x
g:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	G = F*33 + aa
	H = s + 1
	goto j
k:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = E*33 + Z
	s = r + 1
	goto g
h:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = D*33 + Y
	r = q + 1
	goto k
l:
	X = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = C*33 + X
	q = p + 1
	goto h
i:
	W = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = B*33 + W
	p = o + 1
	goto l
w:
	V = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	B = d*33 + V
	o = l0 - i + 1
	goto i
t:
	G = d
	H = g
	goto j
u:
	E = d
	r = g
	goto k
v:
	C = d
	p = g
	goto l
z:
	l = I + K
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != t|-2147483648 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != l1 {
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn7207(m, u+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		v = l
		goto A
	}
d:
	J = l + 12
	goto y
p:
	m.StepsLeft = b
	return 0
a:
	w = c
	goto f
q:
	k = 0
	if h|32 != 102 {
		c = k
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aq|32 != 97 {
		c = k
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ar|32 != 108 {
		c = k
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if as|32 != 115 {
		c = k
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at|32 != 101 {
		c = k
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[21]))
	c = au
	goto a
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am|32 != 114 {
		c = j
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if an|32 != 117 {
		c = j
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ao|32 != 101 {
		c = j
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	w = ap
	goto f
c:
	if h != 84 {
		c = j
		goto a
	}
	goto b
	goto b
}
func Fn253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if c&64 != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	m.StepsLeft = b - 1
	e = Fn217(m, l1, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f | 4
	}
	m.StepsLeft = b
	return
}
func Fn257(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 1024 {
			break
		}
		e = l0 + c<<2
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		d = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(d)+12))
			m.StepsLeft = a - 1
			Fn7239(m, d)
			b = m.M
			a = m.StepsLeft
			d = g
			continue
			break
		}
		*(*int32)(unsafe.Add(b, uint32(e))) = 0
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return
}
func Fn262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, d int32
	b = l0
	c = -2128831035
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(l0+l1) <= uint32(b) {
			break
		}
		d = int32(*(*int8)(unsafe.Add(e, uint32(b))))
		b = b + 1
		c = c*16777619 ^ d
		continue
		break
	}
	m.StepsLeft = a
	return c
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var q, u, d, e, z, P, j, A, B, k, Q, l, C, D, n, R int32
	var o, E, F, G, p, S, H, f, b, c, T, r, v, U, I, J int32
	var K, w, x, s, h, i, t, L, V, N, y, O int32
	q = l1
	u = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(g, uint32(u))))
	if d == 0 {
		goto g
	}
	e = q - l0
	z = 0
	if l0&3 == z {
		goto d
	}
	if e == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if P != d&255 {
		goto h
	}
	h = l0
	i = e
b:
	t = h
	L = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(g, uint32(t))))
	if V != d&255 {
		goto j
	}
	y = t
k:
	if y != 0 {
		goto l
	}
	O = q
m:
	q = O
	u = u + 1
	goto f
g:
	m.StepsLeft = a
	return q
c:
	y = 0
	goto k
a:
	if f == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if T == d&255 {
		x = b
		s = c
		goto e
	}
	if uint32(c) < 4 {
		x = b
		s = c
		goto e
	}
	r = b
	v = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(g, uint32(r)))
	I = U ^ d&255*16843009
	J = -2139062144
	if (16843008-I|I)&J != J {
		h = r
		i = v
		goto b
	}
	K = r + 4
	w = v + -4
	if 3 < uint32(w) {
		r = K
		v = w
		goto n
	}
	x = K
	s = w
e:
	if s == 0 {
		goto c
	}
	h = x
	i = s
	goto b
d:
	f = base.B2i32(e != z)
	b = l0
	c = e
	goto a
h:
	j = e + -1
	A = 0
	B = base.B2i32(j != A)
	k = l0 + 1
	if k&3 == A {
		f = B
		b = k
		c = j
		goto a
	}
	if j == 0 {
		f = B
		b = k
		c = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(g, uint32(k))))
	if Q == d&255 {
		h = k
		i = j
		goto b
	}
	l = e + -2
	C = 0
	D = base.B2i32(l != C)
	n = l0 + 2
	if n&3 == C {
		f = D
		b = n
		c = l
		goto a
	}
	if l == 0 {
		f = D
		b = n
		c = l
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(g, uint32(n))))
	if R == d&255 {
		h = n
		i = l
		goto b
	}
	o = e + -3
	E = 0
	F = base.B2i32(o != E)
	G = 3
	p = l0 + G
	if p&G == E {
		f = F
		b = p
		c = o
		goto a
	}
	if o == 0 {
		f = F
		b = p
		c = o
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(g, uint32(p))))
	if S == d&255 {
		h = p
		i = o
		goto b
	}
	H = e + -4
	f = base.B2i32(H != 0)
	b = l0 + 4
	c = H
	goto a
j:
	N = L + -1
	if N != 0 {
		t = t + 1
		L = N
		goto i
	}
	goto c
l:
	O = y
	goto m
}
func Fn274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	d := m.M
	var a, c, e int32
	a = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(l0+l1) <= uint32(a) {
			break
		}
		c = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
		if base.B2i32(uint32(c) < 32)|base.B2i32(c == 127) == 0 {
		} else {
			e = 95
			*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(e)
		}
		a = a + 1
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn314(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = e
	d = e<<2 + -4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c < 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(f+d)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = c + -1
	d = d + -4
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn315(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = 0
	c = e
	d = e
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f <= d {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g+c)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = c + 4
	d = d + 1
	goto a
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn326(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+30)))
	if c != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn133(m, 11252112, l0, 38)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn328(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn331(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = 0
	base.MemoryFill(m, int32(11163756), c, int32(328))
	d = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, 8442057, 18, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[24])) = e
	g = 0
	*(*int32)(unsafe.Add(b, _consts[25])) = 8582548
	*(*int32)(unsafe.Add(b, _consts[26])) = g
	m.StepsLeft = a
	return
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, c int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if d == 0 {
		c = 0
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		*(*int32)(unsafe.Add(b, uint32(l2))) = c
		m.StepsLeft = a
		return c
	}
	m.StepsLeft = a - 1
	f = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return f
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g int32
	m.StepsLeft = b - 1
	Fn343(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	}
	m.StepsLeft = b
	return
}
func Fn353(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, e, j, c, k int32
	d = l0 + 80
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(b, uint32(g)+240))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn4818(m, i, e, j, d, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn366(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, f, j, k, c int32
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if g != 0 {
		c = d
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+52)) = uint8(h)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(b, uint32(e)+64))
	f = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if f == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[27]))
	if k == 0 {
		c = d
		goto a
	}
	c = -1
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, n, o, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn365(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn366(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	e = 2
	goto e
}
func Fn383(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h int32
	m.StepsLeft = a - 1
	Fn134(m, 11164220)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164248)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164276)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164304)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164332)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164360)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164388)
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn392(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if e&4 != 0 {
		goto a
	}
	d = 11164248
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	d = c
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if e&4 != 0 {
		goto a
	}
	d = 11164276
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	d = c
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = 11164304
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(d)))
	if b == 0 {
		m.StepsLeft = a
		return
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		d = b
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn416(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	var f, g, h int64
	m.StepsLeft = b - 1
	c = Fn417(m, 32)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 67
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b
	return c
}
func Fn419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f int64
	m.StepsLeft = a - 1
	c = Fn417(m, 24)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 64
	f = *(*int64)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a
	return c
}
func Fn420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	var j int64
	d = l1
	e = 24
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	c = Fn417(m, e)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(d)
	h = 64
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b
	return c
}
func Fn421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	var h int64
	d = 24
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	c = Fn417(m, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	m.StepsLeft = b
	return c
}
func Fn422(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = 24
	h = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	c = Fn417(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 64
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if f&d != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a
	return c
}
func Fn423(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = 24
	e = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	c = Fn417(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 64
	m.StepsLeft = a
	return c
}
func Fn424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d, i int32
	e = l1
	m.StepsLeft = b - 1
	c = Fn417(m, 24)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	g = 65
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b
	return c
}
func Fn434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn433(m, l0&65535, 0, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn433(m, l0, l1&65535, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn479(m *base.Module) {
	a := m.M
	var b, c int64
	var d, e, f, g, h, i int32
	_, _, _ = e, f, g
	b = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = b
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(d)
	e = 11164580
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	*(*int64)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = 4
	f = 11164616
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	*(*int64)(unsafe.Add(a, _consts[36])) = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	g = 11164596
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(h)
	c = 0
	*(*int64)(unsafe.Add(a, _consts[39])) = c
	*(*int64)(unsafe.Add(a, _consts[40])) = c
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(i)
	return
}
func Fn502(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, c, k, l, n, f int32
	_ = g
	d = 0
	g = 11164616
	h = *(*int32)(unsafe.Add(b, _consts[36]))
	if h == d {
		f = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[36]))
	if 1 <= e {
		goto b
	}
	c = 0
c:
	k = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn511(m, k, l, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = -1
a:
	m.StepsLeft = a
	return f
b:
	i = *(*int32)(unsafe.Add(b, _consts[35]))
	j = *(*int32)(unsafe.Add(b, _consts[37]))
	c = i + j*(e+-1)
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn506(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, f, a, g, h, i int32
	_ = h
	e = l0
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(c, uint32(a)+9)) = uint16(d)
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(c, uint32(a)+11)) = uint8(d)
	g = *(*int32)(unsafe.Add(c, _consts[29]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	m.StepsLeft = b - 1
	h = Fn92(m, 11164616, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var d, a, e, g, f, h int32
	d = l0
	a = l0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if e == 95 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(e)
	f = a + 1
d:
	d = d + 1
	a = f
	goto a
c:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(h)
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = g + -1
	f = a
	goto d
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, e, i, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	d = Fn535(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if uint32(d) < uint32(l1) {
		f = d
	} else {
		e = l1 + -1
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(l0+e))) = uint8(i)
		f = e
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn535(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, b, g, c, d, e int32
	m.StepsLeft = a - 1
	f = Fn7221(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn7208(m, l1, 92, f+1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn7221(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn7208(m, l1, 47, g+1)
	a = m.StepsLeft
	if b == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d + 1
a:
	if b == 0 {
		goto d
	}
	m.StepsLeft = a
	return b + 1
b:
	d = b
	goto c
d:
	if c != 0 {
		goto e
	}
	e = l1
f:
	m.StepsLeft = a
	return e
e:
	e = c + 1
	goto f
}
func Fn546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, q, d, r, i, s, j, c, k, l, n, A, B, t, u int32
	var v, e, f, C, D, E, F, w, x, o, y, z, p int32
	g = 0
	if l1 == g {
		p = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0+24))) = h
	if h != 0 {
		goto c
	}
	q = 0
d:
	d = q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		p = g
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	i = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if s == i {
		e = l1
		f = i
		goto a
	}
	j = r + 1
	c = l1
	k = s
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k & 255
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 0 {
		goto g
	}
	e = c
	f = l
a:
	m.StepsLeft = a - 1
	C = Fn7086(m, f)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	E = Fn7086(m, D)
	b = m.M
	a = m.StepsLeft
	if C-E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)+4))
	p = F
b:
	m.StepsLeft = a
	return p
c:
	q = h + 8
	goto d
h:
	w = l0 + 24
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		goto i
	}
	z = 0
j:
	d = z
	goto e
k:
	e = u
	f = i
	goto a
g:
	if k&255 == n {
		goto l
	}
	m.StepsLeft = a - 1
	A = Fn7086(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn7086(m, n)
	b = m.M
	a = m.StepsLeft
	if A != B {
		e = c
		f = l
		goto a
	}
l:
	t = 1
	u = c + t
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v != 0 {
		j = j + t
		c = u
		k = v
		goto f
	}
	goto k
i:
	o = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(w))) = o
	if o != 0 {
		goto m
	}
	y = 0
n:
	z = y
	goto j
m:
	y = o + 8
	goto n
}
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	m.StepsLeft = a - 1
	c = Fn582(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(c)+4))
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
		if f&64 != 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1)))
			*(*int32)(unsafe.Add(b, uint32(l1))) = g + 1
		}
		*(*int32)(unsafe.Add(b, uint32(e))) = l1
	}
	m.StepsLeft = a
	return c
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		m.StepsLeft = a - 1
		e = Fn2930(m, d, l1, l2)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		i = int32(*(*uint16)(unsafe.Add(b, uint32(h)+56)))
		j = g&65527 | i&8
		*(*uint16)(unsafe.Add(b, uint32(l0)+56)) = uint16(j)
		m.StepsLeft = a
		return e
	}
	m.StepsLeft = a
	return -1
}
func Fn586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, i, f, j, g, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = a - 1
	Fn5095(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	if l1 != 0 {
		goto e
	}
	e = 7
f:
	m.StepsLeft = a - 1
	h = Fn2923(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = h
	goto c
e:
	e = 3
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		m.StepsLeft = b - 1
		f = Fn2944(m, d, l1, l2)
		a = m.M
		b = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = b
			return 0
		}
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+96))
		*(*int32)(unsafe.Add(a, uint32(l3))) = i
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+56)))
		n = j&65527 | l&8
		*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(n)
		m.StepsLeft = b
		return f
	}
	e = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	m.StepsLeft = b
	return e
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, j, e, k, l, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 11 {
		goto c
	}
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if g == d {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn5260(m, h, i, 117)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return f
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -2
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	k = Fn2933(m, e, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = k
	goto a
}
func Fn598(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	f := m.M
	var c, d, e int64
	var b, a int32
	if l0&3 != 0 {
		goto b
	}
	c = base.I64_rem_s(l0, int64(400))
	b = 8643424
	d = base.I64_rem_s(l0, int64(100))
	if d != 0 {
		a = b
		goto a
	}
	if c == 0 {
		a = b
		goto a
	}
b:
	a = 8643488
a:
	e = int64(*(*int32)(unsafe.Add(f, uint32(a+base.I32_wrap_i64(l1)<<2))))
	return l2 + e + -1
}
func Fn599(m *base.Module, l0 int64, l1 int64) int64 {
	f := m.M
	var c, d, e int64
	var b, a int32
	if l0&3 != 0 {
		goto b
	}
	c = base.I64_rem_s(l0, int64(400))
	b = 8643552
	d = base.I64_rem_s(l0, int64(100))
	if d != 0 {
		a = b
		goto a
	}
	if c == 0 {
		a = b
		goto a
	}
b:
	a = 8643616
a:
	e = int64(*(*int32)(unsafe.Add(f, uint32(a+base.I32_wrap_i64(l1)<<2))))
	return e
}
func Fn609(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e int64
	var c, f, d int32
	e = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = d
	*(*uint32)(unsafe.Add(b, uint32(l0)+56)) = uint32(e)
	*(*int64)(unsafe.Add(b, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	var i int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn5425(m, e)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		i = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(i)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if b != c {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if d == e {
		h = 0
		goto a
	}
	if d < e {
		goto c
	}
	f = 1
d:
	return f
a:
	return h
b:
	if b < c {
		goto e
	}
	g = 1
f:
	h = g
	goto a
c:
	f = -1
	goto d
e:
	g = -1
	goto f
}
func Fn646(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e int32
	m.StepsLeft = a - 1
	c = Fn643(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(224))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn5425(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = g
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = e
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c int64
	var d, e int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if 18446744069414584319 < uint64(b+-2147483648) {
		goto b
	}
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
a:
	return e
b:
	if l1 == 0 {
		c = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = f
c:
	e = base.I32_wrap_i64(c)
	goto a
}
func Fn664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, e, y, f, z, k, g, A, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, B, d, v, C, D, w int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x != 0 {
		goto c
	}
	v = l0 - l0
d:
	m.StepsLeft = a - 1
	C = Fn663(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	if C == -1 {
		w = -1
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[42])) = l0
	*(*int32)(unsafe.Add(b, _consts[43])) = l0
	*(*int32)(unsafe.Add(b, _consts[44])) = l0 + v
	w = 0
f:
	m.StepsLeft = a
	return w
b:
	v = d - l0
	goto d
a:
	l = c + -5
	n = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto g
	}
	s = p
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if B != 0 {
		s = u
		j = j + t
		goto h
	}
	d = u
	goto b
c:
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if y == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn671(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if f != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	switch l0 + -4 {
	case 0, 1, 2, 3, 4, 5, 6, 8, 11, 12, 13, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54:
		goto a
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn671(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn684(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch f + -6 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = c
	goto b
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5251(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = i
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn688(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	m.StepsLeft = a - 1
	Fn5251(m, 11164772)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[45]))
	if c == f {
	} else {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
		g = 0
		*(*int32)(unsafe.Add(b, _consts[45])) = g
	}
	h = 0
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d == h {
	} else {
		m.StepsLeft = a - 1
		Fn7239(m, d)
		b = m.M
		a = m.StepsLeft
		i = 0
		*(*int32)(unsafe.Add(b, _consts[46])) = i
	}
	m.StepsLeft = a
	return
}
func Fn689(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	m.StepsLeft = a - 1
	Fn137(m, 11164816, 139)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn137(m, 11164844, 140)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164816)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn134(m, 11164844)
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		c = b
	} else {
		c = l0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l0
	return
}
func Fn719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == l1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c != 0 {
			d = c
		} else {
			d = l0
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l0
	}
	return
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b int32
	if l2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5420(m, 56)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
c:
	base.MemoryFill(m, b, int32(0), int32(56))
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	f = Fn5394(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn722(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == b {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l0
	return
}
func Fn725(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, d int32
	m.StepsLeft = a - 1
	e = Fn724(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	if e == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)))
		if g != l1 {
			h = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			*(*int32)(unsafe.Add(b, uint32(h)+24)) = 0
			i = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			d = i
		} else {
			c = 0
			*(*int32)(unsafe.Add(b, uint32(l0))) = c
			d = c
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	}
	m.StepsLeft = a
	return
}
func Fn750(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	m.StepsLeft = a - 1
	e = Fn5311(m, b+12, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn2725(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn754(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	Fn755(m, l0, 8396825, l1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn760(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_, _, _ = e, g, i
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[47]))
	if l0 == 0 {
		goto c
	}
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2725(m, 8573520, 19)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn2725(m, 8573500, 19)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	i = Fn2725(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn766(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	_ = g
	m.StepsLeft = a - 1
	c = Fn739(m, l0, l1, 0, 3, 8551375)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	g = Fn2725(m, c+16, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto b
	}
	if d&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, i, j, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&(c+-1) != 0 {
		h = e
		d = c
		goto a
	}
	if c != 0 {
		goto b
	}
	f = 16
c:
	m.StepsLeft = a - 1
	g = Fn5417(m, e, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = g
	d = j
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + 1
	m.StepsLeft = a
	return h + d<<4
b:
	f = c << 5
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn791(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, f int32
	c = 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	d = Fn5424(m, c, g-h+c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = j - e
	if f == 0 {
	} else {
		base.MemoryCopy(m, d, e, f)
	}
	m.StepsLeft = a
	return d
}
func Fn792(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	e = d + -32
	if 15 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&57345 != 0 {
		goto a
	}
c:
	if d == 9 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn802(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return h
a:
	f = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	c = f
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	c = Fn790(m, d, d+8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4 - l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(f)
	m.StepsLeft = a - 1
	g = Fn5425(m, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var a, d, e, g, c int32
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 15
	if a == 0 {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if e == 0 {
		c = d
		goto a
	}
	if e != l0&255 {
		goto c
	}
	g = *(*int32)(unsafe.Add(f, uint32(a+4)))
	c = g
a:
	m.StepsLeft = b
	return c
c:
	a = a + 8
	goto b
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	c = Fn790(m, d+4, d+12)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4 - l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(f)
	m.StepsLeft = a - 1
	g = Fn5425(m, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int64
	var f int32
	c = *(*int64)(unsafe.Add(b, uint32(l1)))
	d = l2 * base.I64_extend_i32_s(l3)
	e = c + d
	*(*int64)(unsafe.Add(b, uint32(l1))) = e
	if base.B2i32(d < 0) == base.B2i32(e < c) {
		goto a
	}
	m.StepsLeft = a - 1
	Fn787(m, l0, 550, 8490978)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn824(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, f int32
	c = 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	d = Fn5424(m, c, g-h+c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = j - e
	if f == 0 {
	} else {
		base.MemoryCopy(m, d, e, f)
	}
	m.StepsLeft = a
	return d
}
func Fn828(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, e, a, j, d, k, l int32
	var f, g, h, n int64
	_ = k
	i = m.G0
	e = 16
	a = i - e
	m.G0 = a
	j = m.G0
	d = j - e
	m.G0 = d
	if a == 0 {
	} else {
		*(*int64)(unsafe.Add(c, uint32(d)+8)) = 0
		m.StepsLeft = b - 1
		k = Fn6949(m, 0, 1000, d+8)
		c = m.M
		b = m.StepsLeft
		f = *(*int64)(unsafe.Add(c, uint32(d)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(c, uint32(a))) = h
		l = base.I32_div_u_s(base.I32_wrap_i64(f-h*g), int32(1000))
		*(*int64)(unsafe.Add(c, uint32(a)+8)) = base.I64_extend_i32_u(l)
	}
	m.G0 = d + 16
	n = *(*int64)(unsafe.Add(c, uint32(a)))
	m.G0 = a + 16
	m.StepsLeft = b
	return n
}
func Fn838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, n, o, i, j, p, q, D, E, r, e, s, f, t int32
	var d, F, u, v, k, l, w, x, G, H, y, g, z, h, A, I int32
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[48]))
	if l1 == c {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	if n != 0 {
		goto e
	}
	t = 0
f:
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[49]))
	if l1 == d {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if F&1 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	if u != 0 {
		goto h
	}
	A = 0
i:
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8422765, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
b:
	t = f
	goto f
d:
	r = l1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(e == c)
	if e == c {
		f = s
		goto b
	}
	if e != 0 {
		r = e
		goto k
	}
	f = s
	goto b
e:
	o = n + 1
	i = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = o + -1
	p = 0
	q = base.B2i32(j != p)
	if j == p {
		f = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		o = j
		i = i + 4
		goto l
	}
	f = q
	goto b
c:
	A = h
	goto i
g:
	y = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(g == d)
	if g == d {
		h = z
		goto c
	}
	if g != 0 {
		y = g
		goto m
	}
	h = z
	goto c
h:
	v = u + 1
	k = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = v + -1
	w = 0
	x = base.B2i32(l != w)
	if l == w {
		h = x
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	H = *(*int32)(unsafe.Add(b, uint32(G+k)))
	if H != d {
		v = l
		k = k + 4
		goto n
	}
	h = x
	goto c
j:
	m.StepsLeft = a
	return 0
}
func Fn839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, g, C, h, D, k, l, E, n, F, G, o, p, q, i int32
	var H, c, d, r, I, j, s, t, J, u, K, v, w, e, x, f int32
	var y, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	g = Fn5415(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	h = g + 8
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	G = *(*int32)(unsafe.Add(a, uint32(F+n)))
	o = G
d:
	p = g + 40
	q = l << 4
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 1 {
		goto e
	}
	c = i
	d = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+r)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = t
	*(*int32)(unsafe.Add(a, uint32(d+r))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if t&65280 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
g:
	u = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = K
	v = 16
	w = c + v
	if w != i+q {
		c = w
		d = d + v
		goto f
	}
a:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	e = i
	x = q
	f = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	y = 16
	z = x + -16
	if z != 0 {
		e = e + y
		x = z
		f = f + y
		goto h
	}
	goto a
	goto a
}
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k int32
	if uint32(l1) < 5 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn3172(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	g = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5221(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l0 + -8
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn918(m, d, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn845(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, F, o, G, H, p, q, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, y, g int32
	var z, A int32
	var k, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+72)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	h = e + 24
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
d:
	q = e + 56
	r = n << 4
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	c = i
	d = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
g:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+r {
		c = x
		d = d + w
		goto f
	}
a:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	p = l0 + 28
	goto d
e:
	f = i
	y = r
	g = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	z = 16
	A = y + -16
	if A != 0 {
		f = f + z
		y = A
		g = g + z
		goto h
	}
	goto a
	goto a
}
func Fn846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k int32
	if uint32(l1) < 5 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn3172(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	g = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5221(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l0 + -24
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn975(m, d, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, k, l, F, n, G, H, o, p, q, i int32
	var I, c, d, r, J, j, s, t, K, u, L, v, w, f, x, g int32
	var y, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n)))
	o = H
d:
	p = e + 48
	q = l << 4
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	c = i
	d = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+r)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = t
	*(*int32)(unsafe.Add(a, uint32(d+r))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if t&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
g:
	u = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = L
	v = 16
	w = c + v
	if w != i+q {
		c = w
		d = d + v
		goto f
	}
a:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = i
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 8 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if d != 8 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+96))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+96))
	if g == j {
		goto b
	}
a:
	m.StepsLeft = a - 1
	k = Fn3167(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8414888, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 1
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn862(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, i, E, l, n, F, o, G, H, p, q, r, j int32
	var I, d, e, s, J, k, t, u, K, v, L, w, x, f, y, g int32
	var z, A int32
	var h, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = c + 32
	m.StepsLeft = b - 1
	Fn3215(m, i, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
d:
	q = c + 64
	r = n << 4
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	d = j
	e = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if u&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
g:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != j+r {
		d = x
		e = e + w
		goto f
	}
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
c:
	p = l0 + 28
	goto d
e:
	f = j
	y = r
	g = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	z = 16
	A = y + -16
	if A != 0 {
		f = f + z
		y = A
		g = g + z
		goto h
	}
	goto a
	goto a
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, f, l, c, n, e, o, p, q int32
	var r int64
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch g + -3 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 8:
		goto i
	case 13:
		goto j
	case 15:
		goto k
	}
a:
	e = c
c:
	if e == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn3585(m, 8496298, l1+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = a
	return 11252456
l:
	m.StepsLeft = a - 1
	p = Fn3147(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	m.StepsLeft = a
	return p
b:
	e = 1
	goto c
k:
	m.StepsLeft = a - 1
	n = Fn7207(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(n == 0)
	goto c
j:
	f = 16
	m.StepsLeft = a - 1
	l = Fn7207(m, l1+f, 8481339, f)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(l == 0)
	goto a
i:
	m.StepsLeft = a - 1
	k = Fn7207(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	c = d
	goto a
h:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if r == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	j = Fn7207(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	i = Fn7207(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	h = Fn7207(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		c = d
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, b, d, g, h, o, p, q, r, s, t int32
	var e, i, j, k, l int64
	m.StepsLeft = c - 1
	f = Fn643(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = base.I64_extend_i32_s(l1)
	d = 0
	m.StepsLeft = c - 1
	Fn605(m, e, b, b+8, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	i = 86400
	j = base.I64_rem_s(e, i)
	k = j>>63&i + j
	g = base.I32_wrap_i64(k)
	h = 60
	o = base.I32_rem_u_s(g, h)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(o)
	p = base.I32_div_u_s(g, int32(3600))
	l = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	q = base.I32_div_s(base.I32_wrap_i64(l*4294963696+k), h)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn642(m, r, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(t)+48)) = base.I64_extend_i32_s(l2)
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn928(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[51]))
	if f == e {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	i = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	Fn929(m, l1, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d + -8
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn908(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(l1)
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(l2)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_s(l3)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn642(m, j, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn961(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d + -8
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn908(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn608(m, e, base.I64_extend_i32_s(l1))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn642(m, i, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int64)(unsafe.Add(b, uint32(k)+48)) = 0
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn966(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h int32
	var i int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c+-8)))
	if d != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int64)(unsafe.Add(b, uint32(d)+48))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(i)
	m.StepsLeft = a
	return
}
func Fn1001(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		d = *(*int32)(unsafe.Add(b, uint32(c+-12)))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c+-6))))
		i = int32(*(*uint8)(unsafe.Add(b, uint32(c+-7))))
		e = (h + i) & 3
		if d == e {
		} else {
			*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
			*(*int32)(unsafe.Add(b, uint32(l1))) = d - e
		}
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1017(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	_ = e
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	e = Fn3473(m, l1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn649(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(b, uint32(c+-8))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c+-16))) = g
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1039(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn138(m, 11248812, 293, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1052(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, n, o, p, x, d, c, g, y, e, J, K, L, N, O, P int32
	var Q, R, f, S, z, q, T, A, r, U, B, s, V, C, t, W int32
	var D, u, X, E, F, Y, v, G, Z, H, I, k, aa, w, ab, ac int32
	var l, ad, h, ae, af, i int32
	j = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == j {
		i = j
		goto a
	}
	o = 8487764
	p = 27
	x = 0
	d = 5381
	c = x
	g = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = p + g
	if uint32(y) < 8 {
		goto j
	}
	e = 33
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	d = (((((((d*e+J)*e+K)*e+L)*e+N)*e+O)*e+P)*e+Q)*e + R
	c = c + 8
	g = g + -8
	goto i
a:
	m.StepsLeft = b
	return i
k:
	if l == 0 {
		i = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ad != 6 {
		i = j
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		i = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	i = h
	goto a
j:
	f = o - g
	switch y {
	default:
		v = d
	case 1:
		goto l
	case 2:
		D = d
		u = f
		goto c
	case 3:
		goto m
	case 4:
		B = d
		s = f
		goto d
	case 5:
		goto n
	case 6:
		z = d
		q = f
		goto e
	case 7:
		goto o
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = G + (Z|v)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != -1 {
		goto r
	}
	l = 0
s:
	goto k
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	v = E*33 + Y
	goto p
c:
	X = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	E = D*33 + X
	F = u + 1
	goto f
g:
	W = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	D = C*33 + W
	u = t + 1
	goto c
d:
	V = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	C = B*33 + V
	t = s + 1
	goto g
h:
	U = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	B = A*33 + U
	s = r + 1
	goto d
e:
	T = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = z*33 + T
	r = q + 1
	goto h
o:
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	z = d*33 + S
	q = o - g + 1
	goto e
l:
	E = d
	F = f
	goto f
m:
	C = d
	t = f
	goto g
n:
	A = d
	r = f
	goto h
r:
	k = G + I
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aa != v|-2147483648 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ab != p {
		goto b
	}
	m.StepsLeft = b - 1
	ac = Fn7207(m, w+16, o, p)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		l = k
		goto s
	}
b:
	H = k + 12
	goto q
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, c, g, n, o, h, i, p, q, d, j, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 4 {
		c = e
		goto c
	}
	f = 4
	m.StepsLeft = a - 1
	k = Fn5150(m, l1+16, f, 8477836, f)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l
c:
	if c != 3 {
		h = c
		goto d
	}
	g = 3
	m.StepsLeft = a - 1
	n = Fn5150(m, l1+16, g, 8421599, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = o
d:
	if h != 2 {
		goto e
	}
	i = 2
	m.StepsLeft = a - 1
	p = Fn5150(m, l1+16, i, 8456007, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	q = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(q != 0)
f:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(d)
	if l5 == 2 {
		goto a
	}
	if l5 == 8 {
		goto a
	}
	if l5 == 64 {
		goto a
	}
	if d != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6840(m, j, 8192, 8504004, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
b:
	d = 1
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, c, g, n, o, h, i, p, q, d, j, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 4 {
		c = e
		goto c
	}
	f = 4
	m.StepsLeft = a - 1
	k = Fn5150(m, l1+16, f, 8477836, f)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l
c:
	if c != 3 {
		h = c
		goto d
	}
	g = 3
	m.StepsLeft = a - 1
	n = Fn5150(m, l1+16, g, 8421599, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = o
d:
	if h != 2 {
		goto e
	}
	i = 2
	m.StepsLeft = a - 1
	p = Fn5150(m, l1+16, i, 8456007, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	q = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(q != 0)
f:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(d)
	if l5 == 2 {
		goto a
	}
	if l5 == 8 {
		goto a
	}
	if l5 == 64 {
		goto a
	}
	if d == 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6840(m, j, 8192, 8503883, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
b:
	d = 1
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, c, g, n, o, h, i, p, q, d, j, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 4 {
		c = e
		goto c
	}
	f = 4
	m.StepsLeft = a - 1
	k = Fn5150(m, l1+16, f, 8477836, f)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l
c:
	if c != 3 {
		h = c
		goto d
	}
	g = 3
	m.StepsLeft = a - 1
	n = Fn5150(m, l1+16, g, 8421599, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = o
d:
	if h != 2 {
		goto e
	}
	i = 2
	m.StepsLeft = a - 1
	p = Fn5150(m, l1+16, i, 8456007, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	q = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(q != 0)
f:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(d)
	if l5 == 2 {
		goto a
	}
	if l5 == 8 {
		goto a
	}
	if l5 == 64 {
		goto a
	}
	if d != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6840(m, j, 8192, 8503963, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
b:
	d = 1
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, c, g, n, o, h, i, p, q, d, j, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 4 {
		c = e
		goto c
	}
	f = 4
	m.StepsLeft = a - 1
	k = Fn5150(m, l1+16, f, 8477836, f)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l
c:
	if c != 3 {
		h = c
		goto d
	}
	g = 3
	m.StepsLeft = a - 1
	n = Fn5150(m, l1+16, g, 8421599, g)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = o
d:
	if h != 2 {
		goto e
	}
	i = 2
	m.StepsLeft = a - 1
	p = Fn5150(m, l1+16, i, 8456007, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	q = Fn7195(m, l1+16)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(q != 0)
f:
	*(*uint8)(unsafe.Add(b, uint32(l3+l2))) = uint8(d)
	if l5 == 2 {
		goto a
	}
	if l5 == 8 {
		goto a
	}
	if l5 == 64 {
		goto a
	}
	if d != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6840(m, j, 8192, 8503840, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
b:
	d = 1
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn1088(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, f, b, g, h, i int32
	_ = h
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if e == 2 {
		goto b
	}
	d = 2
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, b, b, b, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	h = Fn5133(m, l1, l0+48, l0+64)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, b, e, g, h, i, j, k int32
	_ = j
	f = m.G0
	d = 128
	b = f - d
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn1121(m, l0, l1, b, d)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if e != -1 {
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(c, _consts[61]))
	m.StepsLeft = a - 1
	j = Fn3385(m, i, b, h)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 9193864
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	e = Fn1376(m, a, l1, l2)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 9193952
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	e = Fn1376(m, a, l1, l2)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn1152(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e + -7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn1154(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, d, b, g, e int64
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = f ^ c
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	e = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(e, int64(45))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d ^ b<<17
	*(*int64)(unsafe.Add(a, uint32(l0))) = e ^ c
	return base.I64_rotl(b*5, int64(7)) * 9
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 9193972
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	e = Fn1376(m, a, l1, l2)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	var g int64
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn1122(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 4
	g = int64(*(*uint32)(unsafe.Add(c, uint32(b)+12)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn1123(m, l1, l2, b+12, 1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	m.StepsLeft = a
	return g
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 9194084
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	e = Fn1376(m, a, l1, l2)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return e
}
func Fn1169(m *base.Module, l0 float64, l1 float64) float64 {
	var a, i, j, e, b, k, l, f float64
	var c, g, n, o, p, d, h, q, r, s int64
	if base.F64_gt(base.F64_abs(l0), base.F64_abs(l1)) == 0 {
		goto e
	}
	a = float64(1.7976931348623157e+308)
	if base.F64_eq(l0, l0)&base.F64_eq(a, a) != 0 {
		goto f
	}
	e = base.F64_add(l0, a)
a:
	return base.F64_sub(e, l0)
e:
	b = float64(-1.7976931348623157e+308)
	if base.F64_eq(l1, l1)&base.F64_eq(b, b) != 0 {
		goto g
	}
	f = base.F64_add(l1, b)
b:
	return base.F64_sub(l1, f)
f:
	c = base.I64_reinterpret_f64(l0)
	g = base.I64_reinterpret_f64(a)
	if c == g {
		j = a
		goto c
	}
	n = 9223372036854775807
	o = g & n
	p = c & n
	if p != 0 {
		goto h
	}
	if o == 0 {
		goto i
	}
	i = base.F64_copysign(float64(5e-324), a)
j:
	e = i
	goto a
c:
	e = j
	goto a
h:
	if uint64(o) < uint64(p) {
		goto k
	}
	if -1 < g^c {
		goto l
	}
k:
	e = base.F64_reinterpret_i64(c + -1)
	goto a
i:
	i = a
	goto j
l:
	j = base.F64_reinterpret_i64(c + 1)
	goto c
g:
	d = base.I64_reinterpret_f64(l1)
	h = base.I64_reinterpret_f64(b)
	if d == h {
		l = b
		goto d
	}
	q = 9223372036854775807
	r = h & q
	s = d & q
	if s != 0 {
		goto m
	}
	if r == 0 {
		goto n
	}
	k = base.F64_copysign(float64(5e-324), b)
o:
	f = k
	goto b
d:
	f = l
	goto b
m:
	if uint64(r) < uint64(s) {
		goto p
	}
	if -1 < h^d {
		goto q
	}
p:
	f = base.F64_reinterpret_i64(d + -1)
	goto b
n:
	k = b
	goto o
q:
	l = base.F64_reinterpret_i64(d + 1)
	goto d
}
func Fn1170(m *base.Module, l0 float64, l1 float64, l2 float64) int64 {
	var b, c, a, d, e float64
	b = base.F64_div(l1, l2)
	c = base.F64_div(l0, l2)
	a = base.F64_sub(b, c)
	if base.F64_le(base.F64_abs(l0), base.F64_abs(l1)) == 0 {
		d = base.F64_sub(b, base.F64_add(c, a))
	} else {
		d = base.F64_sub(base.F64_div(base.F64_neg(l0), l2), base.F64_sub(a, b))
	}
	e = base.F64_ceil(a)
	return base.I64_trunc_sat_f64_u(e) + base.I64_extend_i32_u(base.F64_eq(a, e)&base.F64_gt(d, float64(0)))
}
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, j, D, k, l, E, n, F, G, o, p, q, h int32
	var H, d, e, r, I, i, s, t, J, u, K, v, w, f, x, g int32
	var y, z, L, N int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = c + 8
	m.StepsLeft = b - 1
	Fn3215(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	G = *(*int32)(unsafe.Add(a, uint32(F+n)))
	o = G
d:
	p = c + 40
	q = l << 4
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 1 {
		goto e
	}
	d = h
	e = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+r)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(d+s)))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = t
	*(*int32)(unsafe.Add(a, uint32(e+r))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if t&65280 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
g:
	u = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = K
	v = 16
	w = d + v
	if w != h+q {
		d = w
		e = e + v
		goto f
	}
a:
	m.StepsLeft = b - 1
	L = Fn1372(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = h
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn1376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	var g int64
	d = m.G0
	b = d - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(c, uint32(l0)))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = g
	m.StepsLeft = a - 1
	e = Fn1370(m, b+8, l2-l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e + l1
}
func Fn1378(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[63])) = 0
	m.StepsLeft = a - 1
	Fn1131(m, 11165652)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[62])) = uint8(e)
a:
	m.StepsLeft = a
	return 11165652
b:
	m.StepsLeft = a
	return 0
}
func Fn1385(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn1378(m)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, _consts[64]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, b, 11165652)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(c, uint32(b)))
		m.G0 = b + 16
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, k, l, F, n, G, H, o, p, q, i int32
	var I, c, d, r, J, j, s, t, K, u, L, v, w, f, x, g int32
	var y, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n)))
	o = H
d:
	p = e + 48
	q = l << 4
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	c = i
	d = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+r)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = t
	*(*int32)(unsafe.Add(a, uint32(d+r))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if t&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
g:
	u = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = L
	v = 16
	w = c + v
	if w != i+q {
		c = w
		d = d + v
		goto f
	}
a:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = i
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn1536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1537(m, l0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn1541(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, d int32
	b = l0
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
		if 9 < uint32((d+-48)&255) {
			break
		}
		b = b + 1
		c = c*10 + d + -48
		continue
		break
	}
	m.StepsLeft = a
	return c
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, d int32
	switch l5 + -1 {
	case 0:
		d = 0
		goto b
	default:
	case 3:
		goto c
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	f = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	if f == e {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1572(m, 11168716, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	h = Fn269(m, l1+16, 11168732)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	c = -1
f:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	c = 0
	goto f
}
func Fn1573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, g, h, i, f int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn185(m, 8447838, 8, 0, d)
	c = m.M
	a = m.StepsLeft
	if e != 0 {
		goto b
	}
	b = d
c:
	if b == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn1574(m, b, 11172828, 1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if h == -1 {
		f = -1
		goto e
	}
a:
	f = 0
e:
	m.StepsLeft = a
	return f
b:
	b = e + 16
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn1584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g, h, i int32
	b = -56
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = b + 8
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	e = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[66])))
	f = *(*int32)(unsafe.Add(c, uint32(e)+8))
	g = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	h = Fn711(m, f, g)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if h != -1 {
		b = d
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn1597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, d, c, g, v, e, I, J, K, L, N, O, P, Q int32
	var f, R, w, n, S, x, o, T, y, p, U, z, q, V, A, r int32
	var W, B, C, X, s, D, Y, E, F, i, Z, t, aa, ab, h, ac int32
	var ad, ae, af, u, G, H int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	k = 8469200
	l = 11
	d = 5381
	c = j
	g = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + g
	if uint32(v) < 8 {
		goto j
	}
	e = 33
	I = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	d = (((((((d*e+I)*e+J)*e+K)*e+L)*e+N)*e+O)*e+P)*e + Q
	c = c + 8
	g = g + -8
	goto i
b:
	m.StepsLeft = b
	return
k:
	if h == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ac != 4 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	u = ad
m:
	G = 0
	if G < u {
		goto n
	}
	H = G
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
j:
	f = k - g
	switch v {
	default:
		s = d
	case 1:
		goto p
	case 2:
		A = d
		r = f
		goto c
	case 3:
		goto q
	case 4:
		y = d
		p = f
		goto d
	case 5:
		goto r
	case 6:
		w = d
		n = f
		goto e
	case 7:
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = D + (Y|s)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		goto v
	}
	h = 0
w:
	goto k
f:
	X = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	s = B*33 + X
	goto t
c:
	W = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	B = A*33 + W
	C = r + 1
	goto f
g:
	V = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = z*33 + V
	r = q + 1
	goto c
d:
	U = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = y*33 + U
	q = p + 1
	goto g
h:
	T = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = x*33 + T
	p = o + 1
	goto d
e:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	x = w*33 + S
	o = n + 1
	goto h
s:
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	w = d*33 + R
	n = k - g + 1
	goto e
p:
	B = d
	C = f
	goto f
q:
	z = d
	q = f
	goto g
r:
	x = d
	o = f
	goto h
v:
	i = D + F
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != s|-2147483648 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aa != l {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn7207(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		h = i
		goto w
	}
a:
	E = i + 12
	goto u
l:
	m.StepsLeft = b - 1
	ae = Fn5109(m, h, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		u = ae
		goto m
	}
	m.StepsLeft = b
	return
n:
	H = u
	goto o
}
func Fn1598(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if e != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1603(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if e != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1605(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if e != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[76]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn1626(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	e := m.M
	var b, c, d, f int32
	b = l0
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d < 1 {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(e, uint32(c&63)+uint32(_consts[77]))))
		*(*uint8)(unsafe.Add(e, uint32(b))) = uint8(f)
		b = b + 1
		c = int32(uint32(c) >> 6)
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l2 < 3 {
	} else {
		b = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(b)
		c = 12330
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if d != 42 {
		} else {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
			if e != 48 {
			} else {
				f = 49
				*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(f)
			}
		}
	}
	return
}
func Fn1653(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = l0
	c = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(g, uint32(b)))
		e = 16711935
		*(*int32)(unsafe.Add(g, uint32(b))) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e
		f = c + -1
		if f != 0 {
			b = b + 4
			c = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn1663(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 60 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
		if e != 36 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
			if f != 50 {
				a = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
				a = base.B2i32(g == 121)
			}
		}
	}
	return a
}
func Fn1667(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, n, u, v, h, i, w, o, j, p, d, e, x, q, y int32
	var z, r, k, s, l, f, A, B, g int32
	_, _ = t, u
	c = 0
	if l0 == c {
		g = c
		goto a
	}
	t = 11246732
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		h = n
		goto e
	}
	m.StepsLeft = b - 1
	u = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = v
e:
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	o = *(*int32)(unsafe.Add(a, uint32(i+(w|h)<<2)))
	if o == -1 {
		goto c
	}
	j = i + o
	p = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if p == l0 {
		l = j
		goto d
	}
	d = j
	e = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != h {
		goto b
	}
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != y {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn7207(m, e+16, l0+16, q)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		l = d
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto c
	}
	k = i + r
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s != l0 {
		d = k
		e = s
		goto f
	}
	l = k
d:
	f = l
g:
	if f == 0 {
		g = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 13 {
		g = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	g = B
a:
	m.StepsLeft = b
	return g
c:
	f = 0
	goto g
}
func Fn1681(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, v, i, w, g, k, h, j, x, y, z, A, l, B int32
	var n, C, D, E, F, c, o, p, G, H, I, J, K, L, N, O int32
	var d, q, r, P, Q, R, S, T, s, U, V, e int32
	f = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 0 {
		e = f
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	if u == 0 {
		e = f
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if v == 0 {
		e = f
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	g = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != w {
		goto h
	}
	k = 1
	h = l0 + 23
	j = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(x) <= uint32(j) {
		s = k
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != y {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	m.StepsLeft = b - 1
	A = Fn1682(m, l0, z, k)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto d
	}
j:
	h = h + 2
	j = j + 1
	goto i
a:
	m.StepsLeft = b
	return e
k:
	if s != 0 {
		e = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if U == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V + 1
l:
	e = 0
	goto a
f:
	goto k
d:
	s = 0
	goto f
h:
	l = l0 + 55 + g<<1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if i != B {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if i != C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		goto e
	}
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	c = l0 + 120
	o = F + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + -1
	if p == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G != n&255 {
		c = c + 12
		o = p
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto c
	}
	goto d
b:
	g = g + 1
	goto g
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	d = l0 + 217
	q = O + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + -1
	if r == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P != n&255 {
		d = d + 3
		q = r
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto d
	}
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1683(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 80
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	e = Fn1676(m, b+12, 462, 463)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 80
	m.StepsLeft = a
	return base.B2i32(e == 0)
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, e, f, h, i, g, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	if e == 0 {
		b = c
		goto a
	}
	f = l0 + 4
	m.StepsLeft = a - 1
	h = Fn2930(m, e, f, l1)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == l1 {
		b = f
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(d, uint32(l0))) = g
	b = g
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn1686(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, l, e, n, f, o, g, h, c, p, q, d, r, s int32
	var t int32
	_ = i
	if 20 < uint32(l0) {
		goto c
	}
	if int32(base.Ui32(int32(2091007))>>(uint(l0)%32))&1 != 0 {
		goto d
	}
c:
	i = 11246776
	j = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if j&4 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(k) <= uint32(l0) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	e = l + l0<<4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	if d != 0 {
		goto f
	}
	m.StepsLeft = b
	return 8462229
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[83])))
	m.StepsLeft = b
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s
e:
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	g = f + (o|l0)<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = f + h
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != l0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == 0 {
		d = c
		goto b
	}
h:
	g = c + 12
	goto g
}
func Fn1698(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, b, h, i, c, d, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = Fn2930(m, l0, b+12, 4)
	f = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if h != 4 {
		e = 0
	} else {
		c = *(*int32)(unsafe.Add(f, uint32(b)+12))
		d = 16711935
		e = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn1704(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, b, h, i, c, d, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = Fn2930(m, l0, b+14, 2)
	f = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	c = int32(*(*uint16)(unsafe.Add(f, uint32(b)+14)))
	m.G0 = b + 16
	d = 8
	if uint32(h) < 2 {
		e = 0
	} else {
		e = c<<(uint(d)%32) | int32(uint32(c)>>(uint(d)%32))
	}
	m.StepsLeft = a
	return e & 65535
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		f = 1
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	*(*uint8)(unsafe.Add(g, uint32(c))) = uint8(e)
	if e != 0 {
		b = b + 2
		c = c + 1
		d = d + -1
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
}
func Fn1722(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	_ = e
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[85]))
	if c == d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn4841(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = g + 1
c:
	*(*int32)(unsafe.Add(b, _consts[85])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn1727(m, l0+16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+80))
	m.StepsLeft = a - 1
	Fn4843(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[85]))
	if d != i {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1722(m, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, n, f, o, p, g, c, h, q, i, r, d, s, t int32
	var e int32
	_, _, _ = j, o, s
	switch l0 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		e = l3
	}
b:
	m.StepsLeft = a
	return e
e:
	g = l2 + l3
	c = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l3 + c
	if h == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+c+-1))))
	i = q + -9
	if 23 < uint32(i) {
		goto a
	}
	if int32(1)<<(uint(i)%32)&8388639 == 0 {
		goto a
	}
	c = c + -1
	goto f
d:
	m.StepsLeft = a - 1
	j = Fn2725(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[86]))
	if l != 0 {
		goto g
	}
	f = 0
h:
	if 0 < f {
		e = l3
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn2804(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return l3
	}
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	n = Fn99(m, 11248408)
	b = m.M
	a = m.StepsLeft
	f = n
	goto h
i:
	m.StepsLeft = a - 1
	s = Fn3494(m, l1, l2, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = d
	goto b
a:
	if c == 0 {
		d = l3
		goto j
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(g+c))) = uint8(r)
	d = h
j:
	goto i
}
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn6950(m, d)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if f&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, _consts[87])) = e
	goto d
e:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn1789(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f int32
	if l0 == 0 {
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	b = b + 4
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn1794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k int32
	var e, f, g, l, n, h, o, p, d int64
	_ = j
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		m.StepsLeft = b - 1
		j = Fn6949(m, 0, 1000, c+8)
		a = m.M
		b = m.StepsLeft
		e = *(*int64)(unsafe.Add(a, uint32(c)+8))
		f = 1000000000
		g = base.I64_div_u_s(e, f)
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		k = base.I32_div_u_s(base.I32_wrap_i64(e-g*f), int32(1000))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(k)
	}
	m.G0 = c + 16
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = l + n
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = o + p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	if d < 1000000 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0))) = h + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d + -1000000
	}
	m.StepsLeft = b
	return
}
func Fn1806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, g, w, e, j, h, x, k, c, l, y, f, n, i, z, o int32
	var d, p, q int32
	var r, s, t, u int64
	v = m.G0
	g = v - 16
	m.G0 = g
	w = m.G0
	e = w - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 28
c:
	c = -1
a:
	m.G0 = e + 32
	if l1 != 0 {
		goto h
	}
	l = 4
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = c&-5 | l
	y = m.G0
	f = y - 32
	m.G0 = f
	switch int32(3) {
	case 0:
		d = 4
		goto b
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 28
d:
	d = -1
b:
	m.G0 = f + 32
	m.G0 = g + 16
	p = -1
	if d == p {
		goto m
	}
	q = 0
n:
	m.StepsLeft = b
	return q
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	x = *(*int32)(unsafe.Add(a, 0))
	m.StepsLeft = b - 1
	k = Fn6953(m, l0, x&4095)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto o
	}
	c = 0
	goto a
f:
	m.StepsLeft = b - 1
	j = Fn6952(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = j
	goto c
e:
	c = 0
	goto a
p:
	r = *(*int64)(unsafe.Add(a, uint32(e)+16))
	s = r & 64
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if r&16386 == 0 {
		goto q
	}
	if s == 0 {
		goto r
	}
	c = h | 335544320
	goto a
q:
	if s == 0 {
		goto s
	}
	c = h | 268435456
	goto a
r:
	c = h | 67108864
	goto a
s:
	c = h | 134217728
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[87])) = k
	goto c
h:
	l = 0
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g + 4
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	o = Fn6953(m, l0, z&4095)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto t
	}
	d = 0
	goto b
k:
	m.StepsLeft = b - 1
	n = Fn6952(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = n
	goto d
j:
	d = 0
	goto b
u:
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	u = t & 64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if t&16386 == 0 {
		goto v
	}
	if u == 0 {
		goto w
	}
	d = i | 335544320
	goto b
v:
	if u == 0 {
		goto x
	}
	d = i | 268435456
	goto b
w:
	d = i | 67108864
	goto b
x:
	d = i | 134217728
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[87])) = o
	goto d
m:
	q = p
	goto n
}
func Fn1807(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	d = 1024
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0&-1024 + d
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8557337, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		m.StepsLeft = a - 1
		f = Fn2944(m, d, l1, l2)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return 0
		}
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		e = *(*int32)(unsafe.Add(b, uint32(h)+96))
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(b, uint32(l3))) = e
		m.StepsLeft = a
		return f
	}
	m.StepsLeft = a
	return -1
}
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e == 0 {
		goto b
	}
	if l1 == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	return g
a:
	return d
b:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = c
	goto a
}
func Fn1819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		if l1 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		}
		return 0
	}
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if e != 0 {
		c = 76
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+c)))
	return f
}
func Fn1831(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f, g, h, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)))
		if d == 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			if e == 0 {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
				if f == 0 {
					b = a
				} else {
					g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
					if g == 0 {
						b = a
					} else {
						h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
						b = base.B2i32(h != 0)
					}
				}
			}
		}
	}
	return b
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int64
	var d, e int32
	b = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(l3)
	if l2 == 0 {
		goto a
	}
	if base.I32_wrap_i64(int64(uint64(b)>>32)) != 0 {
		d = 0
		*(*int32)(unsafe.Add(c, _consts[87])) = 48
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a - 1
	e = Fn7241(m, l1, base.I32_wrap_i64(b))
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = e - f
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if d != 0 {
		if c == 0 {
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(l1)))
			base.MemoryCopy(m, d, i, c)
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + c
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		if c != e {
			m.StepsLeft = a - 1
			f = Fn1840(m, l0, l1, l2)
			b = m.M
			a = m.StepsLeft
			g = m.ExcPending
			if g != 0 {
				m.StepsLeft = a
				return 0
			}
			m.StepsLeft = a
			return f
		}
		d = 8519962
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		m.StepsLeft = a
		return 1
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return 1
}
func Fn1852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, i, j, k, f, h, l, e, n, o, p, q, r, c int32
	d = 1
	if l0 != 0 {
		goto c
	}
	h = 0
d:
	if h != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != p {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn1851(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	c = q
a:
	m.StepsLeft = b
	return c
c:
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		f = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = base.B2i32(k != 0)
b:
	h = f
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn1853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, j, d, f, c, k, l, n, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g != 0 {
		goto a
	}
	if l0 != 0 {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
a:
	m.StepsLeft = b
	return
c:
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = base.B2i32(j != 0)
b:
	f = d
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn1857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c int32
	if l0 == 0 {
		goto a
	}
	if uint32(l1) <= uint32(l0) {
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if 25 < uint32((c+-65)&255) {
		b = b + 1
		goto b
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
}
func Fn1859(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	d := m.M
	var a, c, e int32
	if uint32(l1) <= uint32(l0) {
	} else {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(l1) <= uint32(a) {
				break
			}
			c = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
			if 25 < uint32((c+-65)&255) {
			} else {
				e = c | 32
				*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(e)
			}
			a = a + 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, g, h, i, j, k, c, e, l, n, f int32
	if l2 != 0 {
		goto b
	}
	e = 10433448
c:
	m.StepsLeft = a - 1
	l = Fn1856(m, l0, l1, 0, e)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = l
e:
	m.StepsLeft = a
	return f
b:
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(l2)))
	if g == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(l2)+4))
	if h == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l2)+8))
	if i == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(d, uint32(l2)+12))
	if j == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(d, uint32(l2)+16))
	c = base.B2i32(k != 0)
a:
	if c != 1 {
		f = 10
		goto e
	}
	e = l2
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&l1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if uint32(e) <= uint32(c) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn1840(m, l2, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 1
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = h | l1
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, d, g, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch l1 + -1 {
	case 0:
		e = a
		goto a
	case 1:
		goto b
	default:
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	c = 2
	d = f*10 + a*100
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	e = d + g
a:
	return e & 255
b:
	c = 1
	d = a * 10
	goto c
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, b, f, d int32
	if uint32(l2) <= uint32(l1) {
		d = l2
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = (e + -48) & 255
	if uint32(c) <= 9 {
		goto b
	}
	return l1
a:
	return d
b:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(b) {
		goto c
	}
	f = b + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0+b)+1)) = uint8(c)
c:
	d = l1 + 1
	goto a
}
func Fn1884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, e, d, g, h, i, j int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l2) {
		goto d
	}
	m.StepsLeft = a
	return l2
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn1887(m, l0, l3)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if f != 47 {
		m.StepsLeft = a
		return b
	}
	e = b + 1
	m.StepsLeft = a - 1
	d = Fn1882(m, l0, e, l2, l3)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn1883(m, l0, e, d, l3)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn1909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, u, e, o, v, d, f, p, g, w, q, h, i, x, j, r int32
	var k, y, s, t, z, b, n int32
	l = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 == l {
		n = l
	} else {
		if l1 == 0 {
			n = l
		} else {
			o = e + 12
			v = m.G0
			d = v - 16
			m.G0 = d
			f = 1
			if o == 0 {
				b = f
			} else {
				if l0 == 0 {
					b = f
				} else {
					if uint32(l1) <= uint32(l0) {
						b = f
					} else {
						p = 0
						*(*uint8)(unsafe.Add(c, uint32(d)+12)) = uint8(p)
						m.StepsLeft = a - 1
						g = Fn1876(m, d+12, l0, l1)
						c = m.M
						a = m.StepsLeft
						if g == p {
							b = f
						} else {
							if uint32(l1) <= uint32(g) {
								b = f
							} else {
								w = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
								if w != 46 {
									b = f
								} else {
									q = d + 12
									m.StepsLeft = a - 1
									Fn1873(m, q, o)
									c = m.M
									a = m.StepsLeft
									h = 1
									m.StepsLeft = a - 1
									i = Fn1876(m, q, g+h, l1)
									c = m.M
									a = m.StepsLeft
									if i == 0 {
										b = h
									} else {
										if uint32(l1) <= uint32(i) {
											b = h
										} else {
											x = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
											if x != 46 {
												b = h
											} else {
												j = 1
												r = d + 12
												m.StepsLeft = a - 1
												Fn1873(m, r, e+13)
												c = m.M
												a = m.StepsLeft
												m.StepsLeft = a - 1
												k = Fn1876(m, r, i+j, l1)
												c = m.M
												a = m.StepsLeft
												if k == 0 {
													b = j
												} else {
													if uint32(l1) <= uint32(k) {
														b = j
													} else {
														y = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
														if y != 46 {
															b = j
														} else {
															s = d + 12
															m.StepsLeft = a - 1
															Fn1873(m, s, e+14)
															c = m.M
															a = m.StepsLeft
															t = 1
															m.StepsLeft = a - 1
															z = Fn1876(m, s, k+t, l1)
															c = m.M
															a = m.StepsLeft
															if z != l1 {
																b = t
															} else {
																m.StepsLeft = a - 1
																Fn1873(m, d+12, e+15)
																c = m.M
																a = m.StepsLeft
																b = 0
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
			m.G0 = d + 16
			n = base.B2i32(b == 0)
		}
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return n
}
func Fn1917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l1) {
		goto c
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	c = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if uint32((c+-48)&255) < 10 {
		b = b + 1
		goto b
	}
	goto a
	goto a
}
func Fn1929(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = f
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+168)))
	if d != 0 {
		goto b
	}
	c = l0 + 84
	m.StepsLeft = a - 1
	Fn1936(m, c, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn1865(m, c, -1, 9206484)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+168)) = uint8(h)
b:
	m.StepsLeft = a
	return l0 + 84
a:
	m.StepsLeft = a
	return 0
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, f, i, j, d int32
	e = 1
	m.StepsLeft = a - 1
	g = Fn1928(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)+40))
	if c == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(g)+44))
	if f == 0 {
		d = e
		goto a
	}
	if f == c {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn1932(m, c, f-c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	d = 4
a:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = d
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a int32
	b = 3
	if l0 == 0 {
		a = b
	} else {
		if l1 == 0 {
			a = b
		} else {
			if l2 == 0 {
				a = b
			} else {
				if l3 == 0 {
					a = b
				} else {
					d = 0
					*(*int32)(unsafe.Add(c, _consts[88])) = l1
					*(*int32)(unsafe.Add(c, _consts[89])) = l0
					*(*int32)(unsafe.Add(c, _consts[90])) = l2
					*(*int32)(unsafe.Add(c, _consts[91])) = l3
					a = d
				}
			}
		}
	}
	return a
}
func Fn1964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	if l0 != 0 {
		if l1 != 0 {
			d = (l1 + 3) & -4
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
			m.StepsLeft = a - 1
			c = Fn1965(m, l0, d)
			b = m.M
			a = m.StepsLeft
			e = m.ExcPending
			if e != 0 {
				m.StepsLeft = a
				return 0
			}
			*(*int32)(unsafe.Add(b, uint32(l0))) = c
			if c != 0 {
				*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 1
				m.StepsLeft = a
				return 0
			}
			m.StepsLeft = a
			return 2
		}
		m.StepsLeft = a
		return 9
	}
	m.StepsLeft = a
	return 3
}
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = f
	d = (l2 + 3) & -4
	if uint32(d^-1) < uint32(c) {
		g = f
	} else {
		g = c
	}
	if uint32(c) < uint32(d) {
		e = d + g
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a - 1
	h = Fn1958(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return h
}
func Fn1967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, j, e int32
	_ = g
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto a
	}
	c = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	g = Fn1968(m, l0, c, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = f
	goto c
a:
	if l1 == 0 {
		e = l0
		goto e
	}
	m.StepsLeft = a - 1
	i = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = i
e:
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn1961(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
c:
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a
	return l1
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	h = Fn1961(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
	goto a
}
func Fn1971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int32
	if l0 != 0 {
		if l1 != 0 {
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
			m.StepsLeft = a - 1
			c = Fn1958(m, l1<<2)
			b = m.M
			a = m.StepsLeft
			e = m.ExcPending
			if e != 0 {
				m.StepsLeft = a
				return 0
			}
			*(*int32)(unsafe.Add(b, uint32(l0))) = c
			if c != 0 {
				d = 0
			} else {
				d = 2
			}
			m.StepsLeft = a
			return d
		}
		m.StepsLeft = a
		return 7
	}
	m.StepsLeft = a
	return 3
}
func Fn1972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	e = Fn1961(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
b:
	if l1 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn1973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, c, i, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1^-1) < uint32(f) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f + l1
	m.StepsLeft = a - 1
	c = Fn1959(m, h, g<<2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn1974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(c) < uint32(e) {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn1973(m, l0, 128)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	m.StepsLeft = a
	return 2
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i+d<<2))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = j + 1
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = h
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn1967(m, d, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h = Fn1972(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
	if l1 == 0 {
		c = l0
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn1979(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, e, j, k, f, l, n, g, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.StepsLeft = b - 1
		g = Fn1969(m, l, n)
		a = m.M
		b = m.StepsLeft
		o = m.ExcPending
		if o != 0 {
			m.StepsLeft = b
			return 0
		}
		if g != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 1
			m.StepsLeft = b
			return g
		}
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		e = d + -1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(j+e<<2)))
		f = k
	} else {
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn1985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	if l1 == 0 {
		m.StepsLeft = a
		return 9
	}
	m.StepsLeft = a - 1
	c = Fn1976(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	d = Fn1977(m, c, l1, 24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn1992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn1967(m, d, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h = Fn1986(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
	if l1 == 0 {
		c = l0
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, f, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	d = 7
	if l1 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	e = Fn1958(m, l1*l2<<2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e != 0 {
		goto c
	}
	f = 2
d:
	c = f
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	f = 0
	goto d
}
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	e = Fn1961(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
b:
	if l1 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, i, c, j, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1^-1) < uint32(f) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f + l1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = Fn1959(m, h, g*i<<2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, c, b, h, d, e int32
	g = base.I32_rem_u_s(l2, l1)
	c = 12
	b = l0 + g*c + c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(f, uint32(b)))
	if h == l2 {
		e = b
		goto b
	}
	d = *(*int32)(unsafe.Add(f, uint32(b)+8))
	if d != 0 {
		b = l0 + d*12
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(344))
	c = j*12 + 9248140
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9248128 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9252284
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9252272 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(345))
	c = j*12 + 9256412
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9256400 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(407))
	c = j*12 + 9260572
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9260560 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(344))
	c = j*12 + 9265468
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9265456 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(413))
	c = j*12 + 9269612
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9269600 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(368))
	c = j*12 + 9274588
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9274576 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9279020
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9279008 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9283148
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9283136 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9287276
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9287264 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9291404
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9291392 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(344))
	c = j*12 + 9295532
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9295520 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(347))
	c = j*12 + 9299676
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9299664 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(347))
	c = j*12 + 9299676
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9299664 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(486))
	c = j*12 + 9303852
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9303840 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(380))
	c = j*12 + 9309708
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9309696 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, d, e, f int32
	b = l2
	if l0 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
		e = int32(uint32(b) >> 8)
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		g = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
		e = b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	return
}
func Fn2088(m *base.Module, l0 int32) int32 {
	var a int32
	if 128 <= uint32(l0) {
		if 2048 <= uint32(l0) {
			if 65536 <= uint32(l0) {
				if uint32(l0) < 1114112 {
					a = 4
				} else {
					a = 0
				}
				return a
			}
			return 3
		}
		return 2
	}
	return 1
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9314284
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9314272 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(432))
	c = j*12 + 9318508
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9318496 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(362))
	c = j*12 + 9323708
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9323696 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(373))
	c = j*12 + 9328076
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9328064 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(354))
	c = j*12 + 9332572
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9332560 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(354))
	c = j*12 + 9336844
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9336832 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(467))
	c = j*12 + 9341116
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9341104 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(343))
	c = j*12 + 9346732
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9346720 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(355))
	c = j*12 + 9351020
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9351008 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(405))
	c = j*12 + 9355292
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9355280 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(359))
	c = j*12 + 9360172
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9360160 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, k, e, d, l, f, g, h, i int32
	if uint32(l3) < 128 {
		f = l3
		goto a
	}
	j = base.I32_rem_u_s(l3, int32(373))
	c = j*12 + 9364492
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == l3 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		c = 9364480 + e*12
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 255
e:
	m.StepsLeft = b
	return base.I32_extend8_s(i)
a:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + g
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	i = g
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l
	goto a
}
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d, e int32
	a = l3
	if uint32(a) < 128 {
		goto a
	}
	if a&-128 != 63360 {
		e = 255
		goto b
	}
a:
	c = 1
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + c
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(a)
	e = c
b:
	return base.I32_extend8_s(e)
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[92])))
		d = f
	}
	return d
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[93])))
		d = f
	}
	return d
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[94])))
		d = f
	}
	return d
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[95])))
		d = f
	}
	return d
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[96])))
		d = f
	}
	return d
}
func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[97])))
		d = f
	}
	return d
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[98])))
		d = f
	}
	return d
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[99])))
		d = f
	}
	return d
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[100])))
		d = f
	}
	return d
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[101])))
		d = f
	}
	return d
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[102])))
		d = f
	}
	return d
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[103])))
		d = f
	}
	return d
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[104])))
		d = f
	}
	return d
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[104])))
		d = f
	}
	return d
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[105])))
		d = f
	}
	return d
}
func Fn2174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[106])))
		d = f
	}
	return d
}
func Fn2181(m *base.Module, l0 int32) int32 {
	var a int32
	if base.I32_extend8_s(l0) <= -1 {
		if l0&224 != 192 {
			if l0&240 != 224 {
				if l0&248 == 240 {
					a = 4
				} else {
					a = 0
				}
				return a
			}
			return 3
		}
		return 2
	}
	return 1
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[107])))
		d = f
	}
	return d
}
func Fn2184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[108])))
		d = f
	}
	return d
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[109])))
		d = f
	}
	return d
}
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[110])))
		d = f
	}
	return d
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[111])))
		d = f
	}
	return d
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[112])))
		d = f
	}
	return d
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[113])))
		d = f
	}
	return d
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[114])))
		d = f
	}
	return d
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[115])))
		d = f
	}
	return d
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[116])))
		d = f
	}
	return d
}
func Fn2193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[117])))
		d = f
	}
	return d
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if -1 < e {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[118])))
		d = f
	}
	return d
}
func Fn2197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	if 3 < uint32(l1) {
		c = 9
	} else {
		d = int32(base.Ui32(int32(538444803)) >> (uint(l1<<3) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(d)
		b = l1 << 2
		e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		c = 0
	}
	return c
}
func Fn2199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1961(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = e
b:
	if l1 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2203(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e int32
	var h, i int64
	a = l0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(a) <= uint32(l1) {
			break
		}
		d = a + -8
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a+-4))))
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
		if uint32(f) <= uint32(g) {
			a = d
			continue
		}
		h = *(*int64)(unsafe.Add(b, uint32(a)))
		i = *(*int64)(unsafe.Add(b, uint32(d)))
		*(*int64)(unsafe.Add(b, uint32(a))) = i
		*(*int64)(unsafe.Add(b, uint32(d))) = h
		if uint32(a) < uint32(l0) {
			e = a + 8
		} else {
			e = d
		}
		a = e
		continue
		break
	}
	m.StepsLeft = c
	return
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn2210(m, l0, l1, l2, b+12, l4, l5, 1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn2225(m *base.Module, l0 int32) int32 {
	var a, b, c, d int32
	if 9 < uint32(l0+-48) {
		a = l0 + -65
		if uint32(a) < 26 {
			d = a
		} else {
			b = l0 + -97
			if uint32(b) < 26 {
				c = b
			} else {
				c = 36
			}
			d = c
		}
		return d
	}
	return l0 + -22
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[121])))
	m.StepsLeft = a - 1
	f = Fn2239(m, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		c = 11
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, g, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e int32
	if l0 != 0 {
		m.StepsLeft = a - 1
		c = Fn1993(m, l1, l2+1)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return 0
		}
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		if c == d {
			e = 0
		} else {
			g = 0
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
			h = *(*int32)(unsafe.Add(b, uint32(l0)))
			e = h
		}
		m.StepsLeft = a
		return e
	}
	m.StepsLeft = a
	return 0
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, g, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	b = Fn1993(m, l1, l3+1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		e = d
		goto a
	}
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, b, l2, l3)
c:
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(b+l3))) = uint8(g)
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	e = Fn1996(m, l1, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
b:
	if l2 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn1961(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, d, e, f, g int32
	a = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == a {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[122]))))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1+a))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+uint32(_consts[122]))))
	if e == g {
		a = a + 1
		goto a
	}
b:
	m.StepsLeft = b
	return base.B2i32(uint32(l2) <= uint32(a))
}
func Fn2255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, f int32
	var g int64
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	if l1 != 0 {
		e = l1
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn1990(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn1991(m, c, 4096)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = c
b:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	m.StepsLeft = a
	return f
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2256(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == d {
		goto a
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1961(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g int32
	m.StepsLeft = a - 1
	c = Fn2260(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == l1 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn2261(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn2247(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = g + l2
	h = *(*int32)(unsafe.Add(b, uint32(c+-4)))
	if uint32(d) <= uint32(h) {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2250(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn2271(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, c, a int32
	b = 0
	if uint32(l1-l0) < 2 {
		a = b
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
		if 25 < uint32((e&223+-65)&255) {
			a = b
		} else {
			c = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
			a = base.B2i32(c == 58) | base.B2i32(c == 124)
		}
	}
	return a
}
func Fn2276(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, e, a int32
	b = 0
	if uint32(l1-l0) < 2 {
		a = b
	} else {
		d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
		if 25 < uint32((d&223+-65)&255) {
			a = b
		} else {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			a = base.B2i32(e == 58)
		}
	}
	return a
}
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, d int32
	c = l0 + 52
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	g = Fn2247(m, c, f, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		m.StepsLeft = a
		return 2
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	j = Fn2251(m, c, i, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	d = 2
d:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	goto d
}
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, g, d, b, h int32
	if l3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 7 {
		goto a
	}
	switch l2 - l1 + -2 {
	case 0:
		goto b
	case 1:
		goto d
	default:
	}
a:
	return
b:
	c = 0
	if uint32(l2-l1) < 2 {
		b = c
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((g&223+-65)&255) {
		b = c
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b = base.B2i32(d == 58) | base.B2i32(d == 124)
c:
	if b == 0 {
		goto a
	}
	h = 58
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(h)
	goto a
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-1))))
	if f != 47 {
		goto a
	}
	goto b
	goto b
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c+-1) < 2 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2299(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return d
a:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	h = Fn2241(m, l0, f, g, l2, l3, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i, j int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn272(m, l0, l1, b+15)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(c, _consts[123]))
	m.StepsLeft = a - 1
	i = Fn3385(m, h, 8506973, g)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	d = Fn2336(m, c, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if h&64 != 0 {
		goto d
	}
	e = 262
e:
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	e = 6
	goto e
}
func Fn2344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, k, l, B, d, c, g, C, e, W, X, Y, Z, aa, ab, ac int32
	var ad, f, ae, D, n, af, E, o, ag, F, p, ah, G, q, ai, H int32
	var r, aj, I, J, ak, s, K, al, L, N, h, am, t, an, ao, u int32
	var ap, O, aq, ar, v, w, as, P, x, Q, i, j, at, R, au, av int32
	var S, y, T, z, A, U, aw int32
	_, _, _ = V, ap, aq
	if l0 != 0 {
		goto m
	}
	V = 11247028
	k = 8463123
	l = 9
	B = 0
	d = 5381
	c = B
	g = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = l + g
	if uint32(C) < 8 {
		goto o
	}
	e = 33
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))))
	d = (((((((d*e+W)*e+X)*e+Y)*e+Z)*e+aa)*e+ab)*e+ac)*e + ad
	c = c + 8
	g = g + -8
	goto n
c:
	m.StepsLeft = b
	return 0
d:
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b
	return aw
m:
	ap = 11247028
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		v = O
		goto p
	}
	m.StepsLeft = b - 1
	aq = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ar
p:
	w = *(*int32)(unsafe.Add(a, _consts[132]))
	as = *(*int32)(unsafe.Add(a, _consts[133]))
	P = *(*int32)(unsafe.Add(a, uint32(w+(as|v)<<2)))
	if P == -1 {
		goto e
	}
	x = w + P
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == l0 {
		z = x
		goto f
	}
	i = x
	j = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if at != v {
		goto a
	}
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R != au {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn7207(m, j+16, l0+16, R)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		z = i
		goto f
	}
a:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == -1 {
		goto e
	}
	y = w + S
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T != l0 {
		i = y
		j = T
		goto q
	}
	z = y
f:
	A = z
r:
	if A == 0 {
		goto c
	}
	U = A
	goto d
s:
	if u != 0 {
		U = u
		goto d
	}
	goto c
o:
	f = k - g
	switch C {
	default:
		s = d
	case 1:
		goto t
	case 2:
		H = d
		r = f
		goto g
	case 3:
		goto u
	case 4:
		F = d
		p = f
		goto h
	case 5:
		goto v
	case 6:
		D = d
		n = f
		goto i
	case 7:
		goto w
	}
x:
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	al = *(*int32)(unsafe.Add(a, _consts[133]))
	L = K + (al|s)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != -1 {
		goto z
	}
	u = 0
A:
	goto s
j:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	s = I*33 + ak
	goto x
g:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	I = H*33 + aj
	J = r + 1
	goto j
k:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	H = G*33 + ai
	r = q + 1
	goto g
h:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	G = F*33 + ah
	q = p + 1
	goto k
l:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = E*33 + ag
	p = o + 1
	goto h
i:
	af = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	E = D*33 + af
	o = n + 1
	goto l
w:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	D = d*33 + ae
	n = k - g + 1
	goto i
t:
	I = d
	J = f
	goto j
u:
	G = d
	q = f
	goto k
v:
	E = d
	o = f
	goto l
z:
	h = K + N
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if am != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if an != l {
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn7207(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		u = h
		goto A
	}
b:
	L = h + 12
	goto y
e:
	A = 0
	goto r
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, e, h, d, i, f int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, c, c, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5388(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	f = d
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f+-4)))
	m.StepsLeft = a - 1
	h = Fn1927(m, g, l2, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn5351(m, c, 8500731, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2386(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h, i, j, k int32
	_ = j
	e = 0
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h + d
	i = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	j = Fn3405(m, i, e, 8472686, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn2402(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-4)))
	i = *(*int32)(unsafe.Add(b, uint32(c+-8)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto c
	}
	e = 262
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 6
	goto d
}
func Fn2403(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c+-4)))
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(c+-8)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if n&64 != 0 {
		goto c
	}
	f = 262
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = 6
	goto d
}
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, j, D, k, l, E, n, F, G, o, p, q, h int32
	var H, d, e, r, I, i, s, t, J, u, K, v, w, f, x, g int32
	var y, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = c + 8
	m.StepsLeft = b - 1
	Fn3215(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	G = *(*int32)(unsafe.Add(a, uint32(F+n)))
	o = G
d:
	p = c + 40
	q = l << 4
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 1 {
		goto e
	}
	d = h
	e = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+r)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(d+s)))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = t
	*(*int32)(unsafe.Add(a, uint32(e+r))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if t&65280 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
g:
	u = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = K
	v = 16
	w = d + v
	if w != h+q {
		d = w
		e = e + v
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = h
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn2410(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j, k, l, n int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = -4
	h = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+-8)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c+e))) = k
	m.StepsLeft = a - 1
	Fn3222(m, c, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, h, e, c, i, j, p, N, q, r, s, k, t, u, v int32
	var w, x, y, z, O, A, B, P, C, D, E, l, F, G, H, I int32
	var J, K, Q, R, S, T, f, d, L, U, V, n int32
	g = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	h = o & 255
	if h != 0 {
		goto f
	}
	d = g
a:
	L = base.B2i32(d != 0)
	if d == l0 {
		n = L
		goto c
	}
	if d == 0 {
		n = L
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(d+-1))))
	if U != 10 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d+-2))))
	if V != 13 {
		goto d
	}
	n = 1
c:
	m.StepsLeft = a
	return n
f:
	e = 0
	m.StepsLeft = a - 1
	c = Fn7211(m, g, o)
	b = m.M
	a = m.StepsLeft
	if c == e {
		f = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if i != 0 {
		goto g
	}
	d = c
	goto a
b:
	d = f
	goto a
g:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if j == 0 {
		f = e
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if p != 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	q = 8
	r = N<<(uint(q)%32) | j
	s = h<<(uint(q)%32) | i
	if r != s {
		goto i
	}
	d = c
	goto a
h:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if z == 0 {
		f = e
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if O != 0 {
		goto j
	}
	A = 8
	B = 16
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	C = 24
	D = z<<(uint(A)%32) | j<<(uint(B)%32) | P<<(uint(C)%32)
	E = i<<(uint(B)%32) | h<<(uint(C)%32) | p<<(uint(A)%32)
	if D != E {
		goto k
	}
	d = c
	goto a
i:
	k = c
	t = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = k + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k+2))))
	w = v & 255
	if w == 0 {
		goto m
	}
	x = t<<8&65280 | w
	if x != s {
		k = u
		t = x
		goto l
	}
m:
	if v&255 != 0 {
		goto n
	}
	y = 0
o:
	d = y
	goto a
n:
	y = u
	goto o
j:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if Q == 0 {
		f = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if R != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	S = Fn7231(m, c, l1)
	b = m.M
	a = m.StepsLeft
	d = S
	goto a
k:
	l = c
	F = D
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = l + 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l+3))))
	I = H & 255
	if I == 0 {
		goto r
	}
	J = (F | I) << 8
	if J != E {
		l = G
		F = J
		goto q
	}
r:
	if H&255 != 0 {
		goto s
	}
	K = 0
t:
	d = K
	goto a
s:
	K = G
	goto t
p:
	m.StepsLeft = a - 1
	T = Fn7232(m, c, l1)
	b = m.M
	a = m.StepsLeft
	f = T
	goto b
d:
	g = d + 1
	goto e
}
func Fn2440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, j, k, e int32
	_, _ = f, i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	i = Fn2924(m, h, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2475(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8501366, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn2476(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8489562
	*(*int32)(unsafe.Add(c, uint32(b))) = 8401164
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn2480(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn2478(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if -1 < c {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn2481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn2479(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if -1 < c {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn2482(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 1
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2483(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2477(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[135]))
	if -1 < c {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	var g int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn2484(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = base.I32_wrap_i64(g)
	if -1 < c {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn2491(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, e, b, f, g, i int32
	d = 0
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	m.StepsLeft = a - 1
	f = Fn185(m, 8469339, 13, 0, d)
	c = m.M
	a = m.StepsLeft
	if f != 0 {
		g = f + e
	} else {
		g = d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(c, uint32(b))) = 8464901
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn2497(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0
	m.StepsLeft = a - 1
	Fn132(m, 11257200, b+8)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn2498(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	Fn138(m, 11257200, 844, b+12)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn2505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, c, h, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn5140(m, l0+48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn2510(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, e, j, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 2
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j&254 == e {
		goto c
	}
	f = e
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = 3
	goto d
}
func Fn2517(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, f, b, g, h int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if e == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, b, b, b, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2518(m, l1, l0+48)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2518(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, c, j, k, e int32
	f = 3
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch g + -4 {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto c
	default:
	}
b:
	e = 2
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = 0
	m.StepsLeft = a - 1
	j = Fn5102(m, d+16, i, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		e = f
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn2520(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if 4 < uint32((h+-2)&255) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2522(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, c, k, e, l, n, o, p, q, f, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch l + -7 {
	case 0:
		f = 1
		goto c
	case 1:
		goto d
	default:
	}
	f = 0
c:
	g = f
e:
	if g != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+16))
	p = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	q = Fn5172(m, o, p)
	b = m.M
	a = m.StepsLeft
	g = q
	goto e
f:
	h = 3
	goto g
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, g, o, h, p, q, r, s, t, d, i int32
	var j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k == 1 {
		goto c
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = l0 + 48
	g = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	switch o + -7 {
	case 0:
		d = g
		goto b
	case 1:
		goto d
	default:
	}
	d = 0
b:
	i = d
e:
	if i != 0 {
		goto f
	}
	j = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+20))
	q = *(*int32)(unsafe.Add(b, uint32(p)+76))
	if q != 0 {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(h)+16))
	s = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	t = Fn5172(m, r, s)
	b = m.M
	a = m.StepsLeft
	i = t
	goto e
f:
	j = 3
	goto g
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, d, f, g int32
	b = l0
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
		g = *(*int32)(unsafe.Add(e, uint32((f^b)&255<<2)+uint32(_consts[138])))
		b = g ^ int32(uint32(b)>>8)
		c = c + 1
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return b
}
func Fn2697(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 != 0 {
		b = 816
	} else {
		b = 952
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	}
	if l0 != 0 {
		d = 824
	} else {
		d = 960
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	}
	return
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, e, f, g, h, i, j, l, n, o int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(k) < 32 {
		goto b
	}
	c = l1 + 16
	d = 8550014
	e = 32
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f != g {
		goto d
	}
	h = 1
	i = e + -1
	if i != 0 {
		c = c + h
		d = d + h
		e = i
		goto c
	}
	j = 0
e:
	if j == 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn6840(m, 8453840, 8192, 8503782, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	n = Fn2708(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
d:
	j = f - g
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn2714(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 0
	base.MemoryFill(m, int32(11248408), c, int32(36))
	m.StepsLeft = a - 1
	Fn5199(m, 11248444, 8, c, 1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5199(m, 11248488, 8, 0, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5199(m, 11248532, 8, 1387, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, _consts[140])) = 1388
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2719(m *base.Module) int32 {
	a := m.M
	var c, b, d, e int32
	_ = d
	c = 11248408
	b = 0
	base.MemoryFill(m, c, b, int32(36))
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int64)(unsafe.Add(a, _consts[142])) = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = 4
	d = 32
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = e | 1048576
	return 0
}
func Fn2725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d int32
	c = *(*int32)(unsafe.Add(b, _consts[144]))
	if c&1048576 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2726(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return l1
b:
	if c&2 != 0 {
		d = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2727(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = 0
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	f = *(*int32)(unsafe.Add(b, _consts[145]))
	d = base.B2i32(l0 != c) & base.B2i32(e != c) & base.B2i32(f != c)
	if d != 1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2720(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 1, 8417403, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn2730(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if g&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2733(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e int32
	var c int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn2730(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
}
func Fn2746(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	var f int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b & c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e&c | b&1
	return
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2759(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, _consts[86]))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8469748, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn2735(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
d:
	c = 2
	goto e
}
func Fn2760(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, _consts[86]))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6840(m, 8463276, 8, 8480522, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn2738(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
d:
	c = 2
	goto e
}
func Fn2765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		c = *(*int32)(unsafe.Add(b, _consts[86]))
		if c == 0 {
			*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
			m.StepsLeft = a
			return
		}
		f = *(*int32)(unsafe.Add(b, uint32(c)+24))
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2766(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn100(m, 11248408, 1, 1393, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn2769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_ = i
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn2770(m, e, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	i = Fn5240(m, h, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2775(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	_ = e
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = c
	base.MemoryCopy(m, int32(11248576), l0, int32(148))
	base.MemoryFill(m, int32(11248728), c, int32(448))
	m.StepsLeft = a - 1
	Fn5199(m, 11249048, 8, 1395, 1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn560(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2780(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[146]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[147]))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, d, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[147])) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2785(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, f, g, h int32
	var i, j int64
	_ = h
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn2784(m, 14, c+12)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = 0
	i = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	j = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(d)+6)) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn2794(m, l3^1, b+4)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn2795(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = *(*int32)(unsafe.Add(b, _consts[150]))
	if d == l0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[151]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[151])) = 0
b:
	*(*int32)(unsafe.Add(b, _consts[150])) = l0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn2801(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	if d != 0 {
		b = -1
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[153])) = l0
	b = 0
b:
	return b
}
func Fn2802(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	if d != 0 {
		b = -1
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[155])) = l0
	b = 0
b:
	return b
}
func Fn2803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	if d != 0 {
		b = -1
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[156])) = l1
	*(*int32)(unsafe.Add(a, _consts[157])) = l0
	b = 0
b:
	return b
}
func Fn2805(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, e, f, n, c, g, h, o, p, q, i, j int32
	d = *(*int32)(unsafe.Add(b, _consts[158]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[159]))
		if e != 0 {
			f = 11248872
			n = m.G0
			c = n - 16
			m.G0 = c
			m.StepsLeft = a - 1
			g = Fn7001(m, e, c+12, 28034728, 28034732, 1)
			b = m.M
			a = m.StepsLeft
			h = -1
			if g != h {
				o = 0
				p = *(*int32)(unsafe.Add(b, _consts[160]))
				m.StepsLeft = a - 1
				q = Fn6992(m, g, p, f, o)
				b = m.M
				a = m.StepsLeft
				i = q
			} else {
				*(*int32)(unsafe.Add(b, _consts[87])) = 44
				i = h
			}
			m.G0 = c + 16
			if i == -1 {
				j = 0
			} else {
				j = f
			}
			m.StepsLeft = a
			return j
		}
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	k = m.T0[d].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return k
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b, h, i int32
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5420(m, 176)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = d
c:
	base.MemoryFill(m, b, int32(0), int32(176))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 34359738400
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	m.StepsLeft = a - 1
	h = Fn2922(m, 11157628, b, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	f = Fn5400(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, q, e, f, r, g, h, s, c, t, i, u, j int32
	var k, l int32
	_ = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if o&4 == 0 {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			if d == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				e = q
			} else {
				m.StepsLeft = b - 1
				p = Fn7160(m, d)
				a = m.M
				b = m.StepsLeft
				e = p
			}
			m.StepsLeft = b - 1
			f = Fn6930(m, e, l0+32)
			a = m.M
			b = m.StepsLeft
			r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if f != 0 {
				g = 0
			} else {
				g = 4
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r&-5 | g
			h = f
		} else {
			h = 0
		}
		if h != 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			c = s & 61440
			t = base.B2i32(c == 4096)
			if c == 4096 {
				i = 2
			} else {
				i = 0
			}
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = 0
			if c == 8192 {
				k = j
			} else {
				k = 32
			}
			if c == 4096 {
				l = j
			} else {
				l = k
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i | u&-35 | l
		}
	}
	m.StepsLeft = b
	return
}
func Fn2837(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, i, f, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[161])))
	if g != 1 {
		f = e
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2447(m, c, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	f = i
a:
	m.StepsLeft = a - 1
	j = Fn7158(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn2867(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn2828(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	h = int32(*(*uint16)(unsafe.Add(b, uint32(c)+56)))
	i = h | 16
	*(*uint16)(unsafe.Add(b, uint32(c)+56)) = uint16(i)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2903(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h int32
	_ = g
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn5200(m)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	g = Fn5240(m, d, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, l4, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2936(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, f, g, h, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	f = Fn2930(m, l0, b+15, 1)
	d = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(b)+15)))
	m.G0 = b + 16
	if 0 < f {
		c = h
	} else {
		c = -1
	}
	m.StepsLeft = a
	return c
}
func Fn2946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn2933(m, l0, 10, 1, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, f, g, e int32
	b = l0
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto c
	}
	e = 0
a:
	m.StepsLeft = a
	return e
c:
	d = int32(*(*int8)(unsafe.Add(h, uint32(b))))
	if base.B2i32(uint32(d+-48) < 10)|base.B2i32(uint32(d|32+-97) < 26) != 0 {
		goto d
	}
	f = -1
	g = d&255 + -43
	if 3 < uint32(g) {
		e = f
		goto a
	}
	if g == 1 {
		e = f
		goto a
	}
d:
	b = b + 1
	c = c + -1
	goto b
}
func Fn2959(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h, i int32
	m.StepsLeft = a - 1
	c = Fn5393(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[162])) = c
	d = 0
	f = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn5199(m, c, f, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn5260(m, h, 11249224, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, h, f, g, i, j, c int32
	b = 0
	m.StepsLeft = a - 1
	e = Fn2961(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(e)))
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(f)+32))
	if g == 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, h, f, g, i, j, c int32
	b = 0
	m.StepsLeft = a - 1
	e = Fn2961(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(e)))
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(f)+36))
	if g == 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l0, l1, l2)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn2967(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g int32
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, _consts[164]))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5249(m, d, b+12, 4)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn2971(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0+8)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2972(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
c:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2973(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, 32)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	h = Fn4845(m, c, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = h
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aU, r, aV, s, aW, aa, t, aX, B, i, ab, ac, ad, ae, C int32
	var af, ag, ah, D, ai, aj, aY, n, u, ak, c, E, o, e, al, g int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, j, a7, am, F, a8, an, G, a9 int32
	var ao, H, ba, ap, I, bb, aq, J, bc, ar, as, bd, K, at, be, au int32
	var av, v, bf, L, bg, bh, N, aw, bi, w, bj, x, bk, ax, y, bl int32
	var O, k, ay, az, aA, aB, P, aC, aD, aE, Q, aF, aG, bm, p, z int32
	var aH, d, R, q, f, aI, h, bn, bo, bp, bq, br, bs, bt, bu, l int32
	var bv, aJ, S, bw, aK, T, bx, aL, U, by, aM, V, bz, aN, W, bA int32
	var aO, aP, bB, X, aQ, bC, aR, aS, A, bD, Y, bE, bF, aT int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&3 == 0 {
		i = l1
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aU != 0 {
		goto s
	}
	u = l1 - l1
t:
	ak = 0
	c = 5381
	E = ak
	o = ak
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l1 + E
	al = u + o
	if uint32(al) < 8 {
		goto v
	}
	g = 33
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	c = (((((((c*g+aZ)*g+a0)*g+a1)*g+a2)*g+a3)*g+a4)*g+a5)*g + a6
	E = E + 8
	o = o + -8
	goto u
w:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if l2&3 == 0 {
		k = l2
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bi != 0 {
		goto x
	}
	z = l2 - l2
y:
	aH = 0
	d = 5381
	R = aH
	q = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l2 + R
	aI = z + q
	if uint32(aI) < 8 {
		goto A
	}
	h = 33
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	d = (((((((d*h+bn)*h+bo)*h+bp)*h+bq)*h+br)*h+bs)*h+bt)*h + bu
	R = R + 8
	q = q + -8
	goto z
c:
	u = n - l1
	goto t
a:
	ab = i + -5
	ac = i + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	C = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = C
		goto B
	}
	ah = ae
	D = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aY != 0 {
		ah = aj
		D = D + ai
		goto C
	}
	n = aj
	goto c
s:
	r = l1 + 1
	if r&3 == 0 {
		i = r
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aV == 0 {
		n = r
		goto c
	}
	s = l1 + 2
	if s&3 == 0 {
		i = s
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aW == 0 {
		n = s
		goto c
	}
	aa = 3
	t = l1 + aa
	if t&aa == 0 {
		i = t
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aX == 0 {
		n = t
		goto c
	}
	B = l1 + 4
	if B&3 != 0 {
		n = B
		goto c
	}
	i = B
	goto a
D:
	if N != 0 {
		goto w
	}
	m.StepsLeft = b
	return 0
v:
	j = l1 - o
	switch al {
	default:
		K = c
	case 1:
		goto E
	case 2:
		aq = c
		J = j
		goto g
	case 3:
		goto F
	case 4:
		ao = c
		H = j
		goto h
	case 5:
		goto G
	case 6:
		am = c
		F = j
		goto i
	case 7:
		goto H
	}
I:
	at = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	au = at + (be|K)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != -1 {
		goto K
	}
	N = 0
L:
	goto D
j:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	K = ar*33 + bd
	goto I
g:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ar = aq*33 + bc
	as = J + 1
	goto j
k:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aq = ap*33 + bb
	J = I + 1
	goto g
h:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ap = ao*33 + ba
	I = H + 1
	goto k
l:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ao = an*33 + a9
	H = G + 1
	goto h
i:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	an = am*33 + a8
	G = F + 1
	goto l
H:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	am = c*33 + a7
	F = l1 - o + 1
	goto i
E:
	ar = c
	as = j
	goto j
F:
	ap = c
	I = j
	goto k
G:
	an = c
	G = j
	goto l
K:
	v = at + av
	bf = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bf != K|-2147483648 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bg != u {
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn7207(m, L+16, l1, u)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		N = v
		goto L
	}
e:
	au = v + 12
	goto J
d:
	z = p - l2
	goto y
b:
	ay = k + -5
	az = k + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	P = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = P
		goto M
	}
	aE = aB
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bm != 0 {
		aE = aG
		Q = Q + aF
		goto N
	}
	p = aG
	goto d
x:
	w = l2 + 1
	if w&3 == 0 {
		k = w
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bj == 0 {
		p = w
		goto d
	}
	x = l2 + 2
	if x&3 == 0 {
		k = x
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bk == 0 {
		p = x
		goto d
	}
	ax = 3
	y = l2 + ax
	if y&ax == 0 {
		k = y
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bl == 0 {
		p = y
		goto d
	}
	O = l2 + 4
	if O&3 != 0 {
		p = O
		goto d
	}
	k = O
	goto b
O:
	m.StepsLeft = b
	return aT
A:
	l = l2 - q
	switch aI {
	default:
		X = d
	case 1:
		goto P
	case 2:
		aN = d
		W = l
		goto m
	case 3:
		goto Q
	case 4:
		aL = d
		U = l
		goto n
	case 5:
		goto R
	case 6:
		aJ = d
		S = l
		goto o
	case 7:
		goto S
	}
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aR = aQ + (bC|X)<<2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != -1 {
		goto V
	}
	aT = 0
W:
	goto O
p:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	X = aO*33 + bB
	goto T
m:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aO = aN*33 + bA
	aP = W + 1
	goto p
q:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aN = aM*33 + bz
	W = V + 1
	goto m
n:
	by = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aM = aL*33 + by
	V = U + 1
	goto q
r:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aL = aK*33 + bx
	U = T + 1
	goto n
o:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aK = aJ*33 + bw
	T = S + 1
	goto r
S:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aJ = d*33 + bv
	S = l2 - q + 1
	goto o
P:
	aO = d
	aP = l
	goto p
Q:
	aM = d
	V = l
	goto q
R:
	aK = d
	T = l
	goto r
V:
	A = aQ + aS
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bD != X|-2147483648 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Y == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bE != z {
		goto f
	}
	m.StepsLeft = b - 1
	bF = Fn7207(m, Y+16, l2, z)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		aT = A
		goto W
	}
f:
	aR = A + 12
	goto U
}
func Fn2978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, p, q, g, r, s, t, d, h, i, u, c, j, k, l int32
	var v, n, o int32
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	f = 8415514
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	q = Fn7221(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn5196(m, p, l0, q)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		c = e
		goto a
	}
	h = 0
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 1 {
		c = h
		goto a
	}
	if i != 6 {
		o = h
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	c = u
a:
	if c != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn5196(m, 11247028, 8463123, 9)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		l = j
		goto b
	}
g:
	n = 0
h:
	o = n
e:
	m.StepsLeft = a
	return o
c:
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	s = Fn7221(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn5196(m, r, f, s)
	b = m.M
	a = m.StepsLeft
	d = t
	goto d
b:
	v = *(*int32)(unsafe.Add(b, uint32(l)))
	n = v
	goto h
f:
	m.StepsLeft = a - 1
	k = Fn5198(m, 11247028, c)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	l = k
	goto b
}
func Fn2990(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, B, l, c, C, p, D, V, q, E, F, d, W, r, e, X int32
	var G, s, H, n, f, I, t, J, Y, u, K, L, g, Z, v, h int32
	var aa, N, w, O, o, i, P, x, Q, ab, y, R, S, j, ac, z int32
	var k, ad, T, A, ae int32
	_, _, _, _ = U, W, Z, ac
	U = 11249272
	*(*int64)(unsafe.Add(a, _consts[166])) = 1167088121787636990
	*(*int64)(unsafe.Add(a, _consts[167])) = -1167088121787636991
	*(*int64)(unsafe.Add(a, _consts[168])) = 0
	B = 11249272
	l = 8555299
	c = 5
	C = 0
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	D = (p + c) & 536870911
	*(*int32)(unsafe.Add(a, _consts[168])) = D
	V = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = V + base.B2i32(uint32(D) < uint32(p)) + C
	q = p & 63
	if q == C {
		r = l
		e = c
		goto a
	}
	E = 11249296
	F = E + q
	d = 64 - q
	if uint32(d) <= uint32(c) {
		goto g
	}
	base.MemoryCopy(m, F, l, c)
h:
	H = 11249272
	n = 8522308
	f = 16
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[168]))
	J = (t + f) & 536870911
	*(*int32)(unsafe.Add(a, _consts[168])) = J
	Y = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = Y + base.B2i32(uint32(J) < uint32(t)) + I
	u = t & 63
	if u == I {
		v = n
		h = f
		goto b
	}
	K = 11249296
	L = K + u
	g = 64 - u
	if uint32(g) <= uint32(f) {
		goto i
	}
	base.MemoryCopy(m, L, n, f)
j:
	O = 11249272
	o = 8551466
	i = 17
	P = 0
	x = *(*int32)(unsafe.Add(a, _consts[168]))
	Q = (x + i) & 536870911
	*(*int32)(unsafe.Add(a, _consts[168])) = Q
	ab = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = ab + base.B2i32(uint32(Q) < uint32(x)) + P
	y = x & 63
	if y == P {
		z = o
		k = i
		goto c
	}
	R = 11249296
	S = R + y
	j = 64 - y
	if uint32(j) <= uint32(i) {
		goto k
	}
	base.MemoryCopy(m, S, o, i)
l:
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(ae)
	m.StepsLeft = b
	return
d:
	goto h
a:
	if 64 <= uint32(e) {
		goto m
	}
	G = r
	s = e
n:
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(11249296), G, s)
	goto d
g:
	if d == 0 {
		goto o
	}
	base.MemoryCopy(m, F, l, d)
o:
	m.StepsLeft = b - 1
	W = Fn2987(m, B, E, 64)
	a = m.M
	b = m.StepsLeft
	r = l + d
	e = c - d
	goto a
m:
	m.StepsLeft = b - 1
	X = Fn2987(m, B, r, e&-64)
	a = m.M
	b = m.StepsLeft
	G = X
	s = e & 63
	goto n
e:
	goto j
b:
	if 64 <= uint32(h) {
		goto p
	}
	N = v
	w = h
q:
	if w == 0 {
		goto e
	}
	base.MemoryCopy(m, int32(11249296), N, w)
	goto e
i:
	if g == 0 {
		goto r
	}
	base.MemoryCopy(m, L, n, g)
r:
	m.StepsLeft = b - 1
	Z = Fn2987(m, H, K, 64)
	a = m.M
	b = m.StepsLeft
	v = n + g
	h = f - g
	goto b
p:
	m.StepsLeft = b - 1
	aa = Fn2987(m, H, v, h&-64)
	a = m.M
	b = m.StepsLeft
	N = aa
	w = h & 63
	goto q
f:
	goto l
c:
	if 64 <= uint32(k) {
		goto s
	}
	T = z
	A = k
t:
	if A == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(11249296), T, A)
	goto f
k:
	if j == 0 {
		goto u
	}
	base.MemoryCopy(m, S, o, j)
u:
	m.StepsLeft = b - 1
	ac = Fn2987(m, O, R, 64)
	a = m.M
	b = m.StepsLeft
	z = o + j
	k = i - j
	goto c
s:
	m.StepsLeft = b - 1
	ad = Fn2987(m, O, z, k&-64)
	a = m.M
	b = m.StepsLeft
	T = ad
	A = k & 63
	goto t
}
func Fn2992(m *base.Module) {
	a := m.M
	var c, d, b int32
	_ = c
	c = 11249468
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[172])) = 1427
	*(*int32)(unsafe.Add(a, _consts[173])) = 104
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	*(*int64)(unsafe.Add(a, _consts[175])) = 0
	b = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	return
}
func Fn2998(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, k, e, f int32
	_ = k
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	if 5 < g {
		f = -1
	} else {
		c = 8488618
		h = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
		if h != 0 {
		} else {
			d = 11249272
			m.StepsLeft = a - 1
			i = Fn7221(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn2984(m, d, l0, i)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			j = Fn7221(m, c)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn2984(m, d, c, j)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn2984(m, 11249272, 11249496, 4)
			b = m.M
			a = m.StepsLeft
		}
		k = 0
		e = *(*int32)(unsafe.Add(b, _consts[178]))
		*(*int32)(unsafe.Add(b, _consts[178])) = e + 1
		f = e
	}
	m.StepsLeft = a
	return f
}
func Fn3018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 48
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	b = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if e == b {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
		c = f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return 0
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	m.StepsLeft = a - 1
	Fn3031(m, l0, l1, l2, l3, l4, 1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = e | 8388608
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	if f == 8 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = g | 16
	}
	m.StepsLeft = a
	return
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, h, c, d, e, n, o, i, j, k, f, p, q, r, s int32
	var t int32
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l != 8 {
		goto a
	}
	g = l1 + 16
	h = 8490361
	if g != h {
		goto d
	}
	f = 0
b:
	if f != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	q = Fn3039(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a - 1
	s = Fn3158(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = a
	return s
d:
	c = g
	d = h
	e = 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[180]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[180]))))
	if j == k {
		c = c + i
		d = d + i
		e = e + -1
		goto e
	}
	f = j - k
	goto b
f:
	f = 0
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn3051(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+216))
	m.StepsLeft = a - 1
	Fn3030(m, b, l0+48, e, f, l0+200)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)))
	m.G0 = b + 16
	m.StepsLeft = a
	return h
}
func Fn3052(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(c)+172))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c + -48
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = f | 2097152
	m.StepsLeft = a
	return
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k int32
	var l int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if c&1 == 0 {
		e = c
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[50]))
		h = *(*int32)(unsafe.Add(a, uint32(g+c)))
		e = h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = i + l1
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b
	return
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, f, g, d, h, i int32
	_ = f
	e = m.G0
	a = e - 32
	m.G0 = a
	m.StepsLeft = b - 1
	f = Fn4906(m, l2, a+28, a+24, 0)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 16
	*(*int32)(unsafe.Add(c, uint32(a))) = l0 + d
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1 + d
	h = *(*int32)(unsafe.Add(c, uint32(a)+24))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = h
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483324, a)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn3076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&512 != 0 {
		goto b
	}
	d = 1
	if l1 == 0 {
		a = d
		goto a
	}
	if c&128 == 0 {
		a = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e != 0 {
		goto c
	}
	return 0
a:
	return a
c:
	f = *(*int32)(unsafe.Add(b, uint32(e+l1<<2)))
	a = base.B2i32(f != 0)
	goto a
}
func Fn3090(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[181]))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5250(m, d, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h + 16
	m.StepsLeft = a - 1
	Fn3407(m, 8424623, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, o, p, w, x, g, h, y, q, i, r, d, e, z int32
	var s, A, B, t, j, u, k, v, C, l int32
	_ = w
	if l4 != l0 {
		l = l4
		goto a
	}
	c = l1
	f = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		l = l4
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 0 {
		goto f
	}
	o = n + 84
	p = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if p != 0 {
		g = p
		goto g
	}
	m.StepsLeft = a - 1
	w = Fn5285(m, l3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = x
g:
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	y = *(*int32)(unsafe.Add(b, uint32(o)+12))
	q = *(*int32)(unsafe.Add(b, uint32(h+(y|g)<<2)))
	if q == -1 {
		goto c
	}
	i = h + q
	r = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if r == l3 {
		k = i
		goto d
	}
	d = i
	e = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if z != g {
		goto b
	}
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if s != A {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn7207(m, e+16, l3+16, s)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		k = d
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t == -1 {
		goto c
	}
	j = h + t
	u = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if u != l3 {
		d = j
		e = u
		goto h
	}
	k = j
d:
	v = k
i:
	if v != 0 {
		goto j
	}
f:
	c = c + 4
	f = f + -1
	goto e
a:
	m.StepsLeft = a
	return l
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	l = C
	goto a
c:
	v = 0
	goto i
}
func Fn3097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if c&2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if d&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e | 16
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if f != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 16384
			}
		}
	}
	return
}
func Fn3098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	_ = i
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn3081(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5403(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn5240(m, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, g, o, h, i, c, d, e, p, q, j, k, l, f, r int32
	if l0&32 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = 36
	if n&g != g {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if o != 11 {
		goto c
	}
	h = l2 + 16
	i = 8408287
	if h != i {
		goto d
	}
	f = 0
b:
	if f == 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn5342(m, 128, 8422820, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	c = h
	d = i
	e = 11
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[180]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[180]))))
	if k == l {
		c = c + j
		d = d + j
		e = e + -1
		goto f
	}
	f = k - l
	goto b
g:
	f = 0
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, o, p, w, x, g, h, y, q, i, r, d, e, z int32
	var s, A, B, t, j, u, k, v, C, l int32
	_ = w
	if l4 != l0 {
		l = l4
		goto a
	}
	c = l1
	f = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		l = l4
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 0 {
		goto f
	}
	o = n + 128
	p = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if p != 0 {
		g = p
		goto g
	}
	m.StepsLeft = a - 1
	w = Fn5285(m, l3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = x
g:
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	y = *(*int32)(unsafe.Add(b, uint32(o)+12))
	q = *(*int32)(unsafe.Add(b, uint32(h+(y|g)<<2)))
	if q == -1 {
		goto c
	}
	i = h + q
	r = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if r == l3 {
		k = i
		goto d
	}
	d = i
	e = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if z != g {
		goto b
	}
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if s != A {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn7207(m, e+16, l3+16, s)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		k = d
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t == -1 {
		goto c
	}
	j = h + t
	u = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if u != l3 {
		d = j
		e = u
		goto h
	}
	k = j
d:
	v = k
i:
	if v != 0 {
		goto j
	}
f:
	c = c + 4
	f = f + -1
	goto e
a:
	m.StepsLeft = a
	return l
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	l = C
	goto a
c:
	v = 0
	goto i
}
func Fn3115(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(e) < 1073741824 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn121(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn3113(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn3122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var e, f, b, g, c, d int32
	if l1 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 1
	if l0 == l1 {
		d = e
		goto a
	}
	f = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(h, uint32(f)+8))
	if b == 0 {
		goto c
	}
	if b != l1 {
		f = b
		goto b
	}
c:
	if b != 0 {
		d = e
		goto a
	}
	g = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(h, uint32(g)+8))
	if c == l0 {
		goto e
	}
	if c != 0 {
		g = c
		goto d
	}
e:
	d = base.B2i32(c != 0)
a:
	m.StepsLeft = a
	return d
}
func Fn3125(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, g, h, s, i, c, t, u, v, j, o, p, d, q int32
	var e, k, r int32
	l = *(*int32)(unsafe.Add(b, _consts[182]))
	if l != 0 {
		c = l
		goto c
	}
	n = 11252760
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(n)))
	if f != 0 {
		goto e
	}
	i = 0
a:
	c = i
c:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t != c {
		goto f
	}
	m.StepsLeft = a
	return 1
e:
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 1 {
		i = h
		goto a
	}
	if h != 0 {
		i = h
		goto a
	}
g:
	n = f + 32
	goto d
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if u&8 == 0 {
		m.StepsLeft = a
		return 0
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(v)+20))
	if c != 0 {
		goto h
	}
	r = 0
i:
	m.StepsLeft = a
	return r
h:
	o = 1
	if j == c {
		k = o
		goto b
	}
	p = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if d == 0 {
		goto k
	}
	if d != c {
		p = d
		goto j
	}
k:
	if d != 0 {
		k = o
		goto b
	}
	q = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if e == j {
		goto m
	}
	if e != 0 {
		q = e
		goto l
	}
m:
	k = base.B2i32(e != 0)
b:
	r = k
	goto i
}
func Fn3131(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	if d == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if e == 0 {
			c = b
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(e)+48))
			if f == 0 {
				c = b
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				h = *(*int32)(unsafe.Add(a, uint32(f)+32))
				c = base.B2i32(g == h)
			}
		}
	}
	return c
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(e)+208))
	m.StepsLeft = a - 1
	Fn4818(m, h, l0, e, l2, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn3133(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g, h int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(c, uint32(f)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b))) = g + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8453360, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(e)+196))
	m.StepsLeft = a - 1
	Fn4818(m, h, l0, e, l2, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn3136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, l, n, e, j, o, c, p, q, r, s, k, f int32
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[154]))
	if g == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	e = base.B2i32(l == n)
a:
	if e == 0 {
		f = 1
		goto b
	}
	j = 0
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == l1 {
		f = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p&-1073741824 != 1073741824 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if q&64 == 0 {
		k = c
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	k = s
d:
	if k == l1 {
		f = j
		goto b
	}
c:
	f = 1
b:
	m.StepsLeft = b
	return f
}
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, b, e, g int32
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0 + d
	if l2 != 0 {
		e = 8461428
	} else {
		e = 8448349
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428143, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3140(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b))) = f + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428655, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3143(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b))) = f + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8393651, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3149(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b))) = f + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8427878, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, e, g, d, h int32
	c = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto c
	}
	b = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = base.B2i32(b != 0)
	if b == l0 {
		d = e
		goto a
	}
	if b == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(b)+8))
	b = g
	goto d
e:
	h = *(*int32)(unsafe.Add(f, uint32(c)+8))
	c = h
	goto b
a:
	m.StepsLeft = a
	return d
c:
	if c != l1 {
		goto e
	}
	d = 1
	goto a
}
func Fn3164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b))) = f + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8428484, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return 0
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, c, f, u, n, o, g, p, d, e, v, q, w, x int32
	var r, h, s, i, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k + 40
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	c = *(*int32)(unsafe.Add(a, uint32(t)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f+(u|n)<<2)))
	if o == -1 {
		goto b
	}
	g = f + o
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == c {
		i = g
		goto c
	}
	d = g
	e = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != n {
		goto a
	}
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != w {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn7207(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = d
		goto c
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto b
	}
	h = f + r
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != c {
		d = h
		e = s
		goto d
	}
	i = h
c:
	j = i
e:
	if j == 0 {
		m.StepsLeft = b
		return -1
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	m.StepsLeft = b
	return 0
b:
	j = 0
	goto e
}
func Fn3183(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(b, uint32(f+-8)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
			*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
			*(*int32)(unsafe.Add(b, uint32(l1))) = c
		}
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8389030, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn3196(m, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3201(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[183]))
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	d = Fn5415(m, (f-int32(uint32(g^-1)>>30)&1)<<4+56)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	e = d + 8
	i = *(*int32)(unsafe.Add(b, _consts[183]))
	m.StepsLeft = a - 1
	Fn3215(m, e, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3205(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, e, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn5415(m, (g-int32(uint32(h^-1)>>30)&1)<<4+96)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 48
	base.MemoryFill(m, c, int32(0), d)
	e = c + d
	m.StepsLeft = a - 1
	Fn3215(m, e, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5199(m, c, f, 80, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3216(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h&15 == 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5253(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if c == d {
		goto b
	}
	f = base.I32_div_s(c-d, int32(28))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = l1
	m.StepsLeft = a - 1
	Fn3234(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = h
c:
	m.StepsLeft = a - 1
	Fn3650(m, l1, f, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3242(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, a, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	a = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		d = *(*int32)(unsafe.Add(b, uint32(a)+128))
		if d != 0 {
			a = d
			continue
		}
		break
		break
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+140))
	if e == 0 {
	} else {
		f = 0
		*(*int32)(unsafe.Add(b, uint32(e)+140)) = f
		*(*int32)(unsafe.Add(b, uint32(a)+140)) = f
	}
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = a
	m.StepsLeft = c
	return a
}
func Fn3260(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f int32
	m.StepsLeft = a - 1
	b = Fn5401(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = 0
	base.MemoryFill(m, b, d, int32(200))
	*(*int32)(unsafe.Add(c, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+108)) = -1
	m.StepsLeft = a - 1
	Fn3215(m, b, l0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, e, n, d, f, g, h, i, o, p, q, r, j int32
	_ = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if e != 0 {
		i = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if f != 0 {
		d = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if g == 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if r != 0 {
		goto f
	}
	j = -1
g:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
f:
	j = 0
	goto g
}
func Fn3268(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, g, n, d, h, i, j, e, o, p, q, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn3249(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if l != 0 {
		goto c
	}
	f = c
b:
	m.StepsLeft = a
	return f + 56
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if g != 0 {
		e = g
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+128))
	d = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if h != 0 {
		d = h
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+140))
	if i == 0 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = j
f:
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = d
	e = d
d:
	o = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if o != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn3243(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto b
}
func Fn3275(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(a, _consts[184]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn395(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, _consts[185])) = l0
	*(*int32)(unsafe.Add(a, _consts[184])) = d
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3285(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		c = 2
		d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(b, uint32(d)+72))
		if i != c {
			f = c
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(d)+104))
			if j != 0 {
				e = 2
			} else {
				e = 3
			}
			f = e
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3286(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(b, uint32(c)+72))
		if h == 1 {
			e = 3
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(c)+104))
			if i != 0 {
				d = 3
			} else {
				d = 2
			}
			e = d
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3289(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		c = *(*int32)(unsafe.Add(b, _consts[186]))
		if c != 0 {
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = f + 1
			*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
			*(*int32)(unsafe.Add(b, uint32(l1))) = c
			m.StepsLeft = a
			return
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3290(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8502596, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn3297(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, _consts[187]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[187]))
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = 0
		i = *(*int32)(unsafe.Add(b, _consts[188]))
		*(*int32)(unsafe.Add(b, _consts[188])) = i + 1
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3298(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j int32
	m.StepsLeft = a - 1
	Fn371(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3402(m)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn331(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3043(m)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3258(m)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3200(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn226(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn398(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3291(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, _consts[189]))
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, s, i, j, g, h, k, l, t, u, n, e, o, f, p int32
	var q, v, r int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, _consts[190]))
	if d == c {
		r = c
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if s&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+268))
	if i != 0 {
		goto d
	}
	p = 0
e:
	if p&1 != 0 {
		goto f
	}
	q = 11250216
g:
	v = *(*int32)(unsafe.Add(b, uint32(q)))
	r = v
b:
	m.StepsLeft = a
	return r
a:
	p = f
	goto e
c:
	n = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+8))
	o = base.B2i32(e == c)
	if e == c {
		f = o
		goto a
	}
	if e != 0 {
		n = e
		goto h
	}
	f = o
	goto a
d:
	j = i + 1
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = j + -1
	k = 0
	l = base.B2i32(h != k)
	if h == k {
		f = l
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+284))
	u = *(*int32)(unsafe.Add(b, uint32(t+g)))
	if u != c {
		j = h
		g = g + 4
		goto i
	}
	f = l
	goto a
f:
	q = 11250092
	goto g
}
func Fn3377(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d int32
	c = *(*int32)(unsafe.Add(b, _consts[191]))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[27]))
	m.StepsLeft = a - 1
	Fn3374(m, e, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(b, _consts[27]))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[191])) = d
c:
	*(*int32)(unsafe.Add(b, _consts[27])) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3378(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[191]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[27]))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3374(m, d, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[191])) = 0
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[27])) = c
	goto d
c:
	m.StepsLeft = a
	return
}
func Fn3411(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	m.StepsLeft = a - 1
	d = Fn3409(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[27])) = d
	c = *(*int32)(unsafe.Add(b, _consts[154]))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[192])) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = 11253092
	m.StepsLeft = a
	return
}
func Fn3413(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, e, l, x, n, y, o, f, p, z, q, g, A, h int32
	var i, r, B, j, C, s, t, u, D, k, v, E int32
	w = m.G0
	c = w - 16
	m.G0 = c
	d = c + 12
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e != 0 {
		goto f
	}
	if d != 0 {
		goto a
	}
b:
	g = 8581403
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[154]))
	if i == h {
		k = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if B == 1 {
		u = r
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn4802(m, i)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch C + -1 {
	case 0:
		u = j
		goto e
	case 1:
		goto g
	default:
		k = h
	}
d:
	v = k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn5354(m, 8562791, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	q = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	g = q
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == 1 {
		o = l
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn4802(m, e)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 1 < uint32((y+-1)&255) {
		goto k
	}
	o = n
j:
	f = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d == 0 {
		goto l
	}
	if f != 0 {
		goto m
	}
	p = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
l:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = z + 16
	goto c
k:
	if d == 0 {
		goto b
	}
	goto a
m:
	p = 8550478
	goto n
e:
	D = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = D + 16
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != 0 {
		goto o
	}
	t = 8456567
p:
	v = t
	goto h
o:
	t = s + 16
	goto p
i:
	m.StepsLeft = b
	return
}
func Fn3422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[27]))
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn3432(m, l0, 8435122, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458123, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458046, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458670, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458483, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8457277, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
d:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458445, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
f:
	j = 8477836
	goto b
e:
	d = 8481809
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return
}
func Fn3430(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, e, l, x, n, y, o, f, p, z, q, g, A, h int32
	var i, r, B, j, C, s, t, u, D, k, v, E int32
	w = m.G0
	c = w - 16
	m.G0 = c
	d = c + 12
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e != 0 {
		goto f
	}
	if d != 0 {
		goto a
	}
b:
	g = 8581403
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[154]))
	if i == h {
		k = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if B == 1 {
		u = r
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn4802(m, i)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch C + -1 {
	case 0:
		u = j
		goto e
	case 1:
		goto g
	default:
		k = h
	}
d:
	v = k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn5354(m, 8416842, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	q = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	g = q
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == 1 {
		o = l
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn4802(m, e)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 1 < uint32((y+-1)&255) {
		goto k
	}
	o = n
j:
	f = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d == 0 {
		goto l
	}
	if f != 0 {
		goto m
	}
	p = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
l:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = z + 16
	goto c
k:
	if d == 0 {
		goto b
	}
	goto a
m:
	p = 8550478
	goto n
e:
	D = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = D + 16
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != 0 {
		goto o
	}
	t = 8456567
p:
	v = t
	goto h
o:
	t = s + 16
	goto p
i:
	m.StepsLeft = b
	return
}
func Fn3431(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[27]))
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	Fn3432(m, l0, 8435189, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	e = *(*int32)(unsafe.Add(c, _consts[193]))
	m.StepsLeft = a - 1
	Fn3434(m, e, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	e = *(*int32)(unsafe.Add(c, _consts[194]))
	m.StepsLeft = a - 1
	Fn3434(m, e, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c int32
	d = 0
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if 6 < uint32(e) {
		c = d
		goto a
	}
	if e != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn3442(m, 8463449, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
c:
	m.StepsLeft = a - 1
	h = Fn5140(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
	c = 1
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[154]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	i = Fn3441(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, i, f int32
	c = *(*int32)(unsafe.Add(b, _consts[154]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	h = Fn3441(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	f = h
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[154]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	i = Fn3445(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, i, f int32
	c = *(*int32)(unsafe.Add(b, _consts[154]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	h = Fn3445(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	f = h
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[154]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	i = Fn3452(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, i, f int32
	c = *(*int32)(unsafe.Add(b, _consts[154]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g < e {
		f = e
		goto b
	}
a:
	m.StepsLeft = a - 1
	h = Fn3452(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	f = h
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
}
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn3460(m, l1, l2, b+12, l0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn3460(m, l0, l1, b+12, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn5242(m, e, l1, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(c, uint32(b))) = l2
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn5242(m, e, l1, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h, i int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	f = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn5242(m, g, l1, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5240(m, f, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if g != 0 {
		d = 0
	} else {
		d = -1
	}
	m.StepsLeft = a
	return d
}
func Fn3491(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5240(m, f, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if g != 0 {
		d = 0
	} else {
		d = -1
	}
	m.StepsLeft = a
	return d
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if g&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn5240(m, h, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if i != 0 {
		e = 0
	} else {
		e = -1
	}
	m.StepsLeft = a
	return e
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn5240(m, f, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if g != 0 {
		d = 0
	} else {
		d = -1
	}
	m.StepsLeft = a
	return d
}
func Fn3499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 265
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	m.StepsLeft = a - 1
	Fn3497(m, l0, l1, l2, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3506(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, _consts[195]))
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	d = 0
	*(*int32)(unsafe.Add(b, _consts[195])) = d
	e = *(*int32)(unsafe.Add(b, _consts[196]))
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
	*(*int32)(unsafe.Add(b, _consts[196])) = f
	m.StepsLeft = a - 1
	Fn5256(m, 11250896)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3516(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h + d
	*(*int32)(unsafe.Add(b, uint32(c))) = g + d
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8390553, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, e, j int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if g&d != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i + e
	*(*int32)(unsafe.Add(b, uint32(c))) = h + e
	m.StepsLeft = a - 1
	Fn5342(m, l2, 8514548, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn3543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, e, f, h, d, i, j int32
	c = 0
	g = *(*int32)(unsafe.Add(b, _consts[154]))
	e = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if e == c {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(e)+12))
		if f == 0 {
			d = c
		} else {
			h = *(*int32)(unsafe.Add(b, uint32(f)+4))
			d = int32(uint32(h) >> 31)
		}
	}
	m.StepsLeft = a - 1
	i = Fn3542(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn3545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	e = Fn3543(m, l0, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn3546(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	e = Fn3543(m, l0, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn3547(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 6
	e = *(*int32)(unsafe.Add(c, _consts[16]))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	f = Fn3543(m, l0, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn3548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	g = Fn3543(m, l0, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return g
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	e = Fn3543(m, l0, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	var h int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
	h = *(*int64)(unsafe.Add(c, uint32(l1)))
	*(*int64)(unsafe.Add(c, uint32(b))) = h
	m.StepsLeft = a - 1
	f = Fn3542(m, l0, b, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g int32
	var d int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = d
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	f = Fn3553(m, l0, l1, l2, l3, l4, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_, _ = c, g
	c = 324
	d = *(*int32)(unsafe.Add(b, _consts[182]))
	*(*int32)(unsafe.Add(b, _consts[182])) = l0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = d
	m.StepsLeft = a
	return
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l4
	m.StepsLeft = a - 1
	Fn3556(m, l0, l1, l2, l3, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l4
	f = *(*int32)(unsafe.Add(c, uint32(l4)+4))
	if f&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	Fn3556(m, l0, l1, l2, l3, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	_ = d
	d = 324
	e = *(*int32)(unsafe.Add(b, _consts[182]))
	*(*int32)(unsafe.Add(b, _consts[182])) = l0
	if l3 != 0 {
		c = 3
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, c, 0, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = e
	m.StepsLeft = a
	return h
}
func Fn3565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	_ = d
	d = 324
	e = *(*int32)(unsafe.Add(b, _consts[182]))
	*(*int32)(unsafe.Add(b, _consts[182])) = l0
	if l2 != 0 {
		c = 3
	} else {
		c = 0
	}
	m.StepsLeft = a - 1
	f = Fn3163(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = e
	m.StepsLeft = a
	return f
}
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[197]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		c = *(*int32)(unsafe.Add(a, _consts[198]))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = l1
	*(*int32)(unsafe.Add(a, _consts[197])) = l0
	return
}
func Fn3568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, l, e, n, f, g, c, d, h, o, p, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k + -7 {
	case 0:
		j = 1
		goto a
	case 1:
		goto b
	default:
	}
	j = 0
a:
	m.StepsLeft = b
	return j
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if f != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b
	return i
c:
	g = f + 1
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = g + -1
	h = 0
	if d == h {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+284))
	p = *(*int32)(unsafe.Add(a, uint32(o+c)))
	if p != n {
		g = d
		c = c + 4
		goto e
	}
f:
	i = base.B2i32(d != h)
	goto d
}
func Fn3569(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, n, g, o, p, h, q, i, j, c, d, k, r, s, l, e int32
	f = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch n + -7 {
	case 0:
		e = f
		goto a
	case 1:
		goto b
	default:
	}
	e = 0
a:
	m.StepsLeft = b
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if p != 0 {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if i != 0 {
		goto c
	}
	l = 0
d:
	m.StepsLeft = b
	return l
c:
	j = i + 1
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = j + -1
	k = 0
	if d == k {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+284))
	s = *(*int32)(unsafe.Add(a, uint32(r+c)))
	if s != q {
		j = d
		c = c + 4
		goto e
	}
f:
	l = base.B2i32(d != k)
	goto d
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, c, g, h int32
	if l2 == 0 {
		goto b
	}
	b = 0
	if l0&32 == b {
		c = b
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if e != 4 {
		c = b
		goto a
	}
c:
	m.StepsLeft = a - 1
	g = Fn3579(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return c
b:
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if f != 1 {
		goto c
	}
	c = base.B2i32(l0&124 != 0) & l3
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn3584(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = h
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	h = Fn4906(m, g, c+12, c+8, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3585(m, f+16, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3585(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8427838, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3587(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn5353(m, 8487019, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3609(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8512821, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3611(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, c, b, f int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b))) = l0 + c
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8565318, b)
	d = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3612(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1 + d
	*(*int32)(unsafe.Add(c, uint32(b))) = f + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8563197, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3613(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h + d
	*(*int32)(unsafe.Add(b, uint32(c))) = g + d
	i = *(*int32)(unsafe.Add(b, _consts[200]))
	m.StepsLeft = a - 1
	Fn5351(m, i, 8391907, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn3616(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	d = *(*int32)(unsafe.Add(c, uint32(f)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8561643, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn3640(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	m.StepsLeft = a - 1
	Fn5255(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[201]))
	e = *(*int32)(unsafe.Add(b, _consts[202]))
	if uint32(c) < uint32(e) {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5253(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[201])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a
	return
}
func Fn3642(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	d = 0
	*(*uint8)(unsafe.Add(b, _consts[203])) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(b, _consts[204])))
	if e == 1 {
		goto b
	}
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[205]))
	if c == f {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4817(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
}
func Fn3666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8557921, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 11252440
a:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn5136(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 11252440
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5136(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 11252440
a:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn5133(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 11252440
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5133(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e != 4 {
		m.StepsLeft = a - 1
		h = Fn3733(m, l0, l1, c)
		b = m.M
		a = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return h
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = l0 + g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(d))) = f ^ -1
	m.StepsLeft = a
	return l1 + 28
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 4 {
		m.StepsLeft = a - 1
		i = Fn3733(m, l0, l1, c)
		b = m.M
		a = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return i
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = l0 + h
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(d))) = g ^ -1
	m.StepsLeft = a
	return l1 + 28
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 11252440
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5139(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 6 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+26)))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3850(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn3839(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	f = Fn4783(m, l1, 2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3600(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, e, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + g
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	}
	return l1 + 28
}
func Fn3967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	}
	m.StepsLeft = a - 1
	Fn3966(m, l0+16, d, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 56
}
func Fn3974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	}
	m.StepsLeft = b - 1
	Fn3958(m, l0+e, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return i + 56
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, i, d int32
	if l0 != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = l2 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	return b
a:
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l2 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 12 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i
	goto a
}
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	}
	return l1 + 28
}
func Fn4046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+d+e<<2))) = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	}
	return l1 + 28
}
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, _consts[206]))
	if c&-4438 != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		if b&-4438 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[206])) = b
		}
	}
	return l1 + 28
}
func Fn4055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8563291, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d) <= uint32(e) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4067(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if int32(uint32(h)>>(uint(j)%32))&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn4068(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 28
}
func Fn4071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = g + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	}
	return l1 + 28
}
func Fn4073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	var h int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + f
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	return l1 + 28
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4090(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4092(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4094(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4096(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4098(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4100(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4102(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4104(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4106(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4108(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4110(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4112(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4118(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4120(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4122(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn5201(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5206(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	j = Fn4124(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, c, e, f+g)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
}
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 11252440
a:
	m.StepsLeft = a - 1
	Fn3414(m, f, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		*(*int32)(unsafe.Add(b, uint32(l0+j)+8)) = 1
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return k + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+f)+8)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return l + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c)+8)))
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3619(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+f)+8)) = 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return g + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(f)>>(uint(g<<1+6)%32))&3 != 0 {
		c = -2147483648
	} else {
		c = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d&2147483647 | c
	return l1 + 28
}
func Fn4321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = int32(*(*uint8)(unsafe.Add(b, _consts[207])))
	if d != 0 {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	Fn138(m, 11249468, 1645, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
a:
	m.StepsLeft = a
	return c + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = int32(*(*uint8)(unsafe.Add(b, _consts[207])))
	if d != 0 {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	Fn138(m, 11249468, 1646, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
a:
	m.StepsLeft = a
	return c + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = int32(*(*uint8)(unsafe.Add(b, _consts[207])))
	if d != 0 {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	Fn138(m, 11249468, 1647, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
a:
	m.StepsLeft = a
	return c + 28
b:
	m.StepsLeft = a
	return 0
}
func Fn4349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, f, n, g, h, i, o, p, q, r, j, d, s int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e != 10 {
		g = l0
		h = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = n
c:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto b
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	m.StepsLeft = b - 1
	r = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8430981, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = j
	goto a
e:
	j = 8477836
	goto b
d:
	d = 8481809
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
g:
	m.StepsLeft = b
	return
}
func Fn4411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, c, g, v, o, p, h, q, d, e, w, r, x, y, s int32
	var i, t, j, k, u, z, A, l int32
	f = -1
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g+(v|o)<<2)))
	if p == f {
		goto b
	}
	h = g + p
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == c {
		j = h
		goto c
	}
	d = h
	e = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != o {
		goto a
	}
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != x {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn7207(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		j = d
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto b
	}
	i = g + s
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != c {
		d = i
		e = t
		goto e
	}
	j = i
c:
	k = j
f:
	if k == 0 {
		l = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 0 {
		l = f
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = u
	l = 0
d:
	m.StepsLeft = b
	return l
b:
	k = 0
	goto f
}
func Fn4476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j int32
	_ = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+26)))
	if e != 1 {
		c = 0
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		g = *(*int32)(unsafe.Add(b, uint32(f)))
		c = g
	}
	m.StepsLeft = a - 1
	h = Fn4899(m, d, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return j + 28
}
func Fn4496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, _consts[208]))
	if 0 < e {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+g)+8)) = 3
c:
	h = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if h != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return d
b:
	d = l1 + 28
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn4507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i int32
	var j int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 1 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, f, g, h int32
	var i int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + e
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[154])) = g
	m.StepsLeft = b - 1
	Fn3236(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 1
}
func Fn4540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+64))
	i = base.I32_div_s(l1-h, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if j != 1 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn3659(m, l0, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn4547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	}
	return l1 + 28
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 11252440
a:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn5156(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn3627(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 11252440
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5156(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return l + 28
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if e != 8 {
		m.StepsLeft = a - 1
		h = Fn4582(m, l0, l1)
		b = m.M
		a = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return h
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = l0 + f
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
	m.StepsLeft = a
	return l1 + 28
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = 0
	m.StepsLeft = a - 1
	Fn5351(m, c, 8397539, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e&6 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		*(*int32)(unsafe.Add(b, uint32(l0+f)+8)) = 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return g
}
func Fn4638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, _consts[209]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0+d)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return i + 28
}
func Fn4654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f + d
	return l1 + 28
}
func Fn4655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d + f
	return l1 + 28
}
func Fn4658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(f, g)
	return l1 + 28
}
func Fn4659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(g, f)
	return l1 + 28
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f - d
	return l1 + 28
}
func Fn4661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d - f
	return l1 + 28
}
func Fn4662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f - d
	return l1 + 28
}
func Fn4666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(g, f)
	return l1 + 28
}
func Fn4667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(f, g)
	return l1 + 28
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(g, f)
	return l1 + 28
}
func Fn4669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f * d
	return l1 + 28
}
func Fn4670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d * f
	return l1 + 28
}
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(f, g)
	return l1 + 28
}
func Fn4674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(g, f)
	return l1 + 28
}
func Fn4676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f == h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f != h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f == h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f != h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_ne(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_eq(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_ne(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_eq(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f != h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if f == h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f != h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if f == h {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_eq(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_ne(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_eq(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_ne(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(h <= f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(f < h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if !(h <= f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if !(f < h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(h <= f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(f < h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_lt(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_lt(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(h < f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(f <= h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if !(h < f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if !(f <= h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(h < f) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	if !(f <= h) {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if i != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_le(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.F64_le(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) != 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) == 0 {
		m.StepsLeft = a
		return l1 + 56
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[203])))
	if g != 1 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3659(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	c = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	return l1 + 28
}
func Fn4747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c + 1
	if c <= d {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	}
	return l1 + 28
}
func Fn4750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	c = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	return l1 + 28
}
func Fn4751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c + -1
	if d < c {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	}
	return l1 + 28
}
func Fn4753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	return l1 + 28
}
func Fn4755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	return l1 + 28
}
func Fn4768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	var h int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + f
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	return l1 + 28
}
func Fn4776(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = 0
	c = *(*int32)(unsafe.Add(b, _consts[210]))
	if c == d {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[210]))
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
	g = 0
	*(*int32)(unsafe.Add(b, _consts[210])) = g
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4784(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g, h int32
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(c, uint32(f)+4))
	*(*int32)(unsafe.Add(c, uint32(b))) = g + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8393651, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b != 12 {
		d = l0
		e = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = c
	e = h
a:
	if e&255 != 8 {
		goto b
	}
	f = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == f {
		g = f
		goto c
	}
b:
	g = 0
c:
	return g
}
func Fn4802(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
		if f&252 != 204 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[211]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn4807(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, k, f, l, i, n, o, p, q, g, b, d, r, s, t int32
	var u, v, w, x, e, j int32
	c = *(*int32)(unsafe.Add(a, _consts[154]))
	if c == 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k == 1 {
		b = h
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l == 1 {
		g = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if n&252 != 204 {
		g = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[211]))
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	g = q
b:
	b = g
c:
	d = 0
	if b == d {
		e = d
		goto a
	}
	if l0 == 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(r) < uint32(l0) {
		e = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 2 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if t&4 == 0 {
		goto e
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(u+l0<<4+-16)))
	j = v + 16
f:
	return j
a:
	j = e
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(w+l0<<4+-16)))
	e = x
	goto a
}
func Fn4812(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, d, e, h, f int32
	g = 11252760
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c != 0 {
		goto c
	}
	f = 0
a:
	m.StepsLeft = a
	return f
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h != 1 {
		f = e
		goto a
	}
	if e != 0 {
		f = e
		goto a
	}
d:
	g = c + 32
	goto b
}
func Fn4814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f, g int32
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(c, uint32(b)+15)) = uint8(d)
	m.StepsLeft = a - 1
	f = Fn4813(m, l0, l1, b+15)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn4817(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e, h int32
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, _consts[204])) = uint8(f)
	d = *(*int32)(unsafe.Add(b, _consts[212]))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 1 {
		e = 8581403
	} else {
		e = 8435482
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8508796, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, a, e, f, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	a = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == a {
		goto b
	}
	e = 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+16+a))))
	g = *(*int32)(unsafe.Add(c, uint32(int32(uint32(f)>>3)&28)+uint32(_consts[213])))
	if int32(uint32(g)>>(uint(f)%32))&e != 0 {
		a = a + e
		goto a
	}
b:
	m.StepsLeft = b
	return base.B2i32(uint32(d) <= uint32(a))
}
func Fn4825(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, g, h, f, i, j, k, e int32
	a = l0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = 0
	if a == d {
		e = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+24)))
	if g != 8 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+16))
	e = h
a:
	m.StepsLeft = c
	return e
c:
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if f == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if i != 1 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j != 0 {
		e = d
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	a = k
	goto b
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, e, g, h, b int32
	m.StepsLeft = a - 1
	d = Fn4826(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l4 == 0 {
		b = d
		goto b
	}
	e = *(*int32)(unsafe.Add(c, _consts[27]))
	if e == 0 {
		b = d
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn3380(m, e, 1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn4841(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = e + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		d = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	g = Fn5250(m, 11252816, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = g
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4851(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, n, o, p, g, q, h, r, i, j, d, s, t, f int32
	var u, k, v int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c < 0 {
		goto a
	}
	l = 11252012
	n = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if n&4 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[215]))
	if uint32(o) <= uint32(c) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[216]))
	g = p + c<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		f = g
		goto c
	}
b:
	f = 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
a:
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[216]))
	r = *(*int32)(unsafe.Add(a, _consts[217]))
	i = h + (r|c)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto b
	}
	d = h + j
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != c {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == 0 {
		f = d
		goto c
	}
g:
	i = d + 12
	goto f
e:
	m.StepsLeft = b
	return
}
func Fn4856(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	Fn5258(m, 11252012, 2680, b+12)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e != f {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	Fn5258(m, 11252860, 2681, c+16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 1
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn4869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, i, d, f, g, j, c, h, k int32
	e = l0 + 16
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto c
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	h = c + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = e + k - h
e:
	m.StepsLeft = a
	return base.B2i32(c != 0)
a:
	c = g
	goto d
c:
	f = d + -1
	g = f + e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j != 92 {
		d = f
		goto b
	}
	goto a
	goto a
}
func Fn4872(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e int32
	var d int64
	base.MemoryCopy(m, l0, int32(11252216), int32(68))
	c = 0
	*(*int32)(unsafe.Add(b, _consts[218])) = c
	d = 0
	*(*int64)(unsafe.Add(b, _consts[219])) = d
	*(*int64)(unsafe.Add(b, _consts[220])) = d
	*(*uint16)(unsafe.Add(b, _consts[221])) = uint16(c)
	m.StepsLeft = a - 1
	Fn5199(m, 11252240, 8, c, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4884(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, _consts[222]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
	} else {
		h = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+9)) = uint8(h)
	}
	m.StepsLeft = a
	return c
}
func Fn4885(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, _consts[223]))
	if d == 0 {
		goto a
	}
	c = 0
	e = *(*int32)(unsafe.Add(b, _consts[226]))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 2, c, c, c, c, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(b, _consts[224]))
	*(*int32)(unsafe.Add(b, _consts[225])) = g
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, J, u, v, j, w, e, f, K, x, L, N, y, k int32
	var z, l, n, A, c, B, O, P, o, p, Q, C, q, D, g, h int32
	var R, E, S, T, F, r, G, s, H, U, V, W, X, I int32
	_ = O
	t = *(*int32)(unsafe.Add(a, _consts[227]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(i+(J|u)<<2)))
	if v == -1 {
		goto c
	}
	j = i + v
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w == d {
		l = j
		goto d
	}
	e = j
	f = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != u {
		goto a
	}
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != L {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn7207(m, f+16, d+16, x)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		l = e
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto c
	}
	k = i + y
	z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if z != d {
		e = k
		f = z
		goto h
	}
	l = k
d:
	n = l
i:
	if n != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[227]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != 0 {
		o = B
		goto k
	}
	m.StepsLeft = b - 1
	O = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = P
k:
	p = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(Q|o)<<2)))
	if C == -1 {
		goto e
	}
	q = p + C
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == c {
		s = q
		goto f
	}
	g = q
	h = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R != o {
		goto b
	}
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != S {
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn7207(m, h+16, c+16, E)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		s = g
		goto f
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto e
	}
	r = p + F
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != c {
		g = r
		h = G
		goto l
	}
	s = r
f:
	H = s
m:
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn3439(m, 64, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b - 1
	W = Fn4897(m, n, l0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	if W != 0 {
		goto n
	}
	I = -1
o:
	m.StepsLeft = b
	return I
c:
	n = 0
	goto i
e:
	H = 0
	goto m
g:
	m.StepsLeft = b
	return 0
n:
	I = 0
	goto o
}
func Fn4904(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	var g int64
	d = m.G0
	b = d - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(c, uint32(l0)))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = g
	m.StepsLeft = a - 1
	e = Fn4900(m, b+8, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn4908(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, u, g, h, v, o, i, p, c, d, w, q, x, y int32
	var r, j, s, k, e, f, z, A, B, C, D int32
	_ = t
	l = *(*int32)(unsafe.Add(a, _consts[228]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		g = n
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = u
e:
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h+(v|g)<<2)))
	if o == -1 {
		goto b
	}
	i = h + o
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if p == l0 {
		k = i
		goto c
	}
	c = i
	d = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != g {
		goto a
	}
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != x {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn7207(m, d+16, l0+16, q)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		k = c
		goto c
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == -1 {
		goto b
	}
	j = h + r
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s != l0 {
		c = j
		d = s
		goto f
	}
	k = j
c:
	e = k
g:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(C)
d:
	m.StepsLeft = b
	return base.B2i32(e != 0)
b:
	e = 0
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn4926(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var u, c, l, d, e, f, v, w, n, o, p, g, x, q, h, i int32
	var j, y, z, r, s, t, k int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if u != 3 {
		goto a
	}
	c = l0 + 16
	l = 8408102
	if c != l {
		goto d
	}
	g = 0
b:
	if g != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return -1
e:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 3 {
		goto a
	}
	q = 8407513
	if c != q {
		goto f
	}
	k = 0
c:
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
d:
	d = c
	e = l
	f = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[180]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[180]))))
	if o == p {
		d = d + n
		e = e + n
		f = f + -1
		goto g
	}
	g = o - p
	goto b
h:
	g = 0
	goto b
f:
	h = c
	i = q
	j = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	r = 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[180]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[180]))))
	if s == t {
		h = h + r
		i = i + r
		j = j + -1
		goto i
	}
	k = s - t
	goto c
j:
	k = 0
	goto c
}
func Fn4929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = 0
	switch l0 + -13 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l0 != 52 {
		b = d
		goto a
	}
c:
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+8)))
	b = base.B2i32(h == 5)
a:
	m.StepsLeft = a
	return b
b:
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+8)))
	if e == 6 {
		b = d
		goto a
	}
	if uint32(e) < 4 {
		b = 1
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4927(m, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f ^ 1
	}
	m.StepsLeft = a
	return 0
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var c, e, d, a, f, g int32
	_ = f
	m.StepsLeft = b - 1
	c = Fn4928(m, l1, l2, l3)
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
	switch l1 + -1 {
	case 0:
		d = 379
		goto c
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto d
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17, 47:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	default:
	}
	if l1 == 53 {
		goto d
	}
	if l1 == 170 {
		goto x
	}
r:
	a = 1437
a:
	m.StepsLeft = b - 1
	f = m.T0[a].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l3)
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return c ^ 1
b:
	m.StepsLeft = b
	return 0
c:
	a = d
	goto a
f:
	d = 1452
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a = 1451
	goto a
n:
	a = 1450
	goto a
m:
	a = 1449
	goto a
l:
	a = 1448
	goto a
x:
	a = 1447
	goto a
w:
	a = 85
	goto a
v:
	a = 84
	goto a
u:
	a = 1446
	goto a
t:
	a = 1445
	goto a
s:
	a = 1444
	goto a
d:
	a = 1443
	goto a
k:
	a = 1442
	goto a
j:
	a = 1441
	goto a
i:
	a = 1440
	goto a
h:
	a = 1439
	goto a
o:
	a = 1438
	goto a
g:
	a = 380
	goto a
}
func Fn4935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	if l1 == 259 {
		d = 1
	} else {
		d = -1
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	f = Fn4933(m, l0, 3, l2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn4951(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[229]))
	if c == 0 {
		i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
		if i&64 != 0 {
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(l0)))
			*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
		}
		m.StepsLeft = a
		return l0
	}
	d = 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	g = Fn4998(m, c+d, e, l0+d, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return g
}
func Fn4956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, _consts[230]))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		c = 0
		if b&8192 == c {
			d = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+316))
			d = base.B2i32(f != l1)
		}
		return d
	}
	return int32(uint32(b&16) >> 4)
}
func Fn4957(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g&64 != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	h = Fn4920(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = c + 16
	m.StepsLeft = a
	return h
}
func Fn4958(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	c = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
	if c == 70 {
		a = b
	} else {
		if c == 132 {
			a = b
		} else {
			if c == 138 {
				a = b
			} else {
				if c == 279 {
					a = b
				} else {
					if c == 539 {
						a = b
					} else {
						if c == 776 {
							a = b
						} else {
							a = 0
						}
					}
				}
			}
		}
	}
	return a
}
func Fn4959(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[230])))
	if e&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4919(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = 101
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(g)
	if l0 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(c)+25)) = uint8(d)
	if d != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn4920(m, l0+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	goto a
}
func Fn4963(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e, f, g, h, i int32
	c = m.G0
	b = c - 32
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn416(m, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn428(m, 519, l0, d)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4960(m, b+8, f)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4987(m, b+8)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	m.StepsLeft = a - 1
	d = Fn99(m, 11252352)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5032(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f | 1
b:
	m.StepsLeft = a - 1
	g = Fn5029(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4979(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, e int32
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(d, uint32(b))))
	switch c + -512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch c + -768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 1
a:
	e = *(*int32)(unsafe.Add(d, uint32(b)+8))
	b = e
	goto c
}
func Fn4985(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	_, _ = d, i
	c = *(*int32)(unsafe.Add(a, _consts[231]))
	d = 128
	e = *(*int32)(unsafe.Add(a, _consts[232]))
	b = c + e*20
	f = *(*int32)(unsafe.Add(a, _consts[233]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[232])) = h
	i = 11252060
	j = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, _consts[234])) = j + -1
	return
}
func Fn4988(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, i, j, k, l, e, d, f, n, g, h int32
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	if i&65534 == 512 {
		j = *(*int32)(unsafe.Add(c, uint32(b)+8))
		b = j
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn4973(m, b)
	c = m.M
	a = m.StepsLeft
	if k != 0 {
		e = 1
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn4978(m, b)
	c = m.M
	a = m.StepsLeft
	e = l
d:
	if e == 0 {
		h = 0
		goto e
	}
	d = b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint16)(unsafe.Add(c, uint32(d))))
	switch f + -512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch f + -768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	g = 0
g:
	h = g ^ 1
e:
	m.StepsLeft = a
	return h
b:
	g = 1
	goto g
a:
	n = *(*int32)(unsafe.Add(c, uint32(d)+8))
	d = n
	goto f
}
func Fn4992(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e, f, g, h, i int32
	c = m.G0
	b = c - 32
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn416(m, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn428(m, 518, l0, d)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4960(m, b+8, f)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4987(m, b+8)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4999(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d != 0 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	i = Fn4953(m, d, 8487072)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn5000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g, c, h, b int32
	e = 1
	f = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if int32(uint32(f)>>(uint(g)%32))&e != 0 {
		b = e
		goto a
	}
	c = 0
	if f&32 == c {
		b = c
		goto a
	}
	if g != 4 {
		b = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn5110(m, l1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 1
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn5004(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	e = Fn4957(m, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn5184(m, g, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	m.StepsLeft = a - 1
	j = Fn4957(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5008(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, i, j, o, k, p, q, d, g, h, l, r, e int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 50
	f = c + 12
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(i) < uint32(j) {
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = i - j
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = 8
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = q
	g = o + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		e = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32(l) < 7 {
		goto c
	}
	if l != 7 {
		e = h
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5009(m, l0, f)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		e = h
		goto a
	}
c:
	d = d + -1
	g = g + (p<<1&k ^ 24)
	goto b
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	goto d
}
func Fn5019(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[233]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[235]))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	return base.B2i32(g != 0)
a:
	return d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = base.B2i32(h&2 == 0)
	goto a
}
func Fn5034(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, e, q, r, h, s, f, g, i, j, k, l, n, o, b int32
	d = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if p != 256 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if q != 64 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if r != 6 {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s != 7 {
		b = d
		goto a
	}
	f = h + 16
	g = 8522611
	i = 7
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != k {
		goto c
	}
	l = 1
	n = i + -1
	if n != 0 {
		f = f + l
		g = g + l
		i = n
		goto b
	}
	o = 0
d:
	b = base.B2i32(o == 0)
a:
	m.StepsLeft = c
	return b
c:
	o = j - k
	goto d
}
func Fn5037(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5094(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5041(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c != 1 {
		goto a
	}
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(d)
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn5004(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	m.StepsLeft = a
	return
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(c)
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if h != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn4920(m, l1+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	m.StepsLeft = a
	return
}
func Fn5051(m *base.Module) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, f, g, h, i, d int32
	b = 11252160
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = 0
	if b == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(e, uint32(b)+4))
	g = *(*int32)(unsafe.Add(e, uint32(f)+4))
	if g&16 != 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(f)+12))
	if h == 0 {
		goto c
	}
	d = 1
a:
	m.StepsLeft = a
	return d
c:
	if g&4194304 == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(e, uint32(b)))
	b = i
	goto b
}
func Fn5056(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, c, g, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	b = 0
	c = l0 + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e == b {
			break
		}
		g = *(*int32)(unsafe.Add(d, uint32(c)))
		f = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
		if f == 258 {
			break
		}
		if f == 549 {
			break
		}
		b = b + 1
		c = c + 4
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(e))
}
func Fn5059(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, e, g, b int32
	d = 1
	a = *(*int32)(unsafe.Add(c, _consts[230]))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f != d {
		if a&512 != 0 {
			b = d
		} else {
			e = 0
			if a&8192 == e {
				b = e
			} else {
				g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
				b = base.B2i32(g != l1)
			}
		}
		return b
	}
	return int32(uint32(a&8) >> 3)
}
func Fn5063(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	e = Fn4957(m, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn5184(m, g, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	m.StepsLeft = a - 1
	j = Fn4957(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5065(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, b, c, g int32
	e = 0
	f = *(*int32)(unsafe.Add(d, _consts[209]))
	b = e
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = f + b
	if c == 0 {
		m.StepsLeft = a
		return -1
	}
	g = *(*int32)(unsafe.Add(d, uint32(c)))
	if g == l0 {
		m.StepsLeft = a
		return b >> 2
	}
	b = b + 4
	goto a
}
func Fn5088(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = e - c
	if e == c {
		g = 64
	} else {
		g = int32(uint32(f) >> 3)
	}
	h = g << 4
	m.StepsLeft = a - 1
	d = Fn5417(m, c, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + f
	m.StepsLeft = a
	return
}
func Fn5097(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5345(m, 16, 8494384, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return
}
func Fn5104(m *base.Module, l0 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*float64)(unsafe.Add(c, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	m.StepsLeft = a - 1
	Fn5343(m, 2, 8505353, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5105(m *base.Module, l0 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*float64)(unsafe.Add(c, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	m.StepsLeft = a - 1
	Fn5343(m, 8192, 8455689, b)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5106(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, c, b, f int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b))) = l0 + c
	m.StepsLeft = a - 1
	Fn5343(m, 2, 8505414, b)
	d = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5107(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, c, b, f int32
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b))) = l0 + c
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8455748, b)
	d = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5112(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8430731, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5117(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d int32
	m.StepsLeft = a - 1
	c = Fn5118(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
b:
	m.StepsLeft = a
	return base.B2i32(c != 0)
a:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn5120(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i int32
	var d float64
	_ = h
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if e != 5 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_eq(d, d) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5112(m, 7)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	c = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn5239(m, c, 0, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5135(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	var c float64
	if base.F64_ne(l0, float64(0)) != 0 {
		goto a
	}
	if base.F64_lt(l1, float64(0)) == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8502942, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	c = Fn7129(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return float64(0)
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var o, c, d, e, f, g, h, i, j, k, b, l int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	o = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto b
	}
	c = l3
c:
	d = 0
	if c == d {
		b = d
		goto a
	}
	e = l0
	f = l2
	g = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(n, uint32(f))))
	if h != i {
		goto e
	}
	j = 1
	k = g + -1
	if k != 0 {
		e = e + j
		f = f + j
		g = k
		goto d
	}
	b = d
a:
	if b != 0 {
		l = b
		goto f
	}
	l = base.B2i32(uint32(l3) < uint32(l1)) - o
f:
	m.StepsLeft = a
	return l
b:
	c = l1
	goto c
e:
	b = h - i
	goto a
}
func Fn5155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, e, f int32
	var k, l, c, n, o, d float64
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g != 5 {
		goto a
	}
	k = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = k
b:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i != 5 {
		goto c
	}
	n = *(*float64)(unsafe.Add(b, uint32(l1)))
	d = n
d:
	if base.F64_lt(c, d) != 0 {
		goto e
	}
	e = 1
f:
	if base.F64_eq(c, d) != 0 {
		goto g
	}
	f = e
h:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	l = Fn5122(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = l
		goto b
	}
i:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn5122(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto i
	}
	d = o
	goto d
e:
	e = -1
	goto f
g:
	f = 0
	goto h
}
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, b, c, g, h, i int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)+268))
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	f = e + 1
	b = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = f + -1
	g = 0
	if c == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0)+284))
	i = *(*int32)(unsafe.Add(d, uint32(h+b)))
	if i != l1 {
		f = c
		b = b + 4
		goto a
	}
b:
	m.StepsLeft = a
	return base.B2i32(c != g)
}
func Fn5174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	g := m.M
	var c, d, a, h, e, f int32
	c = l0 + 16
	d = *(*int32)(unsafe.Add(g, uint32(l0)+12))
	a = c
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(uint32(c+d) <= uint32(a))
	if uint32(c+d) <= uint32(a) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	if uint32((e+-123)&255) < 181 {
		goto a
	}
	f = e & 255
	if uint32(f+-58) < 7 {
		goto a
	}
	if 5 < uint32(f+-91) {
		a = a + 1
		goto b
	}
a:
	m.StepsLeft = b
	return h
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, d, e, f, g int32
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = l1 + b
		if uint32(l1+l2) <= uint32(d) {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
		f = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[180]))))
		*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(f)
		b = b + 1
		continue
		break
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(l0+l2))) = uint8(g)
	m.StepsLeft = a
	return l0
}
func Fn5194(m *base.Module, l0 float64) int32 {
	var b, a, c float64
	b = float64(4.294967296e+09)
	a = base.F64_copysign(base.F64_sub(l0, base.F64_mul(base.F64_trunc(base.F64_mul(l0, float64(2.3283064365386963e-10))), b)), l0)
	if base.F64_lt(a, float64(0)) != 0 {
		c = base.F64_add(base.F64_ceil(a), b)
	} else {
		c = a
	}
	return base.I32_trunc_sat_f64_u(c)
}
func Fn5200(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn5393(m)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 80
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10170688
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	m.StepsLeft = c
	return a
}
func Fn5214(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, n, o, p, c, g, e, q, r, s, h, t, u, v, w, x int32
	var d, i, f, y, z, A, j, B, l int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&32 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = p
	g = n * 24
	e = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if q != 12 {
		h = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		h = c
		goto a
	}
	h = c + -1
a:
	c = h
	g = g + -24
	e = e + 24
	goto f
b:
	m.StepsLeft = b
	return l
e:
	u = 11252608
	if l0 != u {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[236]))
	w = *(*int32)(unsafe.Add(a, _consts[237]))
	x = *(*int32)(unsafe.Add(a, _consts[238]))
	d = x
	i = v * 24
	f = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y != 12 {
		j = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if A != 0 {
		j = d
		goto d
	}
	j = d + -1
d:
	d = j
	i = i + -24
	f = f + 24
	goto i
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != t {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k & -33
	m.StepsLeft = b
	return c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = B
	goto b
c:
	m.StepsLeft = b
	return d
	goto c
}
func Fn5215(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, i, b, e, d, j, k, l, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = i
	e = g * 24
	d = h
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if e == 0 {
			break
		}
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
		if j != 12 {
			f = b
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
			if l != 0 {
				f = b
			} else {
				f = b + -1
			}
		}
		b = f
		e = e + -24
		d = d + 24
		continue
		break
	}
	m.StepsLeft = c
	return b
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var f, g, d, c, h, e, i int32
	f = *(*int32)(unsafe.Add(b, _consts[239]))
	g = *(*int32)(unsafe.Add(b, _consts[240]))
	d = f * 12
	c = g
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		if h != l0 {
		} else {
			e = c + 4
			i = *(*int32)(unsafe.Add(b, uint32(e)))
			*(*int32)(unsafe.Add(b, uint32(e))) = i + l1
		}
		d = d + -12
		c = c + 12
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	e = Fn5236(m, l0, l1, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	e = Fn5225(m, l0, l1, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	e = Fn5231(m, l0, l1, l2, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5252(m *base.Module, l0 int32) {
	a := m.StepsLeft
	c := m.M
	var e, f, d, b, g int32
	e = *(*int32)(unsafe.Add(c, _consts[239]))
	f = *(*int32)(unsafe.Add(c, _consts[240]))
	d = e * 12
	b = f
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		g = *(*int32)(unsafe.Add(c, uint32(b)))
		if g != l0 {
		} else {
			*(*int32)(unsafe.Add(c, uint32(b))) = -1
		}
		d = d + -12
		b = b + 12
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, h, e, f, c, i, j, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d + (h|l1)<<2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != -1 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	c = d + f
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if i != l1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if j == 0 {
		g = c
		goto c
	}
d:
	e = c + 12
	goto a
}
func Fn5275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l1))) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	return
}
func Fn5276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	var f, g int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn5299(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	_, _, _ = e, g, i
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[241]))
	if l0 != 0 {
		b = f
	} else {
		b = 2705
	}
	*(*int32)(unsafe.Add(a, _consts[222])) = b
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[242]))
	if l0 != 0 {
		c = h
	} else {
		c = 2704
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[243]))
	if l0 != 0 {
		d = j
	} else {
		d = 2706
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = d
	return
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn5311(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn5313(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn5313(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn5319(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, d, l int32
	_ = h
	m.StepsLeft = a - 1
	c = Fn5316(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, _consts[245]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c+16, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn5321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, f, o, c, g, p, d, h int32
	_ = p
	if l1 == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
		if i&64 != 0 {
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(l0)))
			*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	}
	e = 8515694
	k = int32(*(*int8)(unsafe.Add(b, _consts[246])))
	m.StepsLeft = a - 1
	l = Fn7206(m, 8515888, k, 4)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		f = 0
		m.StepsLeft = a - 1
		o = Fn7161(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		c = Fn7009(m, l0+16, o)
		b = m.M
		a = m.StepsLeft
		if c < f {
			d = f
		} else {
			m.StepsLeft = a - 1
			g = Fn7144(m, c, e)
			b = m.M
			a = m.StepsLeft
			if g != 0 {
				d = g
			} else {
				m.StepsLeft = a - 1
				p = Fn6946(m, c)
				b = m.M
				a = m.StepsLeft
				d = 0
			}
		}
		h = d
	} else {
		n = 0
		*(*int32)(unsafe.Add(b, _consts[87])) = 28
		h = n
	}
	m.StepsLeft = a
	return h
}
func Fn5338(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5337(m, f, g, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = d + -1
		e = e + 4
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 != 0 {
		h = l1
		goto c
	}
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto d
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+4))) = e
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[18]))
	s = *(*int32)(unsafe.Add(b, uint32(r)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = t
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	m.StepsLeft = a - 1
	Fn5341(m, l0, h, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	j = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		m.StepsLeft = a - 1
		k = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = k
		m.StepsLeft = a - 1
		l = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = l
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	m.StepsLeft = a - 1
	p = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = p
	goto b
f:
	m.StepsLeft = a
	return
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i int32
	m.StepsLeft = a - 1
	c = Fn5313(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5337(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto c
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5341(m, l0, s, t, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		m.StepsLeft = a - 1
		j = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = j
		m.StepsLeft = a - 1
		k = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = o
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto c
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5341(m, l0, s, t, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		m.StepsLeft = a - 1
		j = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = j
		m.StepsLeft = a - 1
		k = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = o
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 != 0 {
		h = l1
		goto c
	}
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto d
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+4))) = e
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[18]))
	s = *(*int32)(unsafe.Add(b, uint32(r)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = t
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	m.StepsLeft = a - 1
	Fn5341(m, l0, h, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	j = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		m.StepsLeft = a - 1
		k = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = k
		m.StepsLeft = a - 1
		l = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = l
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	m.StepsLeft = a - 1
	p = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = p
	goto b
f:
	m.StepsLeft = a
	return
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto c
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5341(m, l0, s, t, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	i = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		m.StepsLeft = a - 1
		j = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = j
		m.StepsLeft = a - 1
		k = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = o
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto c
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5341(m, l0, s, t, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	i = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		m.StepsLeft = a - 1
		j = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = j
		m.StepsLeft = a - 1
		k = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = o
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn5347(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, i, j, k, l, n, o, g, e, p, q, r, s int32
	var t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 != 0 {
		goto c
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	e = g
b:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = e
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+40))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5337(m, l0, s, t, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = Fn4883(m)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		m.StepsLeft = a - 1
		j = Fn4881(m)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d))) = j
		m.StepsLeft = a - 1
		k = Fn4882(m)
		b = m.M
		a = m.StepsLeft
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4803(m)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn4811(m)
	b = m.M
	a = m.StepsLeft
	e = o
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn5364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	_, _ = f, h
	d = int32(*(*uint8)(unsafe.Add(b, _consts[247])))
	e = 0
	c = *(*int32)(unsafe.Add(b, _consts[245]))
	if d == e {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8460955, 2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	h = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8476154, 3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, e, i, j int32
	f = int32(*(*uint8)(unsafe.Add(b, _consts[248])))
	if f == 1 {
		g = *(*int32)(unsafe.Add(b, _consts[249]))
		if g != 0 {
			c = 0
			if l1 != 0 {
				d = l1 + 16
			} else {
				d = c
			}
			if l1 == 0 {
				e = c
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
				e = h
			}
			m.StepsLeft = a - 1
			i = Fn513(m, d, e)
			b = m.M
			a = m.StepsLeft
			j = m.ExcPending
			if j != 0 {
				m.StepsLeft = a
				return 0
			}
			m.StepsLeft = a
			return i
		}
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return -1
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn193(m, l1, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[250])) = c
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, _consts[250])) = 1048576
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8444216, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5368(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	e = *(*int32)(unsafe.Add(c, _consts[251]))
	m.StepsLeft = a - 1
	f = Fn7168(m, e, 8572855, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, c, e, f int32
	d = l1 + 4095
	m.StepsLeft = a - 1
	g = Fn5406(m, l0, int32(uint32(d)>>12))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = i + d&4190208
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(c) < uint32(e) {
		f = e
	} else {
		f = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	m.StepsLeft = a
	return g
}
func Fn5386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = l0 + 156
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(d)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e != l1 {
		d = b + 8
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+4))
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn5368(m, 8501855)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5436(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, e, o, p, q, h, r, i, s, j, k, f, t, u int32
	var g, v, w, l, x, y int32
	if l0 == 0 {
		goto c
	}
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[252]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+220))
	e = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o&4 == n {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(p) <= uint32(e) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = q + e<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 0 {
		g = h
		goto b
	}
a:
	g = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = v - w
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	Fn5246(m, x, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, l0)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = i + (s|e)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		goto a
	}
	f = i + k
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t != e {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if u == 0 {
		g = f
		goto b
	}
g:
	j = f + 12
	goto f
e:
	m.StepsLeft = b
	return
}
func Fn5443(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, d, i, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(524288))) {
		f = 28
		goto a
	}
	if uint32(l0) <= 4292870080 {
		goto c
	}
	d = 48
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	if d != 0 {
		goto d
	}
	g = i
e:
	m.StepsLeft = a
	return g
a:
	d = f
	goto b
f:
	if e != 0 {
		goto g
	}
	d = 48
	goto b
c:
	m.StepsLeft = a - 1
	e = Fn7244(m, 2097152, l0)
	c = m.M
	a = m.StepsLeft
	goto f
g:
	*(*int32)(unsafe.Add(c, uint32(b+12))) = e
	f = 0
	goto a
d:
	g = 0
	goto e
}
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	c := m.M
	var d, b, e int32
	d = l0 + 156
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(d)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
b:
	m.StepsLeft = a
	return
c:
	d = b + 8
	goto a
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	e = *(*int32)(unsafe.Add(c, _consts[253]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, e int32
	if l0 != 0 {
		d = l0
	} else {
		d = 2736
	}
	m.StepsLeft = a - 1
	b = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 12, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		if l1 != 0 {
			e = l1
		} else {
			e = 2735
		}
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = e
	}
	m.StepsLeft = a
	return b
}
func Fn5464(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	var f int64
	m.StepsLeft = a - 1
	b = Fn5460(m, 48, l0)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, b, int32(10181360), int32(48))
		if l0 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
			f = *(*int64)(unsafe.Add(c, uint32(l0)))
			*(*int64)(unsafe.Add(c, uint32(b))) = f
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5465(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	var f int64
	m.StepsLeft = a - 1
	b = Fn5460(m, 44, l0)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, b, int32(10181408), int32(44))
		if l0 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
			f = *(*int64)(unsafe.Add(c, uint32(l0)))
			*(*int64)(unsafe.Add(c, uint32(b))) = f
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var b, c, d, e, f, g, h, i int32
	b = l0
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	e = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if (d|e)&255 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	h = 255
	if uint32(e&h) < uint32(d&h) {
		goto d
	}
	i = -1
e:
	m.StepsLeft = a
	return i
b:
	f = 1
	g = 255
	if d&g == e&g {
		b = b + f
		c = c + f
		goto a
	}
	goto c
d:
	i = 1
	goto e
}
func Fn5474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var b, c, d, e, f, g, h, i int32
	b = l0
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	e = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if (d|e)&255 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	h = 255
	if uint32(e&h) < uint32(d&h) {
		goto d
	}
	i = -1
e:
	m.StepsLeft = a
	return i
b:
	f = 1
	g = 255
	if d&g == e&g {
		b = b + f
		c = c + f
		goto a
	}
	goto c
d:
	i = 1
	goto e
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, e, f, g, h int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if e == f {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
b:
	h = 1
	b = b + h
	c = c + h
	d = d + -1
	goto a
c:
	g = 1
	goto d
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, e, f, g, h int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if e == f {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
b:
	h = 1
	b = b + h
	c = c + h
	d = d + -1
	goto a
c:
	g = 1
	goto d
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, d, e, f int32
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l0 + a
		e = int32(*(*uint8)(unsafe.Add(c, uint32(l1+a))))
		if e == 0 {
			break
		}
		*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(e)
		a = a + 1
		continue
		break
	}
	f = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(f)
	m.StepsLeft = b
	return a
}
func Fn5485(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	if 97 < uint32(l0) {
		c = l0
		goto a
	}
	if uint32(l0) <= 84 {
		goto b
	}
	return 85
a:
	return c
b:
	if !(uint32(l0) <= 71) {
		return 72
	}
	if !(uint32(l0) <= 58) {
		return 59
	}
	a = 46
	if uint32(l0) < uint32(a) {
		goto c
	}
	b = a
d:
	c = b
	goto a
c:
	b = 33
	goto d
}
func Fn5524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b, h, i int32
	f = 1
	if uint32(f) < uint32(l0) {
		d = l0
	} else {
		d = f
	}
	g = 65535
	if uint32(d) < uint32(g) {
		e = d
	} else {
		e = g
	}
	m.StepsLeft = a - 1
	b = Fn5460(m, e<<3+56, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if b == 0 {
	} else {
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+49)) = uint8(i)
		*(*uint16)(unsafe.Add(c, uint32(b)+50)) = uint16(e)
		*(*int64)(unsafe.Add(c, uint32(b)+24)) = 0
	}
	m.StepsLeft = a
	return b
}
func Fn5538(m *base.Module, l0 int32) {
	c := m.M
	var b, a int32
	if l0 == -36 {
		a = 5
	} else {
		if l0 != -47 {
			if l0 != -53 {
				if uint32(l0+23) < 21 {
					b = 4
				} else {
					b = 1
				}
				a = b
			} else {
				a = 3
			}
		} else {
			a = 2
		}
	}
	*(*int32)(unsafe.Add(c, _consts[254])) = a
	return
}
func Fn5546(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b - 1
	e = Fn5202(m, a+16, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(c, uint32(l0))) = e
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = d
	if l3 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn5226(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+9)))
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	f = Fn5225(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[27]))
	if f != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5539(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h + 1
	m.StepsLeft = a - 1
	i = Fn5554(m, c, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = k + -1
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn5583(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn5580(m, d, e+1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5496(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	_ = d
	m.StepsLeft = a - 1
	d = Fn198(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[255]))
	if c == f {
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[256]))
		*(*int32)(unsafe.Add(b, uint32(c)+36)) = g
	}
	m.StepsLeft = a
	return 0
}
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	_ = d
	m.StepsLeft = a - 1
	d = Fn198(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	f = 0
	c = *(*int32)(unsafe.Add(b, _consts[255]))
	if c == f {
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[257]))
		*(*int32)(unsafe.Add(b, uint32(c)+40)) = g
	}
	m.StepsLeft = a
	return 0
}
func Fn5595(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8507718
	*(*int32)(unsafe.Add(c, uint32(b))) = 8419067
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5616(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var k, v, l, c, w, g, n, x, o, h, p, y, O, P, z, Q int32
	var d, A, B, R, S, T, C, q, D, U, V, E, e, F, i, r int32
	var G, s, j, t, H, W, X, I, Y, f, J, K, Z, aa, ab, L int32
	var u, N, ac, ad int32
	var ae, af int64
	k = l1 + 64
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+80)))
	l = 16 - v
	if l == 0 {
	} else {
		base.MemoryFill(m, k+v, l, l)
	}
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 16 {
			q = l1 + c
			D = int32(*(*uint8)(unsafe.Add(b, uint32(k+c))))
			*(*uint8)(unsafe.Add(b, uint32(q+16))) = uint8(D)
			U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
			V = D ^ U
			*(*uint8)(unsafe.Add(b, uint32(q+32))) = uint8(V)
			c = c + 1
			continue
		}
		break
		break
	}
	w = 0
	n = w
	o = w
	g = n
	x = o
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if 17 < uint32(g&255) {
			break
		}
		h = 0
		p = x
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h == 48 {
				break
			}
			y = l1 + h
			O = int32(*(*uint8)(unsafe.Add(b, uint32(p&255)+uint32(_consts[258]))))
			P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
			z = O ^ P
			*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(z)
			h = h + 1
			p = z
			continue
			break
		}
		n = g + 1
		o = p + g
		g = n
		x = o
		continue
		break
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	d = 0
	A = Q
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 16 {
			break
		}
		B = l1 + 48 + d
		R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
		S = int32(*(*uint8)(unsafe.Add(b, uint32(k+d))))
		T = int32(*(*uint8)(unsafe.Add(b, uint32(S^A&255)+uint32(_consts[258]))))
		C = R ^ T
		*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
		d = d + 1
		A = C
		continue
		break
	}
	E = l1 + 48
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 16 {
			u = l1 + e
			N = int32(*(*uint8)(unsafe.Add(b, uint32(E+e))))
			*(*uint8)(unsafe.Add(b, uint32(u+16))) = uint8(N)
			ac = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
			ad = N ^ ac
			*(*uint8)(unsafe.Add(b, uint32(u+32))) = uint8(ad)
			e = e + 1
			continue
		}
		break
		break
	}
	F = 0
	r = F
	s = F
	i = r
	G = s
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if 17 < uint32(i&255) {
			break
		}
		j = 0
		t = G
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if j == 48 {
				break
			}
			H = l1 + j
			W = int32(*(*uint8)(unsafe.Add(b, uint32(t&255)+uint32(_consts[258]))))
			X = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
			I = W ^ X
			*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
			j = j + 1
			t = I
			continue
			break
		}
		r = i + 1
		s = t + i
		i = r
		G = s
		continue
		break
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	f = 0
	J = Y
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f == 16 {
			break
		}
		K = l1 + 48 + f
		Z = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
		aa = int32(*(*uint8)(unsafe.Add(b, uint32(E+f))))
		ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa^J&255)+uint32(_consts[258]))))
		L = Z ^ ab
		*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(L)
		f = f + 1
		J = L
		continue
		break
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = af
	m.StepsLeft = a
	return
}
func Fn5617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8557946)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+80)))
			if uint32(g) < 16 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn5623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn5636(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, f, o, p, q, r int32
	var c, g, h, i, j, k, l, n, d, u, v, w, x int64
	s = m.G0
	e = s - 64
	m.G0 = e
	t = m.G0
	f = t - 16
	m.G0 = f
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c<<(uint(g)%64) | c&h<<(uint(i)%64) | (c&j<<(uint(k)%64) | c&l<<(uint(n)%64)) | (int64(uint64(c)>>(uint(n)%64))&l | int64(uint64(c)>>(uint(k)%64))&j | (int64(uint64(c)>>(uint(i)%64))&h | int64(uint64(c)>>(uint(g)%64))))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(f))) = d<<(uint(g)%64) | d&h<<(uint(i)%64) | (d&j<<(uint(k)%64) | d&l<<(uint(n)%64)) | (int64(uint64(d)>>(uint(n)%64))&l | int64(uint64(d)>>(uint(k)%64))&j | (int64(uint64(d)>>(uint(i)%64))&h | int64(uint64(d)>>(uint(g)%64))))
	o = 112
	p = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(p) < uint32(o) {
		q = o
	} else {
		q = 240
	}
	m.StepsLeft = b - 1
	Fn5634(m, l1, 10316720, q-p)
	a = m.M
	b = m.StepsLeft
	r = 16
	m.StepsLeft = b - 1
	Fn5634(m, l1, f, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5630(m, e, l1, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7205(m, l1, 208)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + r
	u = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = e + 64
	m.StepsLeft = b
	return
}
func Fn5637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, f, o, p, q, r, u int32
	var c, g, h, i, j, k, l, n, d, v, w, x int64
	s = m.G0
	e = s - 64
	m.G0 = e
	t = m.G0
	f = t - 16
	m.G0 = f
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c<<(uint(g)%64) | c&h<<(uint(i)%64) | (c&j<<(uint(k)%64) | c&l<<(uint(n)%64)) | (int64(uint64(c)>>(uint(n)%64))&l | int64(uint64(c)>>(uint(k)%64))&j | (int64(uint64(c)>>(uint(i)%64))&h | int64(uint64(c)>>(uint(g)%64))))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(f))) = d<<(uint(g)%64) | d&h<<(uint(i)%64) | (d&j<<(uint(k)%64) | d&l<<(uint(n)%64)) | (int64(uint64(d)>>(uint(n)%64))&l | int64(uint64(d)>>(uint(k)%64))&j | (int64(uint64(d)>>(uint(i)%64))&h | int64(uint64(d)>>(uint(g)%64))))
	o = 112
	p = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(p) < uint32(o) {
		q = o
	} else {
		q = 240
	}
	m.StepsLeft = b - 1
	Fn5634(m, l1, 10316720, q-p)
	a = m.M
	b = m.StepsLeft
	r = 16
	m.StepsLeft = b - 1
	Fn5634(m, l1, f, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5630(m, e, l1, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7205(m, l1, 208)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + r
	u = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = e + 64
	m.StepsLeft = b
	return
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	b = 1
	if l2+l1 != 1600 {
		a = b
	} else {
		if 1599 < uint32(l1+-1) {
			a = b
		} else {
			if l1&7 != 0 {
				a = b
			} else {
				base.MemoryFill(m, l0, int32(0), int32(200))
				*(*int64)(unsafe.Add(c, uint32(l0)+204)) = 0
				*(*int32)(unsafe.Add(c, uint32(l0)+200)) = l1
				a = 0
			}
		}
	}
	return a
}
func Fn5659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, c int32
	if l1 != 101 {
		c = -1
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		e = Fn5826(m, l0, l2, 8534012)
		b = m.M
		a = m.StepsLeft
		if e != 0 {
			c = e
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(d)+204))
			h = *(*int32)(unsafe.Add(b, uint32(d)+200))
			if uint32(g) < uint32(int32(uint32(h)>>3)) {
				f = 0
			} else {
				f = -2000
			}
			c = f
		}
	}
	m.StepsLeft = a
	return c
}
func Fn5678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4336155066020087143
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -8526495038839145832
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 8526495042105434608
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn5692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	return
}
func Fn5693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(b)
	return
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	c := m.M
	var a int32
	var d, e int64
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == l1 {
			break
		}
		d = *(*int64)(unsafe.Add(c, uint32(l2+a&-8)))
		e = int64(uint64(d) >> (uint(base.I64_extend_i32_u(a<<3)) % 64))
		*(*uint8)(unsafe.Add(c, uint32(l0+a))) = uint8(e)
		a = a + 1
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8466393)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+96))
			if uint32(g) < 64 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8553866)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+72)))
			if uint32(g) < 32 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8553866)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(f)+72)))
			if uint32(g) < 32 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, e, f, g int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		g = *(*int32)(unsafe.Add(b, uint32((int32(uint32(e)>>24)^f)<<2)+uint32(_consts[259])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = g ^ e<<8
		c = c + 1
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, f, e, g int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = *(*int32)(unsafe.Add(b, uint32((f^e)&255<<2)+uint32(_consts[260])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = g ^ int32(uint32(e)>>8)
		c = c + 1
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var c, d, f, e, g int32
	c = l1
	d = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = *(*int32)(unsafe.Add(b, uint32((f^e)&255<<2)+uint32(_consts[261])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = g ^ int32(uint32(e)>>8)
		c = c + 1
		d = d + -1
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var f, b, d, i, c, e, j, g int32
	f = l0 + l1
	if l3 == 0 {
		c = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(c) {
				g = e
				break
			}
			j = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
			c = c + 1
			e = e*16777619 ^ j
			continue
			break
		}
	} else {
		b = l0
		d = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(b) {
				g = d
				break
			}
			i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			b = b + 1
			d = (d ^ i) * 16777619
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	e := m.M
	var g, b, c, d, h, f int32
	g = *(*int32)(unsafe.Add(e, uint32(l0)))
	b = l1
	c = l2
	d = g
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 0 {
			break
		}
		h = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
		f = (d + h) * 1025
		b = b + 1
		c = c + -1
		d = int32(uint32(f)>>6) ^ f
		continue
		break
	}
	*(*int32)(unsafe.Add(e, uint32(l0))) = d
	m.StepsLeft = a
	return
}
func Fn5746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = c & 3
	if d == 0 {
		f = b
	} else {
		e = int32(uint32(c) >> (uint(32-d<<3) % 32))
		f = (int32(uint32(e*-862048943)>>17)|e*380141568)*461845907 ^ b
	}
	g = f ^ l
	h = 16
	i = (int32(uint32(g)>>(uint(h)%32)) ^ g) * -2048144789
	j = (int32(uint32(i)>>13) ^ i) * -1028477387
	k = int32(uint32(j)>>(uint(h)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	return
}
func Fn5757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 + 1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1 + -2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + 606290984
	return
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8464137)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+40))
			if uint32(g) < 16 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5763(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l1 + 7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l1 + -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1 + 6983438078262162902
	b = 40
	base.MemoryFill(m, l0+b, int32(0), b)
	return
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, b int32
	if l1 != 2 {
		b = -1
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		m.StepsLeft = a - 1
		d = Fn5826(m, l0, l2, 8446381)
		c = m.M
		a = m.StepsLeft
		if d != 0 {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(f)+72))
			if uint32(g) < 32 {
				e = 0
			} else {
				e = -2000
			}
			b = e
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5781(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	var e, f int64
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == 192 {
			break
		}
		d = l0 + a
		e = *(*int64)(unsafe.Add(c, uint32(a)+uint32(_consts[262])))
		*(*int64)(unsafe.Add(c, uint32(d+8))) = e - l1
		f = *(*int64)(unsafe.Add(c, uint32(a)+uint32(_consts[263])))
		*(*int64)(unsafe.Add(c, uint32(d))) = f + l1
		a = a + 16
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5791(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	var f, e int64
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == 64 {
			break
		}
		d = l0 + a
		f = *(*int64)(unsafe.Add(c, uint32(l1+a)))
		e = *(*int64)(unsafe.Add(c, uint32(d)))
		*(*int64)(unsafe.Add(c, uint32(d))) = (f ^ int64(uint64(e)>>47) ^ e) * 2654435761
		a = a + 8
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5795(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2912
	e = 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5801(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2912
	e = 160
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5803(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2912
	e = 192
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5805(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2912
	e = 224
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5807(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2912
	e = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5809(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2913
	e = 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5811(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2913
	e = 160
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5812(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2913
	e = 192
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5813(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2913
	e = 224
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5814(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2913
	e = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5815(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2914
	e = 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5817(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2914
	e = 160
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2914
	e = 192
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5819(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2914
	e = 224
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5820(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, d, e, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b == 32 {
			break
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
		*(*int32)(unsafe.Add(a, uint32(l0+b))) = d
		b = b + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2914
	e = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	f = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(f)
	m.StepsLeft = c
	return
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, g, h, f, i, j int32
	c = l0
	d = l1
	e = l2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 0 {
			break
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[265]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
		f = 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[265]))))
		*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(j)
		c = c + 2
		d = d + f
		e = e + -1
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32))(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5854(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, f, i, g, j, k int32
	d = l0 + -12
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
b:
	c = l0 + -4
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	g = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if g == 0 {
		goto d
	}
	base.MemoryFill(m, f, int32(0), g)
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn5857(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, k, l, F, n, G, H, o, p, q, i int32
	var I, c, d, r, J, j, s, t, K, u, L, v, w, f, x, g int32
	var y, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == k {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n)))
	o = H
d:
	p = e + 48
	q = l << 4
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	c = i
	d = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+r)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = t
	*(*int32)(unsafe.Add(a, uint32(d+r))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if t&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
g:
	u = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = L
	v = 16
	w = c + v
	if w != i+q {
		c = w
		d = d + v
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 11255300
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	o = l0 + 28
	goto d
e:
	f = i
	x = q
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	y = 16
	z = x + -16
	if z != 0 {
		f = f + y
		x = z
		g = g + y
		goto h
	}
	goto a
	goto a
}
func Fn5870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l1 + c ^ -1 + d
	if b == 0 {
	} else {
		if b == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			base.MemoryCopy(m, e, c, b)
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + b
	}
	return
}
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b int32
	var c, d, e, f int64
	b = 0
	base.MemoryFill(m, l0, b, int32(120))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	c = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = f
	return
}
func Fn5890(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8507718
	*(*int32)(unsafe.Add(c, uint32(b))) = 8401054
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn5938(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	if l0 != 0 {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
		if e&4 != 0 {
			m.StepsLeft = a - 1
			d = Fn5399(m)
			b = m.M
			a = m.StepsLeft
			f = m.ExcPending
			if f != 0 {
				m.StepsLeft = a
				return 0
			}
			base.MemoryCopy(m, d, l0, int32(152))
			c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
			if g&64 != 0 {
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(c)))
				*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
			}
			*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
			m.StepsLeft = a
			return d
		}
		m.StepsLeft = a
		return l0
	}
	m.StepsLeft = a
	return 0
}
func Fn5945(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n int32
	_ = j
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f+-32)))
	c = *(*int32)(unsafe.Add(b, uint32(g)+48))
	if c != 0 {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[266]))
	m.StepsLeft = a - 1
	j = Fn3385(m, i, 8438707, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
}
func Fn5954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, a int32
	var f int64
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[267]))
	if l0 != d {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		if e != 8 {
			a = c
		} else {
			f = *(*int64)(unsafe.Add(b, uint32(l1)+16))
			a = base.B2i32(f == 7308057374787985247)
		}
	}
	return a
}
func Fn5989(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e int32
	var f int64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 0
	f = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = f
	m.StepsLeft = b - 1
	Fn5988(m, l0, a)
	c = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn6022(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 15
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8515810, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6115(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, w, p, c, q, x, y, g, h, z, r, i, s, e, f int32
	var A, t, B, C, u, j, v, k, l, D, n int32
	_ = x
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l1 == o {
		n = d
		goto a
	}
	if d == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&4 != 0 {
		n = d
		goto a
	}
e:
	p = o + 84
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		g = q
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = y
f:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(z|g)<<2)))
	if r == -1 {
		goto c
	}
	i = h + r
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto d
	}
	e = i
	f = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != g {
		goto b
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != B {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn7207(m, f+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		k = e
		goto d
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto c
	}
	j = h + u
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		e = j
		f = v
		goto g
	}
	k = j
d:
	l = k
h:
	if l != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return n
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D
	goto a
c:
	l = 0
	goto h
}
func Fn6148(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 15
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8515810, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6204(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(b, uint32(f+-32)))
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, i, E, l, n, F, o, G, H, p, q, r, j int32
	var I, d, e, s, J, k, t, u, K, v, L, w, x, f, y, g int32
	var z, A int32
	var h, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = c + 32
	m.StepsLeft = b - 1
	Fn3215(m, i, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
d:
	q = c + 64
	r = n << 4
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	d = j
	e = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if u&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
g:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != j+r {
		d = x
		e = e + w
		goto f
	}
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
c:
	p = l0 + 28
	goto d
e:
	f = j
	y = r
	g = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	z = 16
	A = y + -16
	if A != 0 {
		f = f + z
		y = A
		g = g + z
		goto h
	}
	goto a
	goto a
}
func Fn6226(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8507718
	*(*int32)(unsafe.Add(c, uint32(b))) = 8452967
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	if e == 0 {
		goto a
	}
	f = 0
	g = e
	c = f
	d = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(d) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	i = *(*int32)(unsafe.Add(b, uint32(h+c)))
	m.StepsLeft = a - 1
	Fn6227(m, l0, i, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	g = k
	c = c + 4
	d = d + 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	c = 0
	d = 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if !(uint32(c) < uint32(f)) {
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	e = g + d
	h = *(*int32)(unsafe.Add(b, uint32(e+-4)))
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	j = Fn4835(m, h, i, 6)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6227(m, l0, j, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = c + 1
		d = d + 8
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn6230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g int32
	m.StepsLeft = a - 1
	Fn6227(m, l1, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6228(m, l1, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6230(m, c, l1, 1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		d = c
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, e, l int32
	_ = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	c = Fn4905(m, d+16, f, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5226(m, l3, c, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6238(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if e != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6245(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, d, f, g, e int32
	b = l0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(c, uint32(b)+24))
		if d&33554432 == 0 {
			break
		}
		f = *(*int32)(unsafe.Add(c, uint32(b)))
		b = f + -64
		continue
		break
	}
	if d&16777216 != 0 {
		e = 1
	} else {
		g = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
		e = base.B2i32(g == 8)
	}
	m.StepsLeft = a
	return e
}
func Fn6247(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8389030, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6244(m, l0+16, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6248(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8389030, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6249(m, 0, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6252(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn6236(m, e+-64)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5221(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = h
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6261(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(c+-8)))
	m.StepsLeft = a - 1
	g = Fn6262(m, f, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6279(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, j, n, o, k, d, p, e, h, q, r, f, i, s, t int32
	var g, u, v int32
	_ = u
	m.StepsLeft = a - 1
	c = Fn6236(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != -1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6250(m, c, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, _consts[240]))
	k = 4
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p&k == 0 {
		goto d
	}
	e = 0
	h = 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+h))))
	if r == 0 {
		goto f
	}
	g = e
a:
	*(*int32)(unsafe.Add(b, uint32(o+j*12+k))) = g
	m.StepsLeft = a - 1
	u = Fn6251(m, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	f = 0
	i = 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == f {
		g = d
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+16))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s+i))))
	if t == 0 {
		goto h
	}
	g = f
	goto a
f:
	e = e + 1
	h = h + 16
	goto e
h:
	f = f + 1
	i = i + 24
	goto g
}
func Fn6283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, v, q, r, w, x, s, y, j, d, k, z, t, g int32
	var l, A, B, h, n, C, D, i, E, u, f, F, G, H, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o + -64
	m.StepsLeft = b - 1
	c = Fn6236(m, p)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	q = o + -44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != -1 {
		s = r
		goto d
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, p)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	s = x
d:
	y = *(*int32)(unsafe.Add(a, _consts[240]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(y+s*12+4)))
	if uint32(d) < uint32(j) {
		goto e
	}
	k = d
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = z & 4
	if t == 0 {
		goto g
	}
	g = d
	l = d<<4 | 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == g {
		e = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l))))
	if B != 0 {
		i = g
		goto c
	}
	g = g + 1
	l = l + 16
	goto h
b:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b
	return
e:
	k = j
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto i
c:
	if uint32(i) < uint32(j) {
		goto j
	}
	e = 1
	goto a
g:
	h = d
	n = d*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == h {
		e = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
	if D != 0 {
		i = h
		goto c
	}
	h = h + 1
	n = n + 24
	goto k
j:
	if t == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
m:
	e = 4
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = E + i*24
	f = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 == 0 {
		goto o
	}
	e = 6
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	e = 262
	goto a
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	m.StepsLeft = a - 1
	c = Fn5396(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = g + 1
		*(*uint8)(unsafe.Add(b, uint32(c)+72)) = uint8(base.B2i32(l2 != 0))
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10391488
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6308(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, v, q, r, w, x, s, y, j, d, k, z, t, g int32
	var l, A, B, h, n, C, D, i, E, u, f, F, G, H, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = o + -64
	m.StepsLeft = b - 1
	c = Fn6236(m, p)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	q = o + -44
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != -1 {
		s = r
		goto d
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, p)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	s = x
d:
	y = *(*int32)(unsafe.Add(a, _consts[240]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(y+s*12+4)))
	if uint32(d) < uint32(j) {
		goto e
	}
	k = d
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = z & 4
	if t == 0 {
		goto g
	}
	g = d
	l = d<<4 | 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == g {
		e = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l))))
	if B != 0 {
		i = g
		goto c
	}
	g = g + 1
	l = l + 16
	goto h
b:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b
	return
e:
	k = j
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto i
c:
	if uint32(i) < uint32(j) {
		goto j
	}
	e = 1
	goto a
g:
	h = d
	n = d*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == h {
		e = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
	if D != 0 {
		i = h
		goto c
	}
	h = h + 1
	n = n + 24
	goto k
j:
	if t == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
m:
	e = 4
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = E + i*24
	f = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 == 0 {
		goto o
	}
	e = 6
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto m
o:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	e = 262
	goto a
}
func Fn6335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(b, uint32(f+-72)))
		if c != -1 {
			*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
			*(*int32)(unsafe.Add(b, uint32(l1))) = c
			m.StepsLeft = a
			return
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6338(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i + -88
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	e = Fn6339(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if n&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn6343(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, j, e, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i + -88
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8507004, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+80))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
e:
	f = 6
	goto f
}
func Fn6352(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = c + -120
	m.StepsLeft = a - 1
	Fn6353(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6354(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6353(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, e, h int32
	m.StepsLeft = a - 1
	Fn6355(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == d {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+64))
	e = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6356(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+-80))))
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = c + -120
	m.StepsLeft = a - 1
	Fn6360(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6354(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6360(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, e, h, c, i, j, k, l int32
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6355(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = g
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l + 1
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		c = d
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494586, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6361(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if i != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = d + -120
	m.StepsLeft = a - 1
	Fn6353(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6362(m, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6363(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if i != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	f = d + -120
	m.StepsLeft = a - 1
	Fn6360(m, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6362(m, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6374(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c+-24)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6376(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6378(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c+-36)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = c + -120
	m.StepsLeft = a - 1
	Fn6353(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	m.StepsLeft = a - 1
	Fn6385(m, e, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6389(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c+-56)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6393(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	if j&65536 != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6394(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6392(m, c+-120)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6402(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+-24))))
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6414(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c+-96)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+64))
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6428(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if h != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+-80))))
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6430(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if g != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6283(m, c+-40, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, k, h, E, l, n, F, o, G, H, p, q, r int32
	var i, I, c, d, s, J, j, t, u, K, v, L, w, x, f, y int32
	var g, z, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5415(m, (B-int32(uint32(C^-1)>>30)&1)<<4+168)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 120
	base.MemoryFill(m, e, int32(0), k)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
	h = e + k
	m.StepsLeft = b - 1
	Fn3215(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == l {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
d:
	q = e + 152
	r = n << 4
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 1 {
		goto e
	}
	c = i
	d = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
g:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+r {
		c = x
		d = d + w
		goto f
	}
a:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
c:
	p = l0 + 28
	goto d
e:
	f = i
	y = r
	g = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	z = 16
	A = y + -16
	if A != 0 {
		f = f + z
		y = A
		g = g + z
		goto h
	}
	goto a
	goto a
}
func Fn6455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(c+-88)))
	g = *(*int32)(unsafe.Add(a, uint32(c+-84)))
	d = *(*int32)(unsafe.Add(a, uint32(f+g*40)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn6464(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[268])))
	if g != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6465(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[268])))
	if g != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
}
func Fn6469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[268])))
	if h != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[270]))))
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6470(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn6458(m, g+-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto d
	}
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a
	return
d:
	d = 6
	goto e
}
func Fn6485(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, e, l, f, n, o, p, q, d, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[268])))
	if k != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8499515, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
d:
	f = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[270]))))
	if n != 46 {
		d = f
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[271]))))
	if o != 0 {
		goto e
	}
	g = 1
f:
	if g != 0 {
		goto g
	}
	h = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	g = d
	goto f
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[271]))))
	if p != 46 {
		d = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[272]))))
	d = base.B2i32(q == 0)
	goto a
g:
	h = 3
	goto h
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, n, d, i, f, o, j, p, q, r, e, g, h, s int32
	var t, u int32
	m.StepsLeft = a - 1
	k = Fn6535(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if n&4 == 0 {
		h = c
		goto c
	}
	if c != 0 {
		h = c
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if i != 0 {
		goto f
	}
	g = 1
d:
	if g != 0 {
		goto g
	}
	h = 0
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6527(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn6535(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto e
f:
	f = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	j = 9
	if o&j != j {
		e = f
		goto b
	}
	switch i + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		e = f
	}
b:
	g = e
	goto d
i:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if q != 13 {
		e = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	e = base.B2i32(r == 10)
	goto b
h:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	g = base.B2i32(p == 10)
	goto d
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[268])))
	if c != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn2932(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 3
	goto e
}
func Fn6533(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, d, b, g, h, i, j int32
	_ = i
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(b))) = g + d
	h = *(*int32)(unsafe.Add(c, _consts[273]))
	m.StepsLeft = a - 1
	i = Fn3405(m, h, e, 8433105, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, g, f, h, i, j, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		return 1
	}
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 9
	if g&f != f {
		c = d
		goto a
	}
	switch e + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i != 13 {
		c = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	c = base.B2i32(j == 10)
	goto a
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	return base.B2i32(h == 10)
}
func Fn6539(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(b))) = f + -4144
	m.StepsLeft = a - 1
	g = Fn3462(m, e, 8466404, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	if l0 != 0 {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+116)))
	if d != 1 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn6840(m, c, 8192, 8563376, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[27]))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a
	return -500
c:
	m.StepsLeft = a - 1
	h = Fn2898(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return h
a:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn6553(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[268])))
	if c != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn2925(m, c, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
d:
	e = 2
	goto e
}
func Fn6557(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[268])))
	if c != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = Fn2947(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
}
func Fn6561(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[268])))
	if c != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8499515, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2891(m, c, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i int32
	if l2 == 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn6572(m, g+-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10398976
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[268])))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[274])))
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8480991, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	h = Fn3158(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn6588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, A, B, i, j, C, q, k, r, d, e, D, s, E, F int32
	var t, l, u, n, o, f, G, H, I, v, J, w, K, x, y, g int32
	var L, N, h, z, O int32
	_ = A
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		i = p
		goto h
	}
	m.StepsLeft = b - 1
	A = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(j+(C|i)<<2)))
	if q == -1 {
		goto b
	}
	k = j + q
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r == c {
		n = k
		goto c
	}
	d = k
	e = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != i {
		goto a
	}
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != E {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn7207(m, e+16, c+16, s)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		n = d
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == -1 {
		goto b
	}
	l = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != c {
		d = l
		e = u
		goto i
	}
	n = l
c:
	o = n
j:
	if o != 0 {
		z = o
		goto d
	}
k:
	m.StepsLeft = b
	return 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b
	return O
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G&4 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(H) <= uint32(f) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = I + f<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if J != 0 {
		h = v
		goto f
	}
e:
	h = 0
f:
	if h == 0 {
		goto k
	}
	z = h
	goto d
b:
	o = 0
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = w + (K|f)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto e
	}
	g = w + y
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != f {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if N == 0 {
		h = g
		goto f
	}
n:
	x = g + 12
	goto m
}
func Fn6589(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(b)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)))
	d = f + -1
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6607(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, i, c, s, d, e, j, z, t, g, k, A, B, h, l int32
	var C, D, f, n, o, u, E, F, p, q, v, G, H, r, w, I int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i + -64
	s = i + -16
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(e) < uint32(d) {
		goto h
	}
	j = e
i:
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = z & 4
	if t == 0 {
		goto j
	}
	g = e
	k = e<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == g {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+k))))
	if B != 0 {
		f = g
		goto b
	}
	g = g + 1
	k = k + 16
	goto k
g:
	m.StepsLeft = a
	return
c:
	w = i + -20
	I = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(w))) = I + 1
	m.StepsLeft = a
	return
h:
	j = d
	goto i
a:
	goto c
b:
	if uint32(d) <= uint32(f) {
		goto a
	}
	if t == 0 {
		goto l
	}
	n = f
	o = f<<4 + 24
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d+-1 == n {
		goto d
	}
	u = n + 1
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+o))))
	if F == 0 {
		n = u
		o = o + 16
		goto m
	}
	r = u
e:
	*(*int32)(unsafe.Add(b, uint32(s))) = r
	goto c
j:
	h = e
	l = e*24 + 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+l))))
	if D != 0 {
		f = h
		goto b
	}
	h = h + 1
	l = l + 24
	goto n
d:
	r = d
	goto e
l:
	p = f
	q = f*24 + 32
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d+-1 == p {
		goto d
	}
	v = p + 1
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G+q))))
	if H == 0 {
		p = v
		q = q + 24
		goto o
	}
	r = v
	goto e
}
func Fn6616(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(b))) = f + -12
	m.StepsLeft = a - 1
	g = Fn3462(m, e, 8466404, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6632(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if c != 8 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-12))))
	if d&4 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3150(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	h = Fn5250(m, l0+-64, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	_ = g
	if l1 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if c != 8 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-12))))
	if d&2 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn3145(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn6586(m, l0+-64, f, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn6644(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e+-40)))
	m.StepsLeft = a - 1
	Fn6645(m, f, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 0 {
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[273]))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, 8482339, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6646(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e+-40)))
	m.StepsLeft = a - 1
	Fn6647(m, f, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 0 {
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[273]))
	m.StepsLeft = a - 1
	k = Fn3385(m, j, 8482299, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6651(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	_ = i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = Fn6652(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k != 0 {
		goto d
	}
	d = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	goto c
a:
	m.StepsLeft = a
	return
d:
	d = 2
	goto e
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var d, e, f, g, b, c int32
	d = 0
	if l2 != 0 {
		e = d
	} else {
		e = 4
	}
	if l2 != 0 {
		f = 4
	} else {
		f = 0
	}
	g = l0 + f
	b = d
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(h, uint32(g)))
		if c == 0 {
			break
		}
		if l1 <= b {
			break
		}
		g = c + e
		b = b + 1
		continue
		break
	}
	m.StepsLeft = a
	return c
}
func Fn6661(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	g = *(*int32)(unsafe.Add(b, uint32(c+-28)))
	m.StepsLeft = a - 1
	Fn6662(m, c+-36, c+-32, f, g^2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6663(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	g = *(*int32)(unsafe.Add(b, uint32(c+-28)))
	m.StepsLeft = a - 1
	Fn6662(m, c+-36, c+-32, f, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6665(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	g = *(*int32)(unsafe.Add(b, uint32(c+-28)))
	m.StepsLeft = a - 1
	Fn6666(m, c+-36, c+-32, f, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6682(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = e + -1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn5095(m, l0+48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6690(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l1 == c {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5419(m, l1, 16, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = e
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn6691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	f := m.M
	var d, e, g, b, c int32
	d = 4
	e = l1 << (uint(d) % 32)
	g = *(*int32)(unsafe.Add(f, uint32(l0)+4))
	b = l2<<(uint(d)%32) - e
	c = g + e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 0 {
			break
		}
		*(*int32)(unsafe.Add(f, uint32(c)+8)) = 1
		b = b + -16
		c = c + 16
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn6700(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	d = f << 4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	e = d + -16
	m.StepsLeft = a - 1
	Fn5095(m, e+c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	d = e
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn6708(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn3462(m, e, 8389030, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn6709(m, h+-16, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 == 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8494068, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn5396(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
		*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10405392
		*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, h, f, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, _consts[275]))
	if c == d {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+244))
	e = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if h == d {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4818(m, e, l0, c, f, 1, l1, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6709(m, l0+-16, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+-12)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	d = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a - 1
	h = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
	m.StepsLeft = a
	return 0
}
func Fn6726(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, d, i, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	g = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	*(*int32)(unsafe.Add(c, uint32(b))) = g
	h = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6705(m, h+-16, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if d != 0 {
		e = d
	} else {
		e = 11252440
	}
	m.StepsLeft = a
	return e
}
func Fn6733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, c, f, h, i, j, k, d int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if e&1 == 0 {
		goto b
	}
	f = 8557720
c:
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[273]))
	m.StepsLeft = a - 1
	j = Fn3385(m, i, f, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	d = -1
a:
	m.StepsLeft = a
	return d
b:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if e&2 == 0 {
		d = c
		goto a
	}
	f = 8557813
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn6761(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(c+-12)))
	m.StepsLeft = a - 1
	Fn6743(m, l1, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, _consts[276]))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = Fn6763(m, e, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	e = *(*int32)(unsafe.Add(b, _consts[277]))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = Fn6763(m, e, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6781(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if d == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	}
	return
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5391(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	e = Fn5424(m, 64, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = 64
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = l3
		*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6791(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, i, j, h, k, e, l, n, o, p, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	g = f + -16
	m.StepsLeft = a - 1
	i = Fn6733(m, g, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	k = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if k == 0 {
		c = d
		goto a
	}
	e = l0 + 80
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if l != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	o = *(*int32)(unsafe.Add(b, uint32(f+-12)))
	m.StepsLeft = a - 1
	Fn6743(m, e, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn6809(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	f = Fn5314(m, 32, 8555156, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn6818(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn751(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8507718
	*(*int32)(unsafe.Add(c, uint32(b))) = 8401204
	m.StepsLeft = a - 1
	Fn754(m, 2, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6825(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, g, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+40)))
	if d == 0 {
		g = 0
		m.StepsLeft = a - 1
		Fn5351(m, g, 8453588, g)
		b = m.M
		a = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return 0
	}
	e = c + 32
	if d != 10 {
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(e)))
		f = h + 8
	}
	m.StepsLeft = a
	return f
}
func Fn6826(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, i, g, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+56)))
	if d == 0 {
		g = 0
		m.StepsLeft = a - 1
		Fn5351(m, g, 8453286, g)
		b = m.M
		a = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return 0
	}
	e = c + 48
	if d != 10 {
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(e)))
		f = h + 8
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a
	return i
}
func Fn6827(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn6825(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	d = i + -392
	if 5 < uint32(d) {
		e = 2
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[278])))
	e = j
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6829(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn6826(m, l0+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	goto b
}
func Fn6835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn5311(m, b+8, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn2725(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn5311(m, b+8, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn2725(m, g, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn6838(m, l0, 8581403, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l4
	m.StepsLeft = a - 1
	Fn6838(m, l0, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6848(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, b, g, h, i, j, c int32
	e = 0
	f = m.G0
	b = f - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if g != 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2937(m, l0, b)
	d = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(d, uint32(b)+48))
	c = j
a:
	m.G0 = b + 144
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn6854(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8555299
	*(*int32)(unsafe.Add(b, uint32(c))) = 8455532
	m.StepsLeft = a - 1
	Fn754(m, 2, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn682(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c, e, f int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(b) < uint32(l0+l1<<2)) {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(d, uint32(b)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn3512(m, c)
	d = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	b = b + 4
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var x, y, g, e, Q, j, z, A, k, R, l, B, C, n, S, o int32
	var D, E, p, T, F, f, b, c, U, q, t, V, G, H, I, u int32
	var v, r, h, i, s, J, W, K, L, X, N, Y, O, P, w int32
	x = 0
	y = -1
	g = l1 + 16
	e = *(*int32)(unsafe.Add(d, uint32(l1)+12))
	if g&3 == x {
		goto d
	}
	if e == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(g))))
	if Q != 0 {
		goto g
	}
	h = g
	i = e
b:
	s = h
	J = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(d, uint32(s))))
	if W != 0 {
		goto i
	}
	L = s
j:
	if L != 0 {
		w = y
		goto e
	}
	m.StepsLeft = a - 1
	X = Fn7216(m, g, 8581307)
	d = m.M
	a = m.StepsLeft
	N = g + X
	Y = int32(*(*uint8)(unsafe.Add(d, uint32(N))))
	if Y != 0 {
		goto k
	}
	O = 0
l:
	if O != 0 {
		w = y
		goto e
	}
	if l1 != 0 {
		goto m
	}
	P = 0
n:
	*(*int32)(unsafe.Add(d, uint32(l3+l2))) = P
	w = 0
e:
	m.StepsLeft = a
	return w
c:
	L = 0
	goto j
a:
	if f == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if U == 0 {
		v = b
		r = c
		goto f
	}
	if uint32(c) < 4 {
		v = b
		r = c
		goto f
	}
	q = b
	t = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(d, uint32(q)))
	G = V ^ 0
	H = -2139062144
	if (16843008-G|G)&H != H {
		h = q
		i = t
		goto b
	}
	I = q + 4
	u = t + -4
	if 3 < uint32(u) {
		q = I
		t = u
		goto o
	}
	v = I
	r = u
f:
	if r == 0 {
		goto c
	}
	h = v
	i = r
	goto b
d:
	f = base.B2i32(e != x)
	b = g
	c = e
	goto a
g:
	j = e + -1
	z = 0
	A = base.B2i32(j != z)
	k = l1 + 17
	if k&3 == z {
		f = A
		b = k
		c = j
		goto a
	}
	if j == 0 {
		f = A
		b = k
		c = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if R == 0 {
		h = k
		i = j
		goto b
	}
	l = e + -2
	B = 0
	C = base.B2i32(l != B)
	n = l1 + 18
	if n&3 == B {
		f = C
		b = n
		c = l
		goto a
	}
	if l == 0 {
		f = C
		b = n
		c = l
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if S == 0 {
		h = n
		i = l
		goto b
	}
	o = e + -3
	D = 0
	E = base.B2i32(o != D)
	p = l1 + 19
	if p&3 == D {
		f = E
		b = p
		c = o
		goto a
	}
	if o == 0 {
		f = E
		b = p
		c = o
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if T == 0 {
		h = p
		i = o
		goto b
	}
	F = e + -4
	f = base.B2i32(F != 0)
	b = l1 + 20
	c = F
	goto a
i:
	K = J + -1
	if K != 0 {
		s = s + 1
		J = K
		goto h
	}
	goto c
k:
	O = N
	goto l
m:
	P = l1 + 16
	goto n
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, e, g, o, p, L, q, r, s, t, h, u, v, w, x, N int32
	var y, i, z, O, d, f, j, A, B, P, C, D, E, F, k, G int32
	var H, I, J, Q, K, l, n, R int32
	if l5 != 1 {
		goto f
	}
	c = l1 + 16
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = c + 1
	g = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	o = g & 255
	if o == 32 {
		c = e
		goto a
	}
	if 4294967290 < uint32(g+-14) {
		c = e
		goto a
	}
	switch o + -43 {
	case 0:
		p = 1
		goto b
	default:
	case 2:
		goto g
	}
	q = c + 0
	r = g
	s = 1
h:
	t = r + -48
	if 9 < uint32(t) {
		i = 0
		goto i
	}
	h = q + 1
	u = t
	v = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 10
	x = v*w - u
	N = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	y = N + -48
	if uint32(y) < uint32(w) {
		h = h + 1
		u = y
		v = x
		goto j
	}
	i = x
i:
	if s != 0 {
		goto k
	}
	z = i
l:
	*(*int32)(unsafe.Add(b, _consts[212])) = z
c:
	m.StepsLeft = a
	return 0
f:
	O = 0
	*(*uint8)(unsafe.Add(b, _consts[204])) = uint8(O)
	d = l1 + 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d + 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	A = j & 255
	if A == 32 {
		d = f
		goto d
	}
	if 4294967290 < uint32(j+-14) {
		d = f
		goto d
	}
	switch A + -43 {
	case 0:
		B = 1
		goto e
	default:
	case 2:
		goto m
	}
	C = d + 0
	D = j
	E = 1
n:
	F = D + -48
	if 9 < uint32(F) {
		l = 0
		goto o
	}
	k = C + 1
	G = F
	H = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 10
	J = H*I - G
	Q = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	K = Q + -48
	if uint32(K) < uint32(I) {
		k = k + 1
		G = K
		H = J
		goto p
	}
	l = J
o:
	if E != 0 {
		goto q
	}
	n = l
r:
	*(*int32)(unsafe.Add(b, _consts[212])) = n
	if l5 == 8 {
		goto c
	}
	R = 0
	*(*uint8)(unsafe.Add(b, _consts[204])) = uint8(R)
	*(*int32)(unsafe.Add(b, _consts[212])) = n
	goto c
b:
	L = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	q = e
	r = L
	s = p
	goto h
g:
	p = 0
	goto b
k:
	z = 0 - i
	goto l
e:
	P = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	C = f
	D = P
	E = B
	goto n
m:
	B = 0
	goto e
q:
	n = 0 - l
	goto r
}
func Fn6888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, c, b, f, g, d, i, j int32
	h = *(*int32)(unsafe.Add(e, _consts[279]))
	c = l0
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto c
	}
	f = 16384
	if uint32(b) < uint32(f) {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	d = Fn7176(m, c, 1, g, h)
	e = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6865(m)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	c = c + d
	b = b - d
	goto b
c:
	m.StepsLeft = a
	return l1
d:
	g = b
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn6893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	e = *(*int32)(unsafe.Add(c, _consts[251]))
	m.StepsLeft = a - 1
	f = Fn7168(m, e, 8572855, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6899(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, b, E, f, F, g, G, n, h, H, i, d, o, p, q, r int32
	var j, s, t, u, k, v, w, I, e, x, y, z, A, B, C, D int32
	var J, K int32
	if uint32(l0+-65) < 4294967232 {
		A = 10412768
		goto c
	}
	l = l0
	b = 10412768
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if E != 0 {
		goto e
	}
	x = b - b
f:
	y = b + x + 1
	z = l + -1
	if z != 0 {
		l = z
		b = y
		goto d
	}
	A = y
c:
	B = *(*int32)(unsafe.Add(c, _consts[280]))
	if B != 0 {
		D = B
		goto g
	}
	C = 28034768
	*(*int32)(unsafe.Add(c, _consts[280])) = C
	D = C
g:
	J = *(*int32)(unsafe.Add(c, uint32(D)+20))
	m.StepsLeft = a - 1
	K = Fn7094(m, A, J)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return K
b:
	x = e - b
	goto f
a:
	o = d + -5
	p = d + -4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(c, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto h
	}
	u = r
	k = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	I = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if I != 0 {
		u = w
		k = k + v
		goto i
	}
	e = w
	goto b
e:
	f = b + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if F == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if G == 0 {
		e = g
		goto b
	}
	n = 3
	h = b + n
	if h&n == 0 {
		d = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if H == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
	goto a
}
func Fn6914(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = g
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	e = m.G2
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	g = Fn6910(m, f, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6917(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, f, h, i, j int32
	c = 1
	if uint32(c) < uint32(l0) {
		goto c
	}
	d = c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn7236(m, d)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	g = m.G3
	f = *(*int32)(unsafe.Add(b, uint32(g)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
c:
	d = l0
	goto a
e:
	i = m.G1
	m.StepsLeft = a - 1
	Fn6915(m, i+8491769, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn6935(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h int32
	var e, i, f int64
	_ = h
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	e = 1000000000
	m.StepsLeft = a - 1
	h = Fn6949(m, d, e, b+8)
	c = m.M
	a = m.StepsLeft
	i = *(*int64)(unsafe.Add(c, uint32(b)+8))
	f = base.I64_div_u_s(i, e)
	if l0 == d {
	} else {
		*(*int64)(unsafe.Add(c, uint32(l0))) = f
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn6942(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var z, A, e, B, a, C, i, j, D, E, F, k, l, n int32
	var d, o, f, p, q, h, r, s, t, u, v, w, x, y, g int64
	z = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = base.I64_extend_i32_u(l0)
	B = m.G0
	a = B - 112
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*uint16)(unsafe.Add(b, uint32(a)+104)) = uint16(z)
	C = *(*int32)(unsafe.Add(b, _consts[281]))
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = C
	i = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 999999999 < uint32(i) {
		l = 28
	} else {
		o = *(*int64)(unsafe.Add(b, uint32(e)))
		if o < 0 {
			g = d
		} else {
			j = 0
			*(*int32)(unsafe.Add(b, uint32(a)+20)) = j
			f = 0
			m.StepsLeft = c - 1
			Fn6927(m, a, o, f, 1000000000, f, a+20)
			b = m.M
			c = m.StepsLeft
			p = -1
			q = *(*int64)(unsafe.Add(b, uint32(a)+8))
			h = f - q&1
			D = *(*int32)(unsafe.Add(b, uint32(a)+20))
			if base.B2i32(h^q != f)|base.B2i32(D != j) != 0 {
				g = p
			} else {
				if h < 0 {
					g = p
				} else {
					r = -1
					s = *(*int64)(unsafe.Add(b, uint32(a)))
					t = s + base.I64_extend_i32_u(i)
					u = 0
					v = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) + h
					w = u - v&1
					if w < u {
						x = r
					} else {
						x = t
					}
					if w^v != 0 {
						y = r
					} else {
						y = x
					}
					g = y
				}
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
		m.StepsLeft = c - 1
		E = Fn6975(m, a+64, a+24, 1, a+60)
		b = m.M
		c = m.StepsLeft
		F = int32(*(*uint16)(unsafe.Add(b, uint32(a)+32)))
		if (E|F)&65535 != 0 {
			k = 58
		} else {
			k = 0
		}
		l = k
	}
	m.G0 = a + 112
	m.G0 = e + 16
	if l != 0 {
		n = l0
	} else {
		n = 0
	}
	m.StepsLeft = c
	return n
}
func Fn6948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Environ_sizes_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn6970(m, l0, l1, l2, l3, b+12)
	c = m.M
	a = m.StepsLeft
	if d == 0 {
		g = *(*int32)(unsafe.Add(c, uint32(b)+12))
		e = g
	} else {
		*(*int32)(unsafe.Add(c, _consts[87])) = d
		e = -1
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn6989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, i, j, k, s, e, l, c, g, n, t, u, o, f, p int32
	var h int32
	var q int64
	r = m.G0
	d = r - 32
	m.G0 = d
	m.StepsLeft = a - 1
	i = Fn6952(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = i
	e = -1
a:
	m.G0 = d + 32
	if e == -1 {
		h = 0
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	c = Fn7235(m, 40)
	b = m.M
	a = m.StepsLeft
	if c == l {
		o = l
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn7235(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7238(m, c)
	b = m.M
	a = m.StepsLeft
	f = 0
d:
	if f != 0 {
		h = f
		goto b
	}
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn6950(m, e)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto g
	}
h:
	h = 0
b:
	m.StepsLeft = a
	return h
e:
	q = *(*int64)(unsafe.Add(b, uint32(d)+24))
	j = 4
	m.StepsLeft = a - 1
	k = Fn6969(m, l0, 1, l1, 2, q&-4194626, q, j, d+j)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		*(*int32)(unsafe.Add(b, _consts[87])) = k
		e = -1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	e = s
	goto a
c:
	f = o
	goto d
f:
	m.StepsLeft = a - 1
	n = Fn6960(m, e, g, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn7238(m, t)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7238(m, c)
		b = m.M
		a = m.StepsLeft
		u = 0
		*(*int32)(unsafe.Add(b, _consts[87])) = n
		f = u
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	o = c
	goto c
g:
	*(*int32)(unsafe.Add(b, _consts[87])) = p
	goto h
}
func Fn7041(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, e, J, f, K, L, g, N, d, t, O, u, P, Q, R, v int32
	var w, S, x, T, l, U, c, n, V, al, W, y, am, z, o, X int32
	var h, i, A, an, ao, p, B, Y, Z, q, aa, r, j, ab, ac, C int32
	var ad, D, ap, ae, af, ag, k, E, ah, F, ai, G, s, aj, ak, H int32
	if l0&3 == 0 {
		d = l0
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if I != 0 {
		goto k
	}
	n = l0
e:
	if n == l0 {
		goto l
	}
	V = n - l0
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0+V))))
	if al != 0 {
		goto m
	}
l:
	m.StepsLeft = a - 1
	W = Fn7212(m, l0, 61)
	b = m.M
	a = m.StepsLeft
	if W == l0 {
		goto n
	}
	y = W - l0
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0+y))))
	if am == 0 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(b, _consts[87])) = 28
	aa = -1
p:
	m.StepsLeft = a
	return aa
m:
	r = 0
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, _consts[282]))
	if j == r {
		k = r
		goto c
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(b, uint32(j)))
	if ac == ab {
		k = ab
		goto c
	}
	C = j
	ad = 0
	D = ac
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn7223(m, l0, D, V+1)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(C))) = l0
	m.StepsLeft = a - 1
	Fn7038(m, D, r)
	b = m.M
	a = m.StepsLeft
	H = 0
f:
	m.StepsLeft = a
	return H
a:
	n = c
	goto e
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	O = -2139062144
	if (16843008-t|t)&O != O {
		x = d
		goto g
	}
	u = d
	P = t
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ 1027423549
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		x = u
		goto g
	}
	v = u + 4
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	S = -2139062144
	if (16843008-w|w)&S == S {
		u = v
		P = w
		goto s
	}
	x = v
g:
	T = x + -1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		c = l
		goto a
	}
	if U != 61 {
		T = l
		goto t
	}
	c = l
	goto a
u:
	e = l0 + 1
	if e&3 != 0 {
		goto v
	}
	d = e
	goto b
k:
	if I != 61 {
		goto u
	}
	n = l0
	goto e
v:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if J == 0 {
		c = e
		goto a
	}
	if J == 61 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		d = f
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if K == 0 {
		c = f
		goto a
	}
	if K == 61 {
		c = f
		goto a
	}
	L = 3
	g = l0 + L
	if g&L == 0 {
		d = g
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if N == 0 {
		c = g
		goto a
	}
	if N == 61 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
o:
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	z = 0
	o = *(*int32)(unsafe.Add(b, _consts[282]))
	if o == z {
		q = z
		goto d
	}
	X = *(*int32)(unsafe.Add(b, uint32(o)))
	if X == 0 {
		q = z
		goto d
	}
	h = o
	i = X
	A = o
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	an = Fn7223(m, l0, i, y)
	b = m.M
	a = m.StepsLeft
	if an != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(i+y))))
	if ao != 61 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7038(m, i, 0)
	b = m.M
	a = m.StepsLeft
	p = h
x:
	B = A + 4
	Y = *(*int32)(unsafe.Add(b, uint32(B)))
	if Y != 0 {
		h = p
		i = Y
		A = B
		goto w
	}
	Z = 0
	if B == p {
		q = Z
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	q = Z
d:
	aa = q
	goto p
h:
	if A == h {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = i
y:
	p = h + 4
	goto x
c:
	E = k << 2
	ah = E + 8
	F = *(*int32)(unsafe.Add(b, _consts[283]))
	if j != F {
		goto z
	}
	m.StepsLeft = a - 1
	ai = Fn7241(m, F, ah)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		s = ai
		goto i
	}
A:
	m.StepsLeft = a - 1
	Fn7238(m, r)
	b = m.M
	a = m.StepsLeft
	H = -1
	goto f
B:
	k = ae
	goto c
r:
	ae = ad + 1
	af = C + 4
	ag = *(*int32)(unsafe.Add(b, uint32(af)))
	if ag != 0 {
		C = af
		ad = ae
		D = ag
		goto q
	}
	goto B
i:
	aj = 0
	*(*int32)(unsafe.Add(b, _consts[283])) = s
	*(*int32)(unsafe.Add(b, _consts[282])) = s
	ak = s + k<<2
	*(*int32)(unsafe.Add(b, uint32(ak))) = l0
	*(*int32)(unsafe.Add(b, uint32(ak+4))) = aj
	H = aj
	goto f
z:
	m.StepsLeft = a - 1
	G = Fn7235(m, ah)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto A
	}
	if k == 0 {
		goto j
	}
	if E == 0 {
		goto j
	}
	base.MemoryCopy(m, G, j, E)
j:
	m.StepsLeft = a - 1
	Fn7238(m, F)
	b = m.M
	a = m.StepsLeft
	s = G
	goto i
}
func Fn7043(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[280]))
	if c != 0 {
		e = c
	} else {
		d = 28034768
		*(*int32)(unsafe.Add(b, _consts[280])) = d
		e = d
	}
	if 76 < uint32(l0) {
		f = 0
	} else {
		f = l0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[284]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn7094(m, g+10414028, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn7046(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}
func Fn7058(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	}
	if l3 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	}
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	}
	if l5 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 10415750
	}
	return
}
func Fn7060(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, v, w, j, x, k, y, z, l, A, B int64
	var C, D, d, E, V, e, n, F, W, f, o, G, X, g, H, b int32
	var p, I, J, K, q, L, h, N, Y, r, O, P, Q, R, i, Z int32
	var S, T, aa, U, s, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	C = -1
	if uint64(t+-67908586878892801) < 18310926899920143615 {
		s = C
	} else {
		u = t + -951868800
		v = 86400
		w = base.I64_div_s(u, v)
		j = u - w*v
		x = 63
		k = j>>(uint(x)%64) + w
		y = 146097
		z = base.I64_div_s(k, y)
		l = k - z*y
		D = base.I32_wrap_i64(l)
		if l < 0 {
			d = D + 146097
		} else {
			d = D
		}
		E = 36524
		V = base.I32_div_u_s(d, E)
		if uint32(d+-146096) < uint32(E) {
			e = 3
		} else {
			e = V
		}
		n = e*-36524 + d
		F = 1461
		W = base.I32_div_s(n, F)
		if uint32(n+-36525) < uint32(F) {
			f = 24
		} else {
			f = W
		}
		o = f*-1461 + n
		G = 365
		X = base.I32_div_s(o, G)
		if uint32(o+-1460) < uint32(G) {
			g = 3
		} else {
			g = X
		}
		H = 31
		A = base.I64_rem_s(k+3, int64(7))
		b = g*-365 + o
		if b < H {
			h = 0
			N = b
		} else {
			p = 0
			I = H
			J = b
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				K = p + 1
				q = J - I
				L = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[285]))))
				if L <= q {
					p = K
					I = L
					J = q
					continue
				}
				break
				break
			}
			h = K
			N = q
		}
		Y = base.B2i32(9 < uint32(h))
		B = (l>>(uint(x)%64)+z)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(Y)
		if uint64(B+-2147483548) < 18446744069414584320 {
			s = C
		} else {
			r = 0
			if b < 306 {
				O = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
			} else {
				O = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = O
			P = base.I32_wrap_i64(A)
			if A < 0 {
				Q = P + 7
			} else {
				Q = P
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = Q
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N + 1
			R = base.I32_wrap_i64(j)
			if j < 0 {
				i = R + 86400
			} else {
				i = R
			}
			Z = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
			S = 60
			T = base.I32_div_u_s(i, S)
			aa = base.I32_rem_u_s(T, S)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
			if 9 < uint32(h) {
				U = -10
			} else {
				U = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = U + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - T*60
			s = 0
		}
	}
	if -1 < s {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 10415750
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
		m.StepsLeft = c
		return l1
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = 61
	m.StepsLeft = c
	return ab
}
func Fn7069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, _consts[280]))
	if c != 0 {
		e = c
	} else {
		d = 28034768
		*(*int32)(unsafe.Add(b, _consts[280])) = d
		e = d
	}
	m.StepsLeft = a - 1
	f = Fn7068(m, l0, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return f
}
func Fn7089(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, j, k, g, h, i int32
	d = *(*int32)(unsafe.Add(b, _consts[280]))
	if d != 0 {
		f = d
	} else {
		e = 28034768
		*(*int32)(unsafe.Add(b, _consts[280])) = e
		f = e
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if c != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(c)))
		k = *(*int32)(unsafe.Add(b, uint32(c)+4))
		m.StepsLeft = a - 1
		g = Fn7093(m, j, k, l0)
		b = m.M
		a = m.StepsLeft
		if g != 0 {
			h = g
		} else {
			h = l0
		}
		i = h
	} else {
		i = l0
	}
	m.StepsLeft = a
	return i
}
func Fn7130(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = int64(1) << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (d+-1)&l0 != 0 {
				a = 0
			} else {
				if d&l0 == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn7154(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, g, h, i, j, k, l, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	e = -1
	m.StepsLeft = a - 1
	g = Fn7153(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, 1)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		d = e
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
	d = l
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn6910(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn7170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = l0
	c = e & 255
	f = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if c == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d != g {
		*(*int32)(unsafe.Add(b, uint32(l1)+20)) = d + 1
		*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a - 1
	h = Fn7169(m, l1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
	m.StepsLeft = a
	return 0
}
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn7186(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn7188(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn7193(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, e, n, o, I, J, i, K, p, L, c, q, N, r int32
	var s, O, t, u, d, f, j, v, w, P, Q, g, R, x, h, S int32
	var y, z, A, B, T, C, U, D, E, k, V, l int32
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3801
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = m.G0
	e = H - 32
	m.G0 = e
	m.StepsLeft = b - 1
	n = Fn6952(m, G, e+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		i = n
		goto a
	}
	o = 59
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 2 {
		i = o
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if J&36 != 0 {
		i = o
		goto a
	}
	p = 1
e:
	m.G0 = e + 32
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
b:
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = N - q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	t = Fn7149(m, O, c, s)
	a = m.M
	b = m.StepsLeft
	u = r + l2
	if t == u {
		goto c
	}
	d = t
	f = c
	j = s
	v = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < d {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | 32
	if j == 2 {
		l = w
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = l2 - Q
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
a:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = i
	p = K
	goto e
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k + V
	l = l2
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto h
	}
	x = 0
i:
	h = f + x
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(g) < uint32(d) {
		goto j
	}
	y = 0
k:
	z = d - y
	*(*int32)(unsafe.Add(a, uint32(h))) = S + z
	if uint32(g) < uint32(d) {
		goto l
	}
	A = 4
m:
	B = f + A
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T - z
	C = v - d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = j - R
	m.StepsLeft = b - 1
	E = Fn7149(m, U, h, D)
	a = m.M
	b = m.StepsLeft
	if C != E {
		d = E
		f = h
		j = D
		v = C
		goto f
	}
	goto c
h:
	x = 8
	goto i
j:
	y = g
	goto k
l:
	A = 12
	goto m
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, a, f, g int32
	e = m.G0
	d = 112
	a = e - d
	m.G0 = a
	base.MemoryFill(m, a, int32(0), d)
	*(*int32)(unsafe.Add(c, uint32(a)+68)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = 3810
	m.StepsLeft = b - 1
	f = Fn7192(m, a, l1, l2)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 112
	m.StepsLeft = b
	return f
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, d, f, g, h, i, j, e int32
	b = 0
	if l2 == b {
		e = b
		goto a
	}
	c = l0
	d = l1
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	if g != h {
		goto c
	}
	i = 1
	j = f + -1
	if j != 0 {
		c = c + i
		d = d + i
		f = j
		goto b
	}
	e = b
a:
	m.StepsLeft = a
	return e
c:
	e = g - h
	goto a
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, h, aG, A, aH, B, aI, U, C, aJ, L, i, V, W, X, Y int32
	var N, Z, aa, ab, O, ac, ad, aK, o, ae, d, j, p, af, ag, ah int32
	var D, q, ai, aj, r, ak, al, E, s, am, an, t, ao, P, F, u int32
	var ap, aq, v, ar, as, at, e, c, f, g, aL, G, H, Q, R, au int32
	var av, aw, ax, S, w, x, y, k, l, n, I, J, ay, az, aA, aB int32
	var aC, aD, z, K, aM, aE, aF, aN int32
	m.StepsLeft = a - 1
	T = Fn7206(m, l0, 0, l2)
	b = m.M
	a = m.StepsLeft
	if T != 0 {
		goto h
	}
	h = l2
i:
	if l2 != h {
		goto j
	}
	if l1&3 == 0 {
		i = l1
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aG != 0 {
		goto k
	}
	ae = l1 - l1
l:
	m.StepsLeft = a
	return ae + h
j:
	d = l0 + h
	j = l2 - h
	if j != 0 {
		goto m
	}
	aE = d
	aF = l1
n:
	m.StepsLeft = a - 1
	aN = Fn7221(m, aF)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return aE - d + aN + h
h:
	h = T - l0
	goto i
c:
	ae = o - l1
	goto l
b:
	V = i + -5
	W = i + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 4
	Y = V + X
	N = W + X
	Z = *(*int32)(unsafe.Add(b, uint32(N)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = N
		goto o
	}
	ab = Y
	O = N
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 1
	ad = ab + ac
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aK != 0 {
		ab = ad
		O = O + ac
		goto p
	}
	o = ad
	goto c
k:
	A = l1 + 1
	if A&3 == 0 {
		i = A
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aH == 0 {
		o = A
		goto c
	}
	B = l1 + 2
	if B&3 == 0 {
		i = B
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aI == 0 {
		o = B
		goto c
	}
	U = 3
	C = l1 + U
	if C&U == 0 {
		i = C
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aJ == 0 {
		o = C
		goto c
	}
	L = l1 + 4
	if L&3 != 0 {
		o = L
		goto c
	}
	i = L
	goto b
m:
	p = j + -1
	if (l1^d)&3 == 0 {
		goto q
	}
	w = d
	x = l1
	y = p
e:
	if y == 0 {
		z = w
		K = x
		goto f
	}
	k = w
	l = x
	n = y
d:
	I = k
	J = l
	ay = n
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(az)
	if az == 0 {
		z = I
		K = J
		goto f
	}
	aA = 1
	aB = I + aA
	aC = J + aA
	aD = ay + -1
	if aD != 0 {
		I = aB
		J = aC
		ay = aD
		goto r
	}
	z = aB
	K = aC
f:
	aM = 0
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(aM)
	aE = z
	aF = K
	goto n
q:
	af = 0
	if l1&3 == af {
		goto g
	}
	if p == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	if ag != 0 {
		goto s
	}
	k = d
	l = l1
	n = p
	goto d
a:
	if g == 0 {
		z = e
		K = c
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aL == 0 {
		w = e
		x = c
		y = f
		goto e
	}
	if uint32(f) < 4 {
		w = e
		x = c
		y = f
		goto e
	}
	G = e
	H = c
	Q = f
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(H)))
	au = -2139062144
	if (16843008-R|R)&au != au {
		k = G
		l = H
		n = Q
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(G))) = R
	av = 4
	aw = G + av
	ax = H + av
	S = Q + -4
	if 3 < uint32(S) {
		G = aw
		H = ax
		Q = S
		goto t
	}
	w = aw
	x = ax
	y = S
	goto e
g:
	e = d
	c = l1
	f = p
	g = base.B2i32(p != af)
	goto a
s:
	ah = 1
	D = d + ah
	q = j + -2
	ai = 0
	aj = base.B2i32(q != ai)
	r = l1 + ah
	if r&3 == ai {
		e = D
		c = r
		f = q
		g = aj
		goto a
	}
	if q == 0 {
		e = D
		c = r
		f = q
		g = aj
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(ak)
	if ak == 0 {
		k = D
		l = r
		n = q
		goto d
	}
	al = 2
	E = d + al
	s = j + -3
	am = 0
	an = base.B2i32(s != am)
	t = l1 + al
	if t&3 == am {
		e = E
		c = t
		f = s
		g = an
		goto a
	}
	if s == 0 {
		e = E
		c = t
		f = s
		g = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(ao)
	if ao == 0 {
		k = E
		l = t
		n = s
		goto d
	}
	P = 3
	F = d + P
	u = j + -4
	ap = 0
	aq = base.B2i32(u != ap)
	v = l1 + P
	if v&P == ap {
		e = F
		c = v
		f = u
		g = aq
		goto a
	}
	if u == 0 {
		e = F
		c = v
		f = u
		g = aq
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(ar)
	if ar == 0 {
		k = F
		l = v
		n = u
		goto d
	}
	as = 4
	at = j + -5
	e = d + as
	c = l1 + as
	f = at
	g = base.B2i32(at != 0)
	goto a
}
func Fn7257(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn7245(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn7263(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	} else {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn7266(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn7265(m, b, l1, l2, l3, l4, 0)
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
