package p39

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p38"
	"math"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, f, l, n, g, o, p, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= d {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d
	i = k
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, i+h*c, l1, c)
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	m.StepsLeft = b
	return j
a:
	f = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn5421(m, l, n, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = p
		i = g
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, e, i, j, c, k, l, n, o, p int32
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
d:
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	o = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l*c+n, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		c = c + 1
		goto e
	}
	goto a
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = d + -1
	m.StepsLeft = a - 1
	i = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g+h*e, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto f
	}
	goto a
b:
	m.StepsLeft = a
	return
}
func Fn123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, e, i, j, k, l, d, n, o, p, q, r, f int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if h&-1073741824 != 1073741824 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+15)))
	if j&64 == 0 {
		d = l0
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn108(m, l0)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	d = l
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	m.StepsLeft = a - 1
	o = Fn5231(m, e, 8494703, 8, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	f = e
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	q = Fn3116(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, j, r, s, k, l, t, u, v, w, d, x, y, z, n int32
	var h, o, A, B, e, i, C, p, D, q, f int32
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c + -32) >> 4
	if g < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r <= g {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+180))
	k = *(*int32)(unsafe.Add(a, uint32(s+g<<2)))
	if k == 0 {
		h = c
		goto c
	}
	f = k
a:
	m.StepsLeft = b
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	A = *(*int32)(unsafe.Add(a, uint32(o)+104))
	B = *(*int32)(unsafe.Add(a, uint32(o)+100))
	e = B
	i = A * 24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto f
	}
	q = 0
g:
	f = q
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+180))
	n = *(*int32)(unsafe.Add(a, uint32(z+(l1-d+-32)>>2)))
	if n != 0 {
		f = n
		goto a
	}
	h = d
	goto c
b:
	l = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t < l {
		f = l
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if u&64 == 0 {
		d = c
		goto i
	}
	m.StepsLeft = b - 1
	v = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if x&64 != 0 {
		c = d
		goto d
	}
	goto h
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D == l1-h {
		q = p
		goto g
	}
j:
	e = e + 24
	i = i + -24
	goto e
}
func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	m.StepsLeft = a - 1
	Fn129(m, l0, l1, l2, l4, l5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l2, l3)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn132(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, n, c, d, f, g, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = h + 11
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn5420(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d != 0 {
		goto d
	}
	f = l0
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, l1, g)
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	l = Fn5415(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	f = d
	goto e
}
func Fn142(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, f, e, h int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 8 {
			f = c << 2
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				e = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[0])))
				if e == 0 {
					break
				}
				h = *(*int32)(unsafe.Add(b, uint32(e)))
				*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))) = h
				m.StepsLeft = a - 1
				Fn7239(m, e)
				b = m.M
				a = m.StepsLeft
				continue
				break
			}
			c = c + 1
			continue
		}
		break
		break
	}
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(b, _consts[1]))
		if d == 0 {
			break
		}
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, _consts[1])) = g
		m.StepsLeft = a - 1
		Fn7239(m, d)
		b = m.M
		a = m.StepsLeft
		continue
		break
	}
	m.StepsLeft = a
	return 1
}
func Fn159(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn166(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	c := m.M
	var i, j, d, f, e, g, h int32
	var b float64
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if i != 48 {
		d = l0
	} else {
		j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
		if j|32 != 98 {
			d = l0
		} else {
			d = l0 + 2
		}
	}
	f = l0
	e = d
	b = float64(0)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
		if g&254 != 48 {
			break
		}
		h = e + 1
		f = h
		e = h
		b = base.F64_add(base.F64_add(base.F64_add(b, b), base.F64_convert_i32_u(g)), float64(-48))
		continue
		break
	}
	if l1 == 0 {
	} else {
		*(*int32)(unsafe.Add(c, uint32(l1))) = f
	}
	m.StepsLeft = a
	return b
}
func Fn172(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, c, e, h, i, j, k, l, n, o, p int32
	_ = j
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = g
	e = f * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	j = Fn173(m, i, 8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
e:
	c = c + 24
	e = e + -24
	goto c
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	Fn5251(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	Fn5411(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(b, _consts[2])) = 0
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn189(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var v, w, x, e, f, g, Z, aa, y, z, A, h, ab, i, B, C int32
	var j, k, l, ac, ad, D, E, F, n, ae, G, H, I, o, p, q int32
	var af, ag, J, K, L, r, c, d, s, N, O, ah, P, Q, R, S int32
	var t, T, U, V, W, ai, X, u, Y int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if v != 4 {
		i = v
		goto g
	}
	w = l0 + 16
	x = 8477836
	if w != x {
		goto h
	}
	h = 0
b:
	if h == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = ab
g:
	if i != 3 {
		G = i
		goto i
	}
	B = l0 + 16
	C = 8421599
	if B != C {
		goto j
	}
	n = 0
c:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	G = ae
i:
	if G != 2 {
		goto k
	}
	H = l0 + 16
	I = 8456007
	if H != I {
		goto l
	}
	r = 0
d:
	if r == 0 {
		goto a
	}
k:
	c = l0 + 16
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = c + 1
	s = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	N = s & 255
	if N == 32 {
		c = d
		goto e
	}
	if 4294967290 < uint32(s+-14) {
		c = d
		goto e
	}
	switch N + -43 {
	case 0:
		O = 1
		goto f
	default:
	case 2:
		goto m
	}
	P = c + 0
	Q = s
	R = 1
n:
	S = Q + -48
	if 9 < uint32(S) {
		u = 0
		goto o
	}
	t = P + 1
	T = S
	U = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 10
	W = U*V - T
	ai = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	X = ai + -48
	if uint32(X) < uint32(V) {
		t = t + 1
		T = X
		U = W
		goto p
	}
	u = W
o:
	if R != 0 {
		goto q
	}
	Y = u
r:
	m.StepsLeft = a
	return base.B2i32(Y != 0)
a:
	m.StepsLeft = a
	return 1
h:
	e = w
	f = x
	g = 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	y = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[3]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[3]))))
	if z == A {
		e = e + y
		f = f + y
		g = g + -1
		goto s
	}
	h = z - A
	goto b
t:
	h = 0
	goto b
j:
	j = B
	k = C
	l = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[3]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[3]))))
	if E == F {
		j = j + D
		k = k + D
		l = l + -1
		goto u
	}
	n = E - F
	goto c
v:
	n = 0
	goto c
l:
	o = H
	p = I
	q = 2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto x
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	J = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+uint32(_consts[3]))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[3]))))
	if K == L {
		o = o + J
		p = p + J
		q = q + -1
		goto w
	}
	r = K - L
	goto d
x:
	r = 0
	goto d
f:
	ah = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	P = d
	Q = ah
	R = O
	goto n
m:
	O = 0
	goto f
q:
	Y = 0 - u
	goto r
}
func Fn221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, u, c, d, v, e, w, x, f, g, h, y, n, i, j, k int32
	var o, p, q, r, s, l int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = u
	d = t << 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if v == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != x {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != y {
		goto a
	}
	n = 16
	i = 0
	if h == i {
		l = i
		goto c
	}
	j = f + n
	k = g + n
	o = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p != q {
		goto f
	}
	r = 1
	s = o + -1
	if s != 0 {
		j = j + r
		k = k + r
		o = s
		goto e
	}
	l = i
c:
	if l == 0 {
		goto b
	}
a:
	c = c + 16
	d = d + -16
	goto d
b:
	m.StepsLeft = b
	return base.B2i32(d != 0)
f:
	l = p - q
	goto c
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, h, e, d, j, k, l, f int32
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 != 1 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if h&2 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if e&2 == 0 {
		goto d
	}
	d = 8406502
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j + 16
	m.StepsLeft = a - 1
	k = Fn5314(m, 0, 8430168, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	*(*int32)(unsafe.Add(b, uint32(l2)+16)) = h | 2048
	f = g
	goto b
d:
	if e&1 != 0 {
		d = 8495726
		goto a
	}
	if e&268435456 != 0 {
		d = 8461071
		goto a
	}
	d = 8415985
	goto a
e:
	m.StepsLeft = a
	return 0
}
func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p int32
	g = m.G0
	c = g - 32
	m.G0 = c
	d = l4 & 1
	h = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l5<<8 | l4&255
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	k = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l
	m.StepsLeft = a - 1
	o = Fn242(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 6
	goto c
}
func Fn248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aa, o, p, z, A, B, C, D, E, F, c, ab, g, ac, h int32
	var ad, G, i, ae, q, e, H, I, J, K, r, L, N, O, s, P int32
	var Q, af, f, R, d, ag, S, T, ah, ai, t, u, aj, U, v, V int32
	var j, k, ak, W, al, am, X, w, Y, x, y, an, Z, ao, l int32
	_ = ah
	n = 0
	if l1 != 24 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, _consts[5]))
	if aa == 0 {
		l = n
		goto c
	}
	o = l0
	p = 8582496
	z = 24
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if A != B {
		goto i
	}
	C = 1
	D = z + -1
	if D != 0 {
		o = o + C
		p = p + C
		z = D
		goto h
	}
	E = 0
j:
	if E != 0 {
		l = n
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn4810(m)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto k
	}
	c = 8519145
l:
	if c&3 == 0 {
		e = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab != 0 {
		goto m
	}
	R = c - c
n:
	m.StepsLeft = a - 1
	d = Fn4905(m, 8582496, 24, c, R, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, _consts[6]))
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if T != 0 {
		t = T
		goto o
	}
	m.StepsLeft = a - 1
	ah = Fn5285(m, d)
	b = m.M
	a = m.StepsLeft
	ai = *(*int32)(unsafe.Add(b, uint32(d)+8))
	t = ai
o:
	u = *(*int32)(unsafe.Add(b, uint32(S)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(S)+12))
	U = *(*int32)(unsafe.Add(b, uint32(u+(aj|t)<<2)))
	if U == -1 {
		goto f
	}
	v = u + U
	V = *(*int32)(unsafe.Add(b, uint32(v)+20))
	if V == d {
		x = v
		goto g
	}
	j = v
	k = V
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if ak != t {
		goto d
	}
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(k)+12))
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if W != al {
		goto d
	}
	m.StepsLeft = a - 1
	am = Fn7207(m, k+16, d+16, W)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		x = j
		goto g
	}
d:
	X = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if X == -1 {
		goto f
	}
	w = u + X
	Y = *(*int32)(unsafe.Add(b, uint32(w)+20))
	if Y != d {
		j = w
		k = Y
		goto p
	}
	x = w
g:
	y = x
q:
	if y == 0 {
		Z = 0
		goto r
	}
	an = *(*int32)(unsafe.Add(b, uint32(y)))
	Z = an
r:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	l = Z
c:
	m.StepsLeft = a
	return l
i:
	E = A - B
	goto j
k:
	c = F + 16
	goto l
b:
	R = f - c
	goto n
a:
	H = e + -5
	I = e + -4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 4
	K = H + J
	r = I + J
	L = *(*int32)(unsafe.Add(b, uint32(r)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = r
		goto s
	}
	O = K
	s = r
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 1
	Q = O + P
	af = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if af != 0 {
		O = Q
		s = s + P
		goto t
	}
	f = Q
	goto b
m:
	g = c + 1
	if g&3 == 0 {
		e = g
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac == 0 {
		f = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		e = h
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ad == 0 {
		f = h
		goto b
	}
	G = 3
	i = c + G
	if i&G == 0 {
		e = i
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ae == 0 {
		f = i
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	e = q
	goto a
e:
	m.StepsLeft = a
	return 0
f:
	y = 0
	goto q
}
func Fn255(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, e, o, p, q, f, r, s int32
	_, _ = j, n
	g = m.G0
	c = g - 4096
	m.G0 = c
	m.StepsLeft = b - 1
	h = Fn7006(m, c, 4096)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
	} else {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	}
	j = 0
	m.StepsLeft = b - 1
	k = Fn7221(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	m.StepsLeft = b - 1
	l = Fn7217(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[8])) = l
	m.G0 = c + 4096
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	m.StepsLeft = b - 1
	e = Fn5415(m, d+1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	f = q + 1
	if f == p {
	} else {
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		base.MemoryCopy(m, e, r, f)
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = 120
	*(*int64)(unsafe.Add(a, _consts[12])) = 0
	base.MemoryFill(m, int32(11159660), s, int32(4096))
	m.StepsLeft = b
	return
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, c, d, h, f, i, j, k int32
	m.StepsLeft = a - 1
	Fn314(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = e
	d = e<<2 + -4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c < 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(h+d)))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i != 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
c:
	c = c + -1
	d = d + -4
	goto d
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, C, g, D, h, E, o, i, F, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, G, e, d, f, H, y, z, I, A int32
	j = 0
	base.MemoryFill(m, l0+4, j, int32(36))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	B = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(B)
	if l2 == j {
		A = j
		goto c
	}
	if l2&3 == 0 {
		c = l2
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if C != 0 {
		goto d
	}
	d = l2 - l2
e:
	m.StepsLeft = a - 1
	f = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	y = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	z = f + 16
	if d == y {
		goto g
	}
	base.MemoryCopy(m, z, l2, d)
g:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(z+d))) = uint8(I)
	A = f
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = A
	m.StepsLeft = a
	return
b:
	d = e - l2
	goto e
a:
	p = c + -5
	q = c + -4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto h
	}
	v = s
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto i
	}
	e = x
	goto b
d:
	g = l2 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		e = g
		goto b
	}
	h = l2 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		e = h
		goto b
	}
	o = 3
	i = l2 + o
	if i&o == 0 {
		c = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		e = i
		goto b
	}
	k = l2 + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	c = k
	goto a
f:
	m.StepsLeft = a
	return
}
func Fn320(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, i, j, k, l, f, n, o, d int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	if e == g {
		goto c
	}
	m.StepsLeft = a - 1
	i = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f != 0 {
		goto d
	}
	d = -1
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	o = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(o)
	d = 0
	goto b
}
func Fn327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, l, t, e, f, g, u, n, h, i, j, o, p, q, r, s int32
	var k, v, w, x, y, c int32
	d = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if l != t {
		c = d
		goto a
	}
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(x == y)
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(v == w)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == f {
		m.StepsLeft = b
		return 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != u {
		c = d
		goto a
	}
	n = 16
	h = 0
	if g == h {
		k = h
		goto b
	}
	i = e + n
	j = f + n
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p != q {
		goto g
	}
	r = 1
	s = o + -1
	if s != 0 {
		i = i + r
		j = j + r
		o = s
		goto f
	}
	k = h
b:
	m.StepsLeft = b
	return base.B2i32(k == 0)
g:
	k = p - q
	goto b
}
func Fn347(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, k, r, l, s, t, n, c, d, u, e, h, v, w int32
	var f, i, x, y, g, z, o, A, B, C int32
	m.StepsLeft = b - 1
	Fn5095(m, l0+128)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if q == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	l = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u&4 == n {
		goto d
	}
	e = 0
	h = 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == e {
		g = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+h))))
	if w == 0 {
		goto f
	}
	g = e
a:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(base.B2i32(z == o))
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(A+B*12)+4)) = C
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	f = 0
	i = 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == f {
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+i))))
	if y == 0 {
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
func Fn380(m *base.Module) {
	a := m.M
	var j, b, k, l, c, n, o, d, p, q, e, r, s, f, t, u int32
	var g, v, w, h, x, y, i int32
	_, _, _, _, _, _, _, _ = j, l, o, q, s, u, w, y
	j = 11164220
	b = 0
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	*(*int32)(unsafe.Add(a, _consts[18])) = 4
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int64)(unsafe.Add(a, _consts[20])) = 0
	l = 11164248
	c = 0
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[22])) = c
	*(*int32)(unsafe.Add(a, _consts[23])) = 4
	*(*int32)(unsafe.Add(a, _consts[24])) = c
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	o = 11164276
	d = 0
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	*(*int32)(unsafe.Add(a, _consts[28])) = 4
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	q = 11164304
	e = 0
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	*(*int32)(unsafe.Add(a, _consts[33])) = 4
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	*(*int64)(unsafe.Add(a, _consts[35])) = 0
	s = 11164332
	f = 0
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[37])) = f
	*(*int32)(unsafe.Add(a, _consts[38])) = 4
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	u = 11164360
	g = 0
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	*(*int32)(unsafe.Add(a, _consts[43])) = 4
	*(*int32)(unsafe.Add(a, _consts[44])) = g
	*(*int64)(unsafe.Add(a, _consts[45])) = 0
	w = 11164388
	h = 0
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[47])) = h
	*(*int32)(unsafe.Add(a, _consts[48])) = 4
	*(*int32)(unsafe.Add(a, _consts[49])) = h
	*(*int64)(unsafe.Add(a, _consts[50])) = 0
	y = 0
	i = -1
	*(*int32)(unsafe.Add(a, _consts[51])) = i
	*(*int32)(unsafe.Add(a, _consts[52])) = i
	return
}
func Fn415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, C, ae, D, E, af, ag, j, ah, k, ai, l, aj, F, n, ak int32
	var q, f, G, H, I, J, r, K, L, N, s, O, P, al, h, o int32
	var Q, c, t, i, d, R, e, am, an, ao, ap, aq, ar, as, at, g int32
	var au, S, u, av, T, v, aw, U, w, ax, V, x, ay, W, y, az int32
	var X, Y, aA, z, Z, aB, aa, ab, p, aC, A, aD, aE, B, aF, ac int32
	var aG, aH int32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ad&1 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if C == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	D = *(*int32)(unsafe.Add(a, uint32(ae+C)))
	if D == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		j = E
		goto e
	}
n:
	m.StepsLeft = b - 1
	af = Fn3464(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	j = af
e:
	if l1&3 == 0 {
		f = l1
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ah != 0 {
		goto o
	}
	o = l1 - l1
p:
	Q = 0
	c = 5381
	t = Q
	i = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + t
	R = o + i
	if uint32(R) < 8 {
		goto r
	}
	e = 33
	am = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*e+am)*e+an)*e+ao)*e+ap)*e+aq)*e+ar)*e+as)*e + at
	t = t + 8
	i = i + -8
	goto q
d:
	j = l0 + 128
	goto e
f:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	aG = Fn414(m, ac)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	m.StepsLeft = b
	return aG
s:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = aF
	goto g
b:
	o = h - l1
	goto p
a:
	G = f + -5
	H = f + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	r = H + I
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = r
		goto t
	}
	N = J
	s = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al != 0 {
		N = P
		s = s + O
		goto u
	}
	h = P
	goto b
o:
	k = l1 + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		h = k
		goto b
	}
	l = l1 + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aj == 0 {
		h = l
		goto b
	}
	F = 3
	n = l1 + F
	if n&F == 0 {
		f = n
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ak == 0 {
		h = n
		goto b
	}
	q = l1 + 4
	if q&3 != 0 {
		h = q
		goto b
	}
	f = q
	goto a
v:
	if B != 0 {
		goto s
	}
	ac = 0
	goto g
r:
	g = l1 - i
	switch R {
	default:
		z = c
	case 1:
		goto w
	case 2:
		W = c
		y = g
		goto h
	case 3:
		goto x
	case 4:
		U = c
		w = g
		goto i
	case 5:
		goto y
	case 6:
		S = c
		u = g
		goto j
	case 7:
		goto z
	}
A:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = Z + (aB|z)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto C
	}
	B = 0
D:
	goto v
k:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	z = X*33 + aA
	goto A
h:
	az = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	X = W*33 + az
	Y = y + 1
	goto k
l:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	W = V*33 + ay
	y = x + 1
	goto h
i:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	V = U*33 + ax
	x = w + 1
	goto l
m:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	U = T*33 + aw
	w = v + 1
	goto i
j:
	av = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	T = S*33 + av
	v = u + 1
	goto m
z:
	au = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	S = c*33 + au
	u = l1 - i + 1
	goto j
w:
	X = c
	Y = g
	goto k
x:
	V = c
	x = g
	goto l
y:
	T = c
	v = g
	goto m
C:
	p = Z + ab
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aC != z|-2147483648 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aD != o {
		goto c
	}
	m.StepsLeft = b - 1
	aE = Fn7207(m, A+16, l1, o)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		B = p
		goto D
	}
c:
	aa = p + 12
	goto B
}
func Fn417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, f, i, j, g, c, l, k int32
	e = (l0 + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h-f) < uint32(e) {
		i = e + 16
		j = h - d
		if uint32(j) < uint32(i) {
			g = i
		} else {
			g = j
		}
		m.StepsLeft = b - 1
		c = Fn5415(m, g)
		a = m.M
		b = m.StepsLeft
		l = m.ExcPending
		if l != 0 {
			m.StepsLeft = b
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		*(*int32)(unsafe.Add(a, _consts[54])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
		k = c + 16
		*(*int32)(unsafe.Add(a, uint32(c))) = k + e
		m.StepsLeft = b
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + e
	m.StepsLeft = b
	return f
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, s, i, t, j, k, l, e, f, g, u, v, n, o, p int32
	var h, q, w, r, x, y, z, A, B int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, _consts[55]))
	i = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if d != t {
		goto b
	}
	j = 16
	k = c + j
	l = i + j
	if k != l {
		goto e
	}
	h = 0
c:
	if h != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	r = w + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		goto a
	}
	if q&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	y = Fn427(m, 275, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.StepsLeft = a
	return y
b:
	m.StepsLeft = a - 1
	A = Fn428(m, 517, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	m.StepsLeft = a
	return A
e:
	e = k
	f = l
	g = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	n = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[3]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[3]))))
	if o == p {
		e = e + n
		f = f + n
		g = g + -1
		goto g
	}
	h = o - p
	goto c
h:
	h = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
f:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, c, d, k, l, n, o, p, f, q, g, r, s, t int32
	var u, h, v, w int32
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if i != 64 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if j != 64 {
		goto a
	}
	e = 8
	c = l0 + e
	d = l1 + e
	m.StepsLeft = a - 1
	k = Fn4928(m, e, c, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5149(m, c, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+17)))
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	g = q + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5094(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	t = Fn421(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	h = Fn428(m, 521, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = 8
		*(*uint16)(unsafe.Add(b, uint32(h)+2)) = uint16(w)
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, d, n, e, f, o, p int32
	_, _ = g, j
	c = 0
	if l2 != 0 {
		g = 1224
		h = *(*int32)(unsafe.Add(a, _consts[56]))
		i = *(*int32)(unsafe.Add(a, uint32(l2)+316))
		*(*int32)(unsafe.Add(a, _consts[56])) = i
		j = 1228
		k = *(*int32)(unsafe.Add(a, _consts[57]))
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if l&65534 == 64 {
			d = 20
		} else {
			d = 4
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		*(*int32)(unsafe.Add(a, _consts[57])) = n
		e = h
		f = k
	} else {
		e = c
		f = c
	}
	m.StepsLeft = b - 1
	o = Fn442(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = b
		return 0
	}
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[57])) = f
		*(*int32)(unsafe.Add(a, _consts[56])) = e
	}
	m.StepsLeft = b
	return o
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, i, j, h, e, f, k int32
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if g&128 == 0 {
		goto b
	}
	c = 0
	d = l0 + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(c) {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, d, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	c = c + 1
	d = d + 4
	goto c
a:
	m.StepsLeft = a
	return
b:
	h = 8
	e = int32(uint32(g) >> (uint(h) % 32))
	f = l0 + h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, f, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = e + -1
		f = f + 4
		goto e
	}
d:
	m.StepsLeft = a
	return
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, g, c, d, h, e, q, f, r, i, s, j, k, l, n int32
	var t, u int32
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if o != 64 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = h + c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(q) {
		j = d
		k = e
		l = h
		goto c
	}
	f = e
b:
	m.StepsLeft = b - 1
	Fn5447(m, l0, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i
	k = f
	l = s
c:
	if c == 0 {
		goto e
	}
	n = 16
	base.MemoryCopy(m, j+l+n, g+n, c)
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn451(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
}
func Fn468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = c + -68
	if uint32(d) <= 5 {
		if d != 3 {
			*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
			m.StepsLeft = a
			return l0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l1
		m.StepsLeft = a
		return l0
	}
	switch c + -774 {
	case 0:
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
		m.StepsLeft = a
		return l0
	case 1:
		base.Wasm_trap_unreachable()
		for {
		}
	case 2:
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l1
		m.StepsLeft = a
		return l0
	default:
		if c == 139 {
			m.StepsLeft = a - 1
			e = Fn440(m, l0, l1)
			b = m.M
			a = m.StepsLeft
			f = m.ExcPending
			if f != 0 {
				m.StepsLeft = a
				return 0
			}
			m.StepsLeft = a
			return e
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
		m.StepsLeft = a
		return l0
	}
}
func Fn537(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, c, d, k, l, g, n, e, h, o, p, q, r, s int32
	var t int32
	_ = p
	f = *(*int32)(unsafe.Add(b, _consts[58]))
	i = *(*int32)(unsafe.Add(b, uint32(f)+20))
	j = *(*int32)(unsafe.Add(b, uint32(f)+16))
	c = j
	d = i * 24
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = 16
	n = m.G0
	e = n - g
	m.G0 = e
	m.StepsLeft = a - 1
	h = Fn7001(m, l+g, e+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if h != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[60])) = 44
f:
	m.G0 = e + 16
d:
	c = c + 24
	d = d + -24
	goto b
c:
	q = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	Fn5251(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	Fn5411(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[58])) = 0
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	p = Fn6996(m, h, o)
	b = m.M
	a = m.StepsLeft
	goto f
a:
	m.StepsLeft = a
	return
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, k, n, d, b, f, g, e, h, i, l, o int32
	j = l2 & 255
	m.StepsLeft = a - 1
	k = Fn5415(m, l1+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = k
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 <= b {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if f == j {
		goto a
	}
	if f != 92 {
		goto e
	}
	g = b + 1
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+g))))
	if e == 92 {
		h = g
		i = e
		goto b
	}
	if base.B2i32(l2 != 0)&base.B2i32(e == j) != 0 {
		h = g
		i = e
		goto b
	}
e:
	h = b
	i = f
b:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(i)
	l = 1
	d = d + l
	b = h + l
	goto d
c:
	m.StepsLeft = a
	return 0
a:
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(o)
	m.StepsLeft = a
	return k
}
func Fn557(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var x, b, e, S, k, y, z, l, T, n, A, B, o, U, p, C int32
	var D, E, q, V, F, g, c, d, W, r, u, X, G, H, I, v int32
	var w, s, h, i, t, J, Y, K, j, L, Z, aa, ab, N, ac, O int32
	var P, Q, R int32
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&3 == x {
		goto d
	}
	if e == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 10 {
		goto g
	}
	h = b
	i = e
b:
	t = h
	J = i
h:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y != 10 {
		goto i
	}
	j = t
j:
	if j == 0 {
		goto k
	}
	if j-b < 1 {
		goto e
	}
	L = j + -1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if Z != 13 {
		goto e
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aa)
l:
	N = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = b - N + ac
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = b
n:
	m.StepsLeft = f
	return R
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < O {
		R = 0
		goto n
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b+O))) = uint8(P)
	Q = P
	goto m
c:
	j = 0
	goto j
a:
	if g == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 10 {
		w = c
		s = d
		goto f
	}
	if uint32(d) < 4 {
		w = c
		s = d
		goto f
	}
	r = c
	u = d
o:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	G = X ^ 168430090
	H = -2139062144
	if (16843008-G|G)&H != H {
		h = r
		i = u
		goto b
	}
	I = r + 4
	v = u + -4
	if 3 < uint32(v) {
		r = I
		u = v
		goto o
	}
	w = I
	s = v
f:
	if s == 0 {
		goto c
	}
	h = w
	i = s
	goto b
d:
	g = base.B2i32(e != x)
	c = b
	d = e
	goto a
g:
	k = e + -1
	y = 0
	z = base.B2i32(k != y)
	l = b + 1
	if l&3 == y {
		g = z
		c = l
		d = k
		goto a
	}
	if k == 0 {
		g = z
		c = l
		d = k
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 10 {
		h = l
		i = k
		goto b
	}
	n = e + -2
	A = 0
	B = base.B2i32(n != A)
	o = b + 2
	if o&3 == A {
		g = B
		c = o
		d = n
		goto a
	}
	if n == 0 {
		g = B
		c = o
		d = n
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if U == 10 {
		h = o
		i = n
		goto b
	}
	p = e + -3
	C = 0
	D = base.B2i32(p != C)
	E = 3
	q = b + E
	if q&E == C {
		g = D
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = D
		c = q
		d = p
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if V == 10 {
		h = q
		i = p
		goto b
	}
	F = e + -4
	g = base.B2i32(F != 0)
	c = b + 4
	d = F
	goto a
i:
	K = J + -1
	if K != 0 {
		t = t + 1
		J = K
		goto h
	}
	goto c
e:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	goto l
}
func Fn579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g int32
	var h, b, e int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, l1, int32(0), int32(144))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f&1 != 0 {
		c = 292
	} else {
		c = 438
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c | 32768
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = b
	e = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12
	return 0
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, f, j, k, g, h, d, l, n, e, o, p, q int32
	m.StepsLeft = b - 1
	c = Fn5424(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 == f {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5425(m, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
b:
	if l0 == 4 {
		goto c
	}
	g = 8515800
d:
	if l0 == 1 {
		goto e
	}
	h = g
f:
	m.StepsLeft = b - 1
	d = Fn2922(m, 8643284, c, 0, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = n | 2
	m.StepsLeft = b - 1
	e = Fn582(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		*(*int32)(unsafe.Add(a, uint32(e)+120)) = d
		p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
		q = p | 16
		*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(q)
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
c:
	g = 8515808
	goto d
e:
	h = 8515694
	goto f
}
func Fn606(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, g, h, c, i, j, b, B, C, k, D, d, l, E, F, n int64
	var o, p, q, r, s, G, t, u, H, v, w, x, y int64
	var e, z, A, I, J, K int32
	f = 86400
	g = base.I64_div_s(l1, f)
	h = g + (l1-g*f)>>63
	c = h + 719468
	if c < 0 {
		i = h + 573372
	} else {
		i = c
	}
	j = base.I64_div_s(i, int64(146097))
	b = j*-146097 + c
	B = base.I64_div_u_s(b, int64(36524))
	C = base.I64_div_u_s(b, int64(146096))
	k = 1460
	D = base.I64_div_u_s(b, k)
	d = B + b - (C + D)
	l = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l + j*400
	E = base.I64_div_u_s(d, k)
	F = base.I64_div_u_s(d, int64(36500))
	n = b - E + F + l*-365
	o = 5
	p = 2
	q = n*o + p
	r = 153
	s = base.I64_div_u_s(q, r)
	G = base.I64_div_u_s(s*r+p, o)
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = n - G + 1
	if uint64(q) < 1530 {
		t = 3
	} else {
		t = -9
	}
	u = t + s
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = u
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H + base.I64_extend_i32_u(base.B2i32(u < 3))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(l1, v)
	x = w>>63&v + w
	z = base.I32_wrap_i64(x)
	A = 60
	I = base.I32_rem_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(I)
	J = base.I32_div_u_s(z, int32(3600))
	y = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	K = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), A)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(K)
	return
}
func Fn617(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var f, c, g, h, d, e, i, j, k, o, l int32
	var n int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = f + c
		h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
		if h == 48 {
			l = 1
			*(*int32)(unsafe.Add(b, uint32(l0))) = g + l
			c = c + l
			continue
		}
		break
		break
	}
	d = c
	e = 0
	i = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = (i + -48) & 255
		if 9 < uint32(j) {
			break
		}
		k = f + 1 + d
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
		o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
		d = d + 1
		e = e*10 + j
		i = o
		continue
		break
	}
	if d != 0 {
		n = base.I64_extend_i32_s(e)
	} else {
		n = -9999999
	}
	m.StepsLeft = a
	return n
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, f, u, c, g, h, i, q, j, k, l, v, w, r, s int32
	var t, d, n, o, x, y, z int32
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if p == 0 {
		goto b
	}
	e = 0
	f = p + -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	c = int32(uint32(e+f) >> 1)
	g = *(*int32)(unsafe.Add(b, uint32(u+c<<3)))
	m.StepsLeft = a - 1
	h = Fn7221(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn7221(m, g)
	b = m.M
	a = m.StepsLeft
	if l1 != g {
		goto d
	}
	d = 0
a:
	if -1 < d {
		goto e
	}
	n = e
	o = c + -1
f:
	if n <= o {
		e = n
		f = o
		goto c
	}
b:
	m.StepsLeft = a
	return 0
g:
	x = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y+c<<3)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + z
	m.StepsLeft = a
	return 1
e:
	if d == 0 {
		goto g
	}
	n = c + 1
	o = f
	goto f
d:
	if uint32(h) < uint32(i) {
		goto h
	}
	q = i
i:
	j = l1
	k = g
	l = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[61]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[61]))))
	if s == t {
		j = j + r
		k = k + r
		l = l + -1
		goto j
	}
	d = s - t
	goto a
h:
	q = h
	goto i
k:
	d = h - i
	goto a
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, g int64
	var h, i, u, j, v, w, x, y, p, k, c, q, l, n, o, d int32
	var r, e, f, s int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	g = t
	h = 0
	i = 8
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(g == 0) == 0 {
		goto d
	}
	s = -9999999
e:
	m.StepsLeft = b
	return s
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = u + i
	v = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	if l1 != v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if l2 != w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	p = x + y
	k = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c == 0 {
		e = k
		f = c
		goto a
	}
	if c != k&255 {
		e = k
		f = c
		goto a
	}
	q = 1
	l = l3 + q
	n = p + q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if d == 0 {
		e = o
		f = d
		goto a
	}
	r = 1
	if d == o&255 {
		l = l + r
		n = n + r
		goto f
	}
	e = o
	f = d
a:
	if f-e&255 == 0 {
		s = h
		goto e
	}
b:
	g = g + -1
	h = h + 1
	i = i + 20
	goto c
}
func Fn653(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, i, j, k, l, e, f, h, n, o, p, q, r int32
	c = 0
	d = 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i <= c {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+d)))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = c + 1
	d = d + 16
	goto b
c:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	f = 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n <= e {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(h+f)))
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = e + 1
		f = f + 16
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var X, g, Y, h, Z, y, i, aa, p, c, z, A, B, C, q, D int32
	var E, F, r, G, H, ab, e, j, ac, k, ad, l, ae, I, n, af int32
	var s, d, J, K, L, N, t, O, P, Q, u, R, S, ag, f, o int32
	var T, v, w, x, ah, ai, U, V, W int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if X != 0 {
		goto e
	}
	j = l0 - l0
f:
	if l1&3 == 0 {
		d = l1
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ac != 0 {
		goto g
	}
	o = l1 - l1
h:
	if l0 != l1 {
		goto i
	}
	m.StepsLeft = a
	return 0
c:
	j = e - l0
	goto f
a:
	z = c + -5
	A = c + -4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto j
	}
	F = C
	r = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != 0 {
		F = H
		r = r + G
		goto k
	}
	e = H
	goto c
e:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if Y == 0 {
		e = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		e = h
		goto c
	}
	y = 3
	i = l0 + y
	if i&y == 0 {
		c = i
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		e = i
		goto c
	}
	p = l0 + 4
	if p&3 != 0 {
		e = p
		goto c
	}
	c = p
	goto a
d:
	o = f - l1
	goto h
b:
	J = d + -5
	K = d + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	t = K + L
	O = *(*int32)(unsafe.Add(b, uint32(t)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = t
		goto l
	}
	Q = N
	u = t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ag != 0 {
		Q = S
		u = u + R
		goto m
	}
	f = S
	goto d
g:
	k = l1 + 1
	if k&3 == 0 {
		d = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == 0 {
		f = k
		goto d
	}
	l = l1 + 2
	if l&3 == 0 {
		d = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ae == 0 {
		f = l
		goto d
	}
	I = 3
	n = l1 + I
	if n&I == 0 {
		d = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if af == 0 {
		f = n
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		f = s
		goto d
	}
	d = s
	goto b
i:
	if uint32(j) < uint32(o) {
		goto n
	}
	T = o
o:
	v = l0
	w = l1
	x = T
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	U = 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[61]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[61]))))
	if V == W {
		v = v + U
		w = w + U
		x = x + -1
		goto p
	}
	m.StepsLeft = a
	return V - W
n:
	T = j
	goto o
q:
	m.StepsLeft = a
	return j - o
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aa, i, ab, j, ac, z, k, ad, p, c, A, B, C, D, q, E int32
	var F, G, r, H, I, ae, e, f, af, l, ag, n, ah, J, o, ai int32
	var s, d, K, L, N, O, t, P, Q, R, u, S, T, aj, g, h int32
	var v, U, w, x, y, ak, al, V, W, X, Y, Z int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aa != 0 {
		goto e
	}
	f = l0 - l0
f:
	if l1&3 == 0 {
		d = l1
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if af != 0 {
		goto g
	}
	h = l1 - l1
h:
	if l0 != l1 {
		goto i
	}
	m.StepsLeft = a
	return 0
c:
	f = e - l0
	goto f
a:
	A = c + -5
	B = c + -4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(b, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto j
	}
	G = D
	r = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ae != 0 {
		G = I
		r = r + H
		goto k
	}
	e = I
	goto c
e:
	i = l0 + 1
	if i&3 == 0 {
		c = i
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ab == 0 {
		e = i
		goto c
	}
	j = l0 + 2
	if j&3 == 0 {
		c = j
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ac == 0 {
		e = j
		goto c
	}
	z = 3
	k = l0 + z
	if k&z == 0 {
		c = k
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == 0 {
		e = k
		goto c
	}
	p = l0 + 4
	if p&3 != 0 {
		e = p
		goto c
	}
	c = p
	goto a
d:
	h = g - l1
	goto h
b:
	K = d + -5
	L = d + -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	t = L + N
	P = *(*int32)(unsafe.Add(b, uint32(t)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = t
		goto l
	}
	R = O
	u = t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aj != 0 {
		R = T
		u = u + S
		goto m
	}
	g = T
	goto d
g:
	l = l1 + 1
	if l&3 == 0 {
		d = l
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ag == 0 {
		g = l
		goto d
	}
	n = l1 + 2
	if n&3 == 0 {
		d = n
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ah == 0 {
		g = n
		goto d
	}
	J = 3
	o = l1 + J
	if o&J == 0 {
		d = o
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ai == 0 {
		g = o
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		g = s
		goto d
	}
	d = s
	goto b
i:
	if uint32(f) < uint32(h) {
		goto n
	}
	v = h
o:
	if uint32(l2) < uint32(v) {
		goto p
	}
	U = v
q:
	w = l0
	x = l1
	y = U
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	V = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[61]))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[61]))))
	if W == X {
		w = w + V
		x = x + V
		y = y + -1
		goto r
	}
	m.StepsLeft = a
	return W - X
n:
	v = f
	goto o
p:
	U = l2
	goto q
s:
	if uint32(l2) < uint32(f) {
		goto t
	}
	Y = f
u:
	if uint32(l2) < uint32(h) {
		goto v
	}
	Z = h
w:
	m.StepsLeft = a
	return Y - Z
t:
	Y = l2
	goto u
v:
	Z = l2
	goto w
}
func Fn662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn321(m, l0, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		e = -1
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn663(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		e = -1
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[62])) = d
	*(*int32)(unsafe.Add(b, _consts[63])) = d
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[64])) = d + k
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, f int32
	_ = j
	if uint32(l0) < 3 {
		*(*int32)(unsafe.Add(a, _consts[65])) = l0
		*(*int32)(unsafe.Add(a, _consts[66])) = 1
		e = 0
		*(*int32)(unsafe.Add(a, _consts[67])) = l1
		if l1 == e {
			d = e
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
			if h&64 != 0 {
				d = c
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
				d = c
			}
		}
		*(*int32)(unsafe.Add(a, _consts[68])) = d
		j = 11164732
		*(*int32)(unsafe.Add(a, _consts[69])) = 0
		*(*int64)(unsafe.Add(a, _consts[70])) = 0
		*(*int32)(unsafe.Add(a, _consts[71])) = 4
		f = 0
		*(*int32)(unsafe.Add(a, _consts[72])) = f
		m.StepsLeft = b
		return f
	}
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8491814, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return -1
}
func Fn697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, A, g, B, h, C, n, i, D, j, c, o, p, q, r int32
	var k, s, t, u, l, v, w, E, e, x, F, f, G, H, I, J int32
	var K, y int32
	_ = H
	z = m.G0
	d = z - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A != 0 {
		goto d
	}
	x = l0 - l0
e:
	F = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	f = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	H = Fn5226(m, 11164880, f, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	y = K + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = y
	if y == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, f)
		b = m.M
		a = m.StepsLeft
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return 0
b:
	x = e - l0
	goto e
a:
	o = c + -5
	p = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	k = p + q
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = k
		goto g
	}
	u = r
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if E != 0 {
		u = w
		l = l + v
		goto h
	}
	e = w
	goto b
d:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	n = 3
	i = l0 + n
	if i&n == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, a, e, f, i, j, k, g int32
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	base.MemoryFill(m, a+12, d, int32(68))
	*(*int32)(unsafe.Add(c, uint32(a)+44)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 2
	if l2 != 0 {
		e = 4
	} else {
		e = d
	}
	*(*uint8)(unsafe.Add(c, uint32(a)+12)) = uint8(e)
	m.StepsLeft = b - 1
	f = Fn2933(m, l0, 7, 0, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if f != 0 {
		g = f
	} else {
		if l2 == 0 {
		} else {
			j = *(*int32)(unsafe.Add(c, uint32(a)+68))
			*(*int32)(unsafe.Add(c, uint32(l2))) = j
		}
		k = *(*int32)(unsafe.Add(c, uint32(a)+72))
		g = k
	}
	m.G0 = a + 80
	m.StepsLeft = b
	return g
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, a, e, j, f, g, k, l, n, o, p, h int32
	d = 0
	i = m.G0
	a = i - 80
	m.G0 = a
	base.MemoryFill(m, a+12, d, int32(68))
	if l2 != 0 {
		e = 2
	} else {
		e = d
	}
	j = e | base.B2i32(l3 != 0)
	*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(j)
	if l1 != 0 {
		f = 6
	} else {
		f = 5
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	m.StepsLeft = c - 1
	g = Fn2933(m, l0, 7, 0, a+8)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if g != 0 {
		h = g
	} else {
		if l3 == 0 {
		} else {
			l = *(*int32)(unsafe.Add(b, uint32(a)+56))
			*(*int32)(unsafe.Add(b, uint32(l3))) = l
			n = *(*int32)(unsafe.Add(b, uint32(a)+60))
			*(*int32)(unsafe.Add(b, uint32(l4))) = n
		}
		if l2 == 0 {
		} else {
			o = *(*int32)(unsafe.Add(b, uint32(a)+64))
			*(*int32)(unsafe.Add(b, uint32(l2))) = o
		}
		p = *(*int32)(unsafe.Add(b, uint32(a)+72))
		h = p
	}
	m.G0 = a + 80
	m.StepsLeft = c
	return h
}
func Fn711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, B, g, C, h, D, n, i, E, j, c, o, p, q, r int32
	var k, s, t, u, l, v, w, F, e, x, G, f, H, I, J, K int32
	var L, y, z int32
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B != 0 {
		goto d
	}
	x = l0 - l0
e:
	G = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	f = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	I = Fn5225(m, 11164924, f, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if K&64 != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)))
	y = L + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = y
	if y == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, f)
		b = m.M
		a = m.StepsLeft
	}
f:
	m.G0 = d + 16
	if I != 0 {
		goto g
	}
	z = -1
h:
	m.StepsLeft = a
	return z
b:
	x = e - l0
	goto e
a:
	o = c + -5
	p = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	k = p + q
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = k
		goto i
	}
	u = r
	l = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 0 {
		u = w
		l = l + v
		goto j
	}
	e = w
	goto b
d:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	n = 3
	i = l0 + n
	if i&n == 0 {
		c = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
	goto a
c:
	m.StepsLeft = a
	return 0
g:
	z = 0
	goto h
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, j, k, l, c, e, n, f, g int32
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	d = h & 1
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn5420(m, 28)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
d:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l4 != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn5420(m, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, e, l1, l2)
e:
	f = 1
	g = e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+21)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	k = Fn5391(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = base.B2i32(l3 != 0)
	g = l1
	goto f
}
func Fn727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, f, j, k, l, g int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4841(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
f:
	if l1 == 0 {
		g = l0
		goto g
	}
	m.StepsLeft = b - 1
	Fn722(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
g:
	m.StepsLeft = b
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn758(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	_, _, _, _, _, _ = e, g, i, n, p, r
	d = m.G0
	c = d - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn2725(m, 8580003, 94)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn2725(m, 8549898, 43)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2725(m, 8573540, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn756(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8555299
	m.StepsLeft = a - 1
	Fn750(m, 8535112, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn2725(m, 8549712, 59)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn2725(m, 8573548, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2725(m, 8579975, 27)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn771(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, c, D, h, E, i, F, o, j, G, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, H, f, e, g, I, y, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	C = 0
	c = *(*int32)(unsafe.Add(b, _consts[73]))
	if c == C {
		goto e
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto h
	}
	base.MemoryCopy(m, z, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	p = d + -5
	q = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn773(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, c, D, h, E, i, F, o, j, G, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, H, f, e, g, I, y, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	C = 0
	c = *(*int32)(unsafe.Add(b, _consts[74]))
	if c == C {
		goto e
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto h
	}
	base.MemoryCopy(m, z, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	p = d + -5
	q = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, c, D, h, E, i, F, o, j, G, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, H, f, e, g, I, y, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	C = 0
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	if c == C {
		goto e
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto h
	}
	base.MemoryCopy(m, z, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	p = d + -5
	q = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn782(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, d, g, h, i, e, j, k, l, n int32
	var o, p int64
	var q float64
	f = m.G0
	b = f - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	d = b + 16
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_extend_i32_s(g - h)
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = i
	e = 1
	m.StepsLeft = c - 1
	Fn779(m, b, b+16, e, e)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = c
		return float64(0)
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+20))
		l = *(*int32)(unsafe.Add(a, uint32(b)+56))
		n = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + (k - l) + n
	}
	m.StepsLeft = c - 1
	q = Fn7258(m, p, o)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 128
	m.StepsLeft = c
	return q
}
func Fn801(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, S, q, c, h, i, r, T, s, t, u, ar, as, U, V, W int32
	var X, Y, v, w, x, d, j, k, y, Z, z, A, B, at, au, aa int32
	var ab, ac, ad, ae, C, D, E, e, l, n, F, af, G, H, I, av int32
	var aw, ag, ah, ai, aj, ak, J, K, L, f, o, p, N, al, O, P int32
	var Q, ax, ay, am, an, ao, ap, aq, R, az int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if S == 32 {
		goto a
	}
	if 4294967290 < uint32(S+-14) {
		goto a
	}
	q = 8498593
	c = 2
	m.StepsLeft = a - 1
	h = Fn7221(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn7221(m, q)
	b = m.M
	a = m.StepsLeft
	if g != q {
		goto g
	}
	v = 0
c:
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = 8496205
	d = 2
	m.StepsLeft = a - 1
	j = Fn7221(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn7221(m, x)
	b = m.M
	a = m.StepsLeft
	if w != x {
		goto h
	}
	C = 0
d:
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = 8400917
	e = 2
	m.StepsLeft = a - 1
	l = Fn7221(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn7221(m, E)
	b = m.M
	a = m.StepsLeft
	if D != E {
		goto i
	}
	J = 0
e:
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = 8469661
	f = 2
	m.StepsLeft = a - 1
	o = Fn7221(m, K)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn7221(m, L)
	b = m.M
	a = m.StepsLeft
	if K != L {
		goto j
	}
	R = 0
f:
	if R != 0 {
		goto a
	}
b:
	az = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = az + 2
a:
	m.StepsLeft = a
	return
g:
	if uint32(h) < uint32(i) {
		goto k
	}
	r = i
l:
	if uint32(c) < uint32(r) {
		goto m
	}
	T = r
n:
	s = g
	t = q
	u = T
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	U = 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(as)+uint32(_consts[61]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[61]))))
	if V == W {
		s = s + U
		t = t + U
		u = u + -1
		goto o
	}
	v = V - W
	goto c
k:
	r = h
	goto l
m:
	T = c
	goto n
p:
	if uint32(c) < uint32(h) {
		goto q
	}
	X = h
r:
	if uint32(c) < uint32(i) {
		goto s
	}
	Y = i
t:
	v = X - Y
	goto c
q:
	X = c
	goto r
s:
	Y = c
	goto t
h:
	if uint32(j) < uint32(k) {
		goto u
	}
	y = k
v:
	if uint32(d) < uint32(y) {
		goto w
	}
	Z = y
x:
	z = w
	A = x
	B = Z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aa = 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[61]))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(at)+uint32(_consts[61]))))
	if ab == ac {
		z = z + aa
		A = A + aa
		B = B + -1
		goto y
	}
	C = ab - ac
	goto d
u:
	y = j
	goto v
w:
	Z = d
	goto x
z:
	if uint32(d) < uint32(j) {
		goto A
	}
	ad = j
B:
	if uint32(d) < uint32(k) {
		goto C
	}
	ae = k
D:
	C = ad - ae
	goto d
A:
	ad = d
	goto B
C:
	ae = d
	goto D
i:
	if uint32(l) < uint32(n) {
		goto E
	}
	F = n
F:
	if uint32(e) < uint32(F) {
		goto G
	}
	af = F
H:
	G = D
	H = E
	I = af
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto J
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aw)+uint32(_consts[61]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[61]))))
	if ah == ai {
		G = G + ag
		H = H + ag
		I = I + -1
		goto I
	}
	J = ah - ai
	goto e
E:
	F = l
	goto F
G:
	af = e
	goto H
J:
	if uint32(e) < uint32(l) {
		goto K
	}
	aj = l
L:
	if uint32(e) < uint32(n) {
		goto M
	}
	ak = n
N:
	J = aj - ak
	goto e
K:
	aj = e
	goto L
M:
	ak = e
	goto N
j:
	if uint32(o) < uint32(p) {
		goto O
	}
	N = p
P:
	if uint32(f) < uint32(N) {
		goto Q
	}
	al = N
R:
	O = K
	P = L
	Q = al
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	am = 1
	an = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[61]))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[61]))))
	if an == ao {
		O = O + am
		P = P + am
		Q = Q + -1
		goto S
	}
	R = an - ao
	goto f
O:
	N = o
	goto P
Q:
	al = f
	goto R
T:
	if uint32(f) < uint32(o) {
		goto U
	}
	ap = o
V:
	if uint32(f) < uint32(p) {
		goto W
	}
	aq = p
X:
	R = ap - aq
	goto f
U:
	ap = f
	goto V
W:
	aq = f
	goto X
}
func Fn835(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, e, c, l, i, n, f, o, g, p, q, r, h int32
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == j {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		h = d
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn5196(m, 11164772, 8485008, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		goto a
	}
	f = 16
	o = m.G0
	g = o - f
	m.G0 = g
	m.StepsLeft = b - 1
	p = Fn626(m, g+12, i+f, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + f
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return q + 16
b:
	m.StepsLeft = b
	return h
a:
	h = 8533576
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		h = e
		goto b
	}
	goto a
	goto a
}
func Fn842(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, e, f, p, q, g, h, r, s, t, u int32
	var i, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn839(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3222(m, d, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l0 + -8
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto b
	}
	e = d + -8
	m.StepsLeft = b - 1
	f = Fn643(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, q, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == 0 {
		i = g
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn5425(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = r
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u
c:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
}
func Fn851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o int32
	_, _ = j, n
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn3115(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn5221(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	i = *(*int32)(unsafe.Add(b, uint32(l0+-20)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	j = Fn5232(m, d, 8483235, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn976(m, l0+-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5232(m, d, 8485030, 8, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, h, i, j, k, l, n, b int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0+-8))))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn858(m, l0, l1, 3, l3, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e == 11252440 {
		goto b
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		b = 1
		goto a
	default:
	}
	b = 0
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	l = Fn3169(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		b = l
		goto a
	}
c:
	m.StepsLeft = a
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(e)+8)))
	b = base.B2i32(k != 1)
	goto a
e:
	m.StepsLeft = a - 1
	i = Fn5140(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
	goto a
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, e, c, d, f, g, h, i, j, k, r, s, t, l, n int32
	var o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch p + -1 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	m.StepsLeft = a - 1
	s = Fn3147(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	o = s
g:
	m.StepsLeft = a
	return o
b:
	l = 0
	if l3 == l {
		o = l
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if r == 1937334628 {
		goto b
	}
	goto a
e:
	c = l1 + 16
	d = 8401557
	f = 6
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g != h {
		goto i
	}
	i = 1
	j = f + -1
	if j != 0 {
		c = c + i
		d = d + i
		f = j
		goto h
	}
	k = 0
j:
	if k != 0 {
		goto a
	}
	goto b
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	e = q + -100
	if 21 < uint32(e) {
		goto a
	}
	if int32(1)<<(uint(e)%32)&2130485 != 0 {
		goto b
	}
	goto a
i:
	k = g - h
	goto j
f:
	m.StepsLeft = a
	return 0
}
func Fn939(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, i, j, c, k, l, n, g, o, p, q, r, s, h int32
	var t, u int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = f + -8
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn908(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+-8))))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn908(m, l)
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
c:
	g = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	o = *(*int32)(unsafe.Add(b, uint32(c+-12)))
	if o != 2 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn819(m, e, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = p
e:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn644(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = h
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	r = Fn817(m, e, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto e
}
func Fn946(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i, j, k, l, n int32
	var o, p int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	switch c + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	l = Fn5425(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	goto f
c:
	o = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, j, k, l, n, o, p, q, r, s int32
	var h, d, e, i int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = f + -8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn908(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	h = base.I64_extend_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = d
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, o+72, int32(0), int32(104))
	m.StepsLeft = b - 1
	e = Fn595(m, h, d, d)
	a = m.M
	b = m.StepsLeft
	if 4 < e {
		goto c
	}
	i = e
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(p)+88)) = base.I64_extend_i32_s(l2)*7 + base.I64_extend_i32_s(l3) - i + -7
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn642(m, r, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	i = e + -7
	goto d
}
func Fn972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, B, e, c, q, W, h, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var l, aL, X, C, aM, Y, D, aN, Z, E, aO, aa, F, aP, ab, G int32
	var aQ, ac, ad, aR, H, ae, aS, af, ag, t, aT, I, aU, aV, u, J int32
	var K, ah, f, d, r, ai, i, aW, aX, aY, aZ, a0, a1, a2, a3, n int32
	var a4, aj, L, a5, ak, N, a6, al, O, a7, am, P, a8, an, Q, a9 int32
	var ao, ap, ba, R, aq, bb, ar, as, v, bc, S, bd, be, w, bf, bg int32
	var bh, j, bi, o, bj, x, bk, y, bl, z, bm, T, p, at, au, av int32
	var aw, U, ax, ay, az, V, aA, aB, bn, s, aC, bo, bp, bq, k int32
	g = 0
	A = 8483235
	B = 13
	e = 5381
	c = g
	q = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = B + q
	if uint32(W) < 8 {
		goto s
	}
	h = 33
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	e = (((((((e*h+aD)*h+aE)*h+aF)*h+aG)*h+aH)*h+aI)*h+aJ)*h + aK
	c = c + 8
	q = q + -8
	goto r
a:
	m.StepsLeft = b
	return k
t:
	if u == 0 {
		k = g
		goto a
	}
	J = 8485030
	K = 8
	ah = 0
	f = 5381
	d = ah
	r = ah
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = K + r
	if uint32(ai) < 8 {
		goto v
	}
	i = 33
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
	f = (((((((f*i+aW)*i+aX)*i+aY)*i+aZ)*i+a0)*i+a1)*i+a2)*i + a3
	d = d + 8
	r = r + -8
	goto u
s:
	l = A - q
	switch W {
	default:
		H = e
	case 1:
		goto w
	case 2:
		ab = e
		G = l
		goto f
	case 3:
		goto x
	case 4:
		Z = e
		E = l
		goto g
	case 5:
		goto y
	case 6:
		X = e
		C = l
		goto h
	case 7:
		goto z
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = ae + (aS|H)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != -1 {
		goto C
	}
	u = 0
D:
	goto t
i:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	H = ac*33 + aR
	goto A
f:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ac = ab*33 + aQ
	ad = G + 1
	goto i
j:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ab = aa*33 + aP
	G = F + 1
	goto f
g:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	aa = Z*33 + aO
	F = E + 1
	goto j
k:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	Z = Y*33 + aN
	E = D + 1
	goto g
h:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	Y = X*33 + aM
	D = C + 1
	goto k
z:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	X = e*33 + aL
	C = A - q + 1
	goto h
w:
	ac = e
	ad = l
	goto i
x:
	aa = e
	F = l
	goto j
y:
	Y = e
	D = l
	goto k
C:
	t = ae + ag
	aT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aT != H|-2147483648 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if I == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aU != B {
		goto d
	}
	m.StepsLeft = b - 1
	aV = Fn7207(m, I+16, A, B)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		u = t
		goto D
	}
d:
	af = t + 12
	goto B
E:
	if w == 0 {
		k = g
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bf != 4 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bg+-4) < 4294967293 {
		k = g
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bh != 6 {
		k = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = j + 16
	if o&3 == 0 {
		p = o
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bj != 0 {
		goto F
	}
	aC = o - o
G:
	if bi != aC {
		k = g
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bp = Fn969(m, bo, j, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto H
	}
	k = bp
	goto a
v:
	n = J - r
	switch ai {
	default:
		R = f
	case 1:
		goto I
	case 2:
		an = f
		Q = n
		goto l
	case 3:
		goto J
	case 4:
		al = f
		O = n
		goto m
	case 5:
		goto K
	case 6:
		aj = f
		L = n
		goto n
	case 7:
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = aq + (bb|R)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != -1 {
		goto O
	}
	w = 0
P:
	goto E
o:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	R = ao*33 + ba
	goto M
l:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ao = an*33 + a9
	ap = Q + 1
	goto o
p:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	an = am*33 + a8
	Q = P + 1
	goto l
m:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	am = al*33 + a7
	P = O + 1
	goto p
q:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	al = ak*33 + a6
	O = N + 1
	goto m
n:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ak = aj*33 + a5
	N = L + 1
	goto q
L:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	aj = f*33 + a4
	L = J - r + 1
	goto n
I:
	ao = f
	ap = n
	goto o
J:
	am = f
	P = n
	goto p
K:
	ak = f
	N = n
	goto q
O:
	v = aq + as
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bc != R|-2147483648 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if S == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bd != K {
		goto e
	}
	m.StepsLeft = b - 1
	be = Fn7207(m, S+16, J, K)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		w = v
		goto P
	}
e:
	ar = v + 12
	goto N
c:
	aC = s - o
	goto G
b:
	at = p + -5
	au = p + -4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	U = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = U
		goto Q
	}
	az = aw
	V = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bn != 0 {
		az = aB
		V = V + aA
		goto R
	}
	s = aB
	goto c
F:
	x = j + 17
	if x&3 == 0 {
		p = x
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bk == 0 {
		s = x
		goto c
	}
	y = j + 18
	if y&3 == 0 {
		p = y
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bl == 0 {
		s = y
		goto c
	}
	z = j + 19
	if z&3 == 0 {
		p = z
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bm == 0 {
		s = z
		goto c
	}
	T = j + 20
	if T&3 != 0 {
		s = T
		goto c
	}
	p = T
	goto b
H:
	m.StepsLeft = b
	return 0
}
func Fn978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, c, j, k, l, e, n, o, p, f, g, q, r, s int32
	var t int32
	h = 0
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = h
d:
	m.StepsLeft = b - 1
	n = Fn3463(m, j, e, 8526769, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	g = f + -24
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn908(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
	goto d
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn976(m, g, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1004(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, o, p, c, E, h, F, i, G, q, j, H, k, d, r int32
	var s, t, u, l, v, w, x, n, y, z, I, f, e, g, J, A int32
	var B, K int32
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, _consts[95]))
	if o != 0 {
		p = o
		goto e
	}
	p = 9004296
e:
	c = *(*int32)(unsafe.Add(b, uint32(p)))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	A = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = A
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	B = g + 16
	if e == A {
		goto h
	}
	base.MemoryCopy(m, B, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(B+e))) = uint8(K)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	r = d + -5
	s = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	l = s + t
	v = *(*int32)(unsafe.Add(b, uint32(l)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = l
		goto i
	}
	x = u
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if I != 0 {
		x = z
		n = n + y
		goto j
	}
	f = z
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		f = i
		goto b
	}
	q = 3
	j = c + q
	if j&q == 0 {
		d = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if H == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn1007(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, o, D, c, E, h, F, i, G, p, j, H, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, I, f, e, g, J, z int32
	var A, K int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	o = Fn873(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(o)))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	z = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	A = g + 16
	if e == z {
		goto h
	}
	base.MemoryCopy(m, A, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(A+e))) = uint8(K)
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	q = d + -5
	r = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	l = r + s
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = l
		goto i
	}
	w = t
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if I != 0 {
		w = y
		n = n + x
		goto j
	}
	f = y
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		f = i
		goto b
	}
	p = 3
	j = c + p
	if j&p == 0 {
		d = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if H == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn1018(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, e, p, c, f, q, g, h, i, j, r, k, s, l, t int32
	var u, n, v, w int32
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == d {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	g = c
	h = d
	i = c
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = l0 + 16
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	t = Fn1013(m, s+-32, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	n = 0
	m.StepsLeft = a - 1
	Fn5351(m, n, 8409563, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	g = 1
	h = 9
	i = f
	j = 6
	goto c
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn1019(m, k, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1019(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, g, e, i, p, q, j, c, k, f, r, s, t, u, v int32
	var l, w, d, x, h, y, z int32
	var A int64
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = n
	e = o
	i = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p&4 == 0 {
		goto g
	}
	j = e + 16
	c = i
h:
	if c == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if k == 0 {
		goto c
	}
	if k == 10 {
		goto c
	}
	f = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch r + -3 {
	case 0:
		goto i
	default:
		d = f
	case 2:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 8:
		goto m
	case 13:
		goto n
	case 15:
		goto o
	}
a:
	h = d
d:
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn923(m, y, c, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto p
	}
c:
	g = g + -1
	e = j
	i = c
	goto e
f:
	m.StepsLeft = a
	return
g:
	q = *(*int32)(unsafe.Add(b, uint32(e)+20))
	j = e + 24
	c = q
	goto h
b:
	h = 1
	goto d
o:
	m.StepsLeft = a - 1
	x = Fn7207(m, c+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(x == 0)
	goto d
n:
	l = 16
	m.StepsLeft = a - 1
	w = Fn7207(m, c+l, 8481339, l)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(w == 0)
	goto a
m:
	m.StepsLeft = a - 1
	v = Fn7207(m, c+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	d = f
	goto a
l:
	A = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if A == 7809653462537629289 {
		goto b
	}
	d = f
	goto a
i:
	m.StepsLeft = a - 1
	u = Fn7207(m, c+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	d = f
	goto a
k:
	m.StepsLeft = a - 1
	t = Fn7207(m, c+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	d = f
	goto a
j:
	m.StepsLeft = a - 1
	s = Fn7207(m, c+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		d = f
		goto a
	}
	goto b
p:
	m.StepsLeft = a
	return
}
func Fn1025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, j, k, l, c int32
	var f, g, h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(b+-20)))
	if d == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		l = *(*int32)(unsafe.Add(a, uint32(b+-12)))
		c = base.B2i32(l <= k)
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b+-24)))
		f = *(*int64)(unsafe.Add(a, uint32(e)+176))
		g = *(*int64)(unsafe.Add(a, uint32(d)+176))
		if f != g {
			c = base.B2i32(g <= f)
		} else {
			h = *(*int64)(unsafe.Add(a, uint32(d)+48))
			i = *(*int64)(unsafe.Add(a, uint32(e)+48))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b+-6))))
			if j != 1 {
				c = base.B2i32(h <= i)
			} else {
				c = base.B2i32(h < i)
			}
		}
	}
	return 0 - c
}
func Fn1030(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, i, j, g, h, k, l, n, o, p, c, q, r, s int32
	var t, u int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == d {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn644(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = j
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	Fn908(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	n = Fn646(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1029(m, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn1024(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn1042(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	base.MemoryCopy(m, int32(11165468), int32(10147600), int32(104))
	b = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = 294
	*(*int32)(unsafe.Add(a, _consts[98])) = 295
	*(*int32)(unsafe.Add(a, _consts[99])) = 296
	*(*int32)(unsafe.Add(a, _consts[100])) = 297
	*(*int32)(unsafe.Add(a, _consts[101])) = 298
	*(*int32)(unsafe.Add(a, _consts[102])) = 299
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 300
	return
}
func Fn1050(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, d, h, g, l, e, n, o, b, i, p, q, r, j, s int32
	f = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == f {
		b = f
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn5196(m, h, 8487764, 27)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		b = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 6 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8389367
	if b != 0 {
		goto d
	}
	i = 8449676
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8452281, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	j = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	i = b + 16
	goto e
c:
	m.StepsLeft = c
	return
}
func Fn1051(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, d, h, g, l, e, n, o, b, i, p, q, r, j, s int32
	f = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == f {
		b = f
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn5196(m, h, 8487764, 27)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		b = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 6 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b != 0 {
		goto d
	}
	i = 8449676
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn5351(m, 0, 8452281, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	j = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	i = b + 16
	goto e
c:
	m.StepsLeft = c
	return
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b int32
	var d, r, c, h, i, e, j, k, l, n, o, p, f, s, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = 32
	h = 1132846948
	i = int64(uint64(d) >> (uint(c) % 64))
	e = 4294967295
	j = 2681009733
	k = d & e
	l = j * k
	n = int64(uint64(l)>>(uint(c)%64)) + j*i
	o = n&e + h*k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2549297995355413924*d + r*4865540595714422341 + h*i + int64(uint64(n)>>(uint(c)%64)) + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = o<<(uint(c)%64) | l&e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	f = p + 1442695040888963407
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = s + base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(p))) + 6364136223846793005
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_rotr(g^f, int64(uint64(g)>>58))
	m.G0 = b + 16
	return
}
func Fn1179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, q, h, r, i, j, s, t, k, l, n int32
	var o, p, u, c, d float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q < f {
		goto f
	}
	h = -1
g:
	m.StepsLeft = a
	return h
a:
	if base.F64_eq(c, d) != 0 {
		goto h
	}
	if base.F64_lt(c, d) != 0 {
		goto i
	}
	k = 1
j:
	m.StepsLeft = a
	return k
k:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = o
	d = base.F64_convert_i32_s(t)
	goto a
b:
	m.StepsLeft = a - 1
	u = Fn143(m, j+16, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	c = p
	d = u
	goto a
d:
	m.StepsLeft = a - 1
	o = Fn143(m, e+16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		goto k
	}
	j = i
	p = o
	goto b
e:
	j = g
	p = base.F64_convert_i32_s(f)
	goto b
f:
	h = 1
	goto g
c:
	m.StepsLeft = a
	return 0
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
i:
	k = -1
	goto j
}
func Fn1234(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, H, r, I, k, s, J, t, u, v, w, K, c, L, x, g int32
	var y, z, N, A, B, O, C, D, E, l, d, n, P, F, h, o int32
	var Q, R, i, p, S, T, j, U, G, f, V, W, X, e int32
	q = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H == q {
		goto e
	}
	r = 1
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	k = 0
	t = k
	u = k
	v = q
	w = k
f:
	m.StepsLeft = a - 1
	Fn3421(m, v, u, 0, t, w)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	c = Fn1227(m, s, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	x = c + 32
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn5273(m, c, x)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto i
	}
	E = 0
j:
	if E == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if uint32(d) < uint32(l) {
		goto k
	}
	n = d
l:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = P & 4
	if F == 0 {
		goto m
	}
	h = d
	o = d<<4 | 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == h {
		e = 1
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q+o))))
	if R != 0 {
		j = h
		goto d
	}
	h = h + 1
	o = o + 16
	goto n
e:
	s = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((J+-7)&255) < 2 {
		goto g
	}
	t = 6
	u = 1
	v = 9
	w = s
	goto f
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
o:
	E = D
	goto j
i:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if y != 12 {
		A = g
		B = y
		goto p
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	A = z
	B = N
p:
	if B&255 != 0 {
		D = A
		goto q
	}
	m.StepsLeft = a - 1
	O = Fn5268(m, c, x)
	b = m.M
	a = m.StepsLeft
	C = 0
	if O == C {
		goto h
	}
	D = C
q:
	goto o
k:
	n = l
	goto l
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto c
d:
	if uint32(j) < uint32(l) {
		goto r
	}
	e = 1
	goto a
m:
	i = d
	p = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == i {
		e = 1
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+p))))
	if T != 0 {
		j = i
		goto d
	}
	i = i + 1
	p = p + 24
	goto s
r:
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
u:
	e = 4
	goto a
t:
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	G = U + j*24
	f = *(*int32)(unsafe.Add(b, uint32(G)+20))
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if V&64 == 0 {
		goto w
	}
	e = 6
	goto a
v:
	X = *(*int32)(unsafe.Add(b, uint32(G)+16))
	*(*int32)(unsafe.Add(b, uint32(l1))) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = W + 1
	e = 262
	goto a
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, c, j, g, e, d, k, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l3 + l4 + i
	m.StepsLeft = b - 1
	c = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == g {
	} else {
		base.MemoryCopy(m, e, l1+16, d)
	}
	if l4 == 0 {
	} else {
		k = 95
		*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(k)
	}
	h = l3 + 1
	if h == 0 {
	} else {
		base.MemoryCopy(m, e+d+l4, l2, h)
	}
	m.StepsLeft = b
	return 0
}
func Fn1352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, p, h, q, i, j, r, s, k, l int32
	var n, o, t, c, d float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if p < f {
		goto f
	}
	h = -1
g:
	m.StepsLeft = a
	return h
a:
	if base.F64_lt(c, d) != 0 {
		goto h
	}
	k = 1
i:
	if base.F64_eq(c, d) != 0 {
		goto j
	}
	l = k
k:
	m.StepsLeft = a
	return l
l:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = n
	d = base.F64_convert_i32_s(s)
	goto a
b:
	m.StepsLeft = a - 1
	t = Fn143(m, j+16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = o
	d = t
	goto a
d:
	m.StepsLeft = a - 1
	n = Fn143(m, e+16, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		goto l
	}
	j = i
	o = n
	goto b
e:
	j = g
	o = base.F64_convert_i32_s(f)
	goto b
f:
	h = 1
	goto g
c:
	m.StepsLeft = a
	return 0
h:
	k = -1
	goto i
j:
	l = 0
	goto k
}
func Fn1358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, u, i, L, N, v, j, k, w, d, c, g, x, e, O int32
	var P, Q, R, S, T, U, V, f, W, y, l, X, z, n, Y, A int32
	var o, Z, B, p, aa, C, q, ab, D, E, ac, r, F, ad, G, H int32
	var h, ae, s, af, ag, t, ah, I, ai int32
	var aj int64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == 1 {
		aj = *(*int64)(unsafe.Add(a, uint32(l1+-8)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.StepsLeft = b
		return
	}
	u = 0
	m.StepsLeft = b - 1
	i = Fn1372(m, 9194084, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9194084
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = N + 40
	j = 8481076
	k = 8
	w = 0
	d = 5381
	c = w
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = k + g
	if uint32(x) < 8 {
		goto k
	}
	e = 33
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	d = (((((((d*e+O)*e+P)*e+Q)*e+R)*e+S)*e+T)*e+U)*e + V
	c = c + 8
	g = g + -8
	goto j
i:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	m.StepsLeft = b
	return
l:
	if t == 0 {
		I = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ah
	goto b
k:
	f = j - g
	switch x {
	default:
		r = d
	case 1:
		goto m
	case 2:
		C = d
		q = f
		goto c
	case 3:
		goto n
	case 4:
		A = d
		o = f
		goto d
	case 5:
		goto o
	case 6:
		y = d
		l = f
		goto e
	case 7:
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	G = F + (ad|r)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != -1 {
		goto s
	}
	t = 0
t:
	goto l
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	r = D*33 + ac
	goto q
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	D = C*33 + ab
	E = q + 1
	goto f
g:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	C = B*33 + aa
	q = p + 1
	goto c
d:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = A*33 + Z
	p = o + 1
	goto g
h:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = z*33 + Y
	o = n + 1
	goto d
e:
	X = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = y*33 + X
	n = l + 1
	goto h
p:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))))
	y = d*33 + W
	l = j - g + 1
	goto e
m:
	D = d
	E = f
	goto f
n:
	B = d
	p = f
	goto g
o:
	z = d
	n = f
	goto h
s:
	h = F + H
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != r|-2147483648 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af != k {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn7207(m, s+16, j, k)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		t = h
		goto t
	}
a:
	G = h + 12
	goto r
}
func Fn1368(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = p
	d = m.G0
	c = d - 16
	m.G0 = c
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
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	h = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a - 1
	j = Fn3115(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5221(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn5240(m, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn1379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, f, d, j, g, h, k, l int32
	m.StepsLeft = a - 1
	c = Fn5419(m, l1, 2, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1 << 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = l0
	f = l1
	d = c + 16
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = 1
			h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			k = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[112]))))
			*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(k)
			l = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(h)>>4))+uint32(_consts[112]))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(l)
			e = e + g
			f = f + -1
			d = d + 2
			continue
		}
		break
		break
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(j)
	m.StepsLeft = a
	return c
}
func Fn1387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, d int32
	var p int64
	_, _ = f, k
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn1378(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[113]))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn1386(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn1378(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, 11165652)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(c)))
	d = l0 + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(l1), base.F64_convert_i32_s(l0)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(p)>>1)), float64(4.656612873077393e-10))))
	goto c
}
func Fn1528(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, k, l, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	h = *(*int32)(unsafe.Add(b, _consts[115]))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, _consts[116]))
	if d != 1 {
		e = d
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn1529(m, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[115]))
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[116]))
	e = l
d:
	f = e + -1
	*(*int32)(unsafe.Add(b, _consts[116])) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[117])) = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, h, i, l, c, e, f, g, n, o int32
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if d != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)))
		h = k
	} else {
		h = 0
	}
	m.StepsLeft = a - 1
	i = Fn1540(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	if i != 0 {
	} else {
		c = d
		e = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 0 {
				break
			}
			f = c + e<<2 + 8
			g = e
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(c)))
				if n <= g {
					break
				}
				*(*int32)(unsafe.Add(b, uint32(f))) = 0
				f = f + 4
				g = g + 1
				continue
				break
			}
			o = *(*int32)(unsafe.Add(b, uint32(c)+4))
			c = o
			e = 0
			continue
			break
		}
	}
	m.StepsLeft = a
	return i
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var j, a, b, g, i, k, h, e, l, n, f, o int32
	j = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = j + 28
	b = l1
	g = l1<<2 + 8
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = base.B2i32(a != 0)
	if b < 1018 {
		h = i
		goto b
	}
	if a == 0 {
		h = i
		goto b
	}
	k = *(*int32)(unsafe.Add(d, uint32(a)))
	if k == 1018 {
		goto d
	}
	h = 1
b:
	e = 0
	if b < e {
		f = e
		goto a
	}
	if h == 0 {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(a)))
	if l <= b {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(a+g)))
	f = n
a:
	m.StepsLeft = c
	return f
d:
	o = *(*int32)(unsafe.Add(d, uint32(a)+4))
	a = o
	b = b + -1018
	g = g + -4072
	goto c
}
func Fn1562(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, i, j, k, l, e, f, g int32
	h = *(*int32)(unsafe.Add(b, _consts[115]))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[118]))
	if d != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	c = Fn5393(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5199(m, c, 16, 80, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	k = *(*int32)(unsafe.Add(b, _consts[115]))
	if k != 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[119])) = c
	e = c
	f = 1
e:
	*(*int32)(unsafe.Add(b, _consts[118])) = f
	g = e
d:
	m.StepsLeft = a
	return g
c:
	l = *(*int32)(unsafe.Add(b, _consts[119]))
	e = l
	f = d + 1
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn1594(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, g, j, k, e, l, n, f, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l != 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if o != 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, q, r, e, b, h, i, g, j, f, k, l, s, t, n, o int32
	var p, u, v, w, x, y int32
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
b:
	e = 0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	f = i
a:
	if f != 0 {
		l = f
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto g
	}
	l = k
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n == b {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		goto i
	}
	p = l3
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
h:
	e = t + e
	goto c
d:
	if l4 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
k:
	if l5&2 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	w = Fn2944(m, l0, u+v, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto m
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + e
	m.StepsLeft = c
	return 2
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	f = g
	goto a
i:
	p = o
	goto j
m:
	m.StepsLeft = c
	return 0
}
func Fn1668(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, g, i, j, o, h, c, d, p, k, l, q, f int32
	e = 0
	if l0 == e {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(n) < 3 {
		f = e
		goto a
	}
	g = l0 + 17
	i = 36
	m.StepsLeft = a - 1
	j = Fn7212(m, g, i)
	b = m.M
	a = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o == i {
		goto b
	}
	h = 0
c:
	if h == 0 {
		f = e
		goto a
	}
	c = h - g
	m.StepsLeft = a - 1
	d = Fn5415(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	k = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	l = d + 16
	if c == k {
		goto e
	}
	base.MemoryCopy(m, l, g, c)
e:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(l+c))) = uint8(q)
	f = d
a:
	m.StepsLeft = a
	return f
b:
	h = j
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn1669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, g, l, n, d, h, o, i, p, j, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn1668(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		f = l1
		goto c
	}
	e = 0
	if c == e {
		d = e
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn5198(m, 11246732, c)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		d = e
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if l != 13 {
		d = e
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	d = n
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto a
	}
	if h&128 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	if d == 0 {
		f = l1
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if j == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		f = l1
		goto c
	}
f:
	f = d
c:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, h, i, j, k, g, l, n int32
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto c
	}
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(c) < 65 {
		goto e
	}
	m.StepsLeft = a - 1
	h = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, 64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	m.StepsLeft = a
	return 2
b:
	m.StepsLeft = a
	return 0
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
	g = 2
h:
	m.StepsLeft = a
	return g
f:
	c = c + -64
	goto d
a:
	m.StepsLeft = a
	return 0
g:
	g = 0
	goto h
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, e, l, a, f, d, g, n, h int32
	var i, o, j, p int64
	k = l1
	e = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = -1
	if l2 == e {
		d = f
	} else {
		i = *(*int64)(unsafe.Add(b, uint32(l2)))
		if 2147482 < uint64(i) {
			d = f
		} else {
			o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
			j = 1000
			p = base.I64_div_s(o, j)
			d = base.I32_wrap_i64(p + i*j)
		}
	}
	m.StepsLeft = c - 1
	g = Fn6926(m, a+8, 1, d)
	b = m.M
	c = m.StepsLeft
	n = int32(*(*int16)(unsafe.Add(b, uint32(a)+14)))
	m.G0 = a + 16
	if 0 < g {
		h = n
	} else {
		h = g
	}
	m.StepsLeft = c
	return h
}
func Fn1793(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, q, d, l, r, s, I, t, u, c, J, i, K, j, L, v int32
	var k, N, n, e, w, x, y, z, o, A, B, C, p, D, E, O int32
	var g, f, h, P, F, G, Q int32
	H = m.G0
	q = 1024
	d = H - q
	m.G0 = d
	m.StepsLeft = a - 1
	l = Fn7043(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn7221(m, l)
	b = m.M
	a = m.StepsLeft
	if uint32(r) < uint32(q) {
		goto c
	}
	s = 1023
	base.MemoryCopy(m, d, l, s)
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(I)
	u = 68
d:
	if u != 0 {
		goto e
	}
	c = d
f:
	if c&3 == 0 {
		e = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if J != 0 {
		goto g
	}
	f = c - c
h:
	m.StepsLeft = a - 1
	h = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	F = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	G = h + 16
	if f == F {
		goto j
	}
	base.MemoryCopy(m, G, c, f)
j:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(G+f))) = uint8(Q)
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
k:
	u = 0
	goto d
c:
	t = r + 1
	if t == 0 {
		goto l
	}
	base.MemoryCopy(m, d, l, t)
l:
	goto k
e:
	c = 8439109
	goto f
b:
	f = g - c
	goto h
a:
	w = e + -5
	x = e + -4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(b, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto m
	}
	C = z
	p = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O != 0 {
		C = E
		p = p + D
		goto n
	}
	g = E
	goto b
g:
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		g = j
		goto b
	}
	v = 3
	k = c + v
	if k&v == 0 {
		e = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N == 0 {
		g = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		g = n
		goto b
	}
	e = n
	goto a
i:
	m.StepsLeft = a
	return 0
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, e, l, a, f, d, g, n, h int32
	var i, o, j, p int64
	k = l1
	e = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = -1
	if l2 == e {
		d = f
	} else {
		i = *(*int64)(unsafe.Add(b, uint32(l2)))
		if 2147482 < uint64(i) {
			d = f
		} else {
			o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
			j = 1000
			p = base.I64_div_s(o, j)
			d = base.I32_wrap_i64(p + i*j)
		}
	}
	m.StepsLeft = c - 1
	g = Fn6926(m, a+8, 1, d)
	b = m.M
	c = m.StepsLeft
	n = int32(*(*int16)(unsafe.Add(b, uint32(a)+14)))
	m.G0 = a + 16
	if 0 < g {
		h = n
	} else {
		h = g
	}
	m.StepsLeft = c
	return h
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = n, s
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+l2<<3+20)))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, l3, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	q = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[121])))
	r = *(*int32)(unsafe.Add(a, uint32(p+q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	m.StepsLeft = b - 1
	s = Fn3405(m, o, 0, 8500694, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn1838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto a
	}
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if g != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e == h {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = f
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var o, d, e, p, q, A, B, i, r, s, j, c, k, f, t, u int32
	var v, w, g, h, x, y, C, l, z, n int32
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	o = 0
	m.StepsLeft = a
	return base.B2i32(l0 != o) - base.B2i32(l1 != o)
d:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto e
	}
	if d != 0 {
		goto f
	}
e:
	p = 0
	m.StepsLeft = a
	return base.B2i32(e != p) - base.B2i32(d != p)
f:
	q = 1
	A = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = B - e
	r = d - A + i
	if 0 < r {
		n = q
		goto a
	}
	if 0 <= r {
		goto g
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return n
g:
	if i != 0 {
		goto h
	}
	l = 0
i:
	if 0 < l {
		n = q
		goto a
	}
	if l != 0 {
		goto j
	}
	z = 0
k:
	n = z
	goto a
h:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if s != 0 {
		goto l
	}
	x = d
	y = 0
m:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	l = y - C
	goto i
l:
	j = e + 1
	c = d
	k = i + -1
	f = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f&255 != t {
		g = c
		h = f
		goto b
	}
	if t == 0 {
		g = c
		h = f
		goto b
	}
	if k == 0 {
		g = c
		h = f
		goto b
	}
	u = 1
	v = c + u
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w != 0 {
		j = j + u
		c = v
		k = k + -1
		f = w
		goto n
	}
	g = v
	h = 0
b:
	x = g
	y = h & 255
	goto m
j:
	z = -1
	goto k
}
func Fn1858(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, n, e, f, o, g, p, h, q, i, r, j, k, s, l, d int32
	if l0 == 0 {
		goto b
	}
	if uint32(l1) <= uint32(l0) {
		goto b
	}
	a = l0 + 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(a) {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a+-2))))
	if n != 37 {
		goto d
	}
	e = 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(a+-1))))
	if uint32((f+-97)&255) < 6 {
		d = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32((o+-97)&255) < 6 {
		d = e
		goto a
	}
	g = (f + -48) & 255
	if 54 < uint32(g) {
		h = 0
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[122]))))
	h = p
e:
	q = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	i = (q + -48) & 255
	if 54 < uint32(i) {
		j = 0
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[122]))))
	j = r
f:
	k = h&255<<4 + j&255 + -45
	if 81 < uint32(k) {
		l = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[123])))
	l = s
g:
	if l != 0 {
		d = e
		goto a
	}
d:
	a = a + 1
	goto c
a:
	m.StepsLeft = c
	return d
b:
	d = 0
	goto a
}
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, c, n, o, p, q, b int32
	switch l1 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
f:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(b)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = l<<(uint(c)%32) + n
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	b = p<<(uint(c)%32) + q
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = j<<4 + k
	goto a
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = g<<4 + h
	goto a
b:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = e
	goto a
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l2) {
		goto c
	}
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a
	return d
d:
	d = 0
	goto a
c:
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		d = b
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn1901(m, l0, b, l2, l3)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if c != 0 {
		b = c
		goto b
	}
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, x, y, z, A, B, C, D, n, g, e, o, d, E, f int32
	var s, i, F, t, j, k, G, h, u, l, H, v, w, I, c, J int32
	var K, L, N, O, p int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l2, 4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = B
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if g == 0 {
		p = q
		goto c
	}
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n)+20))
	E = m.G0
	f = E - 16
	m.G0 = f
	if g == 0 {
		c = e
		goto a
	}
	if o == 0 {
		c = e
		goto a
	}
	if uint32(d) <= uint32(o) {
		c = e
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(s)
	m.StepsLeft = b - 1
	i = Fn1876(m, f+12, o, d)
	a = m.M
	b = m.StepsLeft
	if i == s {
		c = e
		goto a
	}
	if uint32(d) <= uint32(i) {
		c = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F != 46 {
		c = e
		goto a
	}
	t = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, t, g)
	a = m.M
	b = m.StepsLeft
	j = 1
	m.StepsLeft = b - 1
	k = Fn1876(m, t, i+j, d)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		c = j
		goto a
	}
	if uint32(d) <= uint32(k) {
		c = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 46 {
		c = j
		goto a
	}
	h = 1
	u = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, u, g+h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1876(m, u, k+h, d)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		c = h
		goto a
	}
	if uint32(d) <= uint32(l) {
		c = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if H != 46 {
		c = h
		goto a
	}
	v = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, v, g+2)
	a = m.M
	b = m.StepsLeft
	w = 1
	m.StepsLeft = b - 1
	I = Fn1876(m, v, l+w, d)
	a = m.M
	b = m.StepsLeft
	if I != d {
		c = w
		goto a
	}
	m.StepsLeft = b - 1
	Fn1873(m, f+12, g+3)
	a = m.M
	b = m.StepsLeft
	c = 0
a:
	m.G0 = f + 16
	if c == 0 {
		p = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l2, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 0
	p = e
c:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b
	return 0
}
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, x, y, z, A, B, C, D, n, g, e, o, d, E, f int32
	var s, i, F, t, j, k, G, h, u, l, H, v, w, I, c, J int32
	var K, L, N, O, p int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l2, 4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = B
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if g == 0 {
		p = q
		goto c
	}
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n)+20))
	E = m.G0
	f = E - 16
	m.G0 = f
	if g == 0 {
		c = e
		goto a
	}
	if o == 0 {
		c = e
		goto a
	}
	if uint32(d) <= uint32(o) {
		c = e
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(s)
	m.StepsLeft = b - 1
	i = Fn1876(m, f+12, o, d)
	a = m.M
	b = m.StepsLeft
	if i == s {
		c = e
		goto a
	}
	if uint32(d) <= uint32(i) {
		c = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F != 46 {
		c = e
		goto a
	}
	t = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, t, g)
	a = m.M
	b = m.StepsLeft
	j = 1
	m.StepsLeft = b - 1
	k = Fn1876(m, t, i+j, d)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		c = j
		goto a
	}
	if uint32(d) <= uint32(k) {
		c = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 46 {
		c = j
		goto a
	}
	h = 1
	u = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, u, g+h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1876(m, u, k+h, d)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		c = h
		goto a
	}
	if uint32(d) <= uint32(l) {
		c = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if H != 46 {
		c = h
		goto a
	}
	v = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, v, g+2)
	a = m.M
	b = m.StepsLeft
	w = 1
	m.StepsLeft = b - 1
	I = Fn1876(m, v, l+w, d)
	a = m.M
	b = m.StepsLeft
	if I != d {
		c = w
		goto a
	}
	m.StepsLeft = b - 1
	Fn1873(m, f+12, g+3)
	a = m.M
	b = m.StepsLeft
	c = 0
a:
	m.G0 = f + 16
	if c == 0 {
		p = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l2, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 0
	p = e
c:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b
	return 0
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, n, f, o, d, z, e, g, p, i, A, q int32
	var j, k, B, h, r, l, C, s, t, D, c, E, F, G, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l2, 4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = w
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if f != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n)+20))
	z = m.G0
	e = z - 16
	m.G0 = e
	g = 1
	if f == 0 {
		c = g
		goto a
	}
	if o == 0 {
		c = g
		goto a
	}
	if uint32(d) <= uint32(o) {
		c = g
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(p)
	m.StepsLeft = b - 1
	i = Fn1876(m, e+12, o, d)
	a = m.M
	b = m.StepsLeft
	if i == p {
		c = g
		goto a
	}
	if uint32(d) <= uint32(i) {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 46 {
		c = g
		goto a
	}
	q = e + 12
	m.StepsLeft = b - 1
	Fn1873(m, q, f)
	a = m.M
	b = m.StepsLeft
	j = 1
	m.StepsLeft = b - 1
	k = Fn1876(m, q, i+j, d)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		c = j
		goto a
	}
	if uint32(d) <= uint32(k) {
		c = j
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if B != 46 {
		c = j
		goto a
	}
	h = 1
	r = e + 12
	m.StepsLeft = b - 1
	Fn1873(m, r, f+h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1876(m, r, k+h, d)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		c = h
		goto a
	}
	if uint32(d) <= uint32(l) {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 46 {
		c = h
		goto a
	}
	s = e + 12
	m.StepsLeft = b - 1
	Fn1873(m, s, f+2)
	a = m.M
	b = m.StepsLeft
	t = 1
	m.StepsLeft = b - 1
	D = Fn1876(m, s, l+t, d)
	a = m.M
	b = m.StepsLeft
	if D != d {
		c = t
		goto a
	}
	m.StepsLeft = b - 1
	Fn1873(m, e+12, f+3)
	a = m.M
	b = m.StepsLeft
	c = 0
a:
	m.G0 = e + 16
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l2, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 0
d:
	m.StepsLeft = b
	return 1
}
func Fn1926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn1855(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	if uint32(l1) < 64 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto b
}
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, e, i, c, d, n, j, k, o, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 0 {
		f = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		f = g
		goto b
	}
	c = i - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c == j {
		goto c
	}
	base.MemoryCopy(m, k, e, c)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(o)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, e, i, c, d, n, j, k, o, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		f = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		f = g
		goto b
	}
	c = i - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c == j {
		goto c
	}
	base.MemoryCopy(m, k, e, c)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(o)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, s, i int32
	_ = r
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 1 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn1908(m, l0, d, d, 9206484)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506939
		h = 11247104
		goto e
	default:
	}
	g = 8486273
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	r = Fn3385(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1908(m, l0, f, f+n, 9206484)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, k, l, g, n, o, c, h, i, p, q, r, j int32
	_ = q
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn1920(m, l0, f, f, 9206484)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	switch c {
	case 0:
		j = c
		goto d
	case 1:
		h = 8506907
		i = 11247104
		goto e
	default:
	}
	h = 8469498
	i = 11247100
e:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	q = Fn3385(m, p, h, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = -1
d:
	m.StepsLeft = a
	return j
b:
	g = d + 16
	m.StepsLeft = a - 1
	n = Fn1920(m, l0, g, g+e, 9206484)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, e, i, c, d, n, j, k, o, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if e == 0 {
		f = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if i == 0 {
		f = g
		goto b
	}
	c = i - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c == j {
		goto c
	}
	base.MemoryCopy(m, k, e, c)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(o)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, s, i int32
	_ = r
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 1 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn1922(m, l0, d, d, 9206484)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506738
		h = 11247104
		goto e
	default:
	}
	g = 8391154
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	r = Fn3385(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1922(m, l0, f, f+n, 9206484)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, e, i, c, d, n, j, k, o, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if e == 0 {
		f = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if i == 0 {
		f = g
		goto b
	}
	c = i - e
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c == j {
		goto c
	}
	base.MemoryCopy(m, k, e, c)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(o)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, f, n, o, p, c, g, h, q, r, s, i int32
	_ = r
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 1 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn1924(m, l0, d, d, 9206484)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
c:
	switch c {
	case 0:
		i = c
		goto d
	case 1:
		g = 8506835
		h = 11247104
		goto e
	default:
	}
	g = 8404274
	h = 11247100
e:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	r = Fn3385(m, q, g, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = -1
d:
	m.StepsLeft = a
	return i
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = e + 16
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	o = Fn1924(m, l0, f, f+n, 9206484)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, d, b, c, e, i, j, h int32
	if l0 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	g = 9206592
d:
	d = l0
	b = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	c = l0
	e = l1 + -1 + b
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		h = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(f, uint32(g+c&15))))
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(i)
	c = int32(uint32(c) >> 4)
	e = e + -1
	goto g
a:
	m.StepsLeft = a
	return h
b:
	if l2 != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
c:
	g = 9206624
	goto d
f:
	d = int32(uint32(d) >> 4)
	b = b + 1
	goto e
h:
	j = 48
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(j)
	h = 1
	goto a
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, i, j, k, g, h, l, n, o int32
	_ = k
	c = 0
	f = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if e != l2 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l2
e:
	m.StepsLeft = a - 1
	i = Fn1988(m, l0, d, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
c:
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
g:
	m.StepsLeft = a - 1
	n = Fn1988(m, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
d:
	k = base.B2i32(uint32(e) < uint32(l2))
	if uint32(e) < uint32(l2) {
		goto h
	}
	g = d
i:
	if uint32(e) < uint32(l2) {
		goto j
	}
	h = 8
k:
	c = g
	f = d + h
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	g = c
	goto i
j:
	h = 4
	goto k
f:
	if l3 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
l:
	m.StepsLeft = a
	return 0
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, f, g, h, d, e, i, j, x, y, k, z, l, n, A, o int32
	var B, C, c, p, q, D, E, r, F, s, t, G, u, H, I, J int32
	var v int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = w
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l3) {
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 15
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if 65535 < uint32(d) {
		goto e
	}
	if uint32(h+2) <= uint32(g) {
		c = d
		goto a
	}
f:
	goto d
a:
	if l1 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p+D))) = uint8(E)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(c)
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = J + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	f = v
	goto b
e:
	if uint32(g) < uint32(h+4) {
		goto f
	}
	e = int32(uint32(d+-65536)>>10) | 55296
	if l1 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(k+z))) = uint8(e)
j:
	c = d&1023 | 56320
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+B))) = uint8(C)
	goto j
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+G))) = uint8(c)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + t
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u+H))) = uint8(I)
	goto h
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, i, j, e, k, f, g, l, h, n, o int32
	b = l2
	if l1 == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + g
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(b)
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + g
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(o)
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(b)
	return
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, n, b, f, h, i, o, j, k, l, g int32
	if 127 < uint32(l3) {
		goto d
	}
	j = 1
	k = l3
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(k)
	g = j
c:
	return base.I32_extend8_s(g)
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(e+2) <= uint32(l2)) {
		g = 254
		goto c
	}
	if 65511 < uint32(l3) {
		b = 65535
		goto a
	}
	if 13277 < uint32(l3) {
		goto f
	}
	if 945 <= uint32(l3+-161) {
		goto g
	}
	c = -322
	d = 10929536
b:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+l3<<1+c))))
	b = n
a:
	f = b & 65535
	if f == 65535 {
		g = 255
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	h = 190
	i = base.I32_div_u_s(f&65535, h)
	o = i + -127
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	j = 2
	k = f - i*h + 65
	goto e
f:
	if uint32(l3) < 19968 {
		b = 65535
		goto a
	}
	if 55204 <= uint32(l3) {
		goto h
	}
	c = -39936
	d = 10941584
	goto b
g:
	if uint32(l3) <= 8212 {
		b = 65535
		goto a
	}
	c = -16426
	d = 10931440
	goto b
h:
	if uint32(l3) < 63744 {
		b = 65535
		goto a
	}
	if l3 == 65511 {
		b = 65535
		goto a
	}
	c = -127488
	d = 11012064
	goto b
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, e, i, j, k, f, g, l, h int32
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b) {
		h = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if i < 0 {
		goto d
	}
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = j
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l+g<<2))) = f
	goto c
a:
	m.StepsLeft = c
	return h
f:
	h = 15
	goto a
b:
	goto f
d:
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = k | 63232
	goto e
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, g, e, j, k, h, l, n, o, p, d int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = i - f
	g = c << 1
	if f != l2 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1958(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + c>>1<<2
	m.StepsLeft = a
	return d + c
c:
	m.StepsLeft = a - 1
	h = Fn1959(m, f, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn1961(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	if c == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, e, k, c)
	d = e
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn2251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, h, d, o, e, p, q, i, j, k, r, l, s, t int32
	var f int32
	if l3 == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return n
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(c) {
		f = g
		goto a
	}
	h = l3 + c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if uint32(h) <= uint32(o) {
		i = c
		j = d
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn1995(m, l1, d, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if e == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = q
	j = e
b:
	k = j + i
	if l3 == 0 {
		goto d
	}
	base.MemoryCopy(m, k, l2, l3)
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = r + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	f = k
a:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b
	return 0
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, c, h, d, n, e, o, p, i, j, q, k, r, s, t int32
	var u, f int32
	l = l2
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4294967293 < uint32(c) {
		f = g
		goto a
	}
	h = c + 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if uint32(h) <= uint32(n) {
		i = c
		j = d
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn1995(m, l1, d, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if e == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = p
	j = e
b:
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(l)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+k))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = t + u + -1
a:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b
	return 0
}
func Fn2275(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, g, e, h, f, a int32
	b = 0
	d = l1 - l0
	if uint32(d) < 2 {
		a = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 25 < uint32((g&223+-65)&255) {
		a = b
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if e == 124 {
		goto b
	}
	if e != 58 {
		a = b
		goto a
	}
b:
	if d == 2 {
		a = 1
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	f = h + -35
	if 57 < uint32(f&255) {
		a = 0
		goto a
	}
	a = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(f)&255) % 64)))
a:
	return a & 1
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, e, f, j, k, l, g, n, o, p, q, h int32
	var r int64
	_, _ = j, o
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
a:
	m.StepsLeft = b
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	o = Fn2248(m, l1, l2, g, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto e
	}
	h = 2
f:
	m.StepsLeft = b
	return h
g:
	m.StepsLeft = b - 1
	j = Fn2249(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = l
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		g = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(e) {
		goto g
	}
	f = e + 1
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, d, c, f)
	goto a
c:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto f
}
func Fn2279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, d, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2264(m, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	c = Fn1993(m, j, k+1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	if c != 0 {
		goto d
	}
	m.StepsLeft = b
	return 2
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = n + 1
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, c, o, d)
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	goto b
}
func Fn2280(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, j, f, k, l, c, n, o, d, e, p, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 7 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(j) < 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 25 < uint32((k&223+-65)&255) {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if l == 58 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n + -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		g = d
		goto d
	}
	e = d + -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 47 {
		d = e
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g - c
b:
	m.StepsLeft = b
	return
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, i, b, f, g, d, h, j, k, l, n int32
	_ = l
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(c, uint32(b)+11)) = uint8(e)
	if l2 != 0 {
		goto b
	}
	f = e
c:
	if l2 != 0 {
		goto d
	}
	g = b + 11
e:
	if l1 != 0 {
		d = l1
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(c, uint32(b)+20)) = 0
	d = b + 12
f:
	h = 1
	m.StepsLeft = a - 1
	j = Fn2260(m, d, l0, 0, g, f, h, h)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != b+12 {
		goto g
	}
	m.StepsLeft = a - 1
	l = Fn2257(m, d, 0)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	m.StepsLeft = a
	return j
b:
	f = l3
	goto c
d:
	g = l2
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, c, i, j, n, f, g, d, k, o, p, q, e int32
	_ = p
	h = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	i = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == h {
		f = i
		goto b
	}
	if j == 5 {
		f = i
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = base.B2i32(n == 7)
b:
	if f != 0 {
		e = h
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
c:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+50)) = uint8(g)
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(g)
	e = g
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
d:
	if l1 != 0 {
		d = l1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	d = c + 12
e:
	m.StepsLeft = a - 1
	k = Fn2260(m, d, l0, 0, l2, l3, 13, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if d != c+12 {
		e = k
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn2257(m, d, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = k
		goto a
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, j, b, k, g, h, d, i, l, n, o, e int32
	_ = n
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(c, uint32(b)+11)) = uint8(f)
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+64)))
	if k != 0 {
		e = f
		goto a
	}
	if l2 != 0 {
		goto c
	}
	g = 0
d:
	if l2 != 0 {
		goto e
	}
	h = b + 11
f:
	if l1 != 0 {
		d = l1
		goto g
	}
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(c, uint32(b)+20)) = 0
	d = b + 12
g:
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = 0
	m.StepsLeft = a - 1
	i = Fn2260(m, d, l0, 0, h, g, 17, 1)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != b+12 {
		e = i
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn2257(m, d, 0)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = i
a:
	m.G0 = b + 32
	m.StepsLeft = a
	return e
c:
	g = l3
	goto d
e:
	h = l2
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, d, o, e, p, q, r, c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch f + -1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		c = 0
	}
b:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	d = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8519247, 1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2302(m, l0+4, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, 8519224, 1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = Fn2301(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, g, h, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, z, A, n, g, o, h, p, q, e, B, c, r, C, s int32
	var t, D, u, E, F, i int32
	var v, w, x, j, y, k, d, G int64
	l = l3 + l5<<3
	v = 0
	if uint32(l1) < uint32(l2) {
		goto f
	}
	d = v
	c = 1
a:
	*(*int64)(unsafe.Add(b, uint32(l))) = d
	switch c {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	m.StepsLeft = a - 1
	t = Fn2262(m, l0, l1, 7)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if t != 0 {
		i = t
		goto c
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l)))
	if uint64(G) < 256 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn2262(m, l0, l1, 8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if u != 0 {
		i = u
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l4)))
	if F == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = l5
d:
	i = 0
c:
	m.StepsLeft = a
	return i
h:
	m.StepsLeft = a - 1
	r = Fn2262(m, l0, l1, 6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if r != 0 {
		goto i
	}
	s = 12
j:
	m.StepsLeft = a
	return s
f:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z != 48 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A|32 == 120 {
		goto k
	}
	n = 10110368
	w = 8
	g = f
l:
	o = 20
	if uint32(l2) <= uint32(g) {
		d = v
		c = o
		goto a
	}
	h = o
	p = n
	x = w
	q = g
m:
	j = 0
	e = q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(e) {
		d = j
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	y = int64(*(*uint8)(unsafe.Add(b, uint32(p+B))))
	if y != 255 {
		goto o
	}
	d = 0
	c = 1
	goto a
e:
	h = 0
	p = 10109728
	x = 10
	q = l1
	goto m
k:
	n = 10107264
	w = 16
	g = l1 + 2
	goto l
p:
	d = k
	c = h
	goto a
o:
	k = j*x + y
	if uint64(k) < 4294967296 {
		j = k
		e = e + 1
		goto n
	}
	goto p
b:
	m.StepsLeft = a
	return 0
i:
	s = r
	goto j
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, e, f, k, l, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c == e {
		goto c
	}
	base.MemoryCopy(m, f, i, c)
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(k)
	g = d
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	m.StepsLeft = b
	return 0
a:
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	g = l
	h = 6
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn2411(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, c, C, h, D, i, E, o, j, F, k, d, p, q, r int32
	var s, l, t, u, v, n, w, x, G, f, y, H, g, I, J, K int32
	var L, N, z, A int32
	B = m.G0
	e = B - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&3 == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if C != 0 {
		goto d
	}
	y = c - c
e:
	H = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	g = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(e))) = l0
	m.StepsLeft = a - 1
	J = Fn5225(m, 11247028, g, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if L&64 != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	z = N + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	if z == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, g)
		b = m.M
		a = m.StepsLeft
	}
f:
	m.G0 = e + 16
	if J != 0 {
		goto g
	}
	A = -1
h:
	m.StepsLeft = a
	return A
b:
	y = f - c
	goto e
a:
	p = d + -5
	q = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
	goto b
d:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	o = 3
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
c:
	m.StepsLeft = a
	return 0
g:
	A = 0
	goto h
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, o, h, e, p, q, y, ai, z, A, B, r, C, D, E, F int32
	var G, H, I, aj, J, K, ak, L, N, O, s, P, Q, R, S, T int32
	var U, al, am, an, ao, i, c, ap, t, V, W, aq, d, ar, k, as int32
	var l, at, X, n, au, u, f, Y, Z, aa, ab, v, ac, ad, ae, w int32
	var af, ag, av, j, g, aw, ah int32
	_ = aw
	x = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	o = x & 255
	if o != 0 {
		goto f
	}
	c = l1
a:
	if c == 0 {
		goto e
	}
	if c == l1 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c+-1))))
	if ap != 10 {
		goto e
	}
g:
	t = l0 + (c - l1)
	V = 10
	m.StepsLeft = a - 1
	W = Fn7212(m, c, V)
	b = m.M
	a = m.StepsLeft
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aq == V {
		goto h
	}
	d = 0
i:
	if d == 0 {
		goto j
	}
	if d&3 == 0 {
		f = d
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ar != 0 {
		goto k
	}
	g = d - d
l:
	aw = base.B2i32(g == 0)
	if g == 0 {
		goto m
	}
	base.MemoryCopy(m, c, d+1, g)
m:
	if g != 0 {
		base.MemoryCopy(m, t, t+(d-c)+1, g)
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
f:
	h = 0
	m.StepsLeft = a - 1
	e = Fn7211(m, l1, x)
	b = m.M
	a = m.StepsLeft
	if e == h {
		i = h
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if p != 0 {
		goto n
	}
	c = e
	goto a
c:
	c = i
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if q == 0 {
		i = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if y != 0 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = 8
	A = ai<<(uint(z)%32) | q
	B = o<<(uint(z)%32) | p
	if A != B {
		goto p
	}
	c = e
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if I == 0 {
		i = h
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	if aj != 0 {
		goto q
	}
	J = 8
	K = 16
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	L = 24
	N = I<<(uint(J)%32) | q<<(uint(K)%32) | ak<<(uint(L)%32)
	O = p<<(uint(K)%32) | o<<(uint(L)%32) | y<<(uint(J)%32)
	if N != O {
		goto r
	}
	c = e
	goto a
p:
	r = e
	C = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = r + 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(r+2))))
	F = E & 255
	if F == 0 {
		goto t
	}
	G = C<<8&65280 | F
	if G != B {
		r = D
		C = G
		goto s
	}
t:
	if E&255 != 0 {
		goto u
	}
	H = 0
v:
	c = H
	goto a
u:
	H = D
	goto v
q:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3)))
	if al == 0 {
		i = h
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+4)))
	if am != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	an = Fn7231(m, e, l2)
	b = m.M
	a = m.StepsLeft
	c = an
	goto a
r:
	s = e
	P = N
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = s + 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(s+3))))
	S = R & 255
	if S == 0 {
		goto y
	}
	T = (P | S) << 8
	if T != O {
		s = Q
		P = T
		goto x
	}
y:
	if R&255 != 0 {
		goto z
	}
	U = 0
A:
	c = U
	goto a
z:
	U = Q
	goto A
w:
	m.StepsLeft = a - 1
	ao = Fn7232(m, e, l2)
	b = m.M
	a = m.StepsLeft
	i = ao
	goto c
j:
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ah)
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ah)
	goto e
h:
	d = W
	goto i
d:
	g = j - d
	goto l
b:
	Y = f + -5
	Z = f + -4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	v = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(v)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = v
		goto B
	}
	ae = ab
	w = v
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	av = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if av != 0 {
		ae = ag
		w = w + af
		goto C
	}
	j = ag
	goto d
k:
	k = d + 1
	if k&3 == 0 {
		f = k
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if as == 0 {
		j = k
		goto d
	}
	l = d + 2
	if l&3 == 0 {
		f = l
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if at == 0 {
		j = l
		goto d
	}
	X = 3
	n = d + X
	if n&X == 0 {
		f = n
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if au == 0 {
		j = n
		goto d
	}
	u = d + 4
	if u&3 != 0 {
		j = u
		goto d
	}
	f = u
	goto b
}
func Fn2477(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	var i, j int64
	m.StepsLeft = b - 1
	c = Fn2805(m)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if e == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	if f != -1 {
		goto a
	}
c:
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, _consts[125])) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, _consts[126])) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, _consts[127])) = uint32(i)
	j = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, _consts[128])) = j
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[125])) = 65534
	*(*int32)(unsafe.Add(a, _consts[126])) = 65534
	goto a
}
func Fn2500(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, k, e, l, g, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, h, F, G, i, c, d, H, I int32
	var J int32
	var K int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 1 {
		goto c
	}
	f = 1
	m.StepsLeft = b - 1
	Fn3420(m, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch n + -1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
		i = 0
	}
l:
	c = i
a:
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	K = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	J = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	m.StepsLeft = b
	return
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	D = Fn4864(m, C)
	a = m.M
	b = m.StepsLeft
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[55]))
	if D == E {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+184))
	c = F
	goto a
j:
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+180))
	c = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	c = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	c = r
	goto a
d:
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	c = p
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(h)+188))
	i = G
	goto l
}
func Fn2506(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, j, d, k, g, l, c, n, o, p, q, e, r, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 1 {
		goto c
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	e = c
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	p = Fn5123(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto b
e:
	h = 6
	goto f
}
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, k, b, i, e, f, l, g, j, c, n int32
	h = 0
	k = m.G0
	b = k - 512
	m.G0 = b
	*(*uint8)(unsafe.Add(d, uint32(b)+499)) = uint8(h)
	i = -1
	e = l2
	f = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = int32(*(*uint8)(unsafe.Add(d, uint32(l7+e&int32(int64(i<<(uint(l6)%32))^int64(i))))))
		*(*uint8)(unsafe.Add(d, uint32(b+f+498))) = uint8(l)
		g = f + -1
		j = int32(uint32(e) >> (uint(l6) % 32))
		if j != 0 {
			e = j
			f = g
			continue
		}
		break
		break
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2539(m, l0, l1, b+g+499, l3, c, l4, l5, c-g, c, l8, c)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 512
	m.StepsLeft = a
	return
}
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, o, p, e, c, d, h, q, i, r, j int32
	var s int64
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	g = Fn5419(m, k, 16, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = p
	c = f
	d = o
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e == 0 {
			break
		}
		h = d + 8
		q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
		if q == 0 {
			j = c
		} else {
			i = g + c<<4
			r = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(i)+8)) = r
			s = *(*int64)(unsafe.Add(b, uint32(d)))
			*(*int64)(unsafe.Add(b, uint32(i))) = s
			j = c + 1
		}
		e = e + -1
		c = j
		d = d + (n<<1&8 ^ 24)
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return g
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, i, j, k, c, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	c = i
b:
	if l2 == 0 {
		f = c
		goto c
	}
	e = 16711935
	f = int32(uint32(base.I32_rotr(c&e, int32(8))|base.I32_rotr(c, int32(24))&e) >> (uint(32-l1<<3) % 32))
c:
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = f
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, l3, b+12, l1)
d:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	j = Fn5109(m, l0, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn2631(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, o, p, v, w, x, y, e, q, k, z, A, i, r, f int32
	var g, l, B, C, j, n, s, D, h, t, E, u, F, G int32
	_, _ = w, x
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	o = Fn7212(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if o == c {
		goto f
	}
	p = o - c
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+p))))
	if v != 0 {
		goto g
	}
f:
	m.StepsLeft = a - 1
	w = Fn7042(m, c)
	b = m.M
	a = m.StepsLeft
c:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn7239(m, D)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if t&64 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	u = E + -1
	*(*int32)(unsafe.Add(b, uint32(h))) = u
	if u != 0 {
		goto a
	}
	if t&128 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7239(m, h)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	m.StepsLeft = a
	return
e:
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = y + 16
	m.StepsLeft = a - 1
	q = Fn7212(m, e, 61)
	b = m.M
	a = m.StepsLeft
	if q == e {
		goto j
	}
	k = q - e
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	if z == 0 {
		goto k
	}
j:
	*(*int32)(unsafe.Add(b, _consts[60])) = 28
l:
	goto c
g:
	m.StepsLeft = a - 1
	x = Fn7040(m, c, p, 0)
	b = m.M
	a = m.StepsLeft
	goto c
k:
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	A = 0
	i = *(*int32)(unsafe.Add(b, _consts[131]))
	if i == A {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if r == 0 {
		goto b
	}
	f = i
	g = r
	l = i
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn7223(m, e, g, k)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g+k))))
	if C != 61 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7038(m, g, 0)
	b = m.M
	a = m.StepsLeft
	j = f
n:
	n = l + 4
	s = *(*int32)(unsafe.Add(b, uint32(n)))
	if s != 0 {
		f = j
		g = s
		l = n
		goto m
	}
	if n == j {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
b:
	goto l
d:
	if l == f {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = g
o:
	j = f + 4
	goto n
h:
	m.StepsLeft = a - 1
	Fn5416(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto a
	}
i:
	m.StepsLeft = a
	return
}
func Fn2683(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, f, l, c, n, o, d, p, q, e, r, s, g int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h != 0 {
		goto c
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if l&4 == 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c, o, int32(152))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	e = c
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	m.StepsLeft = b - 1
	Fn4818(m, e, r, s, g, k, j, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(u)
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn2734(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var h, a, g, e, i, j, k, l, f int32
	var d int64
	_ = j
	h = m.G0
	a = h - 48
	m.G0 = a
	g = -1
	e = *(*int32)(unsafe.Add(c, _consts[132]))
	if e == 0 {
		f = g
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(e)+4)))
	if i&16 == 0 {
		f = g
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(c, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(c, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(c, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(c, uint32(a)+16)) = d
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 2
	m.StepsLeft = b - 1
	j = Fn2729(m, e, a+12)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2730(m, a+12)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = a + 48
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, f, j, k, l, g, n int32
	m.StepsLeft = a - 1
	c = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = c + 16
	if l1 == d {
		goto c
	}
	base.MemoryCopy(m, e, l0, l1)
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(e+l1))) = uint8(i)
	m.StepsLeft = a - 1
	f = Fn2745(m, c, l3, l4&-61456)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = l2
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2748(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	k = Fn2744(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	e = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	i = Fn2743(m, 10146656, 22, 1391, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn2722(m, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = -1
	goto e
}
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, g, h, i, j, k, l, n, o, d int32
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	g = Fn3462(m, f, 8416209, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+28))
	j = *(*int32)(unsafe.Add(b, uint32(a)+20))
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	l = *(*int32)(unsafe.Add(b, uint32(a)+16))
	m.StepsLeft = c - 1
	n = Fn2696(m, i, j, k, l, 1)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	d = 3
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	d = 2
	goto d
}
func Fn2796(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, C, D, E, o, p, F, e, G, q, c, H, g, I, h, J int32
	var r, i, K, j, d, s, t, u, v, k, w, x, y, l, z, A int32
	var L, f, B, N, O, P int32
	n = *(*int32)(unsafe.Add(b, _consts[133]))
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 11248812)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C&1 == 0 {
		goto f
	}
e:
	if l0 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = 58
	m.StepsLeft = a - 1
	p = Fn7212(m, E, o)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if F == o {
		goto g
	}
	e = 0
h:
	if e == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(q)
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&3 == q {
		d = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		goto i
	}
	B = c - c
j:
	m.StepsLeft = a - 1
	Fn2797(m, c, B, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(G)
d:
	m.StepsLeft = a - 1
	Fn132(m, 11248812, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2778(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
g:
	e = p
	goto h
b:
	B = f - c
	goto j
a:
	s = d + -5
	t = d + -4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	k = t + u
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = k
		goto k
	}
	y = v
	l = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if L != 0 {
		y = A
		l = l + z
		goto l
	}
	f = A
	goto b
i:
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		f = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	r = 3
	i = c + r
	if i&r == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		f = j
		goto b
	}
	d = j
	goto a
}
func Fn2832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, g, h, c, p, d, q, r, s, f, t, i, u, j, k int32
	var l, v, w, x, y, n int32
	_ = t
	m.StepsLeft = b - 1
	e = Fn5400(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryFill(m, e+16, int32(0), int32(160))
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 34359738400
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if -1 < g {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 8
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	m.StepsLeft = b - 1
	c = Fn2922(m, 11157628, e, 0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn2831(m, d, 0)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f = s & 61440
	t = base.B2i32(f == 4096)
	if f == 4096 {
		goto e
	}
	i = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if f == 8192 {
		goto g
	}
	k = 32
h:
	if f == 4096 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i | u&-35 | l
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v&32 != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w | 1
	n = -1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	i = 2
	goto f
g:
	k = j
	goto h
i:
	l = j
	goto j
k:
	m.StepsLeft = b - 1
	x = Fn7174(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
	goto l
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, n, g, o, d, e, h, i, p, q, r, s, t, u int32
	var j int32
	var v, k int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l&32 != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn6840(m, f, 2, 8462360, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g < 0 {
		goto d
	}
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn6961(m, g, base.I64_extend_i32_s(l1), l2&255, d+8)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto e
	}
	if e == 76 {
		goto f
	}
	h = e
g:
	*(*int32)(unsafe.Add(b, _consts[60])) = h
	k = -1
h:
	m.G0 = d + 16
	i = base.I32_wrap_i64(k)
	if i == -1 {
		j = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return j
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	q = Fn7173(m, p, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	t = Fn7174(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = t
	j = q
	goto b
e:
	v = *(*int64)(unsafe.Add(b, uint32(d)+8))
	k = v
	goto h
f:
	h = 70
	goto g
}
func Fn2842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, h, i, s, t, u, v, j, k, l, w, e, f, n, o int32
	var g, p, q, c int32
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = -1
	m.StepsLeft = a - 1
	s = Fn562(m, l0, 0, d+12, 8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		c = i
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2837(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if -1 < k {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[60])) = 8
	l = -1
d:
	e = l
e:
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn6951(m, e)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto g
	}
	o = 0
h:
	c = o
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	w = *(*int32)(unsafe.Add(b, uint32(h)+4))
	e = w
	goto e
f:
	m.StepsLeft = a - 1
	g = Fn6962(m, e)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto i
	}
	q = 0
j:
	c = q
	goto a
g:
	if f == 76 {
		goto k
	}
	n = f
l:
	*(*int32)(unsafe.Add(b, _consts[60])) = n
	o = -1
	goto h
k:
	n = 8
	goto l
i:
	if g == 76 {
		goto m
	}
	p = g
n:
	*(*int32)(unsafe.Add(b, _consts[60])) = p
	q = -1
	goto j
m:
	p = 28
	goto n
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, l, n, o, d, e, p, q, r, c, f, s, t int32
	var u, g int32
	_ = u
	if l3&4096 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[134]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, 9206052, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	if l3&1024 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn2813(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
d:
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn7001(m, l1, d+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if e != -1 {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(b, _consts[60])) = 44
	c = p
f:
	m.G0 = d + 16
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn2922(m, 10146768, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn6921(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn6946(m, t)
	b = m.M
	a = m.StepsLeft
b:
	g = 0
g:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	q = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	r = Fn6989(m, e, q)
	b = m.M
	a = m.StepsLeft
	c = r
	goto f
}
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, d, l, f, n, o, e, g, h, p, q int32
	_ = p
	i = *(*int32)(unsafe.Add(a, _consts[135]))
	j = *(*int32)(unsafe.Add(a, _consts[136]))
	k = *(*int32)(unsafe.Add(a, _consts[137]))
	c = j
	d = k
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	if n != o {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = g
	h = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if h == g {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4841(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
a:
	c = c + (i<<1&8 ^ 24)
	d = d + -1
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, g, n, h, i, j, k, d, e, c int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l)+32))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g != -2 {
		c = g
		goto a
	}
b:
	h = -2
	switch l1 + h {
	case 0:
		goto d
	default:
		c = h
	case 3:
		goto e
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if l2 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d | 2
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = l2
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto g
	}
	k = j
h:
	m.StepsLeft = a
	return k
g:
	k = i
	goto h
f:
	e = 0
	if d&2 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d & -3
	c = e
	goto a
}
func Fn2958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, g, c, q, d, e, h, r, i, j, f, k, s, t, l, u int32
	var v, n, o int32
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = l0 + g
	e = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto d
	}
	f = 0
a:
	if f == -1 {
		o = -1
		goto e
	}
	k = *(*int32)(unsafe.Add(b, _consts[139]))
	if k != 0 {
		l = k
		goto f
	}
	m.StepsLeft = a - 1
	Fn2959(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[139]))
	l = t
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn5225(m, l, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto g
	}
	n = -1
h:
	o = n
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return o
d:
	h = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	r = Fn7074(m, h)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto i
	}
	i = -1
	j = h&255 + -43
	if 3 < uint32(j) {
		f = i
		goto a
	}
	if j == 1 {
		f = i
		goto a
	}
i:
	d = d + 1
	e = e + -1
	goto c
b:
	m.StepsLeft = a
	return 0
g:
	n = 0
	goto h
}
func Fn3009(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, g, d, j, h, e, f, k int32
	var l int64
	i = m.G0
	c = i - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g&8448 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g&16384 != 0 {
		goto b
	}
	h = 1
c:
	e = j + h
	f = d + -12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	l = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	Fn3010(m, c+8, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	e = e + -1
	f = f + 16
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = 2
	goto c
e:
	m.StepsLeft = a - 1
	Fn7239(m, d+-16)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	m.StepsLeft = a
	return
}
func Fn3039(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, d, e, f, i, g, j, k, l int32
	m.StepsLeft = c - 1
	b = Fn5399(m)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0+48, int32(52))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = e & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 262145
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if i != d {
		goto b
	}
	if e&67108864 == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 67371009
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1455
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
}
func Fn3057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, E, p, F, q, r, s, f, g, h, G, H, t, u, v, i int32
	var j, I, d, J, w, K, x, y, z, k, l, n, L, N, A, B int32
	var C, o, D, O, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, uint32(E)+260))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c != F {
		goto a
	}
	q = 16
	r = l1 + q
	s = p + q
	if r != s {
		goto f
	}
	i = 0
c:
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if I&2 != 0 {
		D = j
		goto d
	}
	e = j
b:
	m.StepsLeft = b
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = O
	goto b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	w = *(*int32)(unsafe.Add(a, uint32(J)+256))
	K = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d != K {
		e = l1
		goto b
	}
	x = 16
	y = l1 + x
	z = w + x
	if y != z {
		goto g
	}
	o = 0
e:
	if o != 0 {
		e = l1
		goto b
	}
	D = l0
	goto d
f:
	f = r
	g = s
	h = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))))
	if u == v {
		f = f + t
		g = g + t
		h = h + -1
		goto h
	}
	i = u - v
	goto c
i:
	i = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
g:
	k = y
	l = z
	n = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))))
	if B == C {
		k = k + A
		l = l + A
		n = n + -1
		goto j
	}
	o = B - C
	goto e
k:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, h, i, f, j, k, d int32
	var l, n int64
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h&33554431 != 0 {
		goto b
	}
	d = 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&33554431 == 0 {
		d = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	j = Fn3056(m, f, c+8, f, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3082(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, g, j, k, e, d, l, n, f, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 == 0 {
		goto d
	}
	d = 8406510
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + f
	m.StepsLeft = b - 1
	Fn5345(m, f, 8433349, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	if e&1 != 0 {
		d = 8495796
		goto b
	}
	if e&268435456 != 0 {
		d = 8461127
		goto b
	}
	d = 8416206
	goto b
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, d, e, o int32
	var p int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	m.StepsLeft = c - 1
	h = Fn4900(m, b+24, g)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b+d))) = h + d
	e = l2 + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n + d
	*(*int32)(unsafe.Add(a, uint32(b))) = k + d
	m.StepsLeft = c - 1
	Fn5345(m, 64, 8432324, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
}
func Fn3117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, d, p, q, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f == 86 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)+56))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b
	return i
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(k) < 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn124(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		m.StepsLeft = b
		return p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	m.StepsLeft = b
	return 0
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, d, j, k, c, l, n, o, p, q, r, e, s, t int32
	var g, u, v, w int32
	m.StepsLeft = a - 1
	h = Fn3131(m, l0)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		c = 1
		goto b
	}
	f = 0
	i = *(*int32)(unsafe.Add(b, _consts[5]))
	d = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if d == l3 {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j&-1073741824 != 1073741824 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn109(m, d)
	b = m.M
	a = m.StepsLeft
	if k == l3 {
		c = f
		goto b
	}
d:
	c = 1
b:
	if c != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if l&2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	Fn3137(m, o, l1, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return c
e:
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	e = 0
	m.StepsLeft = a - 1
	Fn4818(m, l2, l3, r, l4, e, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = t + -1
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3232(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return c
	}
c:
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5072(m, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3157(m *base.Module, l0 int32) {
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
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h + d
	*(*int32)(unsafe.Add(b, uint32(c))) = g + d
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8563047, c)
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
func Fn3165(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, n, o, p, g, h, i, v, j, w, q, d, r, s, x int32
	var k, f, e, t, y, l, z, A, B int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(u)+184))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[141]))
	if o != 0 {
		q = n
		d = o
		goto f
	}
	p = 11252760
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	if g != 0 {
		goto h
	}
	j = 0
d:
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = w
	d = j
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r == d {
		goto a
	}
	if q&4 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if s == 0 {
		k = r
		goto i
	}
	x = *(*int32)(unsafe.Add(b, uint32(s)+12))
	k = x
i:
	f = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto k
	}
	e = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = base.B2i32(e != 0)
	if e == k {
		l = t
		goto b
	}
	if e == 0 {
		l = t
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	e = y
	goto l
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
h:
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if v != 1 {
		j = i
		goto d
	}
	if i != 0 {
		j = i
		goto d
	}
m:
	p = g + 32
	goto g
e:
	m.StepsLeft = a - 1
	Fn3166(m, c, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = B | 256
	goto c
o:
	if l != 0 {
		goto a
	}
	goto e
p:
	z = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = z
	goto j
b:
	goto o
k:
	if f != d {
		goto p
	}
	l = 1
	goto b
n:
	m.StepsLeft = a
	return 0
}
func Fn3208(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, h, i, q, r, s, c, f, t, u, v, w, d, j int32
	var x, g, y, k, z, l, n int32
	o = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	e = Fn3205(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = -48
	i = e + h
	m.StepsLeft = b - 1
	Fn5260(m, i, l0+h, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	s = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	c = s
	f = r * 24
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn3174(m, u<<3, i|1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 10 {
		goto c
	}
	if j != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	l = z
	n = g
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = l + 1
b:
	c = c + 24
	f = f + -24
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return e
c:
	l = j
	n = d
	goto f
}
func Fn3212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var v, d, w, e, p, q, x, y, i, c, j, z, r, f, k, A int32
	var B, g, l, C, D, h, E, s, t, F, n, G, o, H, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = w + -48
	p = 12
	q = d + 8
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(x+y*p+4)))
	if uint32(c) < uint32(i) {
		goto e
	}
	j = c
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = z & 4
	if r == 0 {
		goto g
	}
	f = c
	k = c<<4 | 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == f {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	if B != 0 {
		h = f
		goto c
	}
	f = f + 1
	k = k + 16
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	if n == 3 {
		u = 1
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = G << 3
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	u = 776
	goto d
e:
	j = i
	goto f
a:
	n = 3
	goto b
c:
	if uint32(i) <= uint32(h) {
		goto a
	}
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
j:
	n = 2
	goto b
g:
	g = c
	l = c*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == g {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
	if D != 0 {
		h = g
		goto c
	}
	g = g + 1
	l = l + 24
	goto k
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = E + h*24
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(d+p))) = t
		n = 1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	goto j
}
func Fn3221(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	b = Fn5415(m, (e-int32(uint32(f^-1)>>30)&1)<<4+48)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	Fn3230(m, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if j&64 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(b+l<<4+40))) = 0
b:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
}
func Fn3230(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, d, i, j, e, k int32
	c = *(*int32)(unsafe.Add(a, _consts[143]))
	if c == -1 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if f&2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	h = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	*(*int32)(unsafe.Add(a, _consts[143])) = h >> 1
	e = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = l0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[144]))
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if d != i {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3231(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[144])) = d + 1
	e = d
	goto b
d:
	m.StepsLeft = b
	return
}
func Fn3256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, e, l, n, d, o, f, p int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto c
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
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[148]))
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if k != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	l = Fn3385(m, e, 8506228, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto a
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, f, i, j, k, l, g, n, o, c, p, q, d, r int32
	_, _ = i, n
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(h)+48))
	if e != 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	i = Fn3385(m, f, 8438609, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if l&16 != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	n = Fn3385(m, g, 8493780, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn5396(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn332(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10148720
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn3265(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, k, u, v, l, w, x, y, e, f, p, q, z, A, d int32
	var B, n, C, D, o, E, F, G, g, h, r, s, H, I, J, i int32
	var j int32
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+196)))
	k = int32(uint32(t&16) >> 4)
	if k != 0 {
		j = k
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+132))
	switch u {
	case 0:
		j = k
		goto a
	case 1:
		goto e
	default:
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+136))
	w = *(*int32)(unsafe.Add(b, uint32(l)+8))
	x = *(*int32)(unsafe.Add(b, uint32(l)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l)+20))
	e = y
	f = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = base.B2i32(e != p)
	if e == p {
		j = q
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	d = A
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+196)))
	n = int32(uint32(B&16) >> 4)
	if n != 0 {
		i = n
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+132))
	switch C {
	case 0:
		i = n
		goto b
	case 1:
		goto h
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+136))
	E = *(*int32)(unsafe.Add(b, uint32(o)+8))
	F = *(*int32)(unsafe.Add(b, uint32(o)+16))
	G = *(*int32)(unsafe.Add(b, uint32(o)+20))
	g = G
	h = F
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	s = base.B2i32(g != r)
	if g == r {
		i = s
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if H == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	J = Fn3265(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
j:
	g = g + -1
	h = h + (E<<1&8 ^ 24)
	goto i
a:
	m.StepsLeft = a
	return j
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	c = v
	goto d
c:
	e = e + -1
	f = f + (w<<1&8 ^ 24)
	goto f
k:
	if i != 0 {
		j = q
		goto a
	}
	goto c
b:
	goto k
h:
	D = *(*int32)(unsafe.Add(b, uint32(d)+136))
	d = D
	goto g
}
func Fn3280(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, i, j, g, k, l, n, h, o, p, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	if d != 0 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if i&8 == f {
		g = f
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = j
d:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	if l == k {
		goto e
	}
	h = 8397675
f:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	Fn5351(m, p, h, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = l0 + 48
	goto c
g:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8498672, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if n == 0 {
		goto g
	}
	h = 8501763
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn3307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, d, j, k, l, n, e, o int32
	var p, q int64
	_ = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(i)
	p = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	q = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = q
	d = 1
	m.StepsLeft = b - 1
	j = Fn180(m, c, 8554663, d, d, 16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3308(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, d, j, k, l, n, e, o int32
	var p, q int64
	_ = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(i)
	p = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	q = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = q
	d = 1
	m.StepsLeft = b - 1
	j = Fn180(m, c, 8556007, d, d, 16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3354(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, d, k, l, c, n, o int32
	var p int64
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, 11252928)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	i = 11252976
	j = *(*int32)(unsafe.Add(a, _consts[154]))
	if base.B2i32(j == 0) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	if 1 <= d {
		goto f
	}
	c = 0
g:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[153])) = n
	*(*int64)(unsafe.Add(a, _consts[157])) = p
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = o + -1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	c = k + l*(d+-1)
	goto g
}
func Fn3371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, x, y, z, A, c, B, l, C, D, g, h, E, n int32
	var i, o, e, f, F, p, G, H, q, j, r, k, s, t, I, J int32
	var u, K int32
	_, _ = z, C
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	x = Fn3462(m, w, 8523688, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = 11250896
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn5184(m, A, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		g = l
		goto f
	}
	m.StepsLeft = b - 1
	C = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
f:
	h = *(*int32)(unsafe.Add(a, _consts[158]))
	E = *(*int32)(unsafe.Add(a, _consts[159]))
	n = *(*int32)(unsafe.Add(a, uint32(h+(E|g)<<2)))
	if n == -1 {
		goto d
	}
	i = h + n
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == c {
		k = i
		goto e
	}
	e = i
	f = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != g {
		goto c
	}
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != G {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn7207(m, f+16, c+16, p)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		k = e
		goto e
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == -1 {
		goto d
	}
	j = h + q
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != c {
		e = j
		f = r
		goto g
	}
	k = j
e:
	s = k
h:
	if s != 0 {
		goto i
	}
	t = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	u = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	s = 0
	goto h
i:
	t = 3
	goto j
}
func Fn3389(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, n, o int32
	_ = n
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, _consts[160]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	h = Fn3462(m, f, 8568844, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+28))
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	n = Fn3387(m, l0, a, j, k, l)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn3393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, t, e int32
	var u, v, w, x, y, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[161]))
	if f == d {
		h = d
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5173(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto e
	}
	g = 11250216
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	e = Fn3563(m, h, q, t, r, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 4 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto c
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	x = Fn5109(m, e, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
e:
	g = 11250092
	goto f
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, e, k, f, l int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	m.StepsLeft = a - 1
	c = Fn5313(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3386(m, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, i, t, c, u, j, k, g, h, l, n, v, w, o, e int32
	var p, f, q, x, r, y, z, A int32
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	i = Fn3386(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[162]))
	if l0 == c {
		r = c
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if j != 0 {
		goto f
	}
	q = 0
g:
	if q == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[162]))
	r = x
d:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(d))) = l3
	y = *(*int32)(unsafe.Add(b, _consts[55]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+112))
	m.StepsLeft = a - 1
	Fn3555(m, r, i, z, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
a:
	q = f
	goto g
e:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(o)+8))
	p = base.B2i32(e == c)
	if e == c {
		f = p
		goto a
	}
	if e != 0 {
		o = e
		goto h
	}
	f = p
	goto a
f:
	k = j + 1
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = k + -1
	l = 0
	n = base.B2i32(h != l)
	if h == l {
		f = n
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		k = h
		g = g + 4
		goto i
	}
	f = n
	goto a
}
func Fn3407(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, e, n int32
	f = m.G0
	c = f - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	m.StepsLeft = a - 1
	g = Fn5313(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn3383(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn5123(m, c+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = g + e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k + e
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8429201, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
}
func Fn3408(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, c, d, u, j, k, g, h, l, n, v, w, o, e, p int32
	var f, q, x, r, y, z, s, A, B int32
	if l0 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[160]))
	if c == d {
		r = i
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if u&1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+268))
	if j != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = x
e:
	m.StepsLeft = a - 1
	Fn3379(m, r)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	s = 0
	m.StepsLeft = a - 1
	Fn5351(m, s, 8488902, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5345(m, 16, 8451550, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = f
	goto h
f:
	o = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(o)+8))
	p = base.B2i32(e == d)
	if e == d {
		f = p
		goto b
	}
	if e != 0 {
		o = e
		goto i
	}
	f = p
	goto b
g:
	k = j + 1
	g = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = k + -1
	l = 0
	n = base.B2i32(h != l)
	if h == l {
		f = n
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+284))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != d {
		k = h
		g = g + 4
		goto j
	}
	f = n
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3419(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, _consts[5]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	c = Fn4805(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	m.StepsLeft = a - 1
	Fn5354(m, 8459255, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = d + 16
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
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, e, f, p, g, h, i, q, r, s, t, j int32
	var d, u, v int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[148]))
	if l != 0 {
		goto b
	}
	if l1&-2 != 16 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if n != 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3433(m, l0, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e != 10 {
		g = l2
		h = e
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = p
f:
	i = h & 255
	switch i {
	case 0:
		j = 8464064
		goto d
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	t = Fn3416(m, i)
	a = m.M
	b = m.StepsLeft
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458152, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
d:
	d = j
	goto a
h:
	j = 8477836
	goto d
g:
	d = 8481809
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = s + 16
	goto a
}
func Fn3458(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, e, k, f, g, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if h&4 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 11253396 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = g
	*(*int32)(unsafe.Add(a, _consts[165])) = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn3461(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, d, k, l, g, n int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		d = 8581403
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		d = j + 16
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 16
	if k != 0 {
		g = 8550478
	} else {
		g = 8581403
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	m.StepsLeft = c - 1
	Fn5345(m, 16, 8434909, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, k, h, s, l, f, t, i, j, n, g, e, u, o, p int32
	var v, q, d, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto d
	}
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((s+-58)&255) < 246 {
		goto b
	}
d:
	l = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto e
	}
	if j == 48 {
		d = f
		goto a
	}
e:
	n = l2 - i
	if 10 < n {
		d = f
		goto a
	}
	if j < 51 {
		goto f
	}
	if n == 10 {
		d = f
		goto a
	}
f:
	g = i + 1
	e = j + -48
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = e
	if l2 != g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u != 45 {
		goto i
	}
	o = 0
	if e+-1 < o {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - e
j:
	d = 1
a:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	x = Fn5242(m, k, w, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
k:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	z = Fn5232(m, k, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto k
h:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	q = (v + -48) & 255
	if 9 < uint32(q) {
		d = f
		goto a
	}
	g = g + 1
	e = e*10 + q
	goto g
i:
	p = 0
	if e < p {
		d = p
		goto a
	}
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, k, h, s, l, f, t, i, j, n, g, d, u, o, p int32
	var v, q, c, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	e = r - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if 47 < h {
		goto d
	}
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((s+-58)&255) < 246 {
		goto b
	}
d:
	l = e + 12
	f = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if uint32(l2) < 2 {
		goto e
	}
	if j == 48 {
		c = f
		goto a
	}
e:
	n = l2 - i
	if 10 < n {
		c = f
		goto a
	}
	if j < 51 {
		goto f
	}
	if n == 10 {
		c = f
		goto a
	}
f:
	g = i + 1
	d = j + -48
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = d
	if l2 != g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u != 45 {
		goto i
	}
	o = 0
	if d+-1 < o {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - d
j:
	c = 1
a:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	x = Fn5242(m, k, w, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
k:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	z = Fn5232(m, k, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto k
h:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	q = (v + -48) & 255
	if 9 < uint32(q) {
		c = f
		goto a
	}
	g = g + 1
	d = d*10 + q
	goto g
i:
	p = 0
	if d < p {
		c = p
		goto a
	}
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, B, h, C, i, D, o, j, E, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, F, f, d, g, G, y, z, H, I int32
	var J, K int32
	_ = J
	A = m.G0
	e = A - 16
	m.G0 = e
	if l2&3 == 0 {
		c = l2
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if B != 0 {
		goto d
	}
	d = l2 - l2
e:
	m.StepsLeft = a - 1
	g = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if d == y {
		goto f
	}
	base.MemoryCopy(m, z, l2, d)
f:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(z+d))) = uint8(H)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	J = Fn5242(m, I, l1, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	d = f - l2
	goto e
a:
	p = c + -5
	q = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto g
	}
	v = s
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto h
	}
	f = x
	goto b
d:
	h = l2 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l2 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		f = i
		goto b
	}
	o = 3
	j = l2 + o
	if j&o == 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = l2 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f, i, j, k, l int32
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5415(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l3 == e {
		goto b
	}
	base.MemoryCopy(m, f, l2, l3)
b:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l3))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn5242(m, j, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, C, h, D, i, E, o, j, F, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, G, f, d, g, H, y, z, I, J int32
	var K, L, A int32
	B = m.G0
	e = B - 16
	m.G0 = e
	if l1&3 == 0 {
		c = l1
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if C != 0 {
		goto d
	}
	d = l1 - l1
e:
	m.StepsLeft = a - 1
	g = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if d == y {
		goto f
	}
	base.MemoryCopy(m, z, l1, d)
f:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(z+d))) = uint8(I)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	K = Fn5240(m, J, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	m.G0 = e + 16
	if K != 0 {
		goto g
	}
	A = -1
h:
	m.StepsLeft = a
	return A
b:
	d = f - l1
	goto e
a:
	p = c + -5
	q = c + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
	goto b
d:
	h = l1 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		c = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
	goto a
c:
	m.StepsLeft = a
	return 0
g:
	A = 0
	goto h
}
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, e, f, j, k, l, n, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5415(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l2 == e {
		goto b
	}
	base.MemoryCopy(m, f, l1, l2)
b:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l2))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	l = Fn5240(m, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	if l != 0 {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	g = 0
	goto d
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, e, f, g, j, k, l, n, o, p, h, q int32
	_ = l
	m.StepsLeft = b - 1
	c = Fn5415(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 == d {
		goto c
	}
	base.MemoryCopy(m, e, l1, l2)
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l2))) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, l3, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, B, h, C, i, D, o, j, E, k, d, p, q, r, s int32
	var l, t, u, v, n, w, x, F, f, e, g, G, y, z, H, I int32
	var J int32
	A = m.G0
	c = A - 16
	m.G0 = c
	if l3&3 == 0 {
		d = l3
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if B != 0 {
		goto d
	}
	e = l3 - l3
e:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e == y {
		goto f
	}
	base.MemoryCopy(m, z, l3, e)
f:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(z+e))) = uint8(H)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn3497(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	e = f - l3
	goto e
a:
	p = d + -5
	q = d + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto g
	}
	v = s
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto h
	}
	f = x
	goto b
d:
	h = l3 + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l3 + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		f = i
		goto b
	}
	o = 3
	j = l3 + o
	if j&o == 0 {
		d = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = l3 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn3522(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, e, c, h, i, j, k, l, n, o, p int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, _consts[166]))
	e = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+84))
	j = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, h, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		e = e + 4
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8507288, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7045(m, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3540(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, g, T, h, U, y, i, V, n, d, z, A, B, C, o, D int32
	var E, F, p, G, H, W, e, f, c, X, q, I, j, J, Y, Z int32
	var aa, ab, K, ac, ad, r, s, ae, L, t, N, k, l, af, O, ag int32
	var ah, P, u, Q, v, w, ai, x, aj, ak, R int32
	_, _ = ab, ac
	if l0&3 == 0 {
		d = l0
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 0 {
		goto g
	}
	f = l0 - l0
h:
	m.StepsLeft = b - 1
	c = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	I = c + 16
	j = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = l0 + j
	if uint32(l0+f) <= uint32(J) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(I+j))) = uint8(Z)
	j = j + 1
	goto i
b:
	f = e - l0
	goto h
a:
	z = d + -5
	A = d + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto k
	}
	F = C
	p = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W != 0 {
		F = H
		p = p + G
		goto l
	}
	e = H
	goto b
g:
	g = l0 + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if T == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if U == 0 {
		e = h
		goto b
	}
	y = 3
	i = l0 + y
	if i&y == 0 {
		d = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		e = i
		goto b
	}
	n = l0 + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
	goto a
d:
	m.StepsLeft = b
	return 0
m:
	ab = 11250896
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != 0 {
		r = K
		goto n
	}
	m.StepsLeft = b - 1
	ac = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ad
n:
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	ae = *(*int32)(unsafe.Add(a, _consts[159]))
	L = *(*int32)(unsafe.Add(a, uint32(s+(ae|r)<<2)))
	if L == -1 {
		goto e
	}
	t = s + L
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == c {
		v = t
		goto f
	}
	k = t
	l = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if af != r {
		goto c
	}
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != ag {
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn7207(m, l+16, c+16, O)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		v = k
		goto f
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto e
	}
	u = s + P
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != c {
		k = u
		l = Q
		goto o
	}
	v = u
f:
	w = v
p:
	if w == 0 {
		x = 0
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ai
q:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if x == 0 {
		R = q
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+48))
	R = ak
r:
	m.StepsLeft = b
	return R
j:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(I+f))) = uint8(aa)
	goto m
e:
	w = 0
	goto p
}
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, B, h, C, i, D, o, j, E, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, F, f, d, g, G, y, z, H, I int32
	var J int32
	A = m.G0
	e = A - 16
	m.G0 = e
	if l1&3 == 0 {
		c = l1
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 0 {
		goto d
	}
	d = l1 - l1
e:
	m.StepsLeft = a - 1
	g = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	y = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if d == y {
		goto f
	}
	base.MemoryCopy(m, z, l1, d)
f:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(z+d))) = uint8(H)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	m.StepsLeft = a - 1
	I = Fn3543(m, l0, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return I
b:
	d = f - l1
	goto e
a:
	p = c + -5
	q = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto g
	}
	v = s
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto h
	}
	f = x
	goto b
d:
	h = l1 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f, i, j, k int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5415(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l2 == e {
		goto b
	}
	base.MemoryCopy(m, f, l1, l2)
b:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l2))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	j = Fn3543(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, B, h, C, i, D, o, j, E, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, F, f, d, g, G, y, z, H int32
	A = m.G0
	e = A - 16
	m.G0 = e
	if l4&3 == 0 {
		c = l4
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	if B != 0 {
		goto d
	}
	d = l4 - l4
e:
	m.StepsLeft = a - 1
	g = Fn5415(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(b, uint32(g)+4)) = 22
	y = g + 16
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, y, l4, d)
f:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(y+d))) = uint8(z)
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	m.StepsLeft = a - 1
	Fn3556(m, l0, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	d = f - l4
	goto e
a:
	p = c + -5
	q = c + -4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto g
	}
	v = s
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto h
	}
	f = x
	goto b
d:
	h = l4 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l4 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == 0 {
		f = i
		goto b
	}
	o = 3
	j = l4 + o
	if j&o == 0 {
		c = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = l4 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f, i int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5415(m, l5&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 22
	e = d + 16
	if l5 == 0 {
		goto b
	}
	base.MemoryCopy(m, e, l4, l5)
b:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(e+l5))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn3556(m, l0, l1, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, k, l, f, n int32
	m.StepsLeft = a - 1
	c = Fn5415(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = c + 16
	if l3 == d {
		goto c
	}
	base.MemoryCopy(m, e, l2, l3)
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(e+l3))) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn3563(m, l0, l1, c, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
}
func Fn3574(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, d, e, c, j, h, f int32
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	d = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(l0) < uint32(d+-16) {
		e = d
	} else {
		e = (l0 + d + 15) & (0 - d)
	}
	m.StepsLeft = b - 1
	c = Fn5415(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	h = c + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	f = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, _consts[170])) = h
	*(*int32)(unsafe.Add(a, _consts[168])) = f + l0
	m.StepsLeft = b
	return f
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, d, e, f, j, c, g, k, b, l, h int32
	var n int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i != 0 {
		goto b
	}
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<4)+56)) = h
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&65280 == 0 {
		b = l2
		goto a
	}
	if d&255 != 10 {
		c = l2
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if j == 0 {
		b = f
		goto a
	}
	c = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	b = c
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0+l1<<4)+48)) = n
	h = l
	goto c
}
func Fn3608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, d, j, k, l, n, c int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if e&64 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + 1
d:
	m.StepsLeft = a - 1
	Fn3609(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = i + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	switch d {
	case 0:
		goto e
	case 1:
		goto b
	default:
		c = 0
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	k = *(*int32)(unsafe.Add(b, _consts[148]))
	if k != 0 {
		c = 0
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn5239(m, l0, l1, 11252440)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto c
e:
	m.StepsLeft = a - 1
	Fn5253(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3623(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, g, l, h, d, b, n, i, j, k, o int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	if e&1 == 0 {
		goto b
	}
	f = e & -2
	g = f + 8
	l = *(*int32)(unsafe.Add(c, uint32(f)))
	h = g
	d = g + l<<2
c:
	b = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = base.B2i32(uint32(d) <= uint32(b))
	if uint32(d) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)))
	j = *(*int32)(unsafe.Add(c, uint32(i)+28))
	k = b + 4
	if j&33554431 == 0 {
		b = k
		goto a
	}
	if j&128 != 0 {
		b = k
		goto a
	}
	m.StepsLeft = a - 1
	Fn3624(m, i)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return n
b:
	h = l0 + 24
	d = l0 + 28
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn3630(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, o, p, c, h, j, k, q, r, d, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		n = l1
		goto b
	}
	i = 1
	if f&i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	d = g
	e = i
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e + l
	*(*int32)(unsafe.Add(a, uint32(d+e<<2)+8)) = l1
	n = d | l
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return
c:
	c = f & -2
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != j {
		d = c
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h << 1
	m.StepsLeft = b - 1
	k = Fn5417(m, c, h<<3+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(k)))
		d = k
		e = r
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn3641(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, e, d, n, c, o, f, p, g, q, h, r, i, j, s int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(b, uint32(k)+56))
	e = l
	d = l0 + 48
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+9))))
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5094(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
a:
	e = e + -1
	d = d + 16
	goto b
c:
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 26 {
		i = c
		j = g
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if q&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = h
	j = r
f:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5072(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
}
func Fn3658(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[171])))
	if j != 1 {
		i = h
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn3659(m, l0, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	i = k & -2
d:
	d = l0
	c = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e&1 == 0 {
		c = e
		goto a
	}
	f = e & -2
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[5]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[171])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3659(m, g, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = g
		c = q & -2
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
	goto c
}
func Fn3683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 11252440
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn5136(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 11252440
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn5136(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn3688(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn3690(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn3688(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn3690(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, l, e, n, o, p, q, f, g, r, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if k != 4 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = base.I32_rem_s(p, e)
	f = q
b:
	g = l0 + l
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	r = Fn3688(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	n = Fn3690(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 11252440
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn5133(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 11252440
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn5133(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 11252440
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn5139(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, l, n, d, o, p, q, e, r, g, s, h int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 12 {
		f = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
d:
	m.StepsLeft = b - 1
	Fn3958(m, f, l, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, e, l, n, d, o, f, p, g, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 12 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = k
c:
	m.StepsLeft = b - 1
	Fn3966(m, l0+16, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, d, l, e, n, f, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	m.StepsLeft = b - 1
	Fn3969(m, l0+16, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, o, d, p, f, q, g, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 12 {
		e = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = l
c:
	m.StepsLeft = b - 1
	Fn3958(m, l0+h, i, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, d, n, e, o, f, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	m.StepsLeft = b - 1
	Fn3961(m, l0+h, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r + 56
a:
	m.StepsLeft = b
	return 0
}
func Fn3987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 4 {
		m.StepsLeft = b - 1
		q = Fn3986(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		r = m.ExcPending
		if r != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return q
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f + 1
	if f <= d {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		o = *(*int32)(unsafe.Add(a, uint32(c)+8))
		h = o
		i = d
		j = n
	} else {
		g = 5
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
		h = g
		i = 0
		j = 1105199104
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b
	return l1 + 28
}
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 4 {
		m.StepsLeft = b - 1
		q = Fn3992(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		r = m.ExcPending
		if r != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return q
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f + -1
	if d < f {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		o = *(*int32)(unsafe.Add(a, uint32(c)+8))
		h = o
		i = d
		j = n
	} else {
		g = 5
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
		h = g
		i = 2097152
		j = -1042284544
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b
	return l1 + 28
}
func Fn3994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, l, c, g, n, o, h, i, j, p, q int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 12 {
		c = d
		g = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = l
	}
	if g&255 != 4 {
		m.StepsLeft = b - 1
		p = Fn3995(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		q = m.ExcPending
		if q != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 1
	if i <= j {
		*(*int32)(unsafe.Add(a, uint32(c))) = j
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, l, c, g, n, o, h, i, j, p, q int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 12 {
		c = d
		g = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = l
	}
	if g&255 != 4 {
		m.StepsLeft = b - 1
		p = Fn3999(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		q = m.ExcPending
		if q != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + -1
	if j < i {
		*(*int32)(unsafe.Add(a, uint32(c))) = j
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, d, q, f, r, g, s, t int32
	var u, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	h = l1
d:
	m.StepsLeft = b
	return h + 28
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn4045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = l1
c:
	m.StepsLeft = b
	return f + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	o = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = q
		goto c
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn4048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, r, s, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = d
	f = l1
c:
	m.StepsLeft = b
	return f + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	p = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(e+r<<2))) = p
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = s
		goto c
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j + -8 {
	case 0:
		f = c
		goto b
	default:
	case 2:
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
e:
	if e != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, g, k, l+n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e != 8 {
		goto e
	}
	f = d + 8
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn4237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, n, e, o, f, p, q, r, d, s, g, t int32
	var h, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4233(m, l0+i, l0+j, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, d, c, i, j, f, k, g, l, n, o int32
	var p int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if k == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
b:
	m.StepsLeft = b - 1
	n = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn4351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, e, j, f, k, l, n, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + i
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch d + -6 {
	case 0:
		f = c
		goto c
	case 1, 2, 3:
		goto a
	case 4:
		goto e
	default:
	}
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3619(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[148]))
	if n != 0 {
		goto d
	}
a:
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8472805, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
c:
	m.StepsLeft = a - 1
	Fn4349(m, h, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if j != 6 {
		goto a
	}
	f = e + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn4391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, c, k, l, g, h, n, o, d, e, p, i, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = f + j
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if int32(uint32(l)>>(uint(g<<(uint(h)%32)+6)%32))&h == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		if i&65280 == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	n = Fn4389(m, l0, l1, g, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return n
}
func Fn4393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, f, g, d, h, l, i, n, o, p, q, r, j, s int32
	var t int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = f + -1
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(g) < uint32(h) {
		i = g
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if l&64 == 0 {
		goto a
	}
	i = h
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+i<<4)+11)))
	if o&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4389(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	m.StepsLeft = b
	return p
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b
	return 0
}
func Fn4396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, d, k, l, n, f, o, p, g, q int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = h + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + j
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k != 10 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	s = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto a
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, c, o, h, i, p, j, e, k, q, r, s, t, f, u int32
	var v, w, g, x, y, z, A, l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 7 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 10 {
		j = c
		e = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = p
d:
	k = e & 255
	if k != 0 {
		goto e
	}
	f = 8464064
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8489454, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = A + 28
	goto g
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	g = Fn4427(m, v, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g != 0 {
		goto h
	}
	goto f
e:
	if k == 8 {
		q = *(*int32)(unsafe.Add(a, uint32(j)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+16))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		f = s + 16
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn3416(m, e&255)
	a = m.M
	b = m.StepsLeft
	f = t
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, f, h, i, d, j, k, e, l, n, o, p, q, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = h + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	e = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, f, 2, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 15 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 28
c:
	m.StepsLeft = b - 1
	Fn4442(m, c, f, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn4003(m, e, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, f, h, i, d, j, k, e, l, n, o, p, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = h + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	e = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, f, 2, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 15 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 1
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
c:
	m.StepsLeft = b - 1
	Fn4452(m, c, f, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn4005(m, e, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, c, f, x, n, o, g, p, d, e, y, q int32
	var z, A, r, h, s, i, j, B, C, D, E, F, t, G, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	if w != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[172]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f+(x|n)<<2)))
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
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != n {
		goto a
	}
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != z {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn7207(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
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
		goto e
	}
	i = h
c:
	j = i
f:
	if j != 0 {
		goto g
	}
	t = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = t
d:
	m.StepsLeft = b
	return l1 + 28
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = Fn4897(m, j, l, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[148]))
	if F != 0 {
		goto i
	}
	t = D
	goto h
b:
	j = 0
	goto f
j:
	m.StepsLeft = b
	return 0
}
func Fn4501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, e, o, f, p, g, q, h, i, r, s, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = s
e:
	m.StepsLeft = b
	return j + 28
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	j = l1
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 26 {
		h = f
		i = c
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = q
	i = g
f:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn4504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, e, k, l, f, g, n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d != 12 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = i
c:
	m.StepsLeft = a - 1
	Fn4191(m, f, g, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return o + 28
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 10 {
		f = c
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn5342(m, 8, 8479160, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4310(m, c, e, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, f, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d != 12 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = l0 + i
c:
	m.StepsLeft = a - 1
	Fn4191(m, f, g, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p + 28
b:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = l0 + k
	if d == 10 {
		f = c
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn5342(m, 8, 8479160, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4310(m, c, e, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, d, l, e, n, o, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = l + d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + o
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto d
}
func Fn4541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, e, f, k, l, n, o, p, q, r, s, t int32
	var u, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + h
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	e = 28
	f = j + d*e + e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if k != 1 {
		g = f
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn3659(m, l0, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return g
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[148])) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	s = base.I32_div_s(l1-r, int32(28))
	m.StepsLeft = b - 1
	t = Fn4493(m, l0, l1, p, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = t
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn4549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, e, f, l, g, n, o, p, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(i) < 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + k
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if f&65280 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if n != 1 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3659(m, l0, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return h
b:
	h = l1 + 28
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 11252440
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn5156(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 11252440
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn5156(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4602(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, f, D, E, g, b, F, d, G, H, I, h, i, j int32
	var J int32
	var K int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k + -1 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	default:
		g = 0
	}
j:
	b = g
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		h = 6
		i = b
		goto k
	}
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(H)
	K = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	h = 262
	i = d
k:
	j = l0 + F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c
	return J + 28
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	B = Fn4864(m, A)
	a = m.M
	c = m.StepsLeft
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if B == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+184))
	b = D
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	b = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+116))
	b = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+176))
	b = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+172))
	b = r
	goto a
c:
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	b = p
	goto a
b:
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+164))
	b = n
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)+188))
	g = E
	goto j
l:
	m.StepsLeft = c
	return 0
}
func Fn4748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e + 1
	if e <= c {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = l
		h = c
		i = k
	} else {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
		g = f
		h = 0
		i = 1105199104
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e + -1
	if c < e {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = l
		h = c
		i = k
	} else {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
		g = f
		h = 2097152
		i = -1042284544
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i, j, k, l, n, c, d, o, p, e, g, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(i)>>(uint(j<<1+6)%32))&3 == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c = l0 + n
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		o = *(*int32)(unsafe.Add(a, uint32(c)+4))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = f + p
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(e))) = d
		if g&65280 == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	k = Fn4083(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return k
}
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, E, p, q, r, e, f, g, F, G, s, t, u, h int32
	var H, I, d, v, w, J, x, y, z, i, j, k, K, L, A, B int32
	var C, l, N, O, P, D int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+256))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c != E {
		d = c
		v = n
		goto e
	}
	p = 16
	q = l0 + p
	r = o + p
	if q != r {
		goto f
	}
	h = 0
a:
	if h == 0 {
		D = l1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = I
	v = H
e:
	w = *(*int32)(unsafe.Add(a, uint32(v)+260))
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d != J {
		goto c
	}
	x = 16
	y = l0 + x
	z = w + x
	if y != z {
		goto g
	}
	l = 0
d:
	if l != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return N
b:
	m.StepsLeft = b
	return D
f:
	e = q
	f = r
	g = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))))
	if t == u {
		e = e + s
		f = f + s
		g = g + -1
		goto h
	}
	h = t - u
	goto a
i:
	h = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto a
c:
	m.StepsLeft = b - 1
	O = Fn4822(m, l0, 0, 128)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	D = O
	goto b
g:
	i = y
	j = z
	k = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))))
	if B == C {
		i = i + A
		j = j + A
		k = k + -1
		goto k
	}
	l = B - C
	goto d
l:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
j:
	m.StepsLeft = b
	return 0
}
func Fn4801(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, k, d, l, g, n, o, p, q, c, r, h, e, i, s int32
	var j int32
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	if b != 0 {
		goto d
	}
	if l0 != 0 {
		goto a
	}
b:
	return 8581403
a:
	j = 8581403
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return j
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == 1 {
		h = f
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 1 {
		c = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n&252 != 204 {
		c = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	c = q
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((r+-1)&255) {
		goto f
	}
	h = c
e:
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l0 == 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	i = 8581403
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
g:
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	return s + 16
f:
	if l0 == 0 {
		goto b
	}
	goto a
h:
	i = 8550478
	goto i
}
func Fn4806(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, d, l, n, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn4892(m, g, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d
	goto c
d:
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		f = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
}
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, e, b, h, f, i, j, k int32
	var l int64
	d = 0
	g = m.G0
	e = 48
	b = g - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l0 == d {
		f = d
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	m.StepsLeft = c - 1
	j = Fn4816(m, b, 0)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return j
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e, i, j, k, l int32
	_ = g
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = d
	m.StepsLeft = a - 1
	g = Fn5311(m, b+24, d, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if l0&512 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = e
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8435481, b+16)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5416(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8435481, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4833(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, e, f, j int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1&256 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, _consts[148]))
	if h == 0 {
		goto b
	}
	if l1&512 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3407(m, 8470219, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(c, uint32(b))) = l0 + 16
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8496753
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, f, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	e = 8496701
	goto e
f:
	f = 8496774
	goto g
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, e, j, k, c int32
	switch l1 & 15 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn4822(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4833(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
b:
	m.StepsLeft = a
	return c
d:
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8477029, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	if l2 != 0 {
		c = l2
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8477229, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, l1, l1, 8403591, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a
	return i
}
func Fn4838(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, k, c, d, h, i, l, n, o, p, q, j int32
	_, _ = n, p
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(b, uint32(e)+76))
	c = l0 + 56
	d = k
	h = f << 2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn5247(m, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
e:
	j = h + -4
	if j != 0 {
		c = c + 16
		d = d + 4
		h = j
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = Fn5226(m, g, i, c+-8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		goto e
	}
d:
	m.StepsLeft = a
	return
}
func Fn4844(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, g, s, h, t, i, j, e, u int32
	var v, f, w, k, x int32
	var y, z int64
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	o = 11252012
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if p&4 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[175]))
	if uint32(q) <= uint32(d) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[176]))
	g = r + d<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 0 {
		f = g
		goto b
	}
a:
	f = 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[176]))
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	i = h + (t|d)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto a
	}
	e = h + j
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u != d {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v == 0 {
		f = e
		goto b
	}
g:
	i = e + 12
	goto f
e:
	m.StepsLeft = b
	return
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, o, e, d, f, p, A, q, B, r, g, s, C, t, h int32
	var D, i, j, u, E, k, F, v, w, x, G, l, y, H, I, n int32
	z = m.G0
	c = z - 32
	m.G0 = c
	if l0 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 == o {
		goto a
	}
	if l3 == o {
		goto a
	}
h:
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if f != 0 {
		goto i
	}
	if d != 0 {
		goto c
	}
d:
	h = 8581403
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	if j == i {
		l = i
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if E == 1 {
		x = u
		goto g
	}
	m.StepsLeft = b - 1
	k = Fn4802(m, j)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch F + -1 {
	case 0:
		x = k
		goto g
	case 1:
		goto j
	default:
		l = i
	}
f:
	y = l
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn5353(m, 8493237, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto l
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = I
	goto b
c:
	t = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	h = t
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == 1 {
		r = p
		goto m
	}
	m.StepsLeft = b - 1
	q = Fn4802(m, f)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 1 < uint32((B+-1)&255) {
		goto n
	}
	r = q
m:
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d == 0 {
		goto o
	}
	if g != 0 {
		goto p
	}
	s = 8581403
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
o:
	if g == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = C + 16
	goto e
n:
	if d == 0 {
		goto d
	}
	goto c
p:
	s = 8550478
	goto q
g:
	G = *(*int32)(unsafe.Add(a, uint32(x)+8))
	l = G + 16
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		goto r
	}
	w = 8456567
s:
	y = w
	goto k
r:
	w = v + 16
	goto s
l:
	m.StepsLeft = b
	return 0
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, e, d, f, o, B, p, C, q, g, r, D, s int32
	var h, E, i, j, t, F, k, G, u, v, w, H, l, x, I, n int32
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 != z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = A
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
g:
	e = 0
	if l1 == e {
		n = e
		goto a
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if f != 0 {
		goto h
	}
	if d != 0 {
		goto b
	}
c:
	h = 8581403
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	if j == i {
		l = i
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F == 1 {
		w = t
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn4802(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G + -1 {
	case 0:
		w = k
		goto f
	case 1:
		goto i
	default:
		l = i
	}
e:
	x = l
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn5353(m, 8493237, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto k
	}
	n = e
	goto a
b:
	s = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	h = s
	goto d
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == 1 {
		q = o
		goto l
	}
	m.StepsLeft = b - 1
	p = Fn4802(m, f)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 1 < uint32((C+-1)&255) {
		goto m
	}
	q = p
l:
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d == 0 {
		goto n
	}
	if g != 0 {
		goto o
	}
	r = 8581403
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
n:
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = D + 16
	goto d
m:
	if d == 0 {
		goto c
	}
	goto b
o:
	r = 8550478
	goto p
f:
	H = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l = H + 16
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u != 0 {
		goto q
	}
	v = 8456567
r:
	x = v
	goto j
q:
	v = u + 16
	goto r
k:
	m.StepsLeft = b
	return 0
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, h, i, j, e int32
	f = m.G0
	d = f - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn7236(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	h = Fn5240(m, 11252012, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h != 0 {
		j = *(*int32)(unsafe.Add(a, _consts[178]))
		e = j + -1
	} else {
		m.StepsLeft = b - 1
		Fn7239(m, c)
		a = m.M
		b = m.StepsLeft
		e = -1
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, k, l, f int32
	m.StepsLeft = a - 1
	c = Fn5420(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	e = c + 16
	if l1 == d {
		goto b
	}
	base.MemoryCopy(m, e, l0, l1)
b:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(e+l1))) = uint8(h)
	m.StepsLeft = a - 1
	i = Fn4865(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		m.StepsLeft = a - 1
		Fn7239(m, c)
		b = m.M
		a = m.StepsLeft
	}
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
}
func Fn4867(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, h, c, k, l, n, f, e, g, o, p, q, r, s int32
	var t int32
	_ = l
	i = m.G0
	d = i - 32
	m.G0 = d
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + h
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	l = Fn4869(m, l0, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = 10169616
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if f != o {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn5150(m, n, f, g, f)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
e:
	e = e + 8
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(d))) = l0 + 16
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8500585, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if g != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 1 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if r != 95 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	m.StepsLeft = a - 1
	Fn5342(m, 8192, 8552935, d+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return
a:
	m.G0 = c + 16
	goto g
b:
	m.StepsLeft = a
	return
}
func Fn4868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, l, c, g, u, v, n, o, w, p, d, e, f, x, h, i int32
	var j, y, z, q, r, s, k int32
	t = m.G0
	l = 16
	c = t - l
	m.G0 = c
	g = l0 + l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	n = Fn7208(m, g, 92, v)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + w - o
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 10169616
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if d != x {
		goto e
	}
	if p != f {
		goto f
	}
	k = 0
b:
	if k == 0 {
		goto a
	}
e:
	e = e + 8
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(f != 0)
f:
	h = p
	i = f
	j = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))))
	if r == s {
		h = h + q
		i = i + q
		j = j + -1
		goto g
	}
	k = r - s
	goto b
h:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
}
func Fn4870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c int32
	var d int64
	_ = e
	b = 0
	base.MemoryCopy(m, l0, int32(11252160), int32(56))
	*(*int64)(unsafe.Add(a, _consts[179])) = -1
	*(*int64)(unsafe.Add(a, _consts[180])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[181])) = 64
	*(*uint16)(unsafe.Add(a, _consts[182])) = uint16(b)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[183])) = d
	*(*int64)(unsafe.Add(a, _consts[184])) = d
	*(*int32)(unsafe.Add(a, _consts[185])) = -1
	e = 104
	f = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = l1
	if f != 0 {
		c = l0
	} else {
		c = b
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = c
	return
}
func Fn4877(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j int32
	var e int64
	m.StepsLeft = b - 1
	d = Fn5405(m, 65536)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[188])) = d
	g = 28
	*(*int32)(unsafe.Add(a, _consts[189])) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 65536
	h = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = d + h
	base.MemoryFill(m, int32(11252160), c, int32(56))
	m.StepsLeft = b - 1
	Fn91(m, 11252060, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn91(m, 11252352, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn91(m, 11252420, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[190])) = 0
	*(*uint8)(unsafe.Add(a, _consts[191])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[194])) = c
	m.StepsLeft = b - 1
	Fn4852(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b - 1
		Fn131(m, 11252112, 40, 39, 0)
		a = m.M
		b = m.StepsLeft
		e = 0
		*(*int64)(unsafe.Add(a, _consts[195])) = e
		j = 0
		*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(j)
		*(*int64)(unsafe.Add(a, _consts[197])) = e
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var b, e, d, f, h, i, j, c int32
	_ = i
	if l0&7 == 0 {
		goto d
	}
	if l1&7 != 0 {
		d = 8500524
		goto a
	}
d:
	b = l1 | l0
	e = 96
	if b&e != e {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		d = 8496323
		goto a
	default:
		c = b
	case 3:
		goto c
	}
b:
	m.StepsLeft = a
	return c
a:
	f = 0
	h = *(*int32)(unsafe.Add(g, _consts[198]))
	m.StepsLeft = a - 1
	i = Fn3385(m, h, d, f)
	g = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	c = f
	goto b
c:
	if l0&7168 == 0 {
		c = b
		goto b
	}
	if l1&7168 == 0 {
		c = b
		goto b
	}
	d = 8500524
	goto a
e:
	switch l2 {
	case 0, 3:
		goto c
	default:
		c = b
		goto b
	}
f:
	d = 8389212
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn4890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var c, d, e, b, f, i, j, k, g int32
	_ = j
	c = l1 & l0
	if c&64 == 0 {
		goto b
	}
	b = 8500401
a:
	f = 0
	i = *(*int32)(unsafe.Add(h, _consts[198]))
	m.StepsLeft = a - 1
	j = Fn3385(m, i, b, f)
	h = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = f
d:
	m.StepsLeft = a
	return g
b:
	if c&32 != 0 {
		b = 8500483
		goto a
	}
	if c&65536 != 0 {
		b = 8500357
		goto a
	}
	d = l1 | l0
	e = 96
	if d&e != e {
		g = d
		goto d
	}
	b = 8415609
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, g, l, n, o, p, b, h, d, i, j, e, k int32
	f = l1 + l3 + 2
	g = f&-8 + 24
	if l4 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5420(m, g)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l
	h = 150
c:
	d = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(d)
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = h
	i = 1
	*(*int32)(unsafe.Add(c, uint32(b))) = i
	j = b + 17
	e = l1 + i
	if e == d {
		goto d
	}
	base.MemoryCopy(m, j, l0, e)
d:
	k = l3 + 1
	if k == 0 {
		goto e
	}
	base.MemoryCopy(m, e+j, l2, k)
e:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	o = Fn5415(m, g)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		b = o
		h = 22
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, e, f, j, k, l, n, o, p, d, g int32
	h = l1
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[199]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn5225(m, e, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	g = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if k&128 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn5420(m, 12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
e:
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	g = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn5389(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto e
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, d, o, p, q, e, r, s, t, u, f, g, h, i int32
	var v, w, x, j, y, z, k int32
	var A int64
	l = l1
	m.StepsLeft = c - 1
	b = Fn4919(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(l)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(d)
	if d != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	o = Fn4920(m, l2+8)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(e)
	if e != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	r = Fn4920(m, l3+8)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
c:
	if l0 == 0 {
		goto f
	}
	u = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = g + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	if i != h {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[189]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+120))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = w + x<<4
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = A
	k = y
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
f:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = z
	goto h
}
func Fn4967(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, f, h, n, i, d, o, g, p, q, j, r, s, c int32
	var t, u int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if uint32(e+-768) < 3 {
		goto e
	}
	if e == 551 {
		goto f
	}
	if e != 516 {
		goto g
	}
f:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8397930, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	switch h + -512 {
	case 0, 1, 3:
		goto c
	case 2:
		goto d
	default:
	}
	switch h + -768 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	i = 0
i:
	if i != 0 {
		goto j
	}
	d = 0
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if o != 256 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 64 {
		c = d
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if q != 6 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+8))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if r != 7 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn7207(m, j+16, 8522611, 7)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(s == 0)
b:
	if c != 0 {
		goto k
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8397979, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8394923, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8397780, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = 1
	goto i
c:
	n = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = n
	goto h
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, d, o, p, q, e, r, s, t, u, f, g, h, i int32
	var v, w, x, j, y, z, k int32
	var A int64
	l = l1
	m.StepsLeft = c - 1
	b = Fn4919(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(l)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(d)
	if d != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	o = Fn4920(m, l2+8)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(e)
	if e != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	r = Fn4920(m, l3+8)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
c:
	if l0 == 0 {
		goto f
	}
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = g + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	if i != h {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[189]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+120))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = w + x<<4
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = A
	k = y
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
f:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = z
	goto h
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, f, n, o, g, i, p, q, r, c, d, j, b, k, l, s int32
	var t int32
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	f = *(*int32)(unsafe.Add(a, uint32(h)+60))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n != 2 {
		goto b
	}
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+64))
	g = o + f*28
	i = g + -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != r {
		goto b
	}
	c = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+-28)+24)))
	if uint32(d+-16) < 6 {
		b = c
		goto a
	}
	j = d + -122
	if 26 < uint32(j) {
		goto c
	}
	if int32(1)<<(uint(j)%32)&67174403 != 0 {
		b = c
		goto a
	}
c:
	if uint32(d+-114) < 2 {
		b = c
		goto a
	}
	switch d + -194 {
	case 0, 2:
		b = c
		goto a
	case 1:
		goto d
	default:
	}
	if d == 48 {
		b = c
		goto a
	}
	if d == 154 {
		b = c
		goto a
	}
	if d == 180 {
		b = c
		goto a
	}
	if d == 189 {
		b = c
		goto a
	}
d:
	b = 0
a:
	if b == 0 {
		goto b
	}
	if l0 == 43 {
		goto e
	}
	k = 34
f:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(k)
b:
	l = 0
	m.StepsLeft = e - 1
	s = Fn4918(m, l, l0, l1, l)
	a = m.M
	e = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	m.StepsLeft = e
	return f
e:
	k = 18
	goto f
g:
	m.StepsLeft = e
	return 0
}
func Fn4986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, k, f, l int32
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 3
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(g)
	if l1 == 0 {
		goto b
	}
	c = l1 + 12
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(h) <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4987(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if j != 262 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4994(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(f)
c:
	c = c + 4
	d = d + 1
	goto d
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4960(m, l0, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4989(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, h, c, v, d, i, w, x, n, j, k, e, y, f, o int32
	var z, A, p, q, r, s, t, u int32
	l = 0
	g = l0 + 12
	h = l
	c = l
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if uint32(v) <= uint32(h) {
			break
		}
		d = *(*int32)(unsafe.Add(b, uint32(g)))
		if d == 0 {
			u = c
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(d)+8))
			w = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
			if w == 129 {
				n = 0
				j = i + 12
				k = n
				e = n
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					y = *(*int32)(unsafe.Add(b, uint32(i)+8))
					if uint32(y) <= uint32(k) {
						break
					}
					f = *(*int32)(unsafe.Add(b, uint32(j)))
					if f == 0 {
						r = e
					} else {
						o = *(*int32)(unsafe.Add(b, uint32(f)+8))
						z = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
						if z == 129 {
							m.StepsLeft = a - 1
							p = Fn4989(m, o)
							b = m.M
							a = m.StepsLeft
							*(*uint16)(unsafe.Add(b, uint32(f)+2)) = uint16(p)
							q = p
						} else {
							A = int32(*(*uint16)(unsafe.Add(b, uint32(f)+2)))
							q = A
						}
						r = base.B2i32((q|e&1)&65535 != 0)
					}
					j = j + 4
					k = k + 1
					e = r
					continue
					break
				}
				s = e & 1
				*(*uint16)(unsafe.Add(b, uint32(d)+2)) = uint16(s)
				t = s
			} else {
				x = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
				t = x
			}
			u = base.B2i32((t|c&1)&65535 != 0)
		}
		g = g + 4
		h = h + 1
		c = u
		continue
		break
	}
	m.StepsLeft = a
	return c & 1
}
func Fn5009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, n, u, v, c, g, h, o, p, q, w, r, x, y int32
	var d, i, j, s, z, e, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k) < uint32(l) {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = v
	g = t + n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(c == 0)
	if c == 0 {
		f = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(o) < 7 {
		goto c
	}
	if o != 7 {
		f = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(q) {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - q
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = y
	i = w + r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = base.B2i32(d == 0)
	if d == 0 {
		e = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(s) < 7 {
		goto f
	}
	if s != 7 {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5009(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = j
		goto b
	}
f:
	d = d + -1
	i = i + (x<<1&r ^ 24)
	goto e
a:
	m.StepsLeft = b
	return f
c:
	c = c + -1
	g = g + (u<<1&n ^ 24)
	goto d
g:
	if e == 0 {
		f = h
		goto a
	}
	goto c
b:
	goto g
}
func Fn5020(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, n, g, o, p, f, h, i, q, j, k, r, s int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[189]))
	if e == d {
		f = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if n&64 != 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[194]))
	if g != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = base.B2i32(o != 0)
e:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[194]))
	if i == 0 {
		goto f
	}
	if l0 != 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 0 {
		goto g
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8403653, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l0 == 2 {
		goto h
	}
	j = 8514605
i:
	if l0 == 1 {
		goto j
	}
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8477132, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = f
	goto e
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	f = base.B2i32(p&2 == 0)
	goto b
h:
	j = 8403775
	goto i
j:
	k = 8475868
	goto k
c:
	m.StepsLeft = b
	return
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, k, l, n, o, p, e int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	switch d + -512 {
	case 0:
		goto c
	case 1, 2:
		goto d
	case 3:
		goto e
	default:
	}
	if d != 256 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn5050(m, l0, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return e
f:
	m.StepsLeft = a - 1
	o = Fn4975(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto b
e:
	m.StepsLeft = a - 1
	l = Fn4972(m, l0, l1, l2, l3, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
d:
	m.StepsLeft = a - 1
	c = Fn5032(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l3 == 0 {
		e = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k | 1
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	h = Fn5030(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, g, e, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 173 {
		b = 1
	} else {
		b = 3
	}
	switch l2 {
	default:
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
		return
	case 1:
		f = b + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
		return
	case 2:
		g = b<<1 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
		return
	case 3:
		e = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		i = h + b*3
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
		return
	case 4:
		j = b<<2 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
		return
	case 5:
		k = b*5 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
		return
	}
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, e, k, l, f, n, o, d int32
	_ = k
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if h != 1 {
		d = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4960(m, c+8, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l2 != 18 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	k = Fn4976(m, l0, 52, c+8, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	n = Fn4976(m, l0, 51, c+8, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = l2
	d = f
	goto b
}
func Fn5066(m *base.Module) {
	a := m.M
	var c, d int32
	var b int64
	c = 0
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[200])) = uint8(d)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[201])) = b
	*(*int64)(unsafe.Add(a, _consts[202])) = b
	*(*int64)(unsafe.Add(a, _consts[203])) = b
	*(*int64)(unsafe.Add(a, _consts[204])) = b
	*(*int64)(unsafe.Add(a, _consts[205])) = b
	*(*int64)(unsafe.Add(a, _consts[206])) = b
	*(*int64)(unsafe.Add(a, _consts[207])) = b
	*(*int64)(unsafe.Add(a, _consts[208])) = b
	*(*int64)(unsafe.Add(a, _consts[209])) = b
	*(*int32)(unsafe.Add(a, _consts[210])) = d
	*(*uint16)(unsafe.Add(a, _consts[211])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[212])) = c
	*(*uint8)(unsafe.Add(a, _consts[213])) = uint8(c)
	return
}
func Fn5075(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, l, n, c, o, d, i, p, e, q, r, j, s, t, u int32
	var v, f, k, w, x, y int32
	_, _ = q, u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	l = *(*int32)(unsafe.Add(a, _consts[214]))
	if uint32(l) < 524288 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[212]))
		f = 2
		k = v + h<<(uint(f)%32)
		w = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(k))) = w<<(uint(f)%32) | 1
		x = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, _consts[216])) = x + -1
		y = *(*int32)(unsafe.Add(a, _consts[212]))
		*(*int32)(unsafe.Add(a, _consts[215])) = (k - y) >> (uint(f) % 32)
		m.StepsLeft = b
		return
	}
	n = *(*int32)(unsafe.Add(a, _consts[212]))
	c = n + h<<2
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == o&-4 {
		e = c
	} else {
		d = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = d + 2097152
			p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
			if l0 != p&-4 {
				d = i
				continue
			}
			break
			break
		}
		e = i
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[215]))
	j = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = r<<(uint(j)%32) | 1
	s = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, _consts[216])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[215])) = (e - t) >> (uint(j) % 32)
	m.StepsLeft = b
	return
}
func Fn5095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[218])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	if d != 26 {
		g = c
		h = d
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn5096(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, e, o, f, p, g, h, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k&15<<2)+uint32(_consts[218])))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 26 {
		g = e
		h = c
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if o&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = p
	h = f
d:
	if g&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn5101(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[218])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn5410(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	if d != 26 {
		g = c
		h = d
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
}
func Fn5178(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, E, ai, F, G, H, I, c, aj, ak, k, al, l, am, J int32
	var n, an, r, e, K, L, N, O, s, P, Q, R, t, S, T, ao int32
	var g, h, u, d, ap, o, aq, p, ar, U, q, as, v, f, V, W int32
	var X, Y, w, Z, aa, ab, x, ac, ad, at, i, j, au, ae, y, z int32
	var A, av, aw, af, ag, ah, B, ax, ay int32
	C = *(*int32)(unsafe.Add(b, _consts[219]))
	if C != 0 {
		E = C
		goto g
	}
	D = 28034768
	*(*int32)(unsafe.Add(b, _consts[219])) = D
	E = D
g:
	ai = *(*int32)(unsafe.Add(b, uint32(E)))
	if ai != 0 {
		goto h
	}
	F = 1
i:
	if uint32(F) < 2 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, _consts[219]))
	if G != 0 {
		I = G
		goto k
	}
	H = 28034768
	*(*int32)(unsafe.Add(b, _consts[219])) = H
	I = H
k:
	m.StepsLeft = a - 1
	c = Fn7090(m, 14, I)
	b = m.M
	a = m.StepsLeft
	aj = 1
	*(*uint16)(unsafe.Add(b, _consts[220])) = uint16(aj)
	if c == 0 {
		goto e
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak != 0 {
		goto l
	}
	h = c - c
m:
	u = 10170656
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(u)))
	if d == 0 {
		goto e
	}
	if d&3 == 0 {
		f = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ap != 0 {
		goto o
	}
	j = d - d
p:
	if c != d {
		goto q
	}
	B = 0
f:
	if B != 0 {
		u = u + 4
		goto n
	}
r:
	ay = 1
	*(*uint8)(unsafe.Add(b, _consts[221])) = uint8(ay)
e:
	m.StepsLeft = a
	return
j:
	ax = 0
	*(*uint8)(unsafe.Add(b, _consts[220])) = uint8(ax)
	goto r
h:
	F = 4
	goto i
c:
	h = g - c
	goto m
a:
	K = e + -5
	L = e + -4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	s = L + N
	P = *(*int32)(unsafe.Add(b, uint32(s)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = s
		goto s
	}
	R = O
	t = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ao != 0 {
		R = T
		t = t + S
		goto t
	}
	g = T
	goto c
l:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if al == 0 {
		g = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if am == 0 {
		g = l
		goto c
	}
	J = 3
	n = c + J
	if n&J == 0 {
		e = n
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if an == 0 {
		g = n
		goto c
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto c
	}
	e = r
	goto a
d:
	j = i - d
	goto p
b:
	V = f + -5
	W = f + -4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 4
	Y = V + X
	w = W + X
	Z = *(*int32)(unsafe.Add(b, uint32(w)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = w
		goto u
	}
	ab = Y
	x = w
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 1
	ad = ab + ac
	at = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if at != 0 {
		ab = ad
		x = x + ac
		goto v
	}
	i = ad
	goto d
o:
	o = d + 1
	if o&3 == 0 {
		f = o
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aq == 0 {
		i = o
		goto d
	}
	p = d + 2
	if p&3 == 0 {
		f = p
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ar == 0 {
		i = p
		goto d
	}
	U = 3
	q = d + U
	if q&U == 0 {
		f = q
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if as == 0 {
		i = q
		goto d
	}
	v = d + 4
	if v&3 != 0 {
		i = v
		goto d
	}
	f = v
	goto b
q:
	au = base.B2i32(uint32(h) < uint32(j))
	if uint32(h) < uint32(j) {
		goto w
	}
	ae = j
x:
	y = c
	z = d
	A = ae
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto z
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(aw)+uint32(_consts[3]))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[3]))))
	if ag == ah {
		y = y + af
		z = z + af
		A = A + -1
		goto y
	}
	B = ag - ah
	goto f
w:
	ae = h
	goto x
z:
	B = base.B2i32(uint32(j) < uint32(h)) - au
	goto f
}
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, d, e, f, p, q, i, j, k, g, l, n, o int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l1) < uint32(l3) {
		goto a
	}
	c = l3
b:
	if uint32(l4) < uint32(c) {
		goto c
	}
	h = c
d:
	d = l0
	e = l2
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[3]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[3]))))
	if j == k {
		d = d + i
		e = e + i
		f = f + -1
		goto e
	}
	m.StepsLeft = a
	return j - k
a:
	c = l1
	goto b
c:
	h = l4
	goto d
f:
	if uint32(l4) < uint32(l3) {
		goto g
	}
	g = l3
h:
	if uint32(l1) < uint32(g) {
		goto i
	}
	l = 1
j:
	if uint32(l4) < uint32(l1) {
		goto k
	}
	n = l1
l:
	if n == g {
		goto m
	}
	o = l
n:
	m.StepsLeft = a
	return o
g:
	g = l4
	goto h
i:
	l = -1
	goto j
k:
	n = l4
	goto l
m:
	o = 0
	goto n
}
func Fn5189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	q := m.M
	var b, k, c, d, e, f, g, l, h, i, j, n, o, p int32
	if l0 == l2 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l1) < uint32(l3) {
		goto a
	}
	b = l3
b:
	if uint32(l4) < uint32(b) {
		goto c
	}
	k = b
d:
	c = l0
	d = l2
	e = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(q, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(q, uint32(d))))
	l = 1
	if uint32(f+-65) < 26 {
		goto g
	}
	h = f
h:
	if uint32(g+-65) < 26 {
		goto i
	}
	i = g
j:
	if h == i {
		c = c + l
		d = d + l
		e = e + -1
		goto e
	}
	m.StepsLeft = a
	return h - i
a:
	b = l1
	goto b
c:
	k = l4
	goto d
f:
	if uint32(l4) < uint32(l3) {
		goto k
	}
	j = l3
l:
	if uint32(l1) < uint32(j) {
		goto m
	}
	n = 1
n:
	if uint32(l4) < uint32(l1) {
		goto o
	}
	o = l1
p:
	if o == j {
		goto q
	}
	p = n
r:
	m.StepsLeft = a
	return p
g:
	h = f | 32
	goto h
i:
	i = g | 32
	goto j
k:
	j = l4
	goto l
m:
	n = -1
	goto n
o:
	o = l4
	goto p
q:
	p = 0
	goto r
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, L, N, w, e, i, x, O, P, Q, y, c, l, h, d int32
	var z, f, R, S, T, U, V, W, X, Y, g, Z, A, n, aa, B int32
	var o, ab, C, p, ac, D, q, ad, E, r, ae, F, G, af, s, H int32
	var ag, I, J, j, ah, t, ai, aj, u, ak, K, al int32
	v = m.G0
	k = l2 + 1
	if uint32(k) < 32769 {
		goto j
	}
	m.StepsLeft = b - 1
	L = Fn5415(m, k)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = L
k:
	i = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + i
	if uint32(l1+l2) <= uint32(x) {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(P)
	i = i + 1
	goto l
j:
	w = v - (l2+16)&-16
	m.G0 = w
	e = w
	goto k
b:
	m.StepsLeft = b
	return 0
c:
	if uint32(k) < 32769 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
n:
	m.G0 = v
	m.StepsLeft = b
	return K
o:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	K = ak
	goto c
p:
	y = 0
	c = 5381
	l = y
	h = y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = e + l
	z = l2 + h
	if uint32(z) < 8 {
		goto r
	}
	f = 33
	R = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	c = (((((((c*f+R)*f+S)*f+T)*f+U)*f+V)*f+W)*f+X)*f + Y
	l = l + 8
	h = h + -8
	goto q
m:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l2))) = uint8(Q)
	goto p
s:
	if u != 0 {
		goto o
	}
	K = 0
	goto c
r:
	g = e - h
	switch z {
	default:
		s = c
	case 1:
		goto t
	case 2:
		E = c
		r = g
		goto d
	case 3:
		goto u
	case 4:
		C = c
		p = g
		goto e
	case 5:
		goto v
	case 6:
		A = c
		n = g
		goto f
	case 7:
		goto w
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (ag|s)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != -1 {
		goto z
	}
	u = 0
A:
	goto s
g:
	af = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	s = F*33 + af
	goto x
d:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = E*33 + ae
	G = r + 1
	goto g
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = D*33 + ad
	r = q + 1
	goto d
e:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = C*33 + ac
	q = p + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = B*33 + ab
	p = o + 1
	goto e
f:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = A*33 + aa
	o = n + 1
	goto i
w:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	A = c*33 + Z
	n = e - h + 1
	goto f
t:
	F = c
	G = g
	goto g
u:
	D = c
	q = g
	goto h
v:
	B = c
	o = g
	goto i
z:
	j = H + J
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ah != s|-2147483648 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai != l2 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn7207(m, t+16, e, l2)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		u = j
		goto A
	}
a:
	I = j + 12
	goto y
}
func Fn5202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	var i, j int64
	m.StepsLeft = b - 1
	c = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 80
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 8589934594
	m.StepsLeft = b - 1
	d = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn5213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var k, f, g, h, i, c, d, e, l, n, o, p, q, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	f = 24
	g = k * f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h + g
	c = i + -12
	d = l1*f - g
	e = i
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 0 {
			break
		}
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e+-16))))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + -1
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			p = *(*int32)(unsafe.Add(a, uint32(c+4)))
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(h+(o|p)<<2))) = q
		}
		j = -24
		c = c + j
		d = d + 24
		e = e + j
		continue
		break
	}
	m.StepsLeft = b
	return
}
func Fn5216(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, j, d, l, e, g, n, o, f, h, p, q, k, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(j) < uint32(c) {
		goto c
	}
	d = j
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if l&4 == 0 {
		goto e
	}
	e = c
	g = c<<4 | 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		i = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n+g))))
	if o != 0 {
		k = e
		goto b
	}
	e = e + 1
	g = g + 16
	goto f
c:
	d = c
	goto d
a:
	m.StepsLeft = a
	return i
b:
	i = k
	goto a
e:
	f = c
	h = c*24 + 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == f {
		i = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p+h))))
	if q != 0 {
		k = f
		goto b
	}
	f = f + 1
	h = h + 24
	goto g
}
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, e, k, l, f, n, g, h, o int32
	i = *(*int32)(unsafe.Add(b, _consts[222]))
	d = i
	c = 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[15]))
	e = j + c
	k = *(*int32)(unsafe.Add(b, uint32(e+-4)))
	if k != l0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn5217(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, _consts[15]))
	h = g + c + 4
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(g+f*12)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(h))) = f
c:
	d = d + -1
	c = c + 12
	goto a
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
}
func Fn5263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, y, o, p, f, q, c, d, z, g, A, h, i, j, r, s int32
	var t, u, v, k, w, l, x, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e+(y|o)<<2)))
	if p == -1 {
		goto b
	}
	f = e + p
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == l1 {
		n = f
		goto c
	}
	c = f
	d = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != o {
		goto a
	}
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != A {
		goto a
	}
	h = 0
	if g == h {
		k = h
		goto d
	}
	i = d + 16
	j = l1 + 16
	r = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s != t {
		goto g
	}
	u = 1
	v = r + -1
	if v != 0 {
		i = i + u
		j = j + u
		r = v
		goto f
	}
	k = h
d:
	if k == 0 {
		n = c
		goto c
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == -1 {
		goto b
	}
	l = e + w
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != l1 {
		c = l
		d = x
		goto e
	}
	n = l
c:
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b
	return 0
g:
	k = s - t
	goto d
}
func Fn5264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, e, l, f, n, g, h, c, o, p, d int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) <= uint32(l1) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = k + l1<<4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	m.StepsLeft = b
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + (n|l1)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = f + h
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != l1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		d = c
		goto b
	}
e:
	g = c + 12
	goto d
}
func Fn5266(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, i, d, g, j, k, e, h, l, n, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i&4 == 0 {
		goto b
	}
	d = 0
	g = 8
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == d {
		f = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j+g))))
	if k == 0 {
		goto d
	}
	f = d
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
b:
	e = 0
	h = 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == e {
		f = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+h))))
	if n == 0 {
		goto f
	}
	f = e
	goto a
d:
	d = d + 1
	g = g + 16
	goto c
f:
	e = e + 1
	h = h + 24
	goto e
}
func Fn5267(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, d, e, i, l, n, f, g, j, o, p, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 == 0 {
		goto c
	}
	d = c<<4 + -8
	e = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	i = e + -1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+d))))
	if n == 0 {
		d = d + -16
		e = i
		goto d
	}
	h = i
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return
a:
	h = c
	goto b
c:
	f = c*24 + -16
	g = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto a
	}
	j = g + -1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+f))))
	if p == 0 {
		f = f + -24
		g = j
		goto e
	}
	h = j
	goto b
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, l, c, n, d, o, e, p, f, g, q int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if h&4 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5207(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	m.StepsLeft = a - 1
	Fn5278(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l + -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5253(m, l0)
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
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 26 {
		f = l0
		g = d
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if o&2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = e
	g = p
e:
	if g&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5072(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, h, f, e, g, i int32
	d = l3 + l1 + l5
	m.StepsLeft = a - 1
	b = Fn5415(m, d&-8+24)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	e = b + 16
	if l1 == f {
	} else {
		base.MemoryCopy(m, e, l0, l1)
	}
	g = e + l1
	if l3 == 0 {
	} else {
		base.MemoryCopy(m, g, l2, l3)
	}
	if l5 == 0 {
	} else {
		base.MemoryCopy(m, g+l3, l4, l5)
	}
	i = 0
	*(*uint8)(unsafe.Add(c, uint32(e+d))) = uint8(i)
	m.StepsLeft = a
	return b
}
func Fn5408(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -8
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5409(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -24
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5410(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -32
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5411(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -48
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5412(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -160
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5413(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if j != c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + -224
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = 16711935
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = base.I32_rotr(d&e, int32(8)) | base.I32_rotr(d, int32(24))&e ^ l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5414(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, l, e, f, n, o int32
	g = 0
	c = *(*int32)(unsafe.Add(b, _consts[223]))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == g {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+204))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	if l0&4095 != 0 {
		goto b
	}
	d = l0 & -2097152
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != c {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = l1 + 4095
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l - e&-4096
	f = 12
	m.StepsLeft = a - 1
	Fn5381(m, c, d, int32(uint32(l0)>>(uint(f)%32))&511, int32(uint32(e)>>(uint(f)%32)))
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
b:
	m.StepsLeft = a - 1
	Fn5368(m, 8501855)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	e = l1 + 1
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7236(m, e)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l0, l1)
a:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l1))) = uint8(g)
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn5375(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn5345(m, 1, 8562411, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, j, k, l, f, g int32
	c = *(*int32)(unsafe.Add(a, _consts[223]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(d) <= uint32(l0) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if uint32(l0) < uint32(d-h<<21) {
		g = -1
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+164))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = i
	m.StepsLeft = b - 1
	Fn5370(m, c, e, 2097152)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = k + -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f = l + -2097152
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	if uint32(l0) < uint32(f) {
		goto c
	}
e:
	g = 0
b:
	m.StepsLeft = b
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l0
	goto e
d:
	m.StepsLeft = b
	return 0
}
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, o, p, c, h, d, q, e, r, i, s, j, k, l, n int32
	var t, u, v, w int32
	_ = t
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) < uint32(f) {
		goto b
	}
	g = f
c:
	m.StepsLeft = b - 1
	Fn5448(m, l0, l1+16, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(p) <= uint32(l2) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	e = 3
f:
	m.StepsLeft = b - 1
	Fn5447(m, l0, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i
	k = e
	l = s
g:
	n = j + l
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(u)
	v = int32(*(*uint16)(unsafe.Add(a, _consts[225])))
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
d:
	m.StepsLeft = b
	return
b:
	g = l2
	goto c
a:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = h + 3
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(q) {
		j = c
		k = d
		l = h
		goto g
	}
	e = d
	goto f
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	c := m.M
	var f, b, e, g, h, i, d, j int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if l2 == b {
			break
		}
		e = l0 + 20 + b
		g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
		h = int32(*(*uint8)(unsafe.Add(c, uint32(l1+f+512+b))))
		i = g | (h ^ -1)
		*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(i)
		b = b + 1
		continue
		break
	}
	if l2 == 32 {
	} else {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 8 {
				break
			}
			j = 255
			*(*uint8)(unsafe.Add(c, uint32(l0+44+d))) = uint8(j)
			d = d + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, c, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 - (g + h)
b:
	if l2 != 0 {
		goto c
	}
	e = l3
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return e
c:
	if b == 0 {
		goto a
	}
	if b != l3+-16 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 255 {
		goto a
	}
	d = l3
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 - j
	e = d
	f = c
	goto d
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2147090432
	d = l3 + 16
	c = l3
	goto e
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var i, g, a, f, c, h, j, k, l, e int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = i & 255
	a = l0
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = 0
	c = a + 1
	if l1-c < 2 {
		e = f
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch h + -91 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		e = f
		goto b
	default:
	}
c:
	if h != g {
		a = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if l != 93 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	e = 1
b:
	m.StepsLeft = d
	return e
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if k == g {
		e = f
		goto b
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j&254 == 92 {
		a = a + 2
		goto a
	}
	goto c
	goto c
}
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, q, k, d, l, n, o, e, f, c, p, g, r int32
	_, _ = q, r
	h = *(*int32)(unsafe.Add(b, uint32(l5)))
	if h == 0 {
	} else {
		i = 0
		j = h + -1
		*(*int32)(unsafe.Add(b, uint32(l4)+152)) = j
		*(*int32)(unsafe.Add(b, uint32(l4)+148)) = i
		m.StepsLeft = a - 1
		q = Fn5521(m, l0, l1, l2, l3, l4, i, j)
		b = m.M
		a = m.StepsLeft
	}
	if l2&524288 != 0 {
		k = 1114111
	} else {
		k = -1
	}
	d = l5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = *(*int32)(unsafe.Add(b, uint32(d)))
		if l == -1 {
			break
		}
		n = d
		o = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = o + 1
			f = n + 4
			c = *(*int32)(unsafe.Add(b, uint32(f)))
			if e == c {
				n = f
				o = c
				continue
			}
			break
			break
		}
		p = -1
		if c == p {
			g = k
		} else {
			g = c + p
		}
		*(*int32)(unsafe.Add(b, uint32(l4)+152)) = g
		*(*int32)(unsafe.Add(b, uint32(l4)+148)) = e
		m.StepsLeft = a - 1
		r = Fn5521(m, l0, l1, l2, l3, l4, e, g)
		b = m.M
		a = m.StepsLeft
		d = f
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn5540(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, f, t, b, u, c, v, w, x, y, z, g, A, h, i, B int32
	var j, C, k, l, D, n, o, E, F, G, H, I, J, p, e, K int32
	var q, L, N, O, P, Q, R, r int32
	_ = L
	s = m.G0
	f = s - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
	if t != 0 {
		goto c
	}
	if l0 != 0 {
		q = l0
		goto e
	}
	b = f + 12
	if b != 0 {
		goto f
	}
	e = 4
b:
	if e < 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = K
e:
	if 32 < uint32(q+1) {
		goto c
	}
	L = 0
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[226])) = uint8(N)
	O = *(*int32)(unsafe.Add(a, _consts[228]))
	r = O
g:
	m.G0 = f + 16
	m.StepsLeft = d
	return r
c:
	P = *(*int32)(unsafe.Add(a, _consts[227]))
	m.StepsLeft = d - 1
	Q = Fn5525(m, l1, P)
	a = m.M
	d = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	r = Q
	goto g
f:
	if l1 == 0 {
		e = -51
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if u != 1346589253 {
		e = -31
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if c&1 == 0 {
		e = -32
		goto b
	}
	switch int32(4) {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	case 25:
		goto H
	case 26:
		goto I
	default:
		p = -34
	}
J:
	e = p
	goto b
d:
	e = -55
	goto b
a:
	p = 0
	goto J
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	goto a
C:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + 112
	goto a
z:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
A:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto a
y:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto a
x:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
w:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == -1 {
		goto d
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>13) & 1
	goto a
t:
	l = 0
	if c&128 == l {
		n = l
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	n = D
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>7) & 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>10) & 1
	goto a
H:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k == -1 {
		goto d
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>11) & 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>22) & 1
	goto a
G:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C<<3 + 88
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = c << 25 >> 31 & (l1 + 20)
	goto a
n:
	i = 0
	if c&16 == i {
		j = i
		goto L
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	j = B
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto a
o:
	if c&16 != 0 {
		goto M
	}
	h = int32(uint32(c)>>8) & 2
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	goto a
I:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	goto a
D:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != -1 {
		goto a
	}
	goto d
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto a
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	goto a
k:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
M:
	h = 1
	goto N
h:
	m.StepsLeft = d
	return 0
}
func Fn5626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	return
}
func Fn5631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	return
}
func Fn5632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1060366662362279074
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 3098927326965381290
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -4729309413028513390
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -7626776825740460061
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -7622211418569250115
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2563595384472711505
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6965556091613846334
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2463787394917988140
	return
}
func Fn5633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1230299281376055969
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4583966954114332360
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 8638871050018654530
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1111592415079452072
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 7466358040605728719
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2160240930085379202
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8350123849800275158
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8341449602262348382
	return
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var S, c, f, n, g, o, T, U, V, p, W, X, Y, q, Z, aa int32
	var r, h, ab, ac, ad, ae, s, t, u, v, af, aL, ag, aM, ah, aN int32
	var i, w, j, x, ai, aj, y, ak, al, am, z, an, ao, ap, A, aq int32
	var ar, as, at, au, B, C, D, E, av, aO, aP, F, G, d, H, aw int32
	var e, aQ, k, I, l, J, ax, ay, K, az, aA, aB, L, aC, aD, aE int32
	var N, aF, aG, aH, aI, aJ, O, P, Q, R, aK, aR, aS int32
	if l2 != 0 {
		F = l1
		G = int32(uint32(l2) >> 3)
		d = l3
		H = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			aw = 8 - H
			if uint32(aw) < uint32(d) {
				e = aw
			} else {
				e = d
			}
			aQ = m.G0
			k = aQ - 16
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
			if e == 0 {
			} else {
				base.MemoryCopy(m, k+8+H, F, e)
			}
			I = 3
			l = l0 + G<<(uint(I)%32)
			J = *(*int32)(unsafe.Add(a, uint32(k)+12))
			ax = 1
			ay = 572662306
			K = (int32(uint32(J)>>(uint(ax)%32))^J)&ay*I ^ J
			az = 2
			aA = 202116108
			aB = 5
			L = (int32(uint32(K)>>(uint(az)%32))^K)&aA*aB ^ K
			aC = 4
			aD = 15728880
			aE = 17
			N = (int32(uint32(L)>>(uint(aC)%32))^L)&aD*aE ^ L
			aF = 8
			aG = 65280
			aH = 257
			aI = (int32(uint32(N)>>(uint(aF)%32))^N)&aG*aH ^ N
			aJ = 16
			O = *(*int32)(unsafe.Add(a, uint32(k)+8))
			P = (int32(uint32(O)>>(uint(ax)%32))^O)&ay*I ^ O
			Q = (int32(uint32(P)>>(uint(az)%32))^P)&aA*aB ^ P
			R = (int32(uint32(Q)>>(uint(aC)%32))^Q)&aD*aE ^ Q
			aK = (int32(uint32(R)>>(uint(aF)%32))^R)&aG*aH ^ R
			aR = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = aI<<(uint(aJ)%32) | aK&65535 ^ aR
			aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
			*(*int32)(unsafe.Add(a, uint32(l)+4)) = aI&-65536 | int32(uint32(aK)>>(uint(aJ)%32)) ^ aS
			F = F + e
			G = G + 1
			d = d - e
			H = 0
			continue
			break
		}
	} else {
		S = int32(uint32(l3) >> 3)
		c = l0
		f = l1
		n = S + -1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if n < 0 {
				break
			}
			g = 4
			o = *(*int32)(unsafe.Add(a, uint32(f+g)))
			T = 1
			U = 572662306
			V = 3
			p = (int32(uint32(o)>>(uint(T)%32))^o)&U*V ^ o
			W = 2
			X = 202116108
			Y = 5
			q = (int32(uint32(p)>>(uint(W)%32))^p)&X*Y ^ p
			Z = 15728880
			aa = 17
			r = (int32(uint32(q)>>(uint(g)%32))^q)&Z*aa ^ q
			h = 8
			ab = 65280
			ac = 257
			ad = (int32(uint32(r)>>(uint(h)%32))^r)&ab*ac ^ r
			ae = 16
			s = *(*int32)(unsafe.Add(a, uint32(f)))
			t = (int32(uint32(s)>>(uint(T)%32))^s)&U*V ^ s
			u = (int32(uint32(t)>>(uint(W)%32))^t)&X*Y ^ t
			v = (int32(uint32(u)>>(uint(g)%32))^u)&Z*aa ^ u
			af = (int32(uint32(v)>>(uint(h)%32))^v)&ab*ac ^ v
			aL = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = ad<<(uint(ae)%32) | af&65535 ^ aL
			ag = c + g
			aM = *(*int32)(unsafe.Add(a, uint32(ag)))
			*(*int32)(unsafe.Add(a, uint32(ag))) = ad&-65536 | int32(uint32(af)>>(uint(ae)%32)) ^ aM
			c = c + h
			f = f + h
			n = n + -1
			continue
			break
		}
		ah = l3 & 7
		aN = m.G0
		i = aN - 16
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		if ah == 0 {
		} else {
			base.MemoryCopy(m, i+8, l1+l3&-8, ah)
		}
		w = 3
		j = l0 + S<<(uint(w)%32)
		x = *(*int32)(unsafe.Add(a, uint32(i)+12))
		ai = 1
		aj = 572662306
		y = (int32(uint32(x)>>(uint(ai)%32))^x)&aj*w ^ x
		ak = 2
		al = 202116108
		am = 5
		z = (int32(uint32(y)>>(uint(ak)%32))^y)&al*am ^ y
		an = 4
		ao = 15728880
		ap = 17
		A = (int32(uint32(z)>>(uint(an)%32))^z)&ao*ap ^ z
		aq = 8
		ar = 65280
		as = 257
		at = (int32(uint32(A)>>(uint(aq)%32))^A)&ar*as ^ A
		au = 16
		B = *(*int32)(unsafe.Add(a, uint32(i)+8))
		C = (int32(uint32(B)>>(uint(ai)%32))^B)&aj*w ^ B
		D = (int32(uint32(C)>>(uint(ak)%32))^C)&al*am ^ C
		E = (int32(uint32(D)>>(uint(an)%32))^D)&ao*ap ^ D
		av = (int32(uint32(E)>>(uint(aq)%32))^E)&ar*as ^ E
		aO = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = at<<(uint(au)%32) | av&65535 ^ aO
		aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = at&-65536 | int32(uint32(av)>>(uint(au)%32)) ^ aP
	}
	m.StepsLeft = b
	return
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var O, f, g, o, h, i, c, p, P, Q, R, S, T, U, V, W int32
	var q, X, Y, Z, r, aa, ab, ac, ad, ae, af, s, t, ag, aQ, u int32
	var v, w, ah, j, k, x, ai, aj, ak, al, am, an, ao, ap, y, aq int32
	var ar, as, z, at, au, av, aw, ax, A, B, C, D, d, E, ay, e int32
	var aR, F, G, H, az, l, n, I, aA, aB, aC, aD, aE, aF, aG, aH int32
	var J, aI, aJ, aK, K, aL, aM, aN, aO, aP, L, N int32
	if l2 != 0 {
		C = l1
		D = int32(uint32(l2) >> 3)
		d = l3
		E = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			ay = 8 - E
			if uint32(ay) < uint32(d) {
				e = ay
			} else {
				e = d
			}
			aR = m.G0
			F = 16
			G = aR - F
			H = 3
			az = l0 + D<<(uint(H)%32)
			l = *(*int32)(unsafe.Add(a, uint32(az)+4))
			n = 8
			I = *(*int32)(unsafe.Add(a, uint32(az)))
			aA = int32(uint32(I) >> (uint(F) % 32))
			aB = 65280
			aC = (int32(uint32(l)>>(uint(n)%32)) ^ aA) & aB
			aD = aC<<(uint(n)%32) ^ (l&-65536 | aA)
			aE = aD ^ aC
			aF = 4
			aG = 15728880
			aH = 17
			J = (int32(uint32(aE)>>(uint(aF)%32))^aD)&aG*aH ^ aE
			aI = 2
			aJ = 202116108
			aK = 5
			K = (int32(uint32(J)>>(uint(aI)%32))^J)&aJ*aK ^ J
			aL = 1
			aM = 572662306
			*(*int32)(unsafe.Add(a, uint32(G)+12)) = (int32(uint32(K)>>(uint(aL)%32))^K)&aM*H ^ K
			aN = (I ^ l<<(uint(n)%32)) & aB
			aO = aN<<(uint(n)%32) ^ (l<<(uint(F)%32) | I&65535)
			aP = aO ^ aN
			L = (int32(uint32(aP)>>(uint(aF)%32))^aO)&aG*aH ^ aP
			N = (int32(uint32(L)>>(uint(aI)%32))^L)&aJ*aK ^ L
			*(*int32)(unsafe.Add(a, uint32(G)+8)) = (int32(uint32(N)>>(uint(aL)%32))^N)&aM*H ^ N
			if e == 0 {
			} else {
				base.MemoryCopy(m, C, G+8+E, e)
			}
			C = C + e
			D = D + 1
			d = d - e
			E = 0
			continue
			break
		}
	} else {
		O = int32(uint32(l3) >> 3)
		f = l0
		g = l1
		o = O + -1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if o < 0 {
				break
			}
			h = 4
			i = *(*int32)(unsafe.Add(a, uint32(f+h)))
			c = 8
			p = *(*int32)(unsafe.Add(a, uint32(f)))
			P = 16
			Q = int32(uint32(p) >> (uint(P) % 32))
			R = 65280
			S = (int32(uint32(i)>>(uint(c)%32)) ^ Q) & R
			T = S<<(uint(c)%32) ^ (i&-65536 | Q)
			U = T ^ S
			V = 15728880
			W = 17
			q = (int32(uint32(U)>>(uint(h)%32))^T)&V*W ^ U
			X = 2
			Y = 202116108
			Z = 5
			r = (int32(uint32(q)>>(uint(X)%32))^q)&Y*Z ^ q
			aa = 1
			ab = 572662306
			ac = 3
			*(*int32)(unsafe.Add(a, uint32(g+h))) = (int32(uint32(r)>>(uint(aa)%32))^r)&ab*ac ^ r
			ad = (p ^ i<<(uint(c)%32)) & R
			ae = ad<<(uint(c)%32) ^ (i<<(uint(P)%32) | p&65535)
			af = ae ^ ad
			s = (int32(uint32(af)>>(uint(h)%32))^ae)&V*W ^ af
			t = (int32(uint32(s)>>(uint(X)%32))^s)&Y*Z ^ s
			*(*int32)(unsafe.Add(a, uint32(g))) = (int32(uint32(t)>>(uint(aa)%32))^t)&ab*ac ^ t
			f = f + c
			g = g + c
			o = o + -1
			continue
			break
		}
		ag = l3 & 7
		aQ = m.G0
		u = 16
		v = aQ - u
		w = 3
		ah = l0 + O<<(uint(w)%32)
		j = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		k = 8
		x = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(uint32(x) >> (uint(u) % 32))
		aj = 65280
		ak = (int32(uint32(j)>>(uint(k)%32)) ^ ai) & aj
		al = ak<<(uint(k)%32) ^ (j&-65536 | ai)
		am = al ^ ak
		an = 4
		ao = 15728880
		ap = 17
		y = (int32(uint32(am)>>(uint(an)%32))^al)&ao*ap ^ am
		aq = 2
		ar = 202116108
		as = 5
		z = (int32(uint32(y)>>(uint(aq)%32))^y)&ar*as ^ y
		at = 1
		au = 572662306
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = (int32(uint32(z)>>(uint(at)%32))^z)&au*w ^ z
		av = (x ^ j<<(uint(k)%32)) & aj
		aw = av<<(uint(k)%32) ^ (j<<(uint(u)%32) | x&65535)
		ax = aw ^ av
		A = (int32(uint32(ax)>>(uint(an)%32))^aw)&ao*ap ^ ax
		B = (int32(uint32(A)>>(uint(aq)%32))^A)&ar*as ^ A
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = (int32(uint32(B)>>(uint(at)%32))^B)&au*w ^ B
		if ag == 0 {
		} else {
			base.MemoryCopy(m, l1+l3&-8, v+8, ag)
		}
	}
	m.StepsLeft = b
	return
}
func Fn5650(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, S, T, A, B, j, C, d, D, U, e, k, l, n, E, f int32
	var o, p, F, q, G, H, V, I, W, X, r, c, J, K, g, L int32
	var Y, h, s, t, u, N, i, v, w, O, x, P, Q, Z, R, aa int32
	var y int32
	_, _ = U, Y
	z = 1
	if l1 == 0 {
		y = z
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+208))
		if S != 0 {
			y = z
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			A = 3
			B = int32(uint32(T) >> (uint(A) % 32))
			j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			C = l0 + j&-8
			d = j & 7
			D = d << (uint(A) % 32)
			U = base.B2i32(uint32(d) < 4)
			if uint32(d) < 4 {
				e = l1 << (uint(D) % 32)
			} else {
				e = 0
			}
			k = (int32(uint32(e)>>1)^e)&572662306*3 ^ e
			l = (int32(uint32(k)>>2)^k)&202116108*5 ^ k
			n = (int32(uint32(l)>>4)^l)&15728880*17 ^ l
			E = (int32(uint32(n)>>8)^n)&65280*257 ^ n
			if uint32(d) < 4 {
				f = 0
			} else {
				f = l1 << (uint(D+-32) % 32)
			}
			o = (int32(uint32(f)>>1)^f)&572662306*3 ^ f
			p = (int32(uint32(o)>>2)^o)&202116108*5 ^ o
			F = 4
			q = (int32(uint32(p)>>(uint(F)%32))^p)&15728880*17 ^ p
			G = (int32(uint32(q)>>8)^q)&65280*257 ^ q
			H = 16
			V = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(C))) = E&65535 | G<<(uint(H)%32) ^ V
			I = l0 + (j|F)&-4
			W = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = int32(uint32(E)>>(uint(H)%32)) | G&-65536 ^ W
			if base.I32_extend8_s(l1) < 0 {
				X = *(*int32)(unsafe.Add(a, uint32(l0)+204))
				r = B + -1
				if X != r {
					c = r
				} else {
					m.StepsLeft = b - 1
					Fn5646(m, l0, 24)
					a = m.M
					b = m.StepsLeft
					c = r
				}
			} else {
				c = B + -1
			}
			J = 128
			K = l0 + c&-8
			g = c & 7
			L = g << 3
			Y = base.B2i32(uint32(g) < 4)
			if uint32(g) < 4 {
				h = J << (uint(L) % 32)
			} else {
				h = 0
			}
			s = (int32(uint32(h)>>1)^h)&572662306*3 ^ h
			t = (int32(uint32(s)>>2)^s)&202116108*5 ^ s
			u = (int32(uint32(t)>>4)^t)&15728880*17 ^ t
			N = (int32(uint32(u)>>8)^u)&65280*257 ^ u
			if uint32(g) < 4 {
				i = 0
			} else {
				i = J << (uint(L+-32) % 32)
			}
			v = (int32(uint32(i)>>1)^i)&572662306*3 ^ i
			w = (int32(uint32(v)>>2)^v)&202116108*5 ^ v
			O = 4
			x = (int32(uint32(w)>>(uint(O)%32))^w)&15728880*17 ^ w
			P = (int32(uint32(x)>>8)^x)&65280*257 ^ x
			Q = 16
			Z = *(*int32)(unsafe.Add(a, uint32(K)))
			*(*int32)(unsafe.Add(a, uint32(K))) = N&65535 | P<<(uint(Q)%32) ^ Z
			R = l0 + (c|O)&-4
			aa = *(*int32)(unsafe.Add(a, uint32(R)))
			*(*int32)(unsafe.Add(a, uint32(R))) = int32(uint32(N)>>(uint(Q)%32)) | P&-65536 ^ aa
			m.StepsLeft = b - 1
			Fn5646(m, l0, 24)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967296
			y = 0
		}
	}
	m.StepsLeft = b
	return y
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, k, l, O, P, c, z, g, d, u, v, n, o, A, i, Q int32
	var B, C, D, p, E, R, w, S, F, q, T, U, e, G, h, f int32
	var x, y, r, s, H, j, V, I, J, K, L, W, t int32
	N = m.G0
	k = N - 16
	m.G0 = k
	l = int32(uint32(l2) >> 3)
	O = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if O != 0 {
		p = 1
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	c = int32(uint32(P) >> 3)
	z = 0
	g = l1
	d = z
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(d) {
		p = z
		goto d
	}
	u = l - d
	v = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if v != 0 {
		goto e
	}
	if uint32(u) < uint32(c) {
		goto e
	}
	n = g
	o = 0 - d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l+o) < uint32(c) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn5642(m, l0, n, 0, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	n = n + c
	o = o - c
	goto h
j:
	E = l2 & 7
	if E == 0 {
		t = p
		goto b
	}
	if p != 0 {
		t = p
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
	w = R << (uint(E) % 32)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
	F = int32(int64(w) | int64(S))
	if 255 < uint32(w) {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(F)
	t = 0
b:
	m.G0 = k + 16
	m.StepsLeft = a
	return t
d:
	goto j
e:
	A = c - v
	if uint32(u) < uint32(A) {
		goto l
	}
	i = A
m:
	m.StepsLeft = a - 1
	Fn5642(m, l0, g, v, i)
	b = m.M
	a = m.StepsLeft
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	B = Q + i
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = B
	C = g + i
	D = i + d
	if B != c {
		g = C
		d = D
		goto a
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
	g = C
	d = D
	goto a
i:
	g = n
	d = 0 - o
	goto a
l:
	i = u
	goto m
k:
	*(*uint8)(unsafe.Add(b, uint32(k)+15)) = uint8(F)
	q = 1
	T = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if T != 0 {
		L = q
		goto f
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	e = int32(uint32(U) >> 3)
	G = 0
	h = k + 15
	f = G
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) <= uint32(f) {
		L = G
		goto f
	}
	x = q - f
	y = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if y != 0 {
		goto g
	}
	if uint32(x) < uint32(e) {
		goto g
	}
	r = h
	s = 0 - f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q+s) < uint32(e) {
		goto o
	}
	m.StepsLeft = a - 1
	Fn5642(m, l0, r, 0, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	r = r + e
	s = s - e
	goto n
p:
	W = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(W)
	t = L
	goto b
f:
	goto p
g:
	H = e - y
	if uint32(x) < uint32(H) {
		goto q
	}
	j = H
r:
	m.StepsLeft = a - 1
	Fn5642(m, l0, h, y, j)
	b = m.M
	a = m.StepsLeft
	V = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	I = V + j
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = I
	J = h + j
	K = j + f
	if I != e {
		h = J
		f = K
		goto c
	}
	m.StepsLeft = a - 1
	Fn5647(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
	h = J
	f = K
	goto c
o:
	h = r
	f = 0 - s
	goto c
q:
	j = x
	goto r
}
func Fn5672(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, e, v, L, l, w, x, y, f, n, z, A, N, o, i, B int32
	var g, p, C, D, j, q, r, E, F, O, s, k, G, h, t, H int32
	var I, c, d, u, P, Q, R, S, T, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	L = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = L
	l = 10318864
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = A
	N = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = N + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(i) <= uint32(f) {
		B = l1 + 24
		if i == 0 {
		} else {
			base.MemoryCopy(m, B+o, l, i)
		}
		m.StepsLeft = a - 1
		Fn5671(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5671(m, l1, l+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		p = g
		C = 0
	} else {
		p = 0
		C = o
	}
	D = f - p
	if D == 0 {
	} else {
		base.MemoryCopy(m, l1+C+24, l+p, D)
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = F
	O = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = O + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(k) <= uint32(j) {
		G = l1 + 24
		if k == 0 {
		} else {
			base.MemoryCopy(m, G+s, q, k)
		}
		m.StepsLeft = a - 1
		Fn5671(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(j) {
				m.StepsLeft = a - 1
				Fn5671(m, l1, q+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		t = h
		H = 0
	} else {
		t = 0
		H = s
	}
	I = j - t
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+24, q+t, I)
	}
	c = l0
	d = l1
	u = 4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u == 0 {
			break
		}
		P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(P)
		Q = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(Q)
		R = *(*int32)(unsafe.Add(b, uint32(d)))
		S = int32(uint32(R) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(S)
		T = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
		J = 4
		c = c + J
		d = d + J
		u = u + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5677(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, e, v, L, l, w, x, y, f, n, z, A, N, o, i, B int32
	var g, p, C, D, j, q, r, E, F, O, s, k, G, h, t, H int32
	var I, c, d, u, P, Q, R, S, T, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	L = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = L
	l = 10318864
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = A
	N = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = N + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(i) <= uint32(f) {
		B = l1 + 28
		if i == 0 {
		} else {
			base.MemoryCopy(m, B+o, l, i)
		}
		m.StepsLeft = a - 1
		Fn5676(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5676(m, l1, l+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		p = g
		C = 0
	} else {
		p = 0
		C = o
	}
	D = f - p
	if D == 0 {
	} else {
		base.MemoryCopy(m, l1+C+28, l+p, D)
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = F
	O = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = O + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(k) <= uint32(j) {
		G = l1 + 28
		if k == 0 {
		} else {
			base.MemoryCopy(m, G+s, q, k)
		}
		m.StepsLeft = a - 1
		Fn5676(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(j) {
				m.StepsLeft = a - 1
				Fn5676(m, l1, q+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		t = h
		H = 0
	} else {
		t = 0
		H = s
	}
	I = j - t
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+28, q+t, I)
	}
	c = l0
	d = l1
	u = 5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u == 0 {
			break
		}
		P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(P)
		Q = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(Q)
		R = *(*int32)(unsafe.Add(b, uint32(d)))
		S = int32(uint32(R) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(S)
		T = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
		J = 4
		c = c + J
		d = d + J
		u = u + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5681(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, e, v, L, l, w, x, y, f, n, z, A, N, o, i, B int32
	var g, p, C, D, j, q, r, E, F, O, s, k, G, h, t, H int32
	var I, c, d, u, P, Q, R, S, T, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	L = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = L
	l = 10318864
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = A
	N = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = N + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(i) <= uint32(f) {
		B = l1 + 40
		if i == 0 {
		} else {
			base.MemoryCopy(m, B+o, l, i)
		}
		m.StepsLeft = a - 1
		Fn5680(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5680(m, l1, l+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		p = g
		C = 0
	} else {
		p = 0
		C = o
	}
	D = f - p
	if D == 0 {
	} else {
		base.MemoryCopy(m, l1+C+40, l+p, D)
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = F
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = O + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(k) <= uint32(j) {
		G = l1 + 40
		if k == 0 {
		} else {
			base.MemoryCopy(m, G+s, q, k)
		}
		m.StepsLeft = a - 1
		Fn5680(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(j) {
				m.StepsLeft = a - 1
				Fn5680(m, l1, q+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		t = h
		H = 0
	} else {
		t = 0
		H = s
	}
	I = j - t
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+40, q+t, I)
	}
	c = l0
	d = l1
	u = 8
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u == 0 {
			break
		}
		P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(P)
		Q = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(Q)
		R = *(*int32)(unsafe.Add(b, uint32(d)))
		S = int32(uint32(R) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(S)
		T = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
		J = 4
		c = c + J
		d = d + J
		u = u + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5685(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, e, v, L, l, w, x, y, f, n, z, A, N, o, i, B int32
	var g, p, C, D, j, q, r, E, F, O, s, k, G, h, t, H int32
	var I, c, d, u, P, Q, R, S, T, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	L = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = L
	l = 10318864
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = A
	N = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = N + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(i) <= uint32(f) {
		B = l1 + 48
		if i == 0 {
		} else {
			base.MemoryCopy(m, B+o, l, i)
		}
		m.StepsLeft = a - 1
		Fn5684(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(g+63) < uint32(f) {
				m.StepsLeft = a - 1
				Fn5684(m, l1, l+g)
				b = m.M
				a = m.StepsLeft
				g = g + 64
				continue
			}
			break
			break
		}
		p = g
		C = 0
	} else {
		p = 0
		C = o
	}
	D = f - p
	if D == 0 {
	} else {
		base.MemoryCopy(m, l1+C+48, l+p, D)
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = F
	O = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = O + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(k) <= uint32(j) {
		G = l1 + 48
		if k == 0 {
		} else {
			base.MemoryCopy(m, G+s, q, k)
		}
		m.StepsLeft = a - 1
		Fn5684(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h+63) < uint32(j) {
				m.StepsLeft = a - 1
				Fn5684(m, l1, q+h)
				b = m.M
				a = m.StepsLeft
				h = h + 64
				continue
			}
			break
			break
		}
		t = h
		H = 0
	} else {
		t = 0
		H = s
	}
	I = j - t
	if I == 0 {
	} else {
		base.MemoryCopy(m, l1+H+48, q+t, I)
	}
	c = l0
	d = l1
	u = 10
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u == 0 {
			break
		}
		P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
		*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(P)
		Q = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
		*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(Q)
		R = *(*int32)(unsafe.Add(b, uint32(d)))
		S = int32(uint32(R) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(S)
		T = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
		J = 4
		c = c + J
		d = d + J
		u = u + -1
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn5705(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, h, N, O, P, aN, aO, aP, aQ, aR, aS, aT, aU, Q, R, S int32
	var T, U, V, W, X, p, q, r, s, t, u, v, w, j, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, f, g, x, y, z, A, B, C, D int32
	var E, k, F, G, H, I, J, K, L, l, c, d, ah, ai, aj, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, i, n, o, aV int32
	var aW, aX, aY, aZ int32
	var a0 int64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aM == 0 {
	} else {
		h = -32
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h == 0 {
				break
			}
			N = *(*int32)(unsafe.Add(a, uint32(l1+73+h+32)))
			O = 16711935
			*(*int32)(unsafe.Add(a, uint32(l1+h+64))) = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
			h = h + 4
			continue
			break
		}
		m.StepsLeft = b - 1
		Fn5704(m, l1)
		a = m.M
		b = m.StepsLeft
		P = 32
		m.StepsLeft = b - 1
		Fn7205(m, l1+P, P)
		a = m.M
		b = m.StepsLeft
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = aN
	q = aO
	r = aP
	s = aQ
	t = aR
	u = aS
	v = aT
	w = aU
	j = 0
	Y = Q
	Z = R
	aa = S
	ab = T
	ac = U
	ad = V
	ae = W
	af = X
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if j == 8 {
			break
		}
		ag = j << 11
		f = ag + 10345024
		g = ag + 10344000
		x = p
		y = q
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		k = Y
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		l = -16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if l == 0 {
				break
			}
			c = 255
			d = 2
			ah = *(*int32)(unsafe.Add(a, uint32(g+k&c<<(uint(d)%32))))
			ai = ah ^ F
			aj = *(*int32)(unsafe.Add(a, uint32(g+ai&c<<(uint(d)%32))))
			ak = aj ^ G
			al = *(*int32)(unsafe.Add(a, uint32(f+ak&c<<(uint(d)%32))))
			e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
			am = al ^ H
			an = *(*int32)(unsafe.Add(a, uint32(f+am&c<<(uint(d)%32))))
			ao = an ^ I
			ap = *(*int32)(unsafe.Add(a, uint32(g+ao&c<<(uint(d)%32))))
			aq = ap ^ J
			ar = *(*int32)(unsafe.Add(a, uint32(g+aq&c<<(uint(d)%32))))
			as = ar ^ K
			at = *(*int32)(unsafe.Add(a, uint32(f+as&c<<(uint(d)%32))))
			au = at ^ L
			av = *(*int32)(unsafe.Add(a, uint32(f+au&c<<(uint(d)%32))))
			aw = av ^ E
			ax = *(*int32)(unsafe.Add(a, uint32(g+aw&c<<(uint(d)%32))))
			ay = ax ^ D
			az = *(*int32)(unsafe.Add(a, uint32(g+ay&c<<(uint(d)%32))))
			aA = az ^ C
			aB = *(*int32)(unsafe.Add(a, uint32(f+aA&c<<(uint(d)%32))))
			aC = aB ^ B
			aD = *(*int32)(unsafe.Add(a, uint32(f+aC&c<<(uint(d)%32))))
			aE = aD ^ A
			aF = *(*int32)(unsafe.Add(a, uint32(g+aE&c<<(uint(d)%32))))
			aG = aF ^ z
			aH = *(*int32)(unsafe.Add(a, uint32(g+aG&c<<(uint(d)%32))))
			aI = aH ^ y
			aJ = *(*int32)(unsafe.Add(a, uint32(f+aI&c<<(uint(d)%32))))
			aK = ah ^ x ^ aJ
			aL = *(*int32)(unsafe.Add(a, uint32(f+aK&c<<(uint(d)%32))))
			x = base.I32_rotr(aK, e)
			y = base.I32_rotr(aL^aI, e)
			z = base.I32_rotr(aJ^aG, e)
			A = base.I32_rotr(aH^aE, e)
			B = base.I32_rotr(aF^aC, e)
			C = base.I32_rotr(aD^aA, e)
			D = base.I32_rotr(aB^ay, e)
			E = base.I32_rotr(az^aw, e)
			k = base.I32_rotr(aj^k^aL, e)
			F = base.I32_rotr(al^ai, e)
			G = base.I32_rotr(an^ak, e)
			H = base.I32_rotr(ap^am, e)
			I = base.I32_rotr(ar^ao, e)
			J = base.I32_rotr(at^aq, e)
			K = base.I32_rotr(av^as, e)
			L = base.I32_rotr(ax^au, e)
			l = l + 4
			continue
			break
		}
		p = x
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		j = j + 1
		Y = k
		Z = F
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		af = L
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = w ^ X
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = v ^ W
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u ^ V
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t ^ U
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = s ^ T
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r ^ S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q ^ R
	*(*int32)(unsafe.Add(a, uint32(l1))) = p ^ Q
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 32 {
			break
		}
		n = l0 + i
		o = l1 + i
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aV)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
		*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(o)))
		aY = int32(uint32(aX) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(aY)
		aZ = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aZ)
		i = i + 4
		continue
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(108))
	m.StepsLeft = b
	return
}
func Fn5710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, d, b, e, g, h, i, o, f, j, k, l int32
	n = m.G0
	d = n - 32
	m.G0 = d
	b = -32
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == 0 {
			break
		}
		g = 32
		h = *(*int32)(unsafe.Add(c, uint32(l1+b+g)))
		*(*int32)(unsafe.Add(c, uint32(d+b+g))) = h
		i = l0 + b + 64
		o = *(*int32)(unsafe.Add(c, uint32(i)))
		f = o + e
		j = h + f
		*(*int32)(unsafe.Add(c, uint32(i))) = j
		if f != 0 {
			k = 0
		} else {
			k = e
		}
		if uint32(j) < uint32(f) {
			l = 1
		} else {
			l = k
		}
		b = b + 4
		e = l
		continue
		break
	}
	m.StepsLeft = a - 1
	Fn5711(m, l0, d)
	c = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return
}
func Fn5744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, w, d, c, g, x, e, N, O, P, Q, R, S, T int32
	var U, f, V, y, o, W, z, p, X, A, q, Y, B, r, Z, C int32
	var s, aa, D, E, ab, t, F, ac, G, H, i, ad, u, ae, af, h int32
	var I, J, ag, K, L, ah, v, ai, j int32
	k = 0
	if l1 == k {
		j = k
		goto a
	}
	l = 8508175
	n = 4
	w = 0
	d = 5381
	c = w
	g = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = n + g
	if uint32(x) < 8 {
		goto j
	}
	e = 33
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[235]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))))
	d = (((((((d*e+N)*e+O)*e+P)*e+Q)*e+R)*e+S)*e+T)*e + U
	c = c + 8
	g = g + -8
	goto i
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return
k:
	if h == 0 {
		j = k
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 10 {
		K = h
		L = I
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = ag
l:
	if L&255 != 4 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	j = ah
	goto a
j:
	f = l - g
	switch x {
	default:
		t = d
	case 1:
		goto n
	case 2:
		C = d
		s = f
		goto c
	case 3:
		goto o
	case 4:
		A = d
		q = f
		goto d
	case 5:
		goto p
	case 6:
		y = d
		o = f
		goto e
	case 7:
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = F + (ac|t)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != -1 {
		goto t
	}
	h = 0
u:
	goto k
f:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	t = D*33 + ab
	goto r
c:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	D = C*33 + aa
	E = s + 1
	goto f
g:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = B*33 + Z
	s = r + 1
	goto c
d:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = A*33 + Y
	r = q + 1
	goto g
h:
	X = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = z*33 + X
	q = p + 1
	goto d
e:
	W = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = y*33 + W
	p = o + 1
	goto h
q:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))))
	y = d*33 + V
	o = l - g + 1
	goto e
n:
	D = d
	E = f
	goto f
o:
	B = d
	r = f
	goto g
p:
	z = d
	p = f
	goto h
t:
	i = F + H
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad != t|-2147483648 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != n {
		goto b
	}
	m.StepsLeft = b - 1
	af = Fn7207(m, u+16, l, n)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		h = i
		goto u
	}
b:
	G = i + 12
	goto s
m:
	v = 0
	m.StepsLeft = b - 1
	Fn6840(m, v, 8192, 8555872, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		j = v
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, i, j, k, l, n, o, p, c, d, e, q, r, g int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if f == 0 {
		goto d
	}
	base.MemoryFill(m, l0, int32(0), f)
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if uint32(l4) <= uint32(h) {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	c = l0
	d = l0
	e = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = q ^ 54
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	g = 1
	c = c + g
	d = d + g
	e = e + -1
	goto f
e:
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, l0, l3, l4)
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
	goto c
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, g, e, n, f, o, h, p, i, j, k, q int32
	if l1&128 == 0 {
		goto a
	}
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l <= c {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
	f = 4
d:
	m.StepsLeft = a - 1
	Fn5447(m, l0, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = h
	j = f
	k = p
f:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = j
	c = c + 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + 4
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(n) {
		i = d
		j = e
		k = g
		goto f
	}
	f = e
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var j, o, d, e, c, f, g, h, a, k, l, i int32
	j = 0
	o = *(*int32)(unsafe.Add(n, uint32(l0)))
	e = o - l2
	f = j
	h = j
	d = e
	c = f
	g = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l1<<2 == c {
			break
		}
		a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
		k = a + -48
		if uint32(k&255) <= 9 {
			i = k
		} else {
			if 5 < uint32((a+-65)&255) {
				if uint32((a+-97)&255) < 6 {
					l = a + -87
				} else {
					l = -1
				}
				i = l
			} else {
				i = a + -55
			}
		}
		e = d + -1
		f = c + 4
		h = int32(int64(i<<(uint(c)%32)) | int64(g))
		d = e
		c = f
		g = h
		continue
		break
	}
	m.StepsLeft = b
	return g
}
func Fn5899(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, o, D, c, E, h, F, i, G, p, j, H, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, I, f, e, g, J, z int32
	var A, K int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, _consts[238]))
	if 11 < uint32(o) {
		c = 8439109
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[239])))
	c = D
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E != 0 {
		goto f
	}
	e = c - c
g:
	m.StepsLeft = a - 1
	g = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	z = 0
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	A = g + 16
	if e == z {
		goto h
	}
	base.MemoryCopy(m, A, c, e)
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(A+e))) = uint8(K)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	e = f - c
	goto g
a:
	q = d + -5
	r = d + -4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	l = r + s
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = l
		goto i
	}
	w = t
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if I != 0 {
		w = y
		n = n + x
		goto j
	}
	f = y
	goto b
f:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		f = i
		goto b
	}
	p = 3
	j = c + p
	if j&p == 0 {
		d = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if H == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn5906(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, d, f, c, l, n, g int32
	_ = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&268435456 != 0 {
		e = 11255424
	} else {
		e = 11255428
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	j = Fn3473(m, l1, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		g = 6
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
}
func Fn5913(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn5915(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, k, l, f, n, o, p, g, q, d, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if j != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[240]))
	if k == l {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	g = p + 200
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
}
func Fn5916(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, l, e, n, o, p, f, g, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c+-16)))
	if j != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[240]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
a:
	m.StepsLeft = a
	return
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c+-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+-32)))
	f = p + 48
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5906(m, g, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5925(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+104))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn5926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+108))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn5935(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + int32(uint32(n)>>14)&1
	goto a
}
func Fn5939(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto c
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
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[240]))
	if j == k {
		goto b
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if f == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	Fn5940(m, l1, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
}
func Fn5941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, c, F, h, G, i, H, q, j, I, k, d int32
	var r, s, t, u, l, v, w, x, n, y, z, J, f, e, g, K int32
	var A, B, L int32
	_ = D
	C = *(*int32)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = b - 1
	D = Fn3473(m, l0, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o+-16))) = l1
	*(*int64)(unsafe.Add(a, uint32(o+-12))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 0 {
		goto d
	}
	e = c - c
e:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e == A {
		goto f
	}
	base.MemoryCopy(m, B, c, e)
f:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	e = f - c
	goto e
a:
	r = d + -5
	s = d + -4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	l = s + t
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = l
		goto g
	}
	x = u
	n = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if J != 0 {
		x = z
		n = n + y
		goto h
	}
	f = z
	goto b
d:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H == 0 {
		f = i
		goto b
	}
	q = 3
	j = c + q
	if j&q == 0 {
		d = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if I == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
	goto a
}
func Fn5947(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, c, k, l, e, n, o int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i+-32)))
	c = *(*int32)(unsafe.Add(b, uint32(j)+192))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if k&64 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = c + -48
	m.StepsLeft = a - 1
	Fn5948(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5949(m, e, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = a - 1
	Fn5948(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, q, r, s, t, g, u, d, h, i, j int32
	var f, v, w, x, e, y int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n+-32)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o != 0 {
		goto d
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	r = Fn3385(m, q, 8438707, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if t != 0 {
		goto e
	}
	e = c
b:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g != 0 {
		f = g
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = u
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if h != 0 {
		d = h
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if i == 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
h:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	f = d
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if v != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto b
}
func Fn5967(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[240]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if f&2097152 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	if f&262141 == 128 {
		goto f
	}
	g = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto a
f:
	g = 3
	goto g
}
func Fn5972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, l, c, n, o, p, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
c:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 2 {
		g = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+100))
	g = q
e:
	m.StepsLeft = b - 1
	Fn5929(m, l0, l1, o, l+1, n, 32, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn5977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, k, l, n, o, p, c, f, q, r, d, g, s, h int32
	var t int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != 1 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if j&4 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn3570(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return -1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+64))
	c = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if uint32(f+-63) < 2 {
		goto e
	}
	if f != 164 {
		goto f
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == o+1 {
		goto g
	}
f:
	c = c + 28
	goto d
c:
	m.StepsLeft = b
	return 0
h:
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
i:
	m.StepsLeft = b
	return 0
g:
	if f != 64 {
		d = 0
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = r
j:
	goto h
}
func Fn5984(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, f, h, i, d, j, k, l, n, o, e int32
	var p int64
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f&2097152 == 0 {
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[55]))
	d = *(*int32)(unsafe.Add(b, uint32(i)+224))
	if f&2 == h {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	k = Fn5300(m, 8534644, 1, d+16, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = k
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	p = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = p
	m.StepsLeft = a - 1
	n = Fn4904(m, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6009(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, e, p, q, f, r, s, g, t, d, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(o+-16)))
	if c != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, _consts[148]))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[240]))
	if p == q {
		goto a
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8408976, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&12582912 == 4194304 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = t
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	j = 0
h:
	if j != 0 {
		goto i
	}
	k = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
	goto a
k:
	j = i
	goto h
g:
	h = d + -1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		d = h
		goto f
	}
	goto k
i:
	k = 3
	goto j
}
func Fn6012(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, o, p, q, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[240]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 == 0 {
		g = 2
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+-5))))
	if q&32 != 0 {
		goto g
	}
	f = 3
h:
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
g:
	f = 2
	goto h
}
func Fn6014(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, o, p, q, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[240]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 == 0 {
		g = 2
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+-5))))
	if q&32 != 0 {
		goto g
	}
	f = 2
h:
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
g:
	f = 3
	goto h
}
func Fn6016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, f, n, o, g, p, h, q, r, i, s, t, j int32
	var d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	if c != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[240]))
	if n == o {
		goto a
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	h = 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if q&32 == 0 {
		d = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if i == 0 {
		d = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == t {
		goto g
	}
	j = 2
h:
	d = j
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto a
g:
	j = 3
	goto h
}
func Fn6017(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, g, h, v, w, i, x, j, y, k, l, c, d, e int32
	var z, A, n, o, p, f, q, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(u+-16)))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, _consts[148]))
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+16))
	w = *(*int32)(unsafe.Add(b, _consts[240]))
	if v == w {
		goto a
	}
f:
	i = 0
	m.StepsLeft = a - 1
	Fn5351(m, i, 8408976, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, uint32(g)+8))
	y = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if y != 10 {
		r = 2
		goto g
	}
	k = j + 16
	l = 8408299
	if k != l {
		goto h
	}
	f = 0
b:
	if f != 0 {
		goto i
	}
	q = 3
j:
	r = q
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto a
h:
	c = k
	d = l
	e = 10
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[3]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[3]))))
	if o == p {
		c = c + n
		d = d + n
		e = e + -1
		goto k
	}
	f = o - p
	goto b
l:
	f = 0
	goto b
i:
	q = 2
	goto j
}
func Fn6026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if o != 0 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8453499, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
d:
	e = d + 32
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 != 10 {
		f = e
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, f, k, l, d, n, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
c:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 2 {
		g = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+316))
	g = o
e:
	m.StepsLeft = b - 1
	Fn5929(m, l0, l1, l, 0, d, 16, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn6046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n, o, p, q, r int32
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
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[240]))
	if i == j {
		goto b
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	l = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a - 1
	o = Fn3467(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6047(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6047(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6052(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6057(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+320))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn6058(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	if i == j {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+324))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn6060(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g+-16)))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[240]))
	if h == i {
		goto a
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(c)+300))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 2 {
		f = 0
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+316))
	f = n
e:
	m.StepsLeft = a - 1
	Fn5929(m, l0, l1, k, 0, c, 1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
}
func Fn6061(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto c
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
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[240]))
	if j == k {
		goto b
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+184))
	if f == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5949(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
}
func Fn6076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&268435539 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		m.StepsLeft = b
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o&1 | 2
	goto a
}
func Fn6117(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[240]))
	if l == n {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto f
	}
	g = 1
g:
	if g&l2 != 0 {
		goto h
	}
	h = 2
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = p
	goto g
h:
	h = 3
	goto i
}
func Fn6133(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[240]))
	if k == l {
		goto a
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto f
	}
	g = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = o & 7927
	goto g
}
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p, d, q int32
	_, _ = f, k
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto c
	}
a:
	f = 324
	g = *(*int32)(unsafe.Add(b, _consts[141]))
	h = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	*(*int32)(unsafe.Add(b, _consts[141])) = h
	i = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+24))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l5, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[141])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	n = Fn3153(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn4818(m, n, l4, p, d, 1, l5, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn6151(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[240]))
	if l == n {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if p&33554431 != 0 {
		goto h
	}
	g = 2
i:
	h = g
	goto g
h:
	g = 3
	goto i
}
func Fn6152(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, g, h, r, s, i, t, c, j, k, u, v, d, w int32
	var x, y, z, e, f, A, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(q+-16)))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[148]))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, _consts[240]))
	if r == s {
		goto b
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&16 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+32))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u + v<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 12 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	f = x
h:
	if f != 0 {
		goto i
	}
	n = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto b
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 0 {
		goto k
	}
	l = 2
l:
	n = l
	goto j
a:
	f = e
	goto h
g:
	if k&512 != 0 {
		e = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	e = y + (z+-32)&-16
	goto a
k:
	l = 3
	goto l
}
func Fn6154(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k+-16)))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[240]))
	if l == n {
		goto a
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if p != 0 {
		goto h
	}
	g = 2
i:
	h = g
	goto g
h:
	g = 3
	goto i
}
func Fn6187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6192(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, e, j, k, l, n, o, p int32
	_ = o
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn6042(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[148]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(i+-16)))
	if d != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8408976, e)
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
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+19)))
	if k&16 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	n = *(*int32)(unsafe.Add(b, _consts[240]))
	m.StepsLeft = a - 1
	o = Fn3405(m, n, -1, 8461050, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, e, k, d, l, f, n int32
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
	c = *(*int32)(unsafe.Add(a, uint32(i+-32)))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 3 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn5351(m, e, 8502524, e)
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
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
e:
	m.StepsLeft = b
	return
}
func Fn6210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if d != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[240]))
	if j == k {
		goto a
	}
e:
	f = 0
	m.StepsLeft = b - 1
	Fn5351(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, n, z, o, c, p, A, B, h, i, C, q, j, r, f int32
	var g, D, s, E, F, t, k, u, l, v, e, G, H, I, w, x int32
	var J, K, L int32
	_, _ = A, K
	y = m.G0
	d = y - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(n < l2) == base.B2i32(z&l3 == n) {
		goto b
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		h = p
		goto f
	}
	m.StepsLeft = b - 1
	A = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = B
f:
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i+(C|h)<<2)))
	if q == -1 {
		goto c
	}
	j = i + q
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r == c {
		l = j
		goto d
	}
	f = j
	g = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != h {
		goto a
	}
	if g == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != E {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn7207(m, g+16, c+16, s)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		l = f
		goto d
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == -1 {
		goto c
	}
	k = i + t
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u != c {
		f = k
		g = u
		goto g
	}
	l = k
d:
	v = l
h:
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		w = e
		x = 6
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = I
	x = 262
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	K = Fn5225(m, J, w, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto j
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	v = 0
	goto h
j:
	m.StepsLeft = b
	return
}
func Fn6256(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, n, d, o, e, p, f, q, r, g, h, i, s int32
	var t int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, _consts[242]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o == d {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	Fn3420(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = j
	h = 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, h, i, i, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l+-8))) = t
	goto d
b:
	f = l0 + 48
	m.StepsLeft = a - 1
	q = Fn3440(m, f, c+12, 1, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	g = f
	h = d
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn6277(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, g, a, e, h, i, f, j, k, l, n int32
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	m.StepsLeft = c - 1
	h = Fn3462(m, e, 8466389, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn6255(m, l0+16, j+-64, k, f, base.B2i32(l == 1))
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn6297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, o, e, p, f, q, g, r, s, t int32
	var u, v, h int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n)+96))
	if l != o {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6236(m, c+-64)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn6236(m, d+-64)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn5163(m, e, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if e != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != t {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a - 1
	u = Fn3167(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = u
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3169(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn6240(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn3169(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn3169(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn6292(m, l0, c, l2, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn3129(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn6329(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, c, j, k, l, d, n, o, p int32
	_ = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e+-88)))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(e+-84)))
	c = f + i*40
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = 0
	m.StepsLeft = b - 1
	n = Fn349(m, k, l, c+32, 8459877, 11, l1, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
}
func Fn6330(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, f, g, j, k, c, l, n, o, d, p, q, r int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e+-88)))
	if f != 0 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5351(m, g, 8507004, g)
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
	k = *(*int32)(unsafe.Add(b, uint32(e+-84)))
	c = f + k*40
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = 0
	m.StepsLeft = a - 1
	p = Fn349(m, n, o, c+36, 8459861, 11, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
d:
	m.StepsLeft = a
	return
}
func Fn6334(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	m.StepsLeft = a - 1
	h = Fn3462(m, g, 8462900, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if -2 < d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8554492, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(f+-72))) = d
	goto b
}
func Fn6375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, e, l, f, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn3462(m, h, 8466404, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < 5 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8532462, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(e+-48)))
	if l != -1 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5351(m, f, 8507004, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(e+-24))) = d
	goto b
}
func Fn6382(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, l, n, g, d, o, p, q int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if j != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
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
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+-80))))
	if f == 7 {
		goto d
	}
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
	d = 0
	o = *(*int32)(unsafe.Add(b, _consts[243]))
	m.StepsLeft = a - 1
	p = Fn349(m, c, o, d, 8402196, 6, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c+-88)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if n != 0 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
e:
	g = 3
	goto f
}
func Fn6386(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, e, l, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if j != -1 {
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
b:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c+-36)))
	if e == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c+-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	if e <= l-n {
		g = 2
		goto e
	}
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c+-80))))
	if o != 0 {
		goto f
	}
	f = 2
g:
	g = f
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
f:
	f = 3
	goto g
}
func Fn6387(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l, n, o, p int32
	_ = o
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
	i = *(*int32)(unsafe.Add(b, uint32(c+-48)))
	if i != -1 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8507004, d)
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
	e = c + -120
	m.StepsLeft = a - 1
	Fn6360(m, e, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+-36)))
	if f == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c+-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c+-40)))
	if f <= l-n {
		goto e
	}
d:
	m.StepsLeft = a - 1
	o = Fn6354(m, e, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
}
func Fn6388(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn3462(m, g, 8466404, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d+-48)))
	if j != -1 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6385(m, d+-120, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+-56)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	goto b
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, z, f, q, r, s, t, A, B, g, h, C, u, i, v int32
	var c, d, D, w, E, F, x, j, y, k, l, n, G, H, I, J int32
	var K, L, N, O, e int32
	_ = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn3158(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if p != 0 {
		e = p
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(o+-104)))
	if q == f {
		e = f
		goto a
	}
	r = o + -120
	s = q + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		g = t
		goto f
	}
	m.StepsLeft = b - 1
	A = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
f:
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if u == -1 {
		goto d
	}
	i = h + u
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		k = i
		goto e
	}
	c = i
	d = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != g {
		goto b
	}
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != E {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn7207(m, d+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = c
		goto e
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto d
	}
	j = h + x
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y != l1 {
		c = j
		d = y
		goto g
	}
	k = j
e:
	l = k
h:
	if l != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if H == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+60))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	m.StepsLeft = b
	return K
a:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
i:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	e = N
	goto a
d:
	l = 0
	goto h
}
func Fn6463(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, h, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto b
	}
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
		goto c
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn2968(m, f, l0+64)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
d:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(k)
f:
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
e:
	m.StepsLeft = a
	return
}
func Fn6488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 1, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 2, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 3, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 4, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 5, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 6, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6495(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 7, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6496(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 8, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 9, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6498(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 10, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6499(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 11, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6500(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 12, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 13, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, k, l, n, d, o, p, q, r, f, s int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = Fn6479(m, e+-4168)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[244]))
	d = c + 8
	if d == l {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
d:
	*(*int32)(unsafe.Add(a, _consts[246])) = n
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	m.StepsLeft = b - 1
	Fn2453(m, q, 14, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = c + 8
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, _consts[245])) = s
		t = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, _consts[246])) = t
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6513(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, e, f, g, n, o, p, h, q, r, s, t, d int32
	var i int32
	_ = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[248])))
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[249]))) = e
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[250])))
	if f == e {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	n = Fn2944(m, f, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6463(m, c+-4168)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto e
	}
	h = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[251]))))
	if q != 46 {
		d = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[252]))))
	if r != 0 {
		goto f
	}
	i = 1
g:
	if i != 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = d
	goto g
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[252]))))
	if s != 46 {
		d = h
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[253]))))
	d = base.B2i32(t == 0)
	goto b
}
func Fn6530(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, e, f, n, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[248]))))
	if j&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[254])))
	if k != 0 {
		e = 3
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[251]))))
	if l != 0 {
		goto e
	}
	d = 2
f:
	e = d
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[250])))
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	d = 3
	goto f
g:
	m.StepsLeft = a - 1
	n = Fn2932(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto h
	}
	g = 3
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
h:
	g = 2
	goto i
}
func Fn6531(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, e, j, f, k, l, c, n, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto c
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
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[250])))
	if i != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5351(m, e, 8499515, e)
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
d:
	f = 0
	m.StepsLeft = a - 1
	k = Fn6532(m, d+-4168, f, 1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	goto b
}
func Fn6567(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, c, k, e, l, n, f int32
	_, _ = i, l
	m.StepsLeft = a - 1
	Fn3220(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[255])))
	switch h + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[250])))
	if c == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(c)+56)))
	if k&1 != 0 {
		goto e
	}
	e = 3
f:
	m.StepsLeft = a - 1
	l = Fn2924(m, c, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0+-4072))) = f
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[250]))) = f
	goto b
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[250])))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[250]))) = 0
	m.StepsLeft = a
	return
e:
	e = 19
	goto f
}
func Fn6584(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, l, c, n, g, h, i, j, o, p, q, k, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = -3
	if uint32(e) < uint32(d+e) {
		goto b
	}
	f = 1
	m.StepsLeft = a - 1
	Fn3420(m, f, 2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	g = f
	h = c
	i = c
	j = c
c:
	m.StepsLeft = a - 1
	Fn3421(m, g, j, 0, i, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 1 {
		goto e
	}
	k = l0 + 64
f:
	m.StepsLeft = a - 1
	r = Fn6585(m, p+-64, q, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto d
	}
	g = 9
	h = l0 + 48
	i = 18
	j = 1
	goto c
a:
	m.StepsLeft = a
	return
e:
	k = 0
	goto f
}
func Fn6590(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, t, n, u, h, o, v, p, q, r, s, w, i, c, x, y int32
	var z, d, A, e, j, B, C, f, k, D, E, g int32
	_ = y
	l = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t == l {
		goto c
	}
	n = 1
	m.StepsLeft = a - 1
	Fn3420(m, n, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	p = h
	q = l
	r = h
	s = h
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, s, 0, p, r)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i + -64
	x = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	y = Fn6591(m, c, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if A&4 == 0 {
		goto f
	}
	e = 0
	j = 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B+j))))
	if C == 0 {
		goto h
	}
	g = e
b:
	*(*int32)(unsafe.Add(b, uint32(i+-16))) = g
	*(*int32)(unsafe.Add(b, uint32(i+-20))) = 0
	m.StepsLeft = a
	return
c:
	o = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 8 {
		goto e
	}
	p = 18
	q = 9
	r = o
	s = 1
	goto d
a:
	m.StepsLeft = a
	return
f:
	f = 0
	k = 8
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == f {
		g = d
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D+k))))
	if E == 0 {
		goto j
	}
	g = f
	goto b
h:
	e = e + 1
	j = j + 16
	goto g
j:
	f = f + 1
	k = k + 24
	goto i
}
func Fn6591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, n, e, o, p, q, r, s, f, t int32
	var d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if h&4 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5250(m, l0, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	l = Fn6587(m, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		d = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn5247(m, l0, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
e:
	m.StepsLeft = a - 1
	Fn6589(m, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	r = Fn5250(m, l0, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto e
}
func Fn6594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[256]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn3462(m, g, 8526769, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = -64
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn6595(m, d+e, l+e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn6598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, E, f, F, G, H, r, I, s, J, t, u, g, K, L int32
	var j, N, O, c, v, P, Q, k, l, R, w, n, x, h, i, S int32
	var y, T, U, z, o, A, p, B, q, V, W, C, X, d int32
	_ = P
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F&4 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) <= uint32(f) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H + f<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		j = r
		goto d
	}
c:
	j = 0
d:
	d = base.B2i32(j != 0)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
g:
	m.StepsLeft = b - 1
	N = Fn6587(m, e+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	if N != -1 {
		goto j
	}
	d = 1
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s + (J|f)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto c
	}
	g = s + u
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != f {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto d
	}
l:
	t = g + 12
	goto k
j:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		k = v
		goto m
	}
	m.StepsLeft = b - 1
	P = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Q
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if w == -1 {
		goto e
	}
	n = l + w
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto f
	}
	h = n
	i = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != k {
		goto b
	}
	if i == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != T {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn7207(m, i+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		p = h
		goto f
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == -1 {
		goto e
	}
	o = l + z
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		h = o
		i = A
		goto n
	}
	p = o
f:
	B = p
o:
	q = base.B2i32(B != 0)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		d = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		d = q
		goto a
	}
i:
	m.StepsLeft = b
	return 0
e:
	B = 0
	goto o
}
func Fn6600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	h = Fn3462(m, g, 8462900, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn1193(m, d+-64)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	e = n
	goto d
}
func Fn6605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, p, d, i, c, j, v, q, e, k, w, x, f, l, y int32
	var z, g, r, h, n, o, A, s, B int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p + -64
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	if uint32(c) < uint32(i) {
		goto f
	}
	j = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = v & 4
	if q == 0 {
		goto h
	}
	e = c
	k = c<<4 | 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == e {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	if x != 0 {
		g = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto i
e:
	m.StepsLeft = b
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if s&65280 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
k:
	m.StepsLeft = b
	return
b:
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
f:
	j = i
	goto g
a:
	h = 0
	goto b
c:
	if uint32(i) <= uint32(g) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		goto l
	}
	h = r + g<<4
	goto b
h:
	f = c
	l = c*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == f {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	if z != 0 {
		g = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto m
l:
	h = r + g*24
	goto b
}
func Fn6618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, i, n, o, p, q, d, r, s, t, u, e, v, f, j int32
	var w, x, g, k, y, z, h int32
	_ = t
	l = m.G0
	c = l - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(b, _consts[257]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	p = Fn3462(m, n, 8526769, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto c
	}
	d = i + -64
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn6591(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if v&4 == 0 {
		goto d
	}
	f = 0
	j = 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == f {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x == 0 {
		goto f
	}
	h = f
a:
	*(*int32)(unsafe.Add(b, uint32(i+-16))) = h
	*(*int32)(unsafe.Add(b, uint32(i+-20))) = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	g = 0
	k = 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == g {
		h = e
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+k))))
	if z == 0 {
		goto h
	}
	h = g
	goto a
f:
	f = f + 1
	j = j + 16
	goto e
h:
	g = g + 1
	k = k + 24
	goto g
}
func Fn6621(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, T, J, c, h, i, U, j, u, V, W, k, v, X, Y, l int32
	var w, d, x, Z, K, n, y, aa, ab, o, z, ac, ad, p, L, q int32
	var ae, A, af, N, O, ag, ah, r, ai, e, f, B, aj, P, s, C int32
	var ak, al, t, D, am, an, g, E, F, Q, ao, ap, G, H, R, aq int32
	var ar, I int32
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if S == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = J + -64
	h = J + -16
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if U&4 == 0 {
		goto n
	}
	j = 0
	u = 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == j {
		l = i
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+u))))
	if W == 0 {
		goto p
	}
	l = j
a:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(d) < uint32(w) {
		goto r
	}
	x = d
s:
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	K = Z & 4
	if K == 0 {
		goto t
	}
	n = d
	y = d<<4 | 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == n {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa+y))))
	if ab != 0 {
		p = n
		goto g
	}
	n = n + 1
	y = y + 16
	goto u
e:
	m.StepsLeft = a
	return
n:
	k = 0
	v = 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == k {
		l = i
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		goto w
	}
	l = k
	goto a
p:
	j = j + 1
	u = u + 16
	goto o
w:
	k = k + 1
	v = v + 24
	goto v
h:
	if A == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(b, _consts[148]))
	if af != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(A)))
	O = *(*int32)(unsafe.Add(b, uint32(N)+16))
	ag = *(*int32)(unsafe.Add(b, uint32(O)+240))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+20))
	r = 0
	m.StepsLeft = a - 1
	Fn4818(m, ah, N, O, r, r, r, r)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto x
	}
	B = f
y:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = aj & 4
	if P == 0 {
		goto z
	}
	s = f
	C = f<<4 | 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == s {
		goto c
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+C))))
	if al != 0 {
		g = s
		goto i
	}
	s = s + 1
	C = C + 16
	goto A
d:
	if q == 0 {
		A = 0
		goto h
	}
	ae = *(*int32)(unsafe.Add(b, uint32(q)))
	A = ae
	goto h
r:
	x = w
	goto s
b:
	q = 0
	goto d
g:
	if uint32(w) <= uint32(p) {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if K == 0 {
		goto B
	}
	q = L + p<<4
	goto d
t:
	o = d
	z = d*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == o {
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		p = o
		goto g
	}
	o = o + 1
	z = z + 24
	goto C
B:
	q = L + p*24
	goto d
j:
	goto q
x:
	B = e
	goto y
c:
	goto j
i:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if P == 0 {
		goto D
	}
	E = g
	F = g<<4 + 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == E {
		goto k
	}
	Q = E + 1
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+F))))
	if ap == 0 {
		E = Q
		F = F + 16
		goto E
	}
	I = Q
l:
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto j
z:
	t = f
	D = f*24 + 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == t {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+D))))
	if an != 0 {
		g = t
		goto i
	}
	t = t + 1
	D = D + 24
	goto F
k:
	I = e
	goto l
D:
	G = g
	H = g*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == G {
		goto k
	}
	R = G + 1
	aq = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq+H))))
	if ar == 0 {
		G = R
		H = H + 24
		goto G
	}
	I = R
	goto l
}
func Fn6622(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, T, J, c, h, i, U, j, u, V, W, k, v, X, Y, l int32
	var w, d, x, Z, K, n, y, aa, ab, o, z, ac, ad, p, L, q int32
	var ae, A, af, N, O, ag, ah, r, ai, e, f, B, aj, P, s, C int32
	var ak, al, t, D, am, an, g, E, F, Q, ao, ap, G, H, R, aq int32
	var ar, I int32
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if S == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = J + -64
	h = J + -16
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if U&4 == 0 {
		goto n
	}
	j = 0
	u = 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == j {
		l = i
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+u))))
	if W == 0 {
		goto p
	}
	l = j
a:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(d) < uint32(w) {
		goto r
	}
	x = d
s:
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	K = Z & 4
	if K == 0 {
		goto t
	}
	n = d
	y = d<<4 | 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == n {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa+y))))
	if ab != 0 {
		p = n
		goto g
	}
	n = n + 1
	y = y + 16
	goto u
e:
	m.StepsLeft = a
	return
n:
	k = 0
	v = 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == k {
		l = i
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		goto w
	}
	l = k
	goto a
p:
	j = j + 1
	u = u + 16
	goto o
w:
	k = k + 1
	v = v + 24
	goto v
h:
	if A == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(b, _consts[148]))
	if af != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(A)))
	O = *(*int32)(unsafe.Add(b, uint32(N)+16))
	ag = *(*int32)(unsafe.Add(b, uint32(O)+240))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+16))
	r = 0
	m.StepsLeft = a - 1
	Fn4818(m, ah, N, O, r, r, r, r)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto x
	}
	B = f
y:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = aj & 4
	if P == 0 {
		goto z
	}
	s = f
	C = f<<4 | 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == s {
		goto c
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+C))))
	if al != 0 {
		g = s
		goto i
	}
	s = s + 1
	C = C + 16
	goto A
d:
	if q == 0 {
		A = 0
		goto h
	}
	ae = *(*int32)(unsafe.Add(b, uint32(q)))
	A = ae
	goto h
r:
	x = w
	goto s
b:
	q = 0
	goto d
g:
	if uint32(w) <= uint32(p) {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if K == 0 {
		goto B
	}
	q = L + p<<4
	goto d
t:
	o = d
	z = d*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == o {
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		p = o
		goto g
	}
	o = o + 1
	z = z + 24
	goto C
B:
	q = L + p*24
	goto d
j:
	goto q
x:
	B = e
	goto y
c:
	goto j
i:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if P == 0 {
		goto D
	}
	E = g
	F = g<<4 + 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == E {
		goto k
	}
	Q = E + 1
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+F))))
	if ap == 0 {
		E = Q
		F = F + 16
		goto E
	}
	I = Q
l:
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto j
z:
	t = f
	D = f*24 + 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == t {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+D))))
	if an != 0 {
		g = t
		goto i
	}
	t = t + 1
	D = D + 24
	goto F
k:
	I = e
	goto l
D:
	G = g
	H = g*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e+-1 == G {
		goto k
	}
	R = G + 1
	aq = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq+H))))
	if ar == 0 {
		G = R
		H = H + 24
		goto G
	}
	I = R
	goto l
}
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, f, g, r, s, h, t int32
	var u, e int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if l == o {
		goto d
	}
a:
	m.StepsLeft = b - 1
	p = Fn3167(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return p
d:
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, _consts[256]))
	if g != r {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != g {
		e = f
		goto c
	}
	h = -64
	m.StepsLeft = b - 1
	t = Fn5280(m, c+h, d+h, 3553, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = t
c:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn6642(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, f, g, h, j, d, k, l, e, n int32
	m.StepsLeft = c - 1
	b = Fn5390(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if h&65280 == f {
		e = g
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 1
	m.StepsLeft = c
	return
}
func Fn6645(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, h, i, e, j, f, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		m.StepsLeft = c
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + e
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k + e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5416(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	m.StepsLeft = c
	return
}
func Fn6647(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, h, i, e, j, f, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		m.StepsLeft = c
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + e
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k + e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5416(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
d:
	m.StepsLeft = c
	return
}
func Fn6655(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, n, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn3462(m, h, 8466404, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	if i == -1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if 0 <= d {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			l = *(*int32)(unsafe.Add(a, uint32(k+-40)))
			n = *(*int32)(unsafe.Add(a, uint32(l)+8))
			if d < n {
				e = 3
			} else {
				e = 2
			}
			f = e
		} else {
			f = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn6688(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn3462(m, g, 8462900, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if -1 < d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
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
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e+-12)))
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6689(m, e+-16, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, c, l, n, o, p, q, r, e int32
	_ = p
	if l1 != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5351(m, d, 8394234, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g != 4 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(c) < uint32(l) {
		goto f
	}
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[258]))
	m.StepsLeft = a - 1
	p = Fn3385(m, o, 8490948, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	i = Fn6703(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[148]))
	if k != 0 {
		e = 0
		goto b
	}
	c = i
	goto e
f:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = r + c<<4
	goto b
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, g, k, l int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[259]))
	if d == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+244))
	f = *(*int32)(unsafe.Add(b, uint32(i)+8))
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == e {
		goto a
	}
	if l1 != 0 {
		g = l1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
b:
	m.StepsLeft = a - 1
	Fn4819(m, f, l0, 0, g, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6707(m, l0+-16, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[259]))
	if d == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+244))
	f = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == e {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4818(m, f, l0, d, c, 1, l1, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5140(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	p = Fn6702(m, l0+-16, l1, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = p
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6732(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, k, e, l, n, f, o, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 1 {
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	Fn3420(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn3421(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k + -16
	m.StepsLeft = a - 1
	l = Fn6733(m, e, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if o == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = p + 1
d:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn6734(m, q, f, l0+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, d, q, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	i = Fn349(m, g, h, l1+8, 8482896, 7, c, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[148]))
	if k != 0 {
		e = -1
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l != 4 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	d = n
d:
	*(*int32)(unsafe.Add(b, uint32(l4))) = d
	m.StepsLeft = a - 1
	Fn5095(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn5109(m, c, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto d
}
func Fn6742(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, e, f, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = r
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	d = l0 + 16
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + -16
	m.StepsLeft = a - 1
	j = Fn6733(m, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	n = Fn6736(m, l, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto d
	}
	p = 0
	q = *(*int32)(unsafe.Add(b, _consts[244]))
	m.StepsLeft = a - 1
	r = Fn3385(m, q, 8447770, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(e+-12)))
	m.StepsLeft = a - 1
	Fn6743(m, l1, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6744(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, d, j, k, l, n, o int32
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	g = Fn3462(m, f, 8466404, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i & 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d != 0 {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	l = Fn3385(m, k, 8474651, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(o+-12))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, n, g, h, o, p, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[148]))
	if j != 0 {
		d = 0
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(e+-8)))
	if k == 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	l = Fn6741(m, l2, e+-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn5157(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, n, g, h, o, p, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[148]))
	if j != 0 {
		d = 0
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(e+-8)))
	if k == 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	l = Fn6741(m, l2, e+-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn5157(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn6760(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, f, o, c, g, h, i, p, e, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n+-16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 != 10 {
		e = c
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	e = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = e
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
}
func Fn6777(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn3219(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f | 2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h & -3
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5416(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+28))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, l+n*d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = d + 1
	goto c
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	d = 1073741824
c:
	m.StepsLeft = a - 1
	j = Fn5428(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, _consts[223]))
	n = *(*int32)(unsafe.Add(b, uint32(l+140)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn5342(m, 1, 8559438, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = -1
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn194(m, l1, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, _consts[260])) = d
	*(*int32)(unsafe.Add(b, _consts[261])) = d
	e = 0
	goto e
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, d, h, i int32
	b = l2
	if 2147483639 <= uint32(b) {
		goto a
	}
	if 10 < uint32(b) {
		goto b
	}
	*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
	d = l0
c:
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l1, b)
d:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(d+b))) = uint8(h)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn6905(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = b & 2147483640
	m.StepsLeft = a - 1
	f = Fn6917(m, e+8)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e + -2147483640
		*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(c, uint32(l0))) = f
		d = f
		goto c
	}
e:
	m.StepsLeft = a
	return
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, f, j, d int32
	var g, k int64
	h = m.G0
	c = h - 16
	m.G0 = c
	if l4 == 0 {
		f = 0
		m.StepsLeft = a - 1
		j = Fn6928(m, l0, l1, l2, l3, f, f)
		b = m.M
		a = m.StepsLeft
		d = j
	} else {
		g = *(*int64)(unsafe.Add(b, uint32(l4)+8))
		if uint64(g) < 1000000 {
			e = 0
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
			k = *(*int64)(unsafe.Add(b, uint32(l4)))
			*(*int64)(unsafe.Add(b, uint32(c))) = k
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_wrap_i64(g) * 1000
			m.StepsLeft = a - 1
			i = Fn6928(m, l0, l1, l2, l3, c, e)
			b = m.M
			a = m.StepsLeft
			d = i
		} else {
			*(*int32)(unsafe.Add(b, _consts[60])) = 28
			d = -1
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn6932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, e, f int32
	var g, h, i, l int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn6949(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(l1))) = i
		l = g - i*h
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(l)
		f = e
	} else {
		*(*int32)(unsafe.Add(a, _consts[60])) = d
		f = -1
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, e, g, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if uint32(l3) < 4 {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		m.StepsLeft = b - 1
		e = Fn6979(m, l0, a+8, 1, l3, a+4, a+2)
		c = m.M
		b = m.StepsLeft
		if e == 0 {
			g = *(*int32)(unsafe.Add(c, uint32(a)+4))
			d = g
		} else {
			*(*int32)(unsafe.Add(c, _consts[60])) = e
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(c, _consts[60])) = 58
		d = -1
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return d
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, e, f, h, d int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if l3 == 0 {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		e = 0
		m.StepsLeft = b - 1
		f = Fn6980(m, l0, a+8, 1, e, a+4)
		c = m.M
		b = m.StepsLeft
		if f == e {
			h = *(*int32)(unsafe.Add(c, uint32(a)+4))
			d = h
		} else {
			*(*int32)(unsafe.Add(c, _consts[60])) = f
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(c, _consts[60])) = 58
		d = -1
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return d
}
func Fn7039(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, B, f, C, g, D, E, h, F, d, s, G, t, H, I, J int32
	var u, v, K, w, L, k, N, c, l, n, o, aa, ab, x, O, p int32
	var y, P, z, e, A, i, Q, R, S, T, q, r, U, V, ac, W int32
	var X, ad, Y, j int32
	Z = *(*int32)(unsafe.Add(b, _consts[131]))
	if Z != -1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7004(m)
	b = m.M
	a = m.StepsLeft
g:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B != 0 {
		goto h
	}
	l = l0
e:
	if l == l0 {
		m.StepsLeft = a
		return 0
	}
	n = 0
	o = l - l0
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	if aa != 0 {
		j = n
		goto c
	}
	ab = 0
	x = *(*int32)(unsafe.Add(b, _consts[131]))
	if x == ab {
		j = n
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(x)))
	if O == 0 {
		j = n
		goto c
	}
	p = O
	y = x + 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto j
	}
	W = 0
k:
	if W != 0 {
		goto l
	}
	X = p + o
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ad == 61 {
		goto m
	}
l:
	Y = *(*int32)(unsafe.Add(b, uint32(y)))
	if Y != 0 {
		p = Y
		y = y + 4
		goto i
	}
	j = n
c:
	m.StepsLeft = a
	return j
a:
	l = c
	goto e
b:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	G = -2139062144
	if (16843008-s|s)&G != G {
		w = d
		goto f
	}
	t = d
	H = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = H ^ 1027423549
	J = -2139062144
	if (16843008-I|I)&J != J {
		w = t
		goto f
	}
	u = t + 4
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	K = -2139062144
	if (16843008-v|v)&K == K {
		t = u
		H = v
		goto n
	}
	w = u
f:
	L = w + -1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = L + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N == 0 {
		c = k
		goto a
	}
	if N != 61 {
		L = k
		goto o
	}
	c = k
	goto a
p:
	f = l0 + 1
	if f&3 != 0 {
		goto q
	}
	d = f
	goto b
h:
	if B != 61 {
		goto p
	}
	l = l0
	goto e
q:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		c = f
		goto a
	}
	if C == 61 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		c = g
		goto a
	}
	if D == 61 {
		c = g
		goto a
	}
	E = 3
	h = l0 + E
	if h&E == 0 {
		d = h
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		c = h
		goto a
	}
	if F == 61 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
m:
	j = X + 1
	goto c
j:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P != 0 {
		goto r
	}
	U = p
	V = 0
s:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	W = V - ac
	goto k
r:
	z = l0 + 1
	e = p
	A = o + -1
	i = P
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i&255 != Q {
		q = e
		r = i
		goto d
	}
	if Q == 0 {
		q = e
		r = i
		goto d
	}
	if A == 0 {
		q = e
		r = i
		goto d
	}
	R = 1
	S = e + R
	T = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if T != 0 {
		z = z + R
		e = S
		A = A + -1
		i = T
		goto t
	}
	q = S
	r = 0
d:
	U = q
	V = r & 255
	goto s
}
func Fn7072(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if 250 < uint32(l0) {
		goto a
	}
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[262]))))
	if a != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(c, _consts[60])) = 28
	return -1
b:
	if -2 < a {
		goto c
	}
	switch a&255 + -1 {
	case 0:
		b = 200809
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	case 5, 6:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	}
c:
	b = a
d:
	return b
h:
	return 0
g:
	return 1
i:
	return 2147483647
f:
	return 65536
e:
	return 131072
}
func Fn7099(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var l, g int32
	var e, a, h, n, o, p, c, q, r, j, s, k, d, t, i, u float64
	var w, x float64
	var f, v int64
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if 1023 < uint32(l) {
		goto e
	}
	e = base.F64_add(l0, float64(-1))
	a = base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), base.F64_add(e, e))))
	f = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < f {
		goto f
	}
	if uint64(f) < 13830554455654793216 {
		goto g
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		t = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	i = base.F64_div(base.F64_sub(a, a), float64(0))
a:
	m.StepsLeft = b
	return i
e:
	if 1048 < uint32(l) {
		goto h
	}
	u = float64(-1)
	m.StepsLeft = b - 1
	w = Fn7124(m, base.F64_add(base.F64_add(l0, l0), base.F64_div(u, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), u))))))
	b = m.StepsLeft
	m.StepsLeft = b
	return w
b:
	i = t
	goto a
c:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	s = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	t = base.F64_add(base.F64_mul(q, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(s, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), r), s)))
	goto b
d:
	h = base.F64_add(a, float64(1))
	v = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(v)>>32)) + 614242
	if 1129316351 < uint32(g) {
		o = float64(0)
		goto i
	}
	if 1074790399 < uint32(g) {
		goto j
	}
	n = base.F64_sub(a, base.F64_add(h, float64(-1)))
k:
	o = base.F64_div(n, h)
i:
	p = base.F64_convert_i32_s(int32(uint32(g)>>20) + -1023)
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(g&1048575+1072079006)<<32|v&4294967295), float64(-1))
	q = p
	r = base.F64_add(base.F64_mul(p, float64(1.9082149292705877e-10)), o)
	goto c
f:
	if uint64(f) <= 9218868437227405311 {
		goto d
	}
	i = a
	goto a
g:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(f)>>31)))) {
		i = a
		goto a
	}
	if 13822319959671308288 <= uint64(f) {
		goto d
	}
	c = a
	q = float64(0)
	r = float64(0)
	goto c
j:
	n = base.F64_add(base.F64_sub(a, h), float64(1))
	goto k
h:
	m.StepsLeft = b - 1
	x = Fn7124(m, l0)
	b = m.StepsLeft
	m.StepsLeft = b
	return base.F64_add(x, float64(0.6931471805599453))
}
func Fn7104(m *base.Module, l0 float64) float64 {
	var b, l, n, a, f, o, p, q, c, r, s, i, t, j, d, u float64
	var g, k, v float64
	var w, e, x int64
	var y, h int32
	b = base.F64_abs(l0)
	w = base.I64_reinterpret_f64(l0)
	y = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if 1021 < uint32(y) {
		goto e
	}
	if uint32(y) < 991 {
		k = b
		goto f
	}
	l = base.F64_add(b, b)
	a = base.F64_add(l, base.F64_div(base.F64_mul(b, l), base.F64_sub(float64(1), b)))
g:
	e = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < e {
		goto h
	}
	if uint64(e) < 13830554455654793216 {
		goto i
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		u = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	g = base.F64_div(base.F64_sub(a, a), float64(0))
a:
	k = base.F64_mul(g, float64(0.5))
f:
	if w < 0 {
		goto j
	}
	v = k
k:
	return v
e:
	n = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(n, n)
	goto g
b:
	g = u
	goto a
c:
	i = base.F64_div(c, base.F64_add(c, float64(2)))
	t = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	j = base.F64_mul(i, i)
	d = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(r, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(i, base.F64_add(t, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), s), t)))
	goto b
d:
	f = base.F64_add(a, float64(1))
	x = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(x)>>32)) + 614242
	if 1129316351 < uint32(h) {
		p = float64(0)
		goto l
	}
	if 1074790399 < uint32(h) {
		goto m
	}
	o = base.F64_sub(a, base.F64_add(f, float64(-1)))
n:
	p = base.F64_div(o, f)
l:
	q = base.F64_convert_i32_s(int32(uint32(h)>>20) + -1023)
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(h&1048575+1072079006)<<32|x&4294967295), float64(-1))
	r = q
	s = base.F64_add(base.F64_mul(q, float64(1.9082149292705877e-10)), p)
	goto c
h:
	if uint64(e) <= 9218868437227405311 {
		goto d
	}
	g = a
	goto a
i:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))) {
		g = a
		goto a
	}
	if 13822319959671308288 <= uint64(e) {
		goto d
	}
	c = a
	r = float64(0)
	s = float64(0)
	goto c
m:
	o = base.F64_add(base.F64_sub(a, f), float64(1))
	goto n
j:
	v = base.F64_neg(k)
	goto k
}
func Fn7105(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn7108(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 != 0 {
		return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
	}
	return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
}
func Fn7128(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		return base.F64_add(l0, l1)
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a == b {
		g = l1
		goto a
	}
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	f = base.F64_copysign(float64(5e-324), l1)
d:
	return f
a:
	return g
b:
	if uint64(d) < uint64(e) {
		goto e
	}
	if -1 < b^a {
		goto f
	}
e:
	return base.F64_reinterpret_i64(a + -1)
c:
	f = l1
	goto d
f:
	g = base.F64_reinterpret_i64(a + 1)
	goto a
}
func Fn7138(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	x := m.M
	var Y, g, o, y, Z, aa, z, A, ab, B, C, ac, ad, D, p int32
	var q, E, d, r, h, F, a, G, j, H, I, J, K, L, s, t float64
	var N, c, u, i, O, b, v, e, P, Q, R, S, T, w, U, V float64
	var W, k float64
	var l, n, X int64
	Y = m.G0
	g = Y - 16
	m.G0 = g
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(o) {
		if uint32(o) < 2146435072 {
			m.StepsLeft = f - 1
			ab = Fn7107(m, l0, g)
			x = m.M
			f = m.StepsLeft
			s = *(*float64)(unsafe.Add(x, uint32(g)))
			t = *(*float64)(unsafe.Add(x, uint32(g)+8))
			B = ab & 1
			C = 0
			n = base.I64_reinterpret_f64(s)
			ac = base.B2i32(uint64(n&9223372002495037440) < 4604249089280835585)
			if ac == C {
				ad = base.B2i32(-1 < n)
				if -1 < n {
					N = t
				} else {
					N = base.F64_neg(t)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(s)), base.F64_sub(float64(3.061616997868383e-17), N))
				u = float64(0)
				D = ad
			} else {
				c = s
				u = t
				D = C
			}
			i = base.F64_mul(c, c)
			O = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			v = base.F64_add(base.F64_mul(O, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), u)), u))
			e = base.F64_add(c, v)
			if uint64(n&9223372002495037440) < 4604249089280835585 {
				if B == 0 {
					V = e
				} else {
					T = base.F64_div(float64(-1), e)
					X = -4294967296
					w = base.F64_reinterpret_i64(base.I64_reinterpret_f64(T) & X)
					U = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & X)
					V = base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(w, base.F64_sub(v, base.F64_sub(U, c))), base.F64_add(base.F64_mul(w, U), float64(1)))), w)
				}
				W = V
			} else {
				p = 1
				P = base.F64_convert_i32_s(p - B<<(uint(p)%32))
				Q = base.F64_add(c, base.F64_sub(v, base.F64_div(base.F64_mul(e, e), base.F64_add(e, P))))
				R = base.F64_sub(P, base.F64_add(Q, Q))
				if D&p != 0 {
					S = R
				} else {
					S = base.F64_neg(R)
				}
				W = S
			}
			k = W
		} else {
			k = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(o) < 1044381696 {
			k = l0
		} else {
			q = float64(0)
			y = 0
			l = base.I64_reinterpret_f64(l0)
			Z = base.B2i32(uint64(l&9223372002495037440) < 4604249089280835585)
			if Z == y {
				aa = base.B2i32(-1 < l)
				if -1 < l {
					E = q
				} else {
					E = base.F64_neg(q)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), E))
				r = float64(0)
				z = aa
			} else {
				d = l0
				r = q
				z = y
			}
			h = base.F64_mul(d, d)
			F = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			G = base.F64_add(base.F64_mul(F, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			j = base.F64_add(d, G)
			if uint64(l&9223372002495037440) < 4604249089280835585 {
				L = j
			} else {
				A = 1
				H = base.F64_convert_i32_s(A)
				I = base.F64_add(d, base.F64_sub(G, base.F64_div(base.F64_mul(j, j), base.F64_add(j, H))))
				J = base.F64_sub(H, base.F64_add(I, I))
				if z&A != 0 {
					K = J
				} else {
					K = base.F64_neg(J)
				}
				L = K
			}
			k = L
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn7153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, j, k, l, f, c, n, o, g int32
	_ = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d + -1 | d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == i {
		goto a
	}
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&4 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 32
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = n + o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	m.StepsLeft = b
	return c << 27 >> 31
}
func Fn7156(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, c, d, l, n int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn7158(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j&1 != 0 {
		goto b
	}
	k = 28035056
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = c
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
d:
	l = *(*int32)(unsafe.Add(b, _consts[263]))
	if l != l0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[263])) = c
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn7239(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7239(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a
	return h | e
a:
	m.StepsLeft = a
	return 0
}
func Fn7164(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, i, g, j int32
	var k, d int64
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1
	if uint32(l2) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	d = -1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		*(*int32)(unsafe.Add(a, _consts[60])) = 58
		d = -1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, i, c+8, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if !(-1 < g) {
		d = base.I64_extend_i32_s(g)
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d = k
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, c, h, l, n, o, i, p, j, q, k, r, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		m.StepsLeft = b
		return l2
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == c {
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	h = g - c
	m.StepsLeft = b - 1
	l = Fn7165(m, l0, c, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(l) < uint32(h) {
		e = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if -1 < j {
		e = j
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r | 32
	e = k
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, d, e, g, h int32
	f = m.G0
	a = f - 128
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 126
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3809
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	m.StepsLeft = c - 1
	g = Fn6910(m, a, l2, l3)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return g
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g, h, i int32
	var j int64
	e = m.G0
	a = e - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = d
	m.StepsLeft = c - 1
	j = Fn7189(m, a, l2, 1, int64(-9223372036854775807-1))
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if l1 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+40))
		i = *(*int32)(unsafe.Add(b, uint32(a)+96))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + (g - h) + i
	}
	m.G0 = a + 112
	m.StepsLeft = c
	return j
}
func Fn7209(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	g := m.M
	var h, l, i, b, j, c, d, n, o, p, q, r, f, a, s, k int32
	var t int32
	h = 0
	l = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if l == h {
		f = l1
		a = h
		goto a
	}
	i = l0 + 1
	b = l1
	j = l
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c = j & 255
	d = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if d != 0 {
		goto c
	}
	f = b
	a = c
a:
	if uint32(a+-65) < 26 {
		goto d
	}
	s = a
e:
	k = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(k+-65) < 26 {
		goto f
	}
	t = k
g:
	m.StepsLeft = e
	return s - t
h:
	f = q
	a = h
	goto a
c:
	if j&255 == d {
		goto i
	}
	if uint32(c+-65) < 26 {
		goto j
	}
	n = c
k:
	if uint32(d+-65) < 26 {
		goto l
	}
	o = d
m:
	if n != o {
		f = b
		a = c
		goto a
	}
i:
	p = 1
	q = b + p
	r = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if r != 0 {
		i = i + p
		b = q
		j = r
		goto b
	}
	goto h
j:
	n = c | 32
	goto k
l:
	o = d | 32
	goto m
d:
	s = a | 32
	goto e
f:
	t = k | 32
	goto g
}
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var i, g, a, h, c, j, k, l, n, d, e, o, p, q int32
	if l2 == 0 {
		m.StepsLeft = b
		return 0
	}
	i = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if i != 0 {
		goto b
	}
	o = l1
	p = 0
c:
	q = int32(*(*uint8)(unsafe.Add(f, uint32(o))))
	m.StepsLeft = b
	return p - q
b:
	g = l0 + 1
	a = l1
	h = l2 + -1
	c = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if c&255 != j {
		d = a
		e = c
		goto a
	}
	if j == 0 {
		d = a
		e = c
		goto a
	}
	if h == 0 {
		d = a
		e = c
		goto a
	}
	k = 1
	l = a + k
	n = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if n != 0 {
		g = g + k
		a = l
		h = h + -1
		c = n
		goto d
	}
	d = l
	e = 0
a:
	o = d
	p = e & 255
	goto c
}
func Fn7231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, f, g, j, x, y, k, z, l, n, o, p, q, r, s, c int32
	var h, t, u, v, d, e, w int32
	i = 0
	f = l0 + 3
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	j = base.B2i32(g != i)
	if g == i {
		d = f
		e = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = 24
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	l = 8
	n = x<<16 | y<<(uint(k)%32) | z<<(uint(l)%32) | g
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 16711935
	q = base.I32_rotr(o&p, l) | base.I32_rotr(o, k)&p
	if n == q {
		d = f
		e = j
		goto a
	}
	r = f
	s = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = r + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		d = c
		e = u
		goto a
	}
	v = s<<8 | h
	if v != q {
		r = c
		s = v
		goto b
	}
	d = c
	e = u
a:
	if e != 0 {
		goto c
	}
	w = 0
d:
	m.StepsLeft = b
	return w
c:
	w = d + -3
	goto d
}
func Fn7252(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var l, a, d, b, i, j, e int32
	var c, k, f, g int64
	l = m.G0
	a = l - 16
	m.G0 = a
	d = base.I32_wrap_i64(int64(uint64(l1)>>48)) & 32767
	if uint32(d) < 16383 {
		e = 0
	} else {
		if 4294967263 < uint32(d+-16415) {
			c = l1&281474976710655 | 281474976710656
			b = 16495 - d
			if b&64 == 0 {
				if b == 0 {
					f = l0
					g = c
				} else {
					k = base.I64_extend_i32_u(b)
					f = c<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(k)%64))
					g = int64(uint64(c) >> (uint(k) % 64))
				}
			} else {
				f = int64(uint64(c) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
				g = 0
			}
			*(*int64)(unsafe.Add(h, uint32(a))) = f
			*(*int64)(unsafe.Add(h, uint32(a)+8)) = g
			i = *(*int32)(unsafe.Add(h, uint32(a)))
			if -1 < l1 {
				j = i
			} else {
				j = 0 - i
			}
			e = j
		} else {
			e = base.I32_wrap_i64(l1>>63) ^ 2147483647
		}
	}
	m.G0 = a + 16
	return e
}
func Fn7255(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, g, c int32
	var h, d, i, j, e, f, o, p, k, l int64
	n = m.G0
	a = n - 16
	m.G0 = a
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1)
		i = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 == 0 {
			if c == 0 {
				e = d
				f = i
			} else {
				j = base.I64_extend_i32_u(c)
				e = d << (uint(j) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64)) | i<<(uint(j)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		o = *(*int64)(unsafe.Add(b, uint32(a)+8))
		p = *(*int64)(unsafe.Add(b, uint32(a)))
		k = p
		l = o ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
	} else {
		h = 0
		k = h
		l = h
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	m.G0 = a + 16
	return
}
