package p34

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p28"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, f int32
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = 1
		c = 28034796
		*(*int32)(unsafe.Add(a, _consts[1])) = c
		*(*int32)(unsafe.Add(a, _consts[2])) = 0
		d = 8388608
		*(*int32)(unsafe.Add(a, _consts[3])) = d
		*(*int32)(unsafe.Add(a, _consts[4])) = d
		*(*int32)(unsafe.Add(a, _consts[5])) = c
		*(*int32)(unsafe.Add(a, _consts[6])) = c
		f = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*int32)(unsafe.Add(a, _consts[8])) = f
		*(*int32)(unsafe.Add(a, _consts[9])) = d
		m.StepsLeft = b - 1
		Fn5997(m)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
}
func Fn40(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, e, l, n, o, p, g, c, q, r, s, t, d, h int32
	var i int32
	var u int64
	_, _ = l, q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(h) {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + 4
	goto a
d:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn43(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_wrap_i64(u)
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto a
b:
	k = m.G0
	f = 16
	e = k - f
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	l = Fn43(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn60(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, f, l, n, g, o, p, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < e {
		goto a
	}
	f = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn4615(m, l, n, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = p
	i = g
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	m.StepsLeft = b
	return j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d
	i = k
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, i+h*c, l1, c)
	goto e
}
func Fn65(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, e, h, i, j, c, k, l, n, o, p int32
	switch l0 {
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
	k = *(*int32)(unsafe.Add(b, _consts[10]))
	if k <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[11]))
	n = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l*c+n, l2)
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
	f = *(*int32)(unsafe.Add(b, _consts[10]))
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d <= 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[12]))
	e = d - 1
	h = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g+e*h, l2)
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
func Fn79(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, j, s, t, k, l, u, v, w, x, d, y, z, A, n int32
	var h, o, B, C, e, i, D, p, E, q, r, f int32
	c = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c - 32) >> 4
	if g < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s <= g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+180))
	k = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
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
	B = *(*int32)(unsafe.Add(a, uint32(o)+104))
	C = *(*int32)(unsafe.Add(a, uint32(o)+100))
	e = C
	i = B * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto i
	}
d:
	q = 24
	e = e + q
	i = i - q
	goto g
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+180))
	n = *(*int32)(unsafe.Add(a, uint32(A+(l1-d-32)>>2)))
	if n != 0 {
		f = n
		goto a
	}
	h = d
	goto c
b:
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u < l {
		f = l
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if v&64 != 0 {
		goto k
	}
	d = c
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if y&64 != 0 {
		c = d
		goto f
	}
	goto j
k:
	m.StepsLeft = b - 1
	w = Fn69(m, c)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto l
m:
	f = r
	goto a
e:
	goto m
h:
	r = 0
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == l1-h {
		r = p
		goto e
	}
	goto d
	goto d
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	b = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	d = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, g, h, d, i, n, j, o, p, q, r int32
	e = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto c
	}
	f = c + 8
	m.StepsLeft = a - 1
	k = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto d
	}
	h = l0
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if d != 0 {
		goto f
	}
	i = l0
g:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto h
	}
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if p != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r - 1
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	h = g
	goto e
f:
	i = d
	goto g
h:
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto k
}
func Fn108(m *base.Module, l0 int32) int32 {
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
func Fn123(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, f, j, k, l, g, n, h, o int32
	_ = k
	m.StepsLeft = a - 1
	c = Fn4609(m, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	f = 16
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint32(c+17))) = uint8(e)
	m.StepsLeft = a - 1
	k = Fn122(m, l0, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn130(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, z, A, d, e, f, g, ab, ac, B, C, h, ad, i, D, E int32
	var j, k, l, n, ae, af, F, G, o, ag, H, I, J, p, q, r int32
	var s, ah, ai, K, L, t, u, c, v, N, O, P, aj, Q, R, S int32
	var T, U, w, V, W, X, Y, ak, Z, x, aa int32
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y == 4 {
		goto f
	}
	i = y
g:
	if i == 3 {
		goto h
	}
	H = i
i:
	if H == 2 {
		goto j
	}
k:
	u = l0 + 16
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = u + 1
	v = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	N = v & 255
	if base.B2i32(N == 32)|base.B2i32(4294967290 < uint32(v-14)) != 0 {
		u = c
		goto l
	}
	O = 1
	switch N - 43 {
	case 0:
		P = O
		goto b
	default:
	case 2:
		goto m
	}
	Q = c - 1
	R = v
	S = O
n:
	T = 0
	U = R - 48
	if uint32(U) <= 9 {
		goto o
	}
	x = T
p:
	if S != 0 {
		goto q
	}
	aa = x
r:
	m.StepsLeft = a
	return base.B2i32(aa != 0)
a:
	m.StepsLeft = a
	return 1
f:
	z = l0 + 16
	A = 8477836
	if z == A {
		goto s
	}
	d = z
	e = A
	f = 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto u
	}
	g = 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[13]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[13]))))
	if B == C {
		d = d + g
		e = e + g
		f = f - g
		goto t
	}
	h = B - C
c:
	if h == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = ad
	goto g
s:
	h = 0
	goto c
u:
	h = 0
	goto c
h:
	D = l0 + 16
	E = 8421599
	if D == E {
		goto v
	}
	j = D
	k = E
	l = 3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto x
	}
	n = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[13]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[13]))))
	if F == G {
		j = j + n
		k = k + n
		l = l - n
		goto w
	}
	o = F - G
d:
	if o == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	H = ag
	goto i
v:
	o = 0
	goto d
x:
	o = 0
	goto d
j:
	I = l0 + 16
	J = 8456007
	if I == J {
		goto y
	}
	p = I
	q = J
	r = 2
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		goto A
	}
	s = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[13]))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[13]))))
	if K == L {
		p = p + s
		q = q + s
		r = r - s
		goto z
	}
	t = K - L
e:
	if t == 0 {
		goto a
	}
	goto k
y:
	t = 0
	goto e
A:
	t = 0
	goto e
b:
	aj = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	Q = c
	R = aj
	S = P
	goto n
m:
	P = 0
	goto b
o:
	w = Q + 1
	V = U
	W = T
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 10
	Y = W*X - V
	ak = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	Z = ak - 48
	if uint32(Z) < uint32(X) {
		w = w + 1
		V = Z
		W = Y
		goto B
	}
	x = Y
	goto p
q:
	aa = 0 - x
	goto r
}
func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, f, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn131(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d + e
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + e
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8434961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, f, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn132(m, l0, 1, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d + e
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + e
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8434961, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, t, c, d, u, e, v, k, w, f, g, h, l, n, o, i int32
	var p, j, q, r int32
	if l0 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = t
	d = s << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if u == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if v != l3 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	w = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if w != l2 {
		goto a
	}
	f = 0
	if l2 == f {
		j = f
		goto c
	}
	g = k + 16
	h = l1
	l = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == o {
		goto g
	}
	j = n - o
c:
	if j == 0 {
		r = e
		goto d
	}
a:
	q = 16
	c = c + q
	d = d - q
	goto e
d:
	m.StepsLeft = a
	return r
b:
	r = 0
	goto d
g:
	i = 1
	p = l - i
	if p != 0 {
		g = g + i
		h = h + i
		l = p
		goto f
	}
	j = f
	goto c
}
func Fn156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, c, d, w, e, x, y, f, g, h, z, o, i, j, k int32
	var p, q, r, l, s, n, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = v
	d = u << 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != y {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != z {
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + o
	k = g + o
	p = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto f
	}
	n = q - r
c:
	if n == 0 {
		goto b
	}
a:
	t = 16
	c = c + t
	d = d - t
	goto d
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	goto g
f:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto e
	}
	n = i
	goto c
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, b, e, h, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(c, uint32(l2)+16))
	if b&2 != 0 {
		e = 8429058
		goto a
	}
	if b&1 != 0 {
		e = 8433388
		goto a
	}
	if b&65536 != 0 {
		e = 8429302
		goto a
	}
	if b&268435456 == 0 {
		goto b
	}
	e = 8431418
a:
	h = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	*(*int32)(unsafe.Add(c, uint32(d))) = h + 16
	m.StepsLeft = a - 1
	i = Fn4528(m, 0, e, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(c, uint32(l2)+16)) = b | 32768
	f = 0
	goto d
c:
	m.StepsLeft = a
	return 0
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, g, C, l, h, D, i, d, n, o, p, q, j, r int32
	var s, t, k, u, v, E, e, w, F, c, x, G, y, H, I, z int32
	var J, K, L, N, O int32
	if l2&3 == 0 {
		d = l2
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 0 {
		goto d
	}
	f = l2 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if B == 0 {
		e = f
		goto b
	}
	g = l2 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	l = 3
	h = l2 + l
	if h&l == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	i = l2 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	n = d - 5
	o = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto e
	}
	t = q
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		t = v
		k = k + u
		goto f
	}
	e = v
b:
	w = e - l2
g:
	F = m.G0
	c = F - 32
	m.G0 = c
	x = l3 & 1
	G = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	y = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l2, w, x)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = y
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3&255 | l4<<8
	I = *(*int32)(unsafe.Add(b, uint32(y)+4))
	if I&64 != 0 {
		goto h
	}
	z = 262
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = z
	J = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = K
	m.StepsLeft = a - 1
	N = Fn171(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return N
d:
	w = 0
	goto g
c:
	m.StepsLeft = a
	return 0
h:
	z = 6
	goto i
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, p, q, r, s, t, l, n int32
	var o, u int32
	c = l1
	d = l2
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = d - 1
	if base.B2i32(g != 37)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(i-48) < 10)|base.B2i32(uint32(i|32-97) < 6) == 0 {
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) == 0 {
		goto a
	}
	k = c + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	q = Fn197(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn197(m, r)
	b = m.M
	a = m.StepsLeft
	t = s + q<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(t)
	l = c + 2
	n = d - 3
d:
	o = 1
	c = l + o
	d = n
	e = e + o
	goto b
c:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	m.StepsLeft = a
	return e
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(g)
	l = c
	n = h
	goto d
}
func Fn237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, n, t, e, f, g, u, o, h, i, j, p, q, r, k, s int32
	var l, v, w, x, y, c int32
	d = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if n != t {
		c = d
		goto a
	}
	switch n {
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
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != u {
		c = d
		goto a
	}
	o = 16
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = e + o
	j = f + o
	p = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == r {
		goto h
	}
	l = q - r
b:
	m.StepsLeft = b
	return base.B2i32(l == 0)
f:
	m.StepsLeft = b
	return 1
h:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto g
	}
	l = h
	goto b
}
func Fn254(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, q, l, r, n, s, t, h, c, d, u, i, e, v, w int32
	var j, f, x, y, g, z, o, A, B, C int32
	m.StepsLeft = b - 1
	Fn4337(m, l0+128)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = k
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if q == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	n = r - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4336(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u&4 != 0 {
		goto e
	}
	j = 8
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == d {
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	if y != 0 {
		goto d
	}
	j = j + 24
	f = f + 1
	goto f
b:
	m.StepsLeft = b
	return
g:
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
a:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	goto g
e:
	i = 8
	e = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d {
		g = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+i))))
	if w == 0 {
		i = i + 16
		e = e + 1
		goto h
	}
	g = e
	goto a
d:
	g = f
	goto a
	goto d
}
func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, e, k, l, n, d, o int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if g&16 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + e
	*(*int32)(unsafe.Add(a, uint32(c))) = i + e
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8433216, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + d
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8433300, c+d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if h == 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, f, i, j, g, c, l, k int32
	e = (l0 + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(h-f) {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + e
		m.StepsLeft = b
		return f
	}
	i = e + 16
	j = h - d
	if uint32(j) < uint32(i) {
		g = i
	} else {
		g = j
	}
	m.StepsLeft = b - 1
	c = Fn4609(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = k + e
	m.StepsLeft = b
	return k
}
func Fn308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, s, j, t, k, l, n, e, f, g, h, u, v, o, p int32
	var i, q, w, r, x, y, z, A, B int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, _consts[17]))
	j = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if d != t {
		goto c
	}
	k = 16
	l = c + k
	n = j + k
	if l == n {
		goto e
	}
	e = l
	f = n
	g = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	h = 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[13]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[13]))))
	if o == p {
		e = e + h
		f = f + h
		g = g - h
		goto f
	}
	i = o - p
d:
	if i != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	r = w - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	y = Fn309(m, 275, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return y
c:
	m.StepsLeft = a - 1
	A = Fn310(m, 517, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a
	return A
e:
	i = 0
	goto d
g:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
h:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, f, g, h, i, b, j int32
	e = l0
	m.StepsLeft = c - 1
	d = Fn304(m, 16)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	} else {
		if l2 == 0 {
			b = 11252084
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	m.StepsLeft = c
	return d
}
func Fn315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, d, e, h, f, o, i, p, g, q, j int32
	k = l0
	m.StepsLeft = a - 1
	c = Fn304(m, 32)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(k)
	n = 1536
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(n)
	d = -1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 24 {
			h = *(*int32)(unsafe.Add(b, uint32(l1)))
			*(*int32)(unsafe.Add(b, uint32(l1))) = h + 4
			f = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(c+e+8))) = f
			if d != -1 {
				g = d
			} else {
				if f == 0 {
					g = -1
				} else {
					o = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
					if o&65534 == 64 {
						i = 20
					} else {
						i = 4
					}
					p = *(*int32)(unsafe.Add(b, uint32(f+i)))
					g = p
				}
			}
			d = g
			e = e + 4
			continue
		}
		break
		break
	}
	q = *(*int32)(unsafe.Add(b, _consts[18]))
	if d == -1 {
		j = q
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a
	return c
}
func Fn322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, j, k, g, l, n, h, o, p, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	c = int32(uint32(i)>>2) | 512
	switch c&15 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	h = Fn4115(m, f, 0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn4124(m, f, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
b:
	e = d
c:
	m.StepsLeft = a
	return e
e:
	if l1 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn4123(m, c, 8403591, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = n
	goto c
d:
	if l1 != 0 {
		d = l1
		goto b
	}
	m.StepsLeft = a - 1
	Fn4123(m, c, 8477229, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4123(m, c, 8477029, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, i, j, h, e, f, k int32
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if g&128 != 0 {
		goto b
	}
	h = 8
	e = int32(uint32(g) >> (uint(h) % 32))
	f = l0 + h
c:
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
	if k != 0 {
		goto d
	}
	e = e - 1
	f = f + 4
	goto c
a:
	m.StepsLeft = a
	return
b:
	c = 0
	d = l0 + 12
e:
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
	if j == 0 {
		c = c + 1
		d = d + 4
		goto e
	}
d:
	m.StepsLeft = a
	return
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if d != 0 {
		goto c
	}
	f = c
d:
	m.StepsLeft = b - 1
	Fn4634(m, l0, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i
	k = f
	l = s
e:
	if c != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn329(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = h + c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(q) {
		j = d
		k = e
		l = h
		goto e
	}
	f = e
	goto d
b:
	m.StepsLeft = b
	return
f:
	n = 16
	base.MemoryCopy(m, j+l+n, g+n, c)
	goto g
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, o, h, p, j, q, k, l, n, r, s int32
	var t, u int32
	c = 0
	d = l1 + 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == l5 {
		m.StepsLeft = a
		return
	}
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(c == e) == e {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn329(m, l0, t, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + 2
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(o) {
		k = f
		l = g
		n = i
		goto f
	}
	h = g
g:
	m.StepsLeft = a - 1
	Fn4634(m, l0, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = j
	l = h
	n = q
f:
	r = 8236
	*(*uint16)(unsafe.Add(b, uint32(k+n)+16)) = uint16(r)
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = l
	goto d
e:
	h = 2
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, G, H, g, I, h, J, r, i, K, k, c, s, t, u int32
	var v, l, w, x, y, n, z, A, L, d, e, o, B, p, N, q int32
	var O, C, P, D, E, F, Q, R, S int32
	j = l1 + 12
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if !(uint32(f) < uint32(G)) {
		m.StepsLeft = a
		return
	}
	if f != 0 {
		goto e
	}
f:
	R = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn338(m, l0, R, 0, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	j = j + 4
	f = f + 1
	goto d
e:
	if l3&3 == 0 {
		c = l3
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if H == 0 {
		goto g
	}
	g = l3 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	h = l3 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		d = h
		goto b
	}
	r = 3
	i = l3 + r
	if i&r == 0 {
		c = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		d = i
		goto b
	}
	k = l3 + 4
	if k&3 != 0 {
		d = k
		goto b
	}
	c = k
a:
	s = c - 5
	t = c - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto h
	}
	y = v
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if L != 0 {
		y = A
		n = n + z
		goto i
	}
	d = A
b:
	e = d - l3
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto k
	}
	q = e
l:
	m.StepsLeft = a - 1
	Fn4634(m, l0, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	P = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = q
	E = C
	F = P
m:
	if e != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = D
	goto f
g:
	e = 0
	goto j
k:
	B = *(*int32)(unsafe.Add(b, uint32(o)+12))
	p = B + e
	N = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(p) < uint32(N) {
		D = p
		E = o
		F = B
		goto m
	}
	q = p
	goto l
c:
	m.StepsLeft = a
	return
n:
	base.MemoryCopy(m, E+F+16, l3, e)
	goto o
}
func Fn346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = c - 68
	if 5 < uint32(d) {
		switch c - 774 {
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
				e = Fn320(m, l0, l1)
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
	} else {
		if d != 3 {
			*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
			m.StepsLeft = a
			return l0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l1
		m.StepsLeft = a
		return l0
	}
}
func Fn353(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _, _ = g, i, k, n, p
	d = l0
	f = m.G0
	e = f - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(d)
	c = *(*int32)(unsafe.Add(b, _consts[19]))
	switch d - 60 {
	case 0:
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if d == 9 {
		goto f
	}
	if d != 38 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550213, 5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = m.T0[c].(func(*base.Module, int32, int32) int32)(m, e+15, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	n = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8570554, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	k = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550184, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 8550179, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn366(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, f, g, b, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var h, O, P, i, Q, j, R, S, T, d, U int32
	var V, W, X, Y, Z, aa, ab int64
	_ = x
	e = 0
	k = m.G0
	f = k - 144
	m.G0 = f
	g = 8
	b = f + g
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = 11164580
	V = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = V
	W = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	m.StepsLeft = c - 1
	Fn59(m, s, 4)
	a = m.M
	c = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	t = 11164616
	Y = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	m.StepsLeft = c - 1
	Fn59(m, t, g)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Z = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aa
	m.StepsLeft = c - 1
	Fn225(m)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = 11252080
	ab = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(ab, int64(32))
	y = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int32)(unsafe.Add(a, _consts[35])) = e
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	m.StepsLeft = c - 1
	J = Fn365(m, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = c - 1
	j = Fn367(m, 2)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn4549(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4550(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = j
b:
	m.StepsLeft = c - 1
	Fn358(m, f+8)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = f + 144
		m.StepsLeft = c
		return d
	}
a:
	m.StepsLeft = c
	return 0
d:
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	if L != 0 {
		d = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = N + 16
	if l1 == 8 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4538(m, 1, h)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
	goto b
f:
	m.StepsLeft = c - 1
	Fn4538(m, 2, h)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
e:
	*(*int64)(unsafe.Add(a, _consts[48])) = 0
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(Q)
	goto c
	goto c
}
func Fn377(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, p, q, e, d, h, r, s, t int32
	var u, f int32
	_, _, _ = l, o, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if j == 0 {
		goto b
	}
	o = 11164616
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if g <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	e = p + q*(g-1)
d:
	d = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	h = 0
	if base.B2i32(base.B2i32(d == 123)&base.B2i32(l0 != 125)|base.B2i32(d == 91)&base.B2i32(l0 != 93) == h)&(base.B2i32(l0 == 41)|base.B2i32(d != 40)) == h {
		goto e
	}
	t = 11164616
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = u - 1
	f = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	l = Fn2795(m, k, 0, 8564691, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = -1
		goto a
	}
f:
	m.StepsLeft = b
	return 0
c:
	e = 0
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn380(m, d, r, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	f = -1
	goto a
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, n, d, b, e, i, f, j, k, l, o int32
	g = l2 & 255
	m.StepsLeft = a - 1
	h = Fn4609(m, l1+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = h
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 <= b {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if e == g {
		goto a
	}
	if e == 92 {
		goto e
	}
b:
	j = e
	k = b
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(j)
	l = 1
	d = d + l
	b = k + l
	goto d
c:
	m.StepsLeft = a
	return 0
g:
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(o)
	m.StepsLeft = a
	return h
a:
	goto g
e:
	i = b + 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+i))))
	if base.B2i32(f == 92)|base.B2i32(f == g)&base.B2i32(l2 != 0) != 0 {
		j = f
		k = i
		goto f
	}
	goto b
	goto b
}
func Fn418(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, b, c, U, B, l, u, n, V, C, o, v, p, W, w, q int32
	var x, r, X, D, E, e, f, j, Y, s, y, Z, F, G, H, I int32
	var z, J, A, g, h, t, K, aa, L, N, i, O, ab, ac, ad, P int32
	var ae, Q, R, S, T int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b&3 == k)|base.B2i32(c == k) == k {
		goto e
	}
	e = b
	f = c
	j = base.B2i32(c != k)
b:
	if j == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(10 == Y)|base.B2i32(uint32(f) < 4) == 0 {
		goto f
	}
	J = e
	A = f
g:
	if A == 0 {
		goto c
	}
	g = J
	h = A
a:
	t = g
	K = h
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 10 == aa {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		t = t + L
		K = N
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < Q {
		T = 0
		goto l
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b))) = uint8(R)
	S = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = b
l:
	m.StepsLeft = d
	return T
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U == 10 {
		goto n
	}
	B = 1
	l = c - B
	u = 0
	n = b + B
	if base.B2i32(n&3 == u)|base.B2i32(l == u) != 0 {
		e = n
		f = l
		j = base.B2i32(l != u)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V == 10 {
		g = n
		h = l
		goto a
	}
	C = 2
	o = c - C
	v = 0
	p = b + C
	if base.B2i32(p&3 == v)|base.B2i32(o == v) != 0 {
		e = p
		f = o
		j = base.B2i32(o != v)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 10 {
		g = p
		h = o
		goto a
	}
	w = 3
	q = c - w
	x = 0
	r = b + w
	if base.B2i32(r&w == x)|base.B2i32(q == x) != 0 {
		e = r
		f = q
		j = base.B2i32(q != x)
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X == 10 {
		g = r
		h = q
		goto a
	}
	D = 4
	E = c - D
	e = b + D
	f = E
	j = base.B2i32(E != 0)
	goto b
n:
	g = b
	h = c
	goto a
f:
	s = e
	y = f
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Z ^ 168430090
	G = -2139062144
	if (16843008-F|F)&G != G {
		g = s
		h = y
		goto a
	}
	H = 4
	I = s + H
	z = y - H
	if 3 < uint32(z) {
		s = I
		y = z
		goto o
	}
	J = I
	A = z
	goto g
i:
	i = t
	goto j
k:
	if i-b <= 0 {
		goto d
	}
	O = i - 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ab != 13 {
		goto d
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ac)
p:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = ae + (b - P)
	goto m
d:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	goto p
}
func Fn435(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, f, g, d, k, l, e, n, o, p int32
	m.StepsLeft = b - 1
	c = Fn4618(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 != 0 {
		goto b
	}
c:
	if l0 == 4 {
		goto d
	}
	f = 8515800
e:
	if l0 == 1 {
		goto f
	}
	g = f
g:
	m.StepsLeft = b - 1
	d = Fn2377(m, 8643284, c, 0, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l | 2
	m.StepsLeft = b - 1
	e = Fn438(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		*(*int32)(unsafe.Add(a, uint32(e)+120)) = d
		o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
		p = o | 16
		*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(p)
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	i = Fn4619(m, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto c
d:
	f = 8515808
	goto e
f:
	g = 8515694
	goto g
}
func Fn451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, e, l, c, f, g, h, d, i, j int64
	var k, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	k = 8643744
c:
	l = int64(*(*int32)(unsafe.Add(o, uint32(k+base.I32_wrap_i64(l1)<<2))))
	c = 63
	f = a>>(uint(c)%64)&100 + a
	n = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	g = 7
	h = base.I64_rem_s(l+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(n<<1))+6, g)
	d = h>>(uint(c)%64)&g + h
	if d == 0 {
		goto d
	}
	i = d
e:
	if l3 != 0 {
		goto f
	}
	j = d
g:
	return j
a:
	e = 0
	if base.B2i32(b == e)|base.B2i32(a != e) != 0 {
		k = 8643680
		goto c
	}
	goto b
d:
	i = 7
	goto e
f:
	j = i
	goto g
}
func Fn460(m *base.Module, l0 int32, l1 int64) {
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
func Fn469(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var f, c, g, h, e, d, i, j, k, o, l int32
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
		if h != 48 {
			break
		}
		l = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = g + l
		c = c + l
		continue
		break
	}
	e = 0
	d = c
	i = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = (i - 48) & 255
		if uint32(j) <= 9 {
			k = d + (f + 1)
			*(*int32)(unsafe.Add(b, uint32(l0))) = k
			o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
			e = e*10 + j
			d = d + 1
			i = o
			continue
		}
		break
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
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, f, u, c, g, h, i, r, j, k, l, n, v, w, s int32
	var t, d, o, p, x, y, z int32
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if q != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
d:
	x = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y+c<<3)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + z
	m.StepsLeft = a
	return 1
b:
	e = q - 1
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	c = int32(uint32(e+f) >> 1)
	g = *(*int32)(unsafe.Add(b, uint32(u+c<<3)))
	m.StepsLeft = a - 1
	h = Fn6144(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6144(m, g)
	b = m.M
	a = m.StepsLeft
	if l1 == g {
		goto f
	}
	if uint32(h) < uint32(i) {
		goto g
	}
	r = i
h:
	j = l1
	k = g
	l = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto j
	}
	n = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[52]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[52]))))
	if s == t {
		j = j + n
		k = k + n
		l = l - n
		goto i
	}
	d = s - t
a:
	if d < 0 {
		goto k
	}
	if d == 0 {
		goto d
	}
	o = e
	p = c + 1
l:
	if p <= o {
		e = o
		f = p
		goto e
	}
	goto c
f:
	d = 0
	goto a
g:
	r = h
	goto h
j:
	d = h - i
	goto a
k:
	o = c - 1
	p = f
	goto l
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, d int64
	var e, f, u, g, v, w, x, y, o, h, p, q, i, j, k, c int32
	var r, l, n, s int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	d = t
	e = 8
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = u + e
	v = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if l1 != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if l2 != w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	o = x + y
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(h == 0)|base.B2i32(h != p) != 0 {
		l = h
		n = p
		goto b
	}
	q = 1
	i = l3 + q
	j = o + q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto b
	}
	r = 1
	if c == k {
		i = i + r
		j = j + r
		goto f
	}
	l = c
	n = k
b:
	if l-n == 0 {
		s = f
		goto c
	}
a:
	d = d - 1
	e = e + 20
	f = f + 1
	goto d
g:
	m.StepsLeft = b
	return s
c:
	goto g
e:
	s = -9999999
	goto c
}
func Fn497(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, i, j, k, l, e, f, h, n, o, p, q, r int32
	c = 12
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i <= d {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c+g)))
	m.StepsLeft = a - 1
	Fn4610(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = c + 16
	d = d + 1
	goto c
d:
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 12
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n <= f {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e+h)))
	m.StepsLeft = a - 1
	Fn4610(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = e + 16
		f = f + 1
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4610(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
	goto b
}
func Fn502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ac, i, ad, j, ae, A, k, af, p, c, B, C, D, E, q, F int32
	var G, H, r, I, J, ag, e, f, ah, l, ai, n, aj, K, o, ak int32
	var s, d, L, N, O, P, t, Q, R, S, u, T, U, al, g, h int32
	var v, V, w, x, y, z, am, an, W, X, Y, Z, aa, ab int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ac == 0 {
		goto e
	}
	i = l0 + 1
	if i&3 == 0 {
		c = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	j = l0 + 2
	if j&3 == 0 {
		c = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	A = 3
	k = l0 + A
	if k&A == 0 {
		c = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		e = k
		goto b
	}
	p = l0 + 4
	if p&3 != 0 {
		e = p
		goto b
	}
	c = p
a:
	B = c - 5
	C = c - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	q = C + D
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = q
		goto f
	}
	H = E
	r = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ag != 0 {
		H = J
		r = r + I
		goto g
	}
	e = J
b:
	f = e - l0
h:
	if l1&3 == 0 {
		d = l1
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ah == 0 {
		goto i
	}
	l = l1 + 1
	if l&3 == 0 {
		d = l
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ai == 0 {
		g = l
		goto d
	}
	n = l1 + 2
	if n&3 == 0 {
		d = n
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aj == 0 {
		g = n
		goto d
	}
	K = 3
	o = l1 + K
	if o&K == 0 {
		d = o
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ak == 0 {
		g = o
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		g = s
		goto d
	}
	d = s
c:
	L = d - 5
	N = d - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 4
	P = L + O
	t = N + O
	Q = *(*int32)(unsafe.Add(b, uint32(t)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = t
		goto j
	}
	S = P
	u = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 1
	U = S + T
	al = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if al != 0 {
		S = U
		u = u + T
		goto k
	}
	g = U
d:
	h = g - l1
l:
	if l0 == l1 {
		goto m
	}
	if uint32(f) < uint32(h) {
		goto n
	}
	v = h
o:
	if 2 < uint32(v) {
		goto p
	}
	V = v
q:
	w = l0
	x = l1
	y = V
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto s
	}
	z = 1
	am = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(an)+uint32(_consts[52]))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(am)+uint32(_consts[52]))))
	if W == X {
		w = w + z
		x = x + z
		y = y - z
		goto r
	}
	m.StepsLeft = a
	return W - X
e:
	f = 0
	goto h
i:
	h = 0
	goto l
m:
	m.StepsLeft = a
	return 0
n:
	v = f
	goto o
p:
	V = 2
	goto q
s:
	Y = 2
	if uint32(Y) < uint32(f) {
		goto t
	}
	Z = f
u:
	aa = 2
	if uint32(aa) < uint32(h) {
		goto v
	}
	ab = h
w:
	m.StepsLeft = a
	return Z - ab
t:
	Z = Y
	goto u
v:
	ab = aa
	goto w
}
func Fn504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, f int32
	_ = j
	if 3 <= uint32(l0) {
		m.StepsLeft = b - 1
		Fn4545(m, 2, 8491814, 0)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = l0
	*(*int32)(unsafe.Add(a, _consts[54])) = 1
	*(*int32)(unsafe.Add(a, _consts[55])) = l1
	e = 0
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
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	j = 11164732
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = 4
	f = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	m.StepsLeft = b
	return f
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, e, c, f, n, g int32
	if 3 <= uint32(l1-270) {
		goto a
	}
	g = 273 - l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	m.StepsLeft = b
	return
a:
	d = l3&-8 + 24
	h = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if h == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn4609(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = 22
	c = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	f = c + 16
	if l3 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(n)
	g = 262
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 150
		c = i
		goto e
	}
d:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, f, l2, l3)
	goto g
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, d, C, f, D, g, E, l, h, F, i, c, n, o, p int32
	var q, j, r, s, t, k, u, v, G, e, w, H, I, x, J, K int32
	var y, L, z int32
	A = l1
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(b, _consts[62])) = d + 8
	if l0&3 == 0 {
		c = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto d
	}
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D == 0 {
		e = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if E == 0 {
		e = g
		goto b
	}
	l = 3
	h = l0 + l
	if h&l == 0 {
		c = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		e = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
a:
	n = c - 5
	o = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto e
	}
	t = q
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	G = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if G != 0 {
		t = v
		k = k + u
		goto f
	}
	e = v
b:
	w = e - l0
g:
	m.StepsLeft = a - 1
	H = Fn504(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != -1 {
		goto h
	}
	x = -1
i:
	if x != -1 {
		goto j
	}
	z = -1
k:
	m.G0 = d + 16
	m.StepsLeft = a
	return z
d:
	w = 0
	goto g
c:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, _consts[63])) = l0
	*(*int32)(unsafe.Add(b, _consts[64])) = l0
	*(*int32)(unsafe.Add(b, _consts[65])) = l0 + w
	x = 0
	goto i
j:
	*(*uint8)(unsafe.Add(b, _consts[61])) = uint8(A)
	m.StepsLeft = a - 1
	J = Fn509(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		goto l
	}
	y = 0
m:
	m.StepsLeft = a - 1
	Fn503(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	z = y
	goto k
l:
	y = -1
	goto m
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, l, n, c, e, f, o, g, h int32
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+56)))
	d = i & 1
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4588(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	e = 0
	if l4|base.B2i32(d == e) == e {
		goto d
	}
	g = l1
	h = base.B2i32(l3 != 0)
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+21)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	j = Fn4614(m, 28)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn4614(m, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	g = f
	h = 1
	goto e
f:
	base.MemoryCopy(m, f, l1, l2)
	goto g
}
func Fn579(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, B, C, f, D, g, E, l, h, F, i, d, n, o int32
	var p, q, j, r, s, t, k, u, v, G, e, w, x, y, H int32
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(b, _consts[66]))
	if A == 0 {
		goto c
	}
	if l0&3 == 0 {
		d = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto d
	}
	f = l0 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D == 0 {
		e = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if E == 0 {
		e = g
		goto b
	}
	l = 3
	h = l0 + l
	if h&l == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F == 0 {
		e = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	n = d - 5
	o = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto e
	}
	t = q
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	G = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if G != 0 {
		t = v
		k = k + u
		goto f
	}
	e = v
b:
	w = e - l0
g:
	x = 8570557
	*(*int32)(unsafe.Add(b, uint32(c+32))) = x
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	y = base.I32_div_s(74-w, int32(2))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = y
	m.StepsLeft = a - 1
	Fn565(m, 8572761, c+16)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto h
	}
i:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 2
	m.StepsLeft = a - 1
	Fn565(m, 8573361, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto i
	}
h:
	m.StepsLeft = a
	return
d:
	w = 0
	goto g
}
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, t, u, v, h, e, i, j, w, x, k, y, z, A, B int32
	var C, D, S, E, T, l, d, n, F, G, H, o, f, p, q, I int32
	var J, r, K, L, N, O, P, Q, U, R, V, s int32
	c = 9164048
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto b
	}
	l = -1
c:
	d = 9164048
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if n != 0 {
		goto e
	}
	s = -1
f:
	m.StepsLeft = a
	return base.B2i32(s < l) - base.B2i32(l < s)
g:
	c = c + 12
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if t == 0 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 0 {
		goto i
	}
	v = 1
	h = l0 + v
	e = g
	i = t - v
	j = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(i == w)|(base.B2i32(j != x)|base.B2i32(x == w)) != 0 {
		A = e
		B = j
		goto k
	}
	k = 1
	y = e + k
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if z != 0 {
		h = h + k
		e = y
		i = i - k
		j = z
		goto j
	}
	A = y
	B = 0
k:
	C = A
	D = B
l:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	E = D - S
m:
	if E != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(b, uint32(c+8)))
	l = T
	goto c
h:
	E = 0
	goto m
i:
	C = g
	D = 0
	goto l
n:
	d = d + 12
	goto d
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+4))))
	if F == 0 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G == 0 {
		goto p
	}
	H = 1
	o = l1 + H
	f = n
	p = F - H
	q = G
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(p == I)|(base.B2i32(q != J)|base.B2i32(J == I)) != 0 {
		N = f
		O = q
		goto r
	}
	r = 1
	K = f + r
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		o = o + r
		f = K
		p = p - r
		q = L
		goto q
	}
	N = K
	O = 0
r:
	P = N
	Q = O
s:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	R = Q - U
t:
	if R != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(b, uint32(d+8)))
	s = V
	goto f
o:
	R = 0
	goto t
p:
	P = n
	Q = 0
	goto s
}
func Fn611(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, x, r, s, d, y, e, g, f, h, i, t, j, k int32
	var l, n, z, A, u, v, o, B, w, C int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if uint32((x&223-65)&255) <= 25 {
		goto d
	}
	s = 1
	m.StepsLeft = a - 1
	d = Fn4618(m, s, c+s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	e = 9183840
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
d:
	r = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + r
	c = c + r
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, p, c)
	goto f
h:
	m.StepsLeft = a - 1
	h = Fn6144(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6144(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto i
	}
	if uint32(h) < uint32(i) {
		goto j
	}
	t = i
k:
	j = d
	k = f
	l = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	n = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[52]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[52]))))
	if u == v {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
	o = u - v
b:
	if o == 0 {
		goto n
	}
	w = g
o:
	e = e + 12
	g = w
	goto g
i:
	o = 0
	goto b
j:
	t = h
	goto k
m:
	o = h - i
	goto b
n:
	B = *(*int32)(unsafe.Add(b, uint32(e+8)))
	w = B
	goto o
}
func Fn616(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1970
	} else {
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	} else {
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if d == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	} else {
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	} else {
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if f == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	} else {
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if g == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if h == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	} else {
	}
	return
}
func Fn635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, k, O, l, n, y, d, c, g, z, P, Q, R, S, T int32
	var U, V, W, e, A, f, X, B, o, Y, C, p, Z, D, q, aa int32
	var E, r, ab, F, s, ac, G, H, ad, t, I, ae, J, K, i, af int32
	var u, ag, ah, h, ai, L, aj, v, ak, w, al, am, an, x int32
	_ = O
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	if j != 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	if k == 0 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if an != 0 {
		x = k
		goto c
	}
a:
	x = 8533576
c:
	m.StepsLeft = b
	return x
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N != 0 {
		x = j
		goto c
	}
	goto l
m:
	O = 11164772
	l = 8485008
	n = 14
	y = 0
	d = 5381
	c = y
	g = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = n + g
	if 8 <= uint32(z) {
		goto o
	}
	f = l - g
	switch z - 1 {
	case 0:
		goto p
	case 1:
		F = d
		s = f
		goto d
	case 2:
		goto q
	case 3:
		D = d
		q = f
		goto e
	case 4:
		goto r
	case 5:
		B = d
		o = f
		goto f
	case 6:
		goto s
	default:
		t = d
	}
t:
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	J = I + (ae|t)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto v
	}
	i = K + I
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if af != t|-2147483648 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ag != n {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn6131(m, u+16, l, n)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		h = i
		goto g
	}
b:
	J = i + 12
	goto u
w:
	if h == 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ai != 6 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aj == 0 {
		goto a
	}
	v = 16
	ak = m.G0
	w = ak - v
	m.G0 = w
	m.StepsLeft = b - 1
	al = Fn474(m, w+12, L+v, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + v
	if al == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b
	return am + 16
o:
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	e = 33
	A = 8
	d = P + (Q+(R+(S+(T+(U+(V+(W+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + A
	g = g - A
	goto n
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	t = ad + G*33
	goto t
d:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	G = ac + F*33
	H = s + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = ab + E*33
	s = r + 1
	goto d
e:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = aa + D*33
	r = q + 1
	goto i
j:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = Z + C*33
	q = p + 1
	goto e
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = Y + B*33
	p = o + 1
	goto j
s:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	B = X + d*33
	o = l - g + 1
	goto f
p:
	G = d
	H = f
	goto h
q:
	E = d
	r = f
	goto i
r:
	C = d
	p = f
	goto j
g:
	goto w
v:
	h = 0
	goto g
}
func Fn642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, e, f, p, q, g, h, r, s, t, u int32
	var i, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn639(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2631(m, d, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l0 - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto b
	}
	e = d - 8
	m.StepsLeft = b - 1
	f = Fn487(m)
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
	if h != 0 {
		goto c
	}
	i = g
d:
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
c:
	m.StepsLeft = b - 1
	r = Fn4619(m, h)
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
	goto d
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, e, h, i, j, k, l, n, b int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0-8))))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn657(m, l0, l1, 3, l3, d)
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
	l = Fn2585(m, l0, l1, l2, l3)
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
	i = Fn4375(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
	goto a
}
func Fn653(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn651(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2631(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 12
	l = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = l
	f = 7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if d != 0 {
		goto b
	}
c:
	g = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(q)
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = d
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto g
d:
	m.StepsLeft = b - 1
	r = Fn493(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = r
	goto e
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, f, c, d, g, h, i, e, j, k, r, s, t, l, n int32
	var o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch p - 1 {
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
	s = Fn2567(m, l0, l1, l2, l3)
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
	g = 6
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h == i {
		goto i
	}
	k = h - i
j:
	if k != 0 {
		goto a
	}
	goto b
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	f = q - 100
	if 21 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&2130485 != 0 {
		goto b
	}
	goto a
i:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto h
	}
	k = 0
	goto j
f:
	m.StepsLeft = a
	return 0
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, n, o, p, q, i, r, c, s, g, t, u, v int32
	var h, w, x, y, z, j, A, e int32
	var B int64
	d = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch l - 3 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 8:
		goto j
	case 13:
		goto k
	case 15:
		goto l
	}
a:
	g = c
e:
	if g == 0 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if v == 0 {
		goto n
	}
	if l2 == 2 {
		e = 1
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn668(m, l0, l1, 3, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if l2 == 1 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	j = base.B2i32(z != 1)
p:
	m.StepsLeft = a - 1
	Fn4337(m, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = j
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
b:
	g = 1
	goto e
l:
	m.StepsLeft = a - 1
	s = Fn6131(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	g = base.B2i32(s == 0)
	goto e
k:
	i = 16
	m.StepsLeft = a - 1
	r = Fn6131(m, l1+i, 8481339, i)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(r == 0)
	goto a
j:
	m.StepsLeft = a - 1
	q = Fn6131(m, l1+16, 8424945, 11)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto b
	}
	c = d
	goto a
i:
	B = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if B == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	p = Fn6131(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	c = d
	goto a
h:
	m.StepsLeft = a - 1
	o = Fn6131(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn6131(m, l1+16, 8401593, 5)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		c = d
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	t = Fn2585(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto c
	}
d:
	m.StepsLeft = a
	return 0
n:
	e = base.B2i32(l2 == 2)
	goto c
o:
	m.StepsLeft = a - 1
	x = Fn4375(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = x
	goto p
}
func Fn713(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, g, c, i, q, j, k, r, s, d, h, e, t int32
	var u, v, w, l, x int32
	m.StepsLeft = a - 1
	f = Fn2535(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	p = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = o
	c = p
	i = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q&4 != 0 {
		goto f
	}
	j = c + 24
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r != 12 {
		d = c
		h = j
		e = k
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	d = s
	h = j
	e = k
c:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4452(m, l0, e, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if w == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = x + 1
a:
	g = g - 1
	c = h
	i = e
	goto d
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
f:
	d = c
	h = c + 16
	e = i
	goto c
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, d, i, j, k, l, n int32
	var o, p int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	switch d - c {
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
	l = Fn4619(m, k)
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
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, k, l, n, o, p, q, r, s, t int32
	var h, d, i, e, j int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = f - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = base.I64_extend_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, p+72, int32(0), int32(104))
	i = 7
	m.StepsLeft = b - 1
	e = Fn450(m, h, d, d)
	a = m.M
	b = m.StepsLeft
	if 4 < e {
		goto b
	}
	j = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = base.I64_extend_i32_s(l2)*i + base.I64_extend_i32_s(l3) - j - 7
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn486(m, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn702(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	j = e - i
	goto c
}
func Fn752(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, k, l, n, o, p, d, q int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	j = Fn2838(m, g, e, 8466372, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn753(m, l, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn770(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, i, j, k, e, l, n, o, f, g, p, q, r, s int32
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	l = Fn2838(m, i, e, 8526769, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	g = f - 24
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn768(m, g, l1)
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
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn702(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn776(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, e, o, f, g, p, h, i, j, k, q, r, s int32
	var t, u, v, w int32
	_ = t
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	h = 6
	i = 9
	j = g
	k = 1
d:
	m.StepsLeft = a - 1
	Fn2807(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	s = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	t = Fn2846(m, l1, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v - 16
	m.StepsLeft = a - 1
	Fn777(m, c+12, r)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, c, n, o, p, q, r, s, t, e, f, u, v, g int32
	var h, w, x, y, z, i, j, A int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d - 32
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d-28)))
	m.StepsLeft = b - 1
	r = Fn2846(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn487(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, v, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn702(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	w = Fn4619(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = j
	goto g
}
func Fn791(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, n, o, p, q, r, d, f, s, t, g, h, u int32
	var v, w, x, i, j, y int32
	_ = p
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e - 20
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-28)))
	m.StepsLeft = b - 1
	p = Fn2846(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r - 8
	m.StepsLeft = b - 1
	f = Fn487(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, t, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
d:
	m.StepsLeft = b - 1
	u = Fn4619(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x
	goto e
}
func Fn796(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, o, p, c, D, h, E, i, F, q, j, G, k, d, r int32
	var s, t, u, l, v, w, x, n, y, z, H, f, e, g, I, A int32
	var J int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[82]))
	if o != 0 {
		goto d
	}
	p = 9004296
e:
	c = *(*int32)(unsafe.Add(b, uint32(p)))
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D == 0 {
		goto f
	}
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
	q = 3
	j = c + q
	if j&q == 0 {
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
a:
	r = d - 5
	s = d - 4
g:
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
		goto g
	}
	x = u
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		x = z
		n = n + y
		goto h
	}
	f = z
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(e+A))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
d:
	p = o
	goto e
f:
	e = 0
	goto i
k:
	base.MemoryCopy(m, A, c, e)
	goto l
}
func Fn799(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, o, C, c, D, h, E, i, F, p, j, G, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, H, f, e, g, I, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn670(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if o != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(o)))
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D == 0 {
		goto g
	}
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
	p = 3
	j = c + p
	if j&p == 0 {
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
a:
	q = d - 5
	r = d - 4
h:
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
		goto h
	}
	w = t
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		w = y
		n = n + x
		goto i
	}
	f = y
b:
	e = f - c
j:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(e+z))) = uint8(J)
	goto f
g:
	e = 0
	goto j
k:
	base.MemoryCopy(m, z, c, e)
	goto l
}
func Fn804(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var u, v, w, k, x int32
	_ = s
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto c
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 7 {
		goto d
	}
	g = 6
	h = 9
	i = f
	j = 1
e:
	m.StepsLeft = a - 1
	Fn2807(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	s = Fn2846(m, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	v = Fn805(m, u-32, q)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return
c:
	d = 1
	m.StepsLeft = a - 1
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	k = 0
	m.StepsLeft = a - 1
	Fn4551(m, k, 8409563, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn810(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, d, p, e, f, q, g, h, i, j, r, k, s, l, t int32
	var u, n, v, w int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto c
	}
	g = f
	h = 9
	i = 6
	j = 1
d:
	m.StepsLeft = a - 1
	Fn2807(m, h, j, 0, i, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	k = l0 + 16
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	t = Fn805(m, s-32, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn811(m, k, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn2806(m, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	n = 0
	m.StepsLeft = a - 1
	Fn4551(m, n, 8409563, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, g, p, h, d, q, i, j, r, k, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = l1 + 16
	f = *(*int32)(unsafe.Add(b, _consts[82]))
	if f != 0 {
		goto b
	}
	g = 9004296
c:
	p = m.G0
	h = 16
	d = p - h
	m.G0 = d
	m.StepsLeft = a - 1
	q = Fn474(m, d+12, e, g)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + h
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	i = *(*int32)(unsafe.Add(b, _consts[68]))
	if i != 0 {
		goto d
	}
	j = 8533576
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8512256, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	n = -1
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
a:
	k = 0
	if l1 != 0 {
		goto h
	}
	l = k
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l
	n = k
	goto g
b:
	g = f
	goto c
d:
	j = i
	goto e
f:
	m.StepsLeft = a
	return 0
h:
	l = l1 + 16
	goto i
}
func Fn820(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, d, c, f, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = l, p
	g = m.G0
	e = 16
	d = g - e
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = c - 24
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	i = *(*int32)(unsafe.Add(b, uint32(c-e)))
	m.StepsLeft = a - 1
	Fn821(m, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(k) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn2533(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(c-28)))
	m.StepsLeft = a - 1
	Fn808(m, r, s, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = v + 1
	m.StepsLeft = a - 1
	Fn816(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.G0 = d + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn78(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn855(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, f, k, v, l, w, n, i, x, o, y, z, p, q, r, s int32
	var A, t, B, e, j, C int32
	var d, D, g, h, E, F, G, H, c float64
	u = m.G0
	f = u - 16
	m.G0 = f
	k = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != k {
		goto d
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 5 {
		t = i
		goto b
	}
	o = 1
	m.StepsLeft = a - 1
	y = Fn2825(m, i, f+8, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto e
	}
	p = o
	q = 9
	r = i
	s = 20
f:
	m.StepsLeft = a - 1
	Fn2807(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return
b:
	d = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	B = m.G0
	e = B - 16
	m.G0 = e
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(j) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(j) {
		goto i
	}
	m.StepsLeft = a - 1
	C = Fn6061(m, d, e)
	b = m.M
	a = m.StepsLeft
	g = *(*float64)(unsafe.Add(b, uint32(e)+8))
	h = *(*float64)(unsafe.Add(b, uint32(e)))
	switch C&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	m.StepsLeft = a - 1
	E = Fn6062(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = E
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	t = f + 8
	goto b
d:
	l = 1
	m.StepsLeft = a - 1
	Fn2806(m, l, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto f
	}
c:
	m.StepsLeft = a
	return
h:
	if uint32(j) < 1045430272 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn6062(m, d, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	c = D
	goto a
i:
	c = base.F64_sub(d, d)
	goto a
l:
	m.StepsLeft = a - 1
	H = Fn6060(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(H)
	goto a
k:
	m.StepsLeft = a - 1
	G = Fn6062(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(G)
	goto a
j:
	m.StepsLeft = a - 1
	F = Fn6060(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = F
	goto a
}
func Fn856(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, f, k, v, l, w, n, i, x, o, y, z, p, q, r, s int32
	var A, t, B, d, j, C int32
	var e, D, g, h, E, F, G, H, c float64
	u = m.G0
	f = u - 16
	m.G0 = f
	k = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != k {
		goto d
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 5 {
		t = i
		goto b
	}
	o = 1
	m.StepsLeft = a - 1
	y = Fn2825(m, i, f+8, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto e
	}
	p = o
	q = 9
	r = i
	s = 20
f:
	m.StepsLeft = a - 1
	Fn2807(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return
b:
	e = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	B = m.G0
	d = B - 16
	m.G0 = d
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(j) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(j) {
		c = base.F64_sub(e, e)
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn6061(m, e, d)
	b = m.M
	a = m.StepsLeft
	g = *(*float64)(unsafe.Add(b, uint32(d)+8))
	h = *(*float64)(unsafe.Add(b, uint32(d)))
	switch C&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	m.StepsLeft = a - 1
	E = Fn6060(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = E
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	t = f + 8
	goto b
d:
	l = 1
	m.StepsLeft = a - 1
	Fn2806(m, l, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto f
	}
c:
	m.StepsLeft = a
	return
h:
	if uint32(j) < 1044816030 {
		c = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn6060(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	c = D
	goto a
k:
	m.StepsLeft = a - 1
	H = Fn6062(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = H
	goto a
j:
	m.StepsLeft = a - 1
	G = Fn6060(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(G)
	goto a
i:
	m.StepsLeft = a - 1
	F = Fn6062(m, h, g, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(F)
	goto a
}
func Fn859(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f := m.M
	var E, h, o, F, p, G, q, l, H, r, I, J, s, t, u, v int32
	var K, w, i int32
	var e, x, d, y, b, z, A, B, a, n, j, C, D, g float64
	var k int64
	E = m.G0
	h = E - 16
	m.G0 = h
	o = 1
	F = *(*int32)(unsafe.Add(f, uint32(l0)+28))
	if F != o {
		goto d
	}
	l = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+56)))
	if H == 5 {
		w = l
		goto b
	}
	r = 1
	m.StepsLeft = c - 1
	I = Fn2825(m, l, h+8, r)
	f = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto e
	}
	s = r
	t = 9
	u = l
	v = 20
f:
	m.StepsLeft = c - 1
	Fn2807(m, t, s, 0, v, u)
	f = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
g:
	m.G0 = h + 16
	m.StepsLeft = c
	return
b:
	e = *(*float64)(unsafe.Add(f, uint32(w)))
	*(*int32)(unsafe.Add(f, uint32(l1)+8)) = 5
	k = base.I64_reinterpret_f64(e)
	i = base.I32_wrap_i64(int64(uint64(k)>>32)) & 2147483647
	if 1072693248 <= uint32(i) {
		goto h
	}
	if uint32(i) <= 1071644671 {
		goto i
	}
	if k < 0 {
		goto j
	}
	B = float64(1)
	a = base.F64_mul(base.F64_sub(B, e), float64(0.5))
	n = base.F64_sqrt(a)
	j = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	C = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), B)), n), base.F64_div(base.F64_sub(a, base.F64_mul(j, j)), base.F64_add(n, j))), j)
	D = base.F64_add(C, C)
k:
	g = D
a:
	*(*float64)(unsafe.Add(f, uint32(l1))) = g
	goto g
e:
	w = h + 8
	goto b
d:
	p = 1
	m.StepsLeft = c - 1
	Fn2806(m, p, p)
	f = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		q = 0
		s = q
		t = o
		u = 0
		v = q
		goto f
	}
c:
	m.StepsLeft = c
	return
h:
	if base.I32_wrap_i64(k)|(i-1072693248) != 0 {
		g = base.F64_div(float64(0), base.F64_sub(e, e))
		goto a
	}
	if 0 <= k {
		goto l
	}
	x = float64(3.141592653589793)
m:
	g = x
	goto a
l:
	x = float64(0)
	goto m
i:
	if uint32(i) < 1012924417 {
		D = float64(1.5707963267948966)
		goto k
	}
	d = base.F64_mul(e, e)
	g = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), e), float64(1.5707963267948966))
	goto a
j:
	y = float64(1)
	b = base.F64_mul(base.F64_add(e, y), float64(0.5))
	z = base.F64_sqrt(b)
	A = base.F64_sub(float64(1.5707963267948966), base.F64_add(z, base.F64_add(base.F64_mul(z, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), y))), float64(-6.123233995736766e-17))))
	g = base.F64_add(A, A)
	goto a
}
func Fn860(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var D, i, o, E, p, F, q, j, G, r, H, I, s, t, u, v int32
	var J, w, g, h, x int32
	var e, f, b, k, c, y, z, K, L, A, B, l, n float64
	var C int64
	D = m.G0
	i = D - 16
	m.G0 = i
	o = 1
	E = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if E != o {
		goto f
	}
	j = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+56)))
	if G == 5 {
		w = j
		goto b
	}
	r = 1
	m.StepsLeft = a - 1
	H = Fn2825(m, j, i+8, r)
	d = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto g
	}
	s = r
	t = 9
	u = j
	v = 20
h:
	m.StepsLeft = a - 1
	Fn2807(m, t, s, 0, v, u)
	d = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
i:
	m.G0 = i + 16
	m.StepsLeft = a
	return
b:
	e = *(*float64)(unsafe.Add(d, uint32(w)))
	*(*int32)(unsafe.Add(d, uint32(l1)+8)) = 5
	C = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(g) {
		goto j
	}
	if uint32(g) <= 1071382527 {
		goto k
	}
	f = base.F64_abs(e)
	if uint32(g) <= 1072889855 {
		goto l
	}
	if uint32(g) <= 1073971199 {
		goto m
	}
	b = base.F64_div(float64(-1), f)
	h = 3
a:
	k = base.F64_mul(b, b)
	c = base.F64_mul(k, k)
	y = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	z = base.F64_mul(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto n
	}
	x = h << 3
	K = *(*float64)(unsafe.Add(d, uint32(x)+uint32(_consts[84])))
	L = *(*float64)(unsafe.Add(d, uint32(x)+uint32(_consts[85])))
	A = base.F64_sub(K, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(y, z)), L), b))
	if C < 0 {
		goto o
	}
	B = A
p:
	l = B
d:
	n = l
e:
	*(*float64)(unsafe.Add(d, uint32(l1))) = n
	goto i
g:
	w = i + 8
	goto b
f:
	p = 1
	m.StepsLeft = a - 1
	Fn2806(m, p, p)
	d = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		q = 0
		s = q
		t = o
		u = 0
		v = q
		goto h
	}
c:
	m.StepsLeft = a
	return
j:
	if base.F64_ne(e, e) != 0 {
		l = e
		goto d
	}
	n = base.F64_copysign(float64(1.5707963267948966), e)
	goto e
k:
	if 1044381696 <= uint32(g) {
		b = e
		h = -1
		goto a
	}
	l = e
	goto d
l:
	if !(uint32(g) <= 1072037887) {
		b = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		h = 1
		goto a
	}
	b = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	h = 0
	goto a
m:
	b = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	h = 2
	goto a
n:
	n = base.F64_sub(b, base.F64_mul(b, base.F64_add(y, z)))
	goto e
o:
	B = base.F64_neg(A)
	goto p
}
func Fn870(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, f, r, g, d, s, h, t, u, i, j, k, l int32
	var v, n, o int32
	var w float64
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 5 {
		n = d
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn2825(m, d, c+8, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto d
	}
	i = h
	j = 9
	k = d
	l = 20
e:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	w = *(*float64)(unsafe.Add(b, uint32(n)))
	if base.F64_eq(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	o = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	goto f
d:
	n = c + 8
	goto a
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	o = 3
	goto h
}
func Fn871(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, e, r, f, s, g, d, t, h, u, v, i, j, k, l int32
	var w, n, o int32
	var p float64
	q = m.G0
	c = q - 16
	m.G0 = c
	e = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != e {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 5 {
		n = d
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	u = Fn2825(m, d, c+8, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	i = h
	j = 9
	k = d
	l = 20
e:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	p = *(*float64)(unsafe.Add(b, uint32(n)))
	if base.F64_ne(p, p) != 0 {
		goto g
	}
	o = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	goto f
d:
	n = c + 8
	goto a
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	o = 3
	goto h
}
func Fn873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, q, N, r, O, s, i, P, t, Q, R, u, v, w, x int32
	var S, y, d, z, A int32
	var h, T, U, V, B, C, D, W, X, e, j, Y, Z, aa, ab, ac float64
	var k, E, l, F, f, G, H, I, J, K, c float64
	var n, o, ad, p int64
	L = m.G0
	g = L - 16
	m.G0 = g
	q = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != q {
		goto e
	}
	i = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 5 {
		y = i
		goto b
	}
	t = 1
	m.StepsLeft = b - 1
	Q = Fn2825(m, i, g+8, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto f
	}
	u = t
	v = 9
	w = i
	x = 20
g:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, x, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
h:
	m.G0 = g + 16
	m.StepsLeft = b
	return
b:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	n = base.I64_reinterpret_f64(h)
	d = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if uint32(d-969) < 63 {
		goto i
	}
	if uint32(d) < 969 {
		goto j
	}
	if uint32(d) < 1033 {
		z = 0
		goto d
	}
	if n == -4503599627370496 {
		goto k
	}
	if d == 2047 {
		goto l
	}
	if n < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	U = Fn6067(m, 0)
	a = m.M
	b = m.StepsLeft
	c = U
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	goto h
f:
	y = g + 8
	goto b
e:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		s = 0
		u = s
		v = q
		w = 0
		x = s
		goto g
	}
c:
	m.StepsLeft = b
	return
d:
	V = *(*float64)(unsafe.Add(a, _consts[86]))
	B = *(*float64)(unsafe.Add(a, _consts[87]))
	C = base.F64_add(base.F64_mul(h, V), B)
	D = base.F64_sub(C, B)
	W = *(*float64)(unsafe.Add(a, _consts[88]))
	X = *(*float64)(unsafe.Add(a, _consts[89]))
	e = base.F64_add(base.F64_mul(D, W), base.F64_add(base.F64_mul(D, X), h))
	j = base.F64_mul(e, e)
	Y = *(*float64)(unsafe.Add(a, _consts[90]))
	Z = *(*float64)(unsafe.Add(a, _consts[91]))
	aa = *(*float64)(unsafe.Add(a, _consts[92]))
	ab = *(*float64)(unsafe.Add(a, _consts[93]))
	o = base.I64_reinterpret_f64(C)
	A = base.I32_wrap_i64(o) << 4 & 2032
	ac = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	k = base.F64_add(base.F64_mul(base.F64_mul(j, j), base.F64_add(base.F64_mul(e, Y), Z)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(e, aa), ab)), base.F64_add(ac, e)))
	ad = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	p = ad + o<<45
	if z == 0 {
		goto n
	}
	K = base.F64_reinterpret_i64(p)
	c = base.F64_add(base.F64_mul(K, k), K)
	goto a
i:
	z = d
	goto d
j:
	c = float64(1)
	goto a
k:
	c = float64(0)
	goto a
l:
	c = base.F64_add(h, float64(1))
	goto a
m:
	m.StepsLeft = b - 1
	T = Fn6066(m, 0)
	a = m.M
	b = m.StepsLeft
	c = T
	goto a
n:
	if o&2147483648 == 0 {
		goto o
	}
	l = base.F64_reinterpret_i64(p + 4602678819172646912)
	F = base.F64_mul(l, k)
	f = base.F64_add(F, l)
	if base.F64_lt(f, float64(1)) != 0 {
		goto p
	}
	I = f
q:
	J = base.F64_mul(I, float64(2.2250738585072014e-308))
r:
	c = J
	goto a
o:
	E = base.F64_reinterpret_i64(p - 4544132024016830464)
	J = base.F64_mul(base.F64_add(base.F64_mul(E, k), E), float64(5.486124068793689e+303))
	goto r
p:
	G = float64(1)
	H = base.F64_add(f, G)
	I = base.F64_add(base.F64_add(H, base.F64_add(base.F64_add(F, base.F64_sub(l, f)), base.F64_add(f, base.F64_sub(G, H)))), float64(-1))
	goto q
}
func Fn874(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g := m.M
	var Q, i, t, R, u, S, v, n, T, w, U, V, x, y, z, A int32
	var W, B, j, C, o, d int32
	var b, D, k, l, E, a, p, F, e, G, H, I, h, J, K, q float64
	var L, N, O, P, r, f float64
	var s int64
	Q = m.G0
	i = Q - 16
	m.G0 = i
	t = 1
	R = *(*int32)(unsafe.Add(g, uint32(l0)+28))
	if R != t {
		goto g
	}
	n = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+56)))
	if T == 5 {
		B = n
		goto b
	}
	w = 1
	m.StepsLeft = c - 1
	U = Fn2825(m, n, i+8, w)
	g = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		goto h
	}
	x = w
	y = 9
	z = n
	A = 20
i:
	m.StepsLeft = c - 1
	Fn2807(m, y, x, 0, A, z)
	g = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
j:
	m.G0 = i + 16
	m.StepsLeft = c
	return
b:
	b = *(*float64)(unsafe.Add(g, uint32(B)))
	*(*int32)(unsafe.Add(g, uint32(l1)+8)) = 5
	s = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(s)>>32)) & 2147483647
	if 1078159482 <= uint32(j) {
		goto k
	}
	if uint32(j) < 1071001155 {
		goto l
	}
	if 1072734897 < uint32(j) {
		goto d
	}
	if 0 <= s {
		goto m
	}
	o = -1
	k = float64(-1.9082149292705877e-10)
	l = base.F64_add(b, float64(0.6931471803691238))
e:
	E = base.F64_sub(l, k)
	a = E
	d = o
	p = base.F64_sub(base.F64_sub(l, E), k)
n:
	F = base.F64_mul(a, float64(0.5))
	e = base.F64_mul(a, F)
	G = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	H = base.F64_sub(float64(3), base.F64_mul(G, F))
	I = base.F64_mul(e, base.F64_div(base.F64_sub(G, H), base.F64_sub(float64(6), base.F64_mul(a, H))))
	if d == 0 {
		goto o
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(I, p)), p), e)
	switch d + 1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	K = base.F64_reinterpret_i64(base.I64_extend_i32_u(d+1023) << 52)
	if 57 <= uint32(d) {
		goto r
	}
	N = float64(1)
	O = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-d) << 52)
	if uint32(d) <= 19 {
		goto s
	}
	P = base.F64_add(base.F64_sub(a, base.F64_add(h, O)), N)
t:
	r = base.F64_mul(P, K)
f:
	f = r
a:
	*(*float64)(unsafe.Add(g, uint32(l1))) = f
	goto j
h:
	B = i + 8
	goto b
g:
	u = 1
	m.StepsLeft = c - 1
	Fn2806(m, u, u)
	g = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		v = 0
		x = v
		y = t
		z = 0
		A = v
		goto i
	}
c:
	m.StepsLeft = c
	return
l:
	if uint32(j) < 1016070144 {
		r = b
		goto f
	}
	a = b
	d = 0
	p = float64(0)
	goto n
d:
	C = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	D = base.F64_convert_i32_s(C)
	o = C
	k = base.F64_mul(D, float64(1.9082149292705877e-10))
	l = base.F64_add(b, base.F64_mul(D, float64(-0.6931471803691238)))
	goto e
k:
	if base.F64_ne(b, b) != 0 {
		r = b
		goto f
	}
	if s < 0 {
		goto u
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto d
	}
	f = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
u:
	f = float64(-1)
	goto a
m:
	o = 1
	k = float64(1.9082149292705877e-10)
	l = base.F64_add(b, float64(-0.6931471803691238))
	goto e
o:
	f = base.F64_sub(a, base.F64_sub(base.F64_mul(a, I), e))
	goto a
q:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto v
	}
	J = base.F64_sub(a, h)
	f = base.F64_add(base.F64_add(J, J), float64(1))
	goto a
p:
	f = base.F64_add(base.F64_mul(base.F64_sub(a, h), float64(0.5)), float64(-0.5))
	goto a
v:
	f = base.F64_mul(base.F64_sub(h, base.F64_add(a, float64(0.5))), float64(-2))
	goto a
r:
	q = base.F64_add(base.F64_sub(a, h), float64(1))
	if d == 1024 {
		goto w
	}
	L = base.F64_mul(q, K)
x:
	f = base.F64_add(L, float64(-1))
	goto a
w:
	L = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto x
s:
	P = base.F64_add(base.F64_sub(N, O), base.F64_sub(a, h))
	goto t
}
func Fn875(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var H, g, o, I, p, J, q, k, K, r, L, N, s, t, u, v int32
	var O, w, h int32
	var b, x, y, i, z, A, B, d, C, D, l, E, n, e, F, j float64
	var f, G int64
	H = m.G0
	g = H - 16
	m.G0 = g
	o = 1
	I = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if I != o {
		goto g
	}
	k = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if K == 5 {
		w = k
		goto b
	}
	r = 1
	m.StepsLeft = a - 1
	L = Fn2825(m, k, g+8, r)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto h
	}
	s = r
	t = 9
	u = k
	v = 20
i:
	m.StepsLeft = a - 1
	Fn2807(m, t, s, 0, v, u)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
j:
	m.G0 = g + 16
	m.StepsLeft = a
	return
b:
	b = *(*float64)(unsafe.Add(c, uint32(w)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	x = float64(0)
	f = base.I64_reinterpret_f64(b)
	if f <= 4601133429810003967 {
		goto k
	}
	if uint64(f) <= 9218868437227405311 {
		goto d
	}
	j = b
a:
	*(*float64)(unsafe.Add(c, uint32(l1))) = j
	goto j
h:
	w = g + 8
	goto b
g:
	p = 1
	m.StepsLeft = a - 1
	Fn2806(m, p, p)
	c = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		q = 0
		s = q
		t = o
		u = 0
		v = q
		goto i
	}
c:
	m.StepsLeft = a
	return
e:
	j = F
	goto a
f:
	l = base.F64_div(d, base.F64_add(d, float64(2)))
	E = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	n = base.F64_mul(l, l)
	e = base.F64_mul(n, n)
	F = base.F64_add(base.F64_mul(C, float64(0.6931471803691238)), base.F64_add(d, base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_add(E, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(n, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), D), E)))
	goto e
d:
	y = float64(1)
	i = base.F64_add(b, y)
	G = base.I64_reinterpret_f64(i)
	h = base.I32_wrap_i64(int64(uint64(G)>>32)) + 614242
	if 1074790399 < uint32(h) {
		goto l
	}
	z = base.F64_sub(b, base.F64_add(i, float64(-1)))
m:
	if uint32(h) <= 1129316351 {
		goto n
	}
	A = float64(0)
o:
	B = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	d = base.F64_add(base.F64_reinterpret_i64(G&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	C = B
	D = base.F64_add(base.F64_mul(B, float64(1.9082149292705877e-10)), A)
	goto f
k:
	if 13830554455654793216 <= uint64(f) {
		goto p
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto q
	}
	if 13822319959671308288 <= uint64(f) {
		goto d
	}
	d = b
	C = x
	D = x
	goto f
p:
	if base.F64_eq(b, float64(-1)) != 0 {
		F = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	j = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
q:
	j = b
	goto a
l:
	z = base.F64_add(base.F64_sub(b, i), y)
	goto m
n:
	A = base.F64_div(z, i)
	goto o
}
func Fn877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var L, g, r, N, s, O, t, i, P, u, Q, R, v, w, x, y int32
	var S, z, A, j, k, B int32
	var b, C, D, e, l, n, E, F, G, o, p, f, H, I, h float64
	var d, J, K, q int64
	L = m.G0
	g = L - 16
	m.G0 = g
	r = 1
	N = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if N != r {
		goto f
	}
	i = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if P == 5 {
		z = i
		goto c
	}
	u = 1
	m.StepsLeft = a - 1
	Q = Fn2825(m, i, g+8, u)
	c = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto g
	}
	v = u
	w = 9
	x = i
	y = 20
h:
	m.StepsLeft = a - 1
	Fn2807(m, w, v, 0, y, x)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
i:
	m.G0 = g + 16
	m.StepsLeft = a
	return
c:
	b = *(*float64)(unsafe.Add(c, uint32(z)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.I64_reinterpret_f64(b)
	if d <= 4503599627370495 {
		goto j
	}
	if 9218868437227405311 < uint64(d) {
		I = b
		goto e
	}
	A = -1023
	J = int64(uint64(d) >> 32)
	if J != 1072693248 {
		goto k
	}
	if base.I32_wrap_i64(d) != 0 {
		q = d
		j = A
		k = 1072693248
		goto a
	}
	h = float64(0)
b:
	*(*float64)(unsafe.Add(c, uint32(l1))) = h
	goto i
g:
	z = g + 8
	goto c
f:
	s = 1
	m.StepsLeft = a - 1
	Fn2806(m, s, s)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		t = 0
		v = t
		w = r
		x = 0
		y = t
		goto h
	}
d:
	m.StepsLeft = a
	return
e:
	h = I
	goto b
a:
	B = k + 614242
	C = base.F64_convert_i32_s(int32(uint32(B)>>20) + j)
	D = base.F64_mul(C, float64(0.30102999566361177))
	e = base.F64_add(base.F64_reinterpret_i64(q&4294967295|base.I64_extend_i32_u(B&1048575+1072079006)<<32), float64(-1))
	l = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e, l)) & -4294967296)
	E = float64(0.4342944818781689)
	F = base.F64_mul(n, E)
	G = base.F64_add(D, F)
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	H = base.F64_add(base.F64_mul(o, base.F64_add(l, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(e, n), l))
	I = base.F64_add(G, base.F64_add(base.F64_add(F, base.F64_sub(D, G)), base.F64_add(base.F64_mul(H, E), base.F64_add(base.F64_mul(C, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(H, n), float64(2.5082946711645275e-11))))))
	goto e
l:
	K = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	q = K
	j = -1077
	k = base.I32_wrap_i64(int64(uint64(K) >> 32))
	goto a
j:
	if base.F64_eq(b, float64(0)) != 0 {
		goto m
	}
	if 0 <= d {
		goto l
	}
	h = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
m:
	h = base.F64_div(float64(-1), base.F64_mul(b, b))
	goto b
k:
	q = d
	j = A
	k = base.I32_wrap_i64(J)
	goto a
}
func Fn878(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, p, f, q, g, d, r, h, s, t, i, j, k, l int32
	var u, n int32
	var v float64
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		n = d
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	s = Fn2825(m, d, c+8, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	i = h
	j = 9
	k = d
	l = 20
e:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	v = *(*float64)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_sqrt(v)
	goto f
d:
	n = c + 8
	goto a
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, l, n, e, o, p, f, q, r int32
	_, _, _ = i, l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 8
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 2504 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1131(m, l0+d, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	q = Fn4465(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = d + 4
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn4465(m, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn4465(m, l1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn921(m *base.Module, l0 int32, l1 int32) {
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
	o = k*h + n&e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d*2549297995355413924 + r*4865540595714422341 + h*i + int64(uint64(n)>>(uint(c)%64)) + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = l&e | o<<(uint(c)%64)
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
func Fn923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, k, l, f, g, n, o, h, p, q, i, r, s int32
	var t, u int64
	_, _ = n, r
	j = m.G0
	c = j - 32
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	d = c + 24
	m.StepsLeft = b - 1
	e = Fn1131(m, d, 8)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	g = c + 8
	m.StepsLeft = b - 1
	n = Fn4465(m, l1, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	h = Fn1131(m, d, 8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if q&64 != 0 {
		goto d
	}
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	r = Fn4465(m, l1, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = 6
	goto c
d:
	i = 6
	goto e
}
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, D, f, E, c, o, F, G, H, p, I, q, J, r, s, i int32
	var K, L, g, N, k, O, t, u, P, v, h, j, l, w, x, y int32
	var z, n, A, B, C, Q, e int32
	var R, S int64
	d = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E != 2 {
		e = d
		goto a
	}
	c = d
	o = f - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 2 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (J|c)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	i = s + q
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == K {
		goto i
	}
j:
	r = i + 12
	goto h
k:
	if g == 0 {
		e = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N != 6 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 16 {
		e = d
		goto a
	}
	t = 1
	u = o + 8
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(P) >> (uint(t) % 32))
	h = 0
	j = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	Q = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(Q)
	h = h + 1
	j = j + 2
	goto l
d:
	goto k
b:
	g = 0
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(G) <= uint32(c) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		g = p
		goto d
	}
	goto b
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if L == 0 {
		g = i
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(h) {
		c = c + t
		o = u
		goto e
	}
	e = d
	goto a
c:
	goto m
}
func Fn933(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, k, l, n, d, e, f, g, h, w, x, y, z, A, p int64
	var q, r, s, t, B, u, o, C, v int64
	var i int32
	c = 0
	j = c
	k = c
	l = c
	n = c
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 4 {
			d = 0
			e = j
			f = k
			g = l
			h = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if d == 64 {
					break
				}
				w = *(*int64)(unsafe.Add(a, uint32(l1+i<<3)))
				if base.B2i32(int64(uint64(w)>>(uint(d)%64))&1 == 0) == 0 {
					x = *(*int64)(unsafe.Add(a, uint32(l0)))
					y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					p = A ^ e
					q = x ^ f
					r = y ^ g
					s = z ^ h
				} else {
					p = e
					q = f
					r = g
					s = h
				}
				t = *(*int64)(unsafe.Add(a, uint32(l0)))
				B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				u = t ^ B
				o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ o
				C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				v = o ^ C
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(v, int64(45))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ o<<17
				*(*int64)(unsafe.Add(a, uint32(l0))) = t ^ v
				d = d + 1
				e = p
				f = q
				g = r
				h = s
				continue
				break
			}
			j = e
			k = f
			l = g
			n = h
			i = i + 1
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = b
	return
}
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, v, i, w, j, k, x, y, l, n, o, p, q int32
	var r, s int32
	var t, u, z, c, d float64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn92(m, f+16, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto c
	}
	k = j
	u = t
d:
	m.StepsLeft = b - 1
	z = Fn92(m, k+16, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = u
	d = z
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	l = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	n = 0
i:
	o = n
j:
	p = e - o
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
l:
	m.StepsLeft = b
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = t
	d = base.F64_convert_i32_s(y)
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		k = h
		u = base.F64_convert_i32_s(g)
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v < g {
		goto m
	}
	i = -1
n:
	o = i
	goto j
m:
	i = 1
	goto n
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto g
h:
	n = l
	goto i
k:
	s = p
	goto l
}
func Fn945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, q, h, r, i, j, s, t, k, l, n int32
	var o, p, u, c, d float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn92(m, e+16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	j = i
	p = o
d:
	m.StepsLeft = a - 1
	u = Fn92(m, j+16, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = p
	d = u
e:
	if base.F64_ne(c, d) != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
c:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = o
	d = base.F64_convert_i32_s(t)
	goto e
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		j = g
		p = base.F64_convert_i32_s(f)
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q < f {
		goto g
	}
	h = -1
h:
	m.StepsLeft = a
	return h
g:
	h = 1
	goto h
a:
	m.StepsLeft = a
	return 0
f:
	if base.F64_lt(c, d) != 0 {
		goto i
	}
	k = 1
j:
	m.StepsLeft = a
	return k
i:
	k = -1
	goto j
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, t, u, f, g, j, v, h, w, k, l, n, x, i, o int32
	var y, c, d, p, z, A, q, B, C, D, E, F, G, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 7 {
		goto e
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[96]))
	if g == f {
		i = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == 1 {
		n = j
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4095(m, g)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 1 {
	case 0:
		n = h
		goto d
	case 1:
		goto f
	default:
		i = f
	}
c:
	o = i
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	Fn5906(m, 0, 8192, 8503122, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(p) < 2 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p - 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = A
i:
	m.StepsLeft = b - 1
	B = Fn4449(m, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = u
	goto j
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = x + 16
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k != 0 {
		goto k
	}
	l = 8456567
l:
	o = l
	goto g
k:
	l = k + 16
	goto l
a:
	m.StepsLeft = b
	return 0
h:
	q = d
	goto i
}
func Fn1000(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, K, q, L, r, s, N, t, u, v, w, O, c, P, x, g int32
	var y, z, Q, A, B, R, C, D, E, k, d, l, S, F, G, h int32
	var n, T, U, H, i, o, V, W, j, I, X, J, f, Y, Z, aa int32
	var e int32
	p = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != p {
		goto d
	}
	s = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((N-7)&255) < 2 {
		goto e
	}
	t = 1
	u = 9
	v = s
	w = 6
f:
	m.StepsLeft = a - 1
	Fn2807(m, u, t, 0, w, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	c = Fn993(m, s, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = c + 32
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn4497(m, c, x)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if y == 12 {
		goto i
	}
	A = g
	B = y
j:
	if B&255 == 0 {
		goto k
	}
	D = A
l:
	E = D
m:
	if E != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
d:
	q = 1
	m.StepsLeft = a - 1
	Fn2806(m, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto f
	}
b:
	m.StepsLeft = a
	return
h:
	E = 0
	goto m
i:
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	A = z
	B = Q
	goto j
k:
	m.StepsLeft = a - 1
	R = Fn4492(m, c, x)
	b = m.M
	a = m.StepsLeft
	C = 0
	if R == C {
		goto g
	}
	D = C
	goto l
n:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if uint32(d) < uint32(k) {
		goto p
	}
	l = d
q:
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = S & 4
	if F != 0 {
		goto r
	}
	H = 1
	i = d
	o = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == l {
		e = H
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+o))))
	if W != 0 {
		j = i
		I = H
		goto c
	}
	i = i + 1
	o = o + 24
	goto s
p:
	l = k
	goto q
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto o
c:
	if uint32(k) <= uint32(j) {
		e = I
		goto a
	}
	if F != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	J = X + j*24
	f = *(*int32)(unsafe.Add(b, uint32(J)+20))
	if f != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(b, uint32(J)+16))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
v:
	e = 4
	goto a
r:
	G = 1
	h = d
	n = d<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == l {
		e = G
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T+n))))
	if U != 0 {
		j = h
		I = G
		goto c
	}
	h = h + 1
	n = n + 16
	goto w
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto v
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if Y&64 == 0 {
		Z = *(*int32)(unsafe.Add(b, uint32(f)))
		*(*int32)(unsafe.Add(b, uint32(f))) = Z + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, e, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if g != 7 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	switch i - 2 {
	case 0:
		goto e
	case 1:
		d = 1
		goto b
	default:
	}
	m.StepsLeft = a - 1
	j = Fn2820(m, l3, c+15, 3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	e = l
g:
	m.StepsLeft = a - 1
	Fn1011(m, l0, l1, l2, e&1, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2808(m, 2, 6, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2808(m, 3, 2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
b:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	e = d
	goto g
e:
	d = 0
	goto b
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, f, d, g, k, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = i + (l3 + 1)
	m.StepsLeft = b - 1
	c = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		base.MemoryCopy(m, f, l1+16, d)
	} else {
	}
	g = f + d
	k = 95
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	h = l3 + 1
	if h != 0 {
		base.MemoryCopy(m, g+1, l2, h)
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, p, D, q, E, r, s, F, t, u, v, w, G, e, k int32
	var c, l, H, x, y, h, n, I, J, z, i, o, K, L, j, A int32
	var N, B, f, O, P, Q, d int32
	C = m.G0
	g = C - 16
	m.G0 = g
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != p {
		goto c
	}
	s = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 7 {
		goto d
	}
	t = 1
	u = 9
	v = s
	w = 6
e:
	m.StepsLeft = b - 1
	Fn2807(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(c) < uint32(k) {
		goto h
	}
	l = c
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = H & 4
	if x != 0 {
		goto j
	}
	z = 1
	i = c
	o = c*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l {
		d = z
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	if L != 0 {
		j = i
		A = z
		goto b
	}
	i = i + 1
	o = o + 24
	goto k
c:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto e
	}
f:
	m.StepsLeft = b
	return
h:
	l = k
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto g
b:
	if uint32(k) <= uint32(j) {
		d = A
		goto a
	}
	if x != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = N + j*24
	f = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
n:
	d = 4
	goto a
j:
	y = 1
	h = c
	n = c<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		d = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if J != 0 {
		j = h
		A = y
		goto b
	}
	h = h + 1
	n = n + 16
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn1040(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, v, N, w, O, x, y, P, z, A, B, C, Q, c, D int32
	var f, R, l, n, E, S, T, o, p, F, U, V, q, r, d, s int32
	var W, G, H, h, t, X, Y, I, i, u, Z, aa, j, J, ab, K int32
	var g, ac, ad, ae, e int32
	L = m.G0
	k = L - 16
	m.G0 = k
	v = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != v {
		goto e
	}
	y = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto f
	}
	z = 1
	A = 9
	B = y
	C = 6
g:
	m.StepsLeft = b - 1
	Fn2807(m, A, z, 0, C, B)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
i:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	D = k + 12
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R&4 != 0 {
		goto j
	}
	o = f
	p = f*24 - 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	F = o - 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V == 0 {
		o = F
		p = p - 24
		goto k
	}
	q = F
c:
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(d) < uint32(r) {
		goto l
	}
	s = d
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = W & 4
	if G != 0 {
		goto n
	}
	I = 1
	i = d
	u = d*24 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		e = I
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+u))))
	if aa != 0 {
		j = i
		J = I
		goto d
	}
	i = i + 1
	u = u + 24
	goto o
e:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		x = 0
		z = x
		A = v
		B = 0
		C = x
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	q = f
	goto c
j:
	l = f
	n = f<<4 - 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	E = l - 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+n))))
	if T == 0 {
		l = E
		n = n - 16
		goto p
	}
	q = E
	goto c
l:
	s = r
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto i
d:
	if uint32(r) <= uint32(j) {
		e = J
		goto a
	}
	if G != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = ab + j*24
	g = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if g != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
s:
	e = 4
	goto a
n:
	H = 1
	h = d
	t = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == s {
		e = H
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+t))))
	if Y != 0 {
		j = h
		J = H
		goto d
	}
	h = h + 1
	t = t + 16
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn1114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, l, d, n, o, p, q, f, r int32
	var g, s, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-12)))
	l = *(*int32)(unsafe.Add(b, uint32(e-16)))
	d = 0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[46]))
	if p != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	h = s<<(uint(base.I64_extend_i32_u(d<<3))%64) | g
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = q + d
	if uint32(f) < 8 {
		d = f
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(h)>>11)), float64(1.1102230246251565e-16))
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p int32
	var q, r int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	i = *(*int32)(unsafe.Add(a, uint32(d-16)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 <= uint32(n) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	r = int64(uint64(q) >> 1)
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(r)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn2776(m, o, 8403165, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, f, d, g, h, j, k, l int32
	m.StepsLeft = a - 1
	c = Fn4613(m, l1, 2, 24)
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
			j = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[98]))))
			*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(h)>>4))+uint32(_consts[98]))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
			e = e + g
			f = f - g
			d = d + 2
			continue
		}
		break
		break
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(l)
	m.StepsLeft = a
	return c
}
func Fn1136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, d int32
	var s int64
	_, _, _ = f, i, o
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn1130(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[99]))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn1130(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, 11165652)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(c)))
	d = l0 + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(l1), base.F64_convert_i32_s(l0)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(s)>>1)), float64(4.656612873077393e-10))))
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn1130(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 11165652, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto c
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, l, f, n, g, o int32
	var d int64
	if l2 < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l2 - 1
	d = base.I64_extend_i32_u(l2) - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[46]))
	if l != 0 {
		goto a
	}
	if base.I64_extend_i32_s(e) != d {
		goto d
	}
e:
	c = c - 1
	d = d - 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	f = l1 + c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = e + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(o)
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(n)
	goto e
}
func Fn1267(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, b, j, k, l, n, f, g, h int32
	var d int64
	i = *(*int32)(unsafe.Add(a, _consts[102]))
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	b = Fn4601(m, 4108)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if l != 0 {
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	f = b
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[103])) = g
	h = f
d:
	m.StepsLeft = c
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	f = n
	g = e + 1
	goto e
a:
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	if e != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = c
	return 0
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn1275(m, l0, l1, l2, l3)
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
				if g < n {
					*(*int32)(unsafe.Add(b, uint32(f))) = 0
					f = f + 4
					g = g + 1
					continue
				}
				break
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
func Fn1277(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var g, k, a, b, e, h, l, i, j, n, o, f, p int32
	g = 0
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = k + 28
	b = l1
	e = l1<<2 + 8
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = 0
	if base.B2i32(a == h)|base.B2i32(b < 1018) != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(a)))
	if l == 1018 {
		goto d
	}
	i = 1
e:
	j = 0
	if base.B2i32(i == j)|base.B2i32(b < j) != 0 {
		f = g
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(a)))
	if n <= b {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(d, uint32(a+e)))
	f = o
a:
	m.StepsLeft = c
	return f
d:
	p = *(*int32)(unsafe.Add(d, uint32(a)+4))
	a = p
	b = b - 1018
	e = e - 4072
	goto b
c:
	i = base.B2i32(a != h)
	goto e
}
func Fn1284(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	h = 11
d:
	d = 0
	m.StepsLeft = a - 1
	Fn2807(m, h, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	i = 0
	if i < c {
		goto f
	}
	j = i
g:
	e = j
	f = l0 + 48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1282(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn2806(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		h = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, d, f, k, h, e, l, n, o, i, p, q, r int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g << 3
	f = g
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if !(uint32(f) < uint32(k)) {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h+d+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(d+i)))
	m.StepsLeft = b - 1
	q = Fn4452(m, l2, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = d + 8
	f = f + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	i = h
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn1320(m *base.Module, l0 int32) {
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
	if j == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
f:
	m.StepsLeft = a - 1
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	if q == -1 {
		goto b
	}
c:
	e = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
g:
	if l5&2 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + e
	m.StepsLeft = c
	return 2
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	f = g
a:
	if f == 0 {
		goto k
	}
	l = f
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != n {
		goto n
	}
o:
	e = e + t
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	f = i
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto m
	}
	l = k
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		goto p
	}
	p = l3
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	goto o
p:
	p = o
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	w = Fn2397(m, l0, u+v, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
	m.StepsLeft = c
	return 0
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, r, s, l, t, n, u, o, d, e, f, g, h, v int32
	var w, p, q, x, i int32
	j = 0
	k = 16
	m.StepsLeft = a - 1
	c = Fn1365(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		i = j
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(s) <= 12 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != u {
		p = -1
		goto c
	}
	o = 16
	d = c + o
	e = l1 + o
	f = 0
	g = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		p = f
		goto c
	}
	h = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	d = d + h
	e = e + h
	f = f | (v ^ w)
	g = g - h
	goto f
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		i = j
		goto b
	}
	if l&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto d
	}
	if q&128 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = base.B2i32(p == 0)
	goto b
c:
	goto h
i:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, f, o, O, P, Q, R, j, S, T, p, q, y, d, c int32
	var h, z, U, V, W, X, Y, Z, aa, ab, e, A, g, ac, B, r int32
	var ad, C, s, ae, D, t, af, E, u, ag, F, v, ah, G, H, ai int32
	var w, I, aj, J, K, k, ak, x, al, am, i, an, ao, ap, aq, l int32
	var ar, L int32
	_ = S
	n = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	o = 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 60 {
		j = n
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if P != 36 {
		j = n
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Q != 50 {
		j = n
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	j = base.B2i32(R == 121)
b:
	if j != 0 {
		goto l
	}
	L = 1
m:
	m.G0 = f + 16
	m.StepsLeft = b
	return L
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	m.StepsLeft = b - 1
	S = Fn6115(m, l0+16, 8564949, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if l1 == 0 {
		l = o
		goto a
	}
	p = 8398918
	q = 4
	y = 0
	d = 5381
	c = y
	h = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = q + h
	if 8 <= uint32(z) {
		goto o
	}
	g = p - h
	switch z - 1 {
	case 0:
		goto p
	case 1:
		F = d
		v = g
		goto e
	case 2:
		goto q
	case 3:
		D = d
		t = g
		goto f
	case 4:
		goto r
	case 5:
		B = d
		r = g
		goto g
	case 6:
		goto s
	default:
		w = d
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = I + (aj|w)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto v
	}
	k = K + I
	ak = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ak != w|-2147483648 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if al != q {
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn6131(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		i = k
		goto h
	}
c:
	J = k + 12
	goto u
d:
	m.StepsLeft = b
	return 0
a:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = base.B2i32(ar != l)
	goto m
w:
	if i == 0 {
		l = o
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if an == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	ap = Fn4350(m, i, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	l = ap
	goto a
o:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	e = 33
	A = 8
	d = U + (V+(W+(X+(Y+(Z+(aa+(ab+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + A
	h = h - A
	goto n
i:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	w = ai + G*33
	goto t
e:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	G = ah + F*33
	H = v + 1
	goto i
j:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	F = ag + E*33
	v = u + 1
	goto e
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	E = af + D*33
	u = t + 1
	goto j
k:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	D = ae + C*33
	t = s + 1
	goto f
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = ad + B*33
	s = r + 1
	goto k
s:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	B = ac + d*33
	r = p - h + 1
	goto g
p:
	G = d
	H = g
	goto i
q:
	E = d
	u = g
	goto j
r:
	C = d
	s = g
	goto k
h:
	goto w
v:
	i = 0
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	l = ao
	goto a
}
func Fn1422(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, u, e, v, w, l, x, f, g, n, y, h, z, o int32
	var p, q, A, i, r, B, s, C, j, D, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if u != 9 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if w != x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+76)))
	if C&64 != 0 {
		d = s
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8505931, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8505931, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[96]))
	if g == f {
		i = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4095(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto d
	case 1:
		goto g
	default:
		i = f
	}
c:
	r = i
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4553(m, 8505220, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto i
	}
	p = 8456567
j:
	r = p
	goto h
i:
	p = o + 16
	goto j
}
func Fn1428(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, F, k, q, G, H, r, l, I, h, J, i, K, s int32
	var j, L, n, d, t, u, v, w, o, x, y, z, p, A, B, N int32
	var f, e, g, O, C, P int32
	D = m.G0
	c = D - 4096
	m.G0 = c
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, _consts[115]))
	if c == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	G = Fn6144(m, k)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(G+1) {
		goto g
	}
	m.StepsLeft = a - 1
	H = Fn6138(m, c, k)
	b = m.M
	a = m.StepsLeft
	r = H
h:
	l = r
c:
	if l != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
d:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto d
	}
j:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	q = Fn6140(m, k)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		r = q
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[116])) = 48
	l = 0
	goto c
g:
	*(*int32)(unsafe.Add(b, _consts[116])) = 68
	l = 0
	goto c
i:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I == 0 {
		goto k
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	t = d - 5
	u = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(b, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto l
	}
	z = w
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if N != 0 {
		z = B
		p = p + A
		goto m
	}
	f = B
b:
	e = f - c
n:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	C = g + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(e+C))) = uint8(P)
	goto d
k:
	e = 0
	goto n
o:
	base.MemoryCopy(m, C, c, e)
	goto p
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, e, j, k, l, n, o, f, p, q int32
	var r, s int64
	_ = k
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(e)
	r = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn4113(m, j, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn1476(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, k, c, j, l, f, g, n, d, o, p, q, e, h int32
	i = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	j = l1 + 2
	base.MemoryFill(m, j, i, int32(108))
	l = 3
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == i {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n != 0 {
		goto c
	}
	d = 108
d:
	if uint32(g) <= uint32(d) {
		e = g
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn5906(m, 0, 8, 8502810, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = p
	h = q
a:
	if e != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 0
	h = f
	goto a
c:
	d = 107
	goto d
e:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, j, h, e)
	goto g
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n, o, p, q, r, s int32
	var t, u, v int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, s, l3, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[119])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn2928(m, n+16, q+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, k, l, c, n, g, h, i, o, j int32
	var p int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	j = 1
c:
	m.StepsLeft = b
	return j
a:
	d = 0
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 9206484
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, 16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		d = c
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	g = 0
	if d == g {
		j = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	goto h
}
func Fn1523(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, k, l, n, o, p, q, f int32
	var r int64
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	h = 9206484
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8558068
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8558067
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = 0
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	n = Fn1513(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, 9206484, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, f, l, n, g, o, d, p, j, k, e int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		e = c
		goto a
	}
	if h != i {
		goto b
	}
c:
	e = 1
a:
	m.StepsLeft = a
	return e
b:
	f = i - h
	if f < 0 {
		e = c
		goto a
	}
	l = 9206484
	n = *(*int32)(unsafe.Add(b, _consts[120]))
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if g == 0 {
		e = c
		goto a
	}
	d = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != d {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	*(*int32)(unsafe.Add(b, uint32(l1))) = f + g
	goto c
d:
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(p+d))))
	if uint32((j-65)&255) < 26 {
		goto g
	}
	k = j
h:
	*(*uint8)(unsafe.Add(b, uint32(g+d))) = uint8(k)
	d = d + 1
	goto e
g:
	k = j | 32
	goto h
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c, o, p, q, b int32
	switch l1 - 1 {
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
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 4
	o = l + n<<(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = p + q<<(uint(c)%32)
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = j + k<<4
	goto a
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = g + h<<4
	goto a
b:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = e
	goto a
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		d = b
	}
d:
	m.StepsLeft = a
	return d
e:
	d = 0
	goto d
b:
	m.StepsLeft = a
	return l2
c:
	m.StepsLeft = a - 1
	c = Fn1565(m, l0, b, l2)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn1559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, u, v, w, x, y, z, A, B, l, g, c, n, d, r int32
	var C, h, s, f, i, D, j, E, t, k, F, G, e, H, I, J int32
	var K, L, o int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l1
	x = 9206484
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x, 4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		o = p
		goto c
	}
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	r = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if base.B2i32(g == r)|base.B2i32(n == r)|base.B2i32(uint32(d) <= uint32(n)) != 0 {
		e = c
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(s)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn1542(m, f, n, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == s)|base.B2i32(uint32(d) <= uint32(i)) != 0 {
		e = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn1542(m, f, i+1, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(d) <= uint32(j)) != 0 {
		e = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 46 {
		e = c
		goto a
	}
	t = 1
	m.StepsLeft = b - 1
	Fn1539(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn1542(m, f, j+t, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(d) <= uint32(k)) != 0 {
		e = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn1542(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = h + 16
	if e == 0 {
		o = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 9206484, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 0
	o = c
c:
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return 0
}
func Fn1560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, u, v, w, x, y, z, A, B, l, g, c, n, d, r int32
	var C, h, s, f, i, D, j, E, t, k, F, G, e, H, I, J int32
	var K, L, o int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = l1
	x = 9206484
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x, 4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		o = p
		goto c
	}
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	r = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if base.B2i32(g == r)|base.B2i32(n == r)|base.B2i32(uint32(d) <= uint32(n)) != 0 {
		e = c
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(s)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn1542(m, f, n, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == s)|base.B2i32(uint32(d) <= uint32(i)) != 0 {
		e = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn1542(m, f, i+1, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(d) <= uint32(j)) != 0 {
		e = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 46 {
		e = c
		goto a
	}
	t = 1
	m.StepsLeft = b - 1
	Fn1539(m, f, g+t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn1542(m, f, j+t, d)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(d) <= uint32(k)) != 0 {
		e = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F != 46 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn1542(m, f, k+1, d)
	a = m.M
	b = m.StepsLeft
	if G != d {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1539(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	e = 0
a:
	m.G0 = h + 16
	if e == 0 {
		o = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, 9206484, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 0
	o = c
c:
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return 0
}
func Fn1578(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn1526(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9206484, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
b:
	if 64 <= uint32(l1) {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, 9206484, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != k {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	l = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 9206484, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, k, e, i, c, d, l, j, n, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(n)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, j, e, c)
	goto d
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, h, i, o, p, q, c, f, d, e, r, s, j int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = h + 16
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	p = Fn1572(m, l0, i, i+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
d:
	f = 11247104
	switch c {
	case 0:
		j = c
		goto e
	case 1:
		goto f
	default:
	}
	switch c - 14 {
	case 0:
		goto g
	case 1:
		d = f
		e = 8401416
		goto a
	default:
	}
	d = 11247100
	e = 8398762
a:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn2776(m, r, e, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = -1
e:
	m.StepsLeft = a
	return j
c:
	g = 0
	m.StepsLeft = a - 1
	l = Fn1572(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto d
	}
b:
	m.StepsLeft = a
	return 0
f:
	d = f
	e = 8506771
	goto a
g:
	d = f
	e = 8448969
	goto a
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, k, e, i, c, d, l, j, n, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(n)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, j, e, c)
	goto d
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, k, e, i, c, d, l, j, n, f int32
	g = 1
	m.StepsLeft = b - 1
	h = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(n)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, j, e, c)
	goto d
}
func Fn1636(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65510 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 40891 {
		goto c
	}
	if uint32(l0) < 57344 {
		a = 65535
		goto a
	}
	if l0 == 65510 {
		a = 65535
		goto a
	}
	b = 11083792
	c = -114688
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-164) < 942 {
		goto d
	}
	if uint32(l0) <= 7742 {
		a = 65535
		goto a
	}
	b = 11017488
	c = -15486
	goto b
d:
	b = 11015600
	c = -328
	goto b
}
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if uint32(l3) <= uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= 65535 {
		goto d
	}
	if uint32(g) < uint32(h+4) {
		goto a
	}
	e = int32(uint32(d-65536)>>10) | 55296
	if l1 != 0 {
		goto e
	}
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
f:
	c = d&1023 | 56320
g:
	if l1 != 0 {
		goto h
	}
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
i:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = J + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	f = v
	goto b
j:
	m.StepsLeft = b
	return 15
c:
	m.StepsLeft = b
	return 0
a:
	goto j
d:
	if uint32(h+2) <= uint32(g) {
		c = d
		goto g
	}
	goto a
e:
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
	goto f
h:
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
	goto i
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, i, j, e, k, f, g, l, h, n, o int32
	b = l2
	if l1 != 0 {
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
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, k, h, i, j, e int32
	if uint32(l3) <= 127 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(c+2) {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn6186(m, l3, -127488, 11012064, 65511, 63744, 10941584, 55204, -16426, 10931440, 8212, -322, 10929536, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if d == 65535 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	f = 190
	g = base.I32_div_u_s(d&65535, f)
	k = g - 127
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	h = d - g*f + 65
	i = 2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(h)
	e = i
a:
	m.StepsLeft = b
	return base.I32_extend8_s(e)
b:
	h = l3
	i = 1
	goto e
c:
	e = 254
	goto a
d:
	e = 255
	goto a
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if 0 <= i {
		goto d
	}
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = k | 63232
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = j
	goto e
}
func Fn1815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, c, j, f, d int32
	if l0 == 0 {
		goto b
	}
	if l0 == 0 {
		d = 3
		goto a
	}
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(e)
	m.StepsLeft = b - 1
	c = Fn1607(m, 32768)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		d = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1024
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 32768
	d = f
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 3
c:
	m.StepsLeft = b
	return 0
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, h, e, o, f, p, q, i, j, k, r, l, s, t int32
	var g int32
	c = 0
	if l3 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(d) {
		g = c
		goto a
	}
	h = l3 + d + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(o) < uint32(h) {
		goto c
	}
	i = e
	j = d
d:
	k = j + i
	if l3 != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = r + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	g = k
a:
	m.StepsLeft = b
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
c:
	m.StepsLeft = b - 1
	f = Fn1624(m, l1, e, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	if f == 0 {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = f
	j = q
	goto d
g:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, l2, l3)
	goto f
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, i, f, j, k, g, l, n, o, h int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		g = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(e) {
		goto e
	}
	f = e + 1
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, d, c, f)
b:
	m.StepsLeft = b
	return 0
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1828(m, l1, l2, g, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 0 {
		goto f
	}
	h = 2
g:
	m.StepsLeft = b
	return h
e:
	m.StepsLeft = b - 1
	Fn1829(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = k
	goto a
d:
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = p
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	h = 0
	goto g
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, f, g, h, d, o, c, i, j, k, p, q, r, s, l int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 6 {
		goto b
	}
	h = 0
	d = 8581403
c:
	o = m.G0
	c = o - 32
	m.G0 = c
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(i)
	if d != 0 {
		goto d
	}
	j = c + 11
e:
	if d != 0 {
		goto f
	}
	k = 0
g:
	m.StepsLeft = a - 1
	p = Fn1834(m, l0, i, j, k, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 11246956 {
		goto h
	}
i:
	m.G0 = c + 32
	if p != 0 {
		goto j
	}
	l = 0
k:
	m.StepsLeft = a
	return l
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f != 0 {
		goto l
	}
	g = 8581403
m:
	h = f
	d = g
	goto c
l:
	g = e + 16
	goto m
d:
	j = d
	goto e
f:
	k = h
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn1833(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn1874(m, l2, 8486294)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = -1
	goto k
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, f, g, d, c, h, r, i, j, k, l, s, t, u, v int32
	var w, n, o, x, p int32
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q == 6 {
		goto b
	}
	d = 0
	c = 8581403
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(h == 0)|base.B2i32(h == 5) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.B2i32(r == 7)
e:
	if i != 0 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = j
	k = l0 + 32
	if d != 0 {
		goto g
	}
	l = j
h:
	if l == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	v = Fn1840(m, c, c+d, k, u, 32)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = v
j:
	o = n
k:
	if o != 0 {
		goto l
	}
	p = 0
m:
	m.StepsLeft = a
	return p
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f != 0 {
		goto n
	}
	g = 8581403
o:
	d = f
	c = g
	goto c
n:
	g = e + 16
	goto o
d:
	i = 1
	goto e
f:
	n = 0
	goto j
g:
	l = c
	goto h
i:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn1829(m, k, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		o = 0
		goto k
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn1874(m, l2, 8486441)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = -1
	goto m
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, f, g, d, c, h, r, i, j, k, l, s, t, u, v int32
	var w, n, o, x, p int32
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q == 6 {
		goto b
	}
	d = 0
	c = 8581403
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(h == 0)|base.B2i32(h == 5) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.B2i32(r == 7)
e:
	if i != 0 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = j
	k = l0 + 40
	if d != 0 {
		goto g
	}
	l = j
h:
	if l == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	v = Fn1840(m, c, c+d, k, u, 32)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = v
j:
	o = n
k:
	if o != 0 {
		goto l
	}
	p = 0
m:
	m.StepsLeft = a
	return p
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f != 0 {
		goto n
	}
	g = 8581403
o:
	d = f
	c = g
	goto c
n:
	g = e + 16
	goto o
d:
	i = 1
	goto e
f:
	n = 0
	goto j
g:
	l = c
	goto h
i:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn1829(m, k, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		o = 0
		goto k
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn1874(m, l2, 8496110)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = -1
	goto m
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, i, e, j, k, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	f = k
	g = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.StepsLeft = b
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(j)
	f = d
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, h, c)
	goto e
}
func Fn1884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, g, h, i, j, d, q, c, r, s, k, l, n, t, u int32
	var e, v, o int32
	f = 0
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p == 6 {
		goto c
	}
	j = f
	d = 8581403
d:
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if s != 0 {
		e = f
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
	if d != 0 {
		goto e
	}
	k = c + 11
f:
	if d != 0 {
		goto g
	}
	l = 0
h:
	m.StepsLeft = a - 1
	n = Fn1834(m, l0, 0, k, l, 17)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 11246956 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn1833(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 32
	if e != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = a
	return o
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h != 0 {
		goto k
	}
	i = 8581403
l:
	j = h
	d = i
	goto d
k:
	i = g + 16
	goto l
e:
	k = d
	goto f
g:
	l = j
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn1874(m, l2, 8469532)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, g, n, o, h, p, e, i, c, d, q, j, r, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-4)))
	m.StepsLeft = b - 1
	h = Fn1579(m, o, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(r)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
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
d:
	base.MemoryCopy(m, j, e, c)
	goto e
}
func Fn1957(m *base.Module, l0 int32) int32 {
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
	if C == 0 {
		goto e
	}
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
a:
	p = d - 5
	q = d - 4
f:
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
		goto f
	}
	v = s
	n = l
g:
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
		goto g
	}
	f = x
b:
	y = f - c
h:
	H = *(*int32)(unsafe.Add(b, _consts[14]))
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
	J = Fn4452(m, 11247028, g, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if L&64 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	z = N - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
d:
	m.G0 = e + 16
	if J != 0 {
		goto i
	}
	A = -1
j:
	m.StepsLeft = a
	return A
e:
	y = 0
	goto h
c:
	m.StepsLeft = a
	return 0
i:
	A = 0
	goto j
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, D, k, q, r, E, b, F, h, G, i, H, s, j, I, l int32
	var e, t, u, v, w, n, x, y, z, o, A, B, J, f, g, p int32
	var K, C int32
	m.StepsLeft = a - 1
	d = Fn6152(m, l1, l2)
	c = m.M
	a = m.StepsLeft
	if d == 0 {
		goto c
	}
	if l1 != d {
		goto d
	}
e:
	k = l0 + (d - l1)
	q = 10
	m.StepsLeft = a - 1
	r = Fn6136(m, d, q)
	c = m.M
	a = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if E == q {
		goto f
	}
	b = 0
g:
	if b != 0 {
		goto h
	}
	C = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(C)
	*(*uint8)(unsafe.Add(c, uint32(k))) = uint8(C)
c:
	m.StepsLeft = a
	return
d:
	D = int32(*(*uint8)(unsafe.Add(c, uint32(d-1))))
	if D != 10 {
		goto c
	}
	goto e
f:
	b = r
	goto g
h:
	if b&3 == 0 {
		e = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if F == 0 {
		goto i
	}
	h = b + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if G == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if H == 0 {
		f = i
		goto b
	}
	s = 3
	j = b + s
	if j&s == 0 {
		e = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if I == 0 {
		f = j
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	e = l
a:
	t = e - 5
	u = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(c, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto j
	}
	z = w
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	J = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if J != 0 {
		z = B
		o = o + A
		goto k
	}
	f = B
b:
	g = f - b
l:
	p = 0
	K = base.B2i32(g == p)
	if K == p {
		goto m
	}
n:
	if g == p {
		goto c
	}
	base.MemoryCopy(m, k, k+(b-d)+1, g)
	m.StepsLeft = a
	return
i:
	g = 0
	goto l
m:
	base.MemoryCopy(m, d, b+1, g)
	goto n
}
func Fn1976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, c, d, h, o, i, p, j, k, f, q, r, g, s, t int32
	var u, v, l int32
	_, _ = s, u
	e = 0
	n = m.G0
	c = n - 528
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto c
	}
	l = e
d:
	m.G0 = c + 528
	m.StepsLeft = a
	return l
c:
	h = l1 + 58
	m.StepsLeft = a - 1
	o = Fn6139(m, h, 8558104)
	b = m.M
	a = m.StepsLeft
	i = o + h
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		g = e
		goto b
	}
	k = c + 16
	m.StepsLeft = a - 1
	f = Fn1974(m, d, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.B2i32(f == 226)|base.B2i32(f == 250) != 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8427021, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = -1
b:
	m.StepsLeft = a - 1
	s = Fn2389(m, d, 8581221, 6)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = 0
	l = g
	goto d
e:
	j = i
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn2015(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d int32
	var j, k int64
	m.StepsLeft = b - 1
	c = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	if f != -1 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
	d = 65534
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	*(*int32)(unsafe.Add(a, _consts[126])) = d
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if g != -1 {
		goto e
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, _consts[125])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, _consts[126])) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, _consts[127])) = uint32(j)
	k = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, _consts[128])) = k
	m.StepsLeft = b
	return
}
func Fn2029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, k, e, l, g, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, h, E, F, i, c, d, G, H, I int32
	var J int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch n - 1 {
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
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	D = Fn4143(m, C)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if D != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+188))
	i = F
	goto l
j:
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+180))
	c = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	c = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	c = r
	goto a
d:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	c = p
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)+184))
	c = E
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
}
func Fn2035(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, j, d, k, g, l, c, n, o, p, q, e, r, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn4361(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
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
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, d, d, d, d)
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
d:
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	e = c
	goto b
e:
	h = 6
	goto f
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, g, h, k, l, n, e, o, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = j
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if uint32(g-48) < 10 {
		d = d + 1
		goto c
	}
	if g != 36 {
		f = -1
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2062(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h <= 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = n + e
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = o - e
	f = h - e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn4555(m, 8513201, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = -2
	goto a
}
func Fn2070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, o, p, e, d, c, h, q, i, r, j int32
	var s int64
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	g = Fn4613(m, k, 16, f)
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
	d = o
	c = f
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 0 {
			h = d + 8
			q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			if q != 0 {
				i = g + c<<4
				r = *(*int32)(unsafe.Add(b, uint32(h)))
				*(*int32)(unsafe.Add(b, uint32(i)+8)) = r
				s = *(*int64)(unsafe.Add(b, uint32(d)))
				*(*int64)(unsafe.Add(b, uint32(i))) = s
				j = c + 1
			} else {
				j = c
			}
			e = e - 1
			d = d + (n<<1&8 ^ 24)
			c = j
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return g
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, i, f, d, j, g, k int32
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l5
	m.StepsLeft = a - 1
	e = Fn399(m, b+16, 32, 8512723, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = e + (l2 + l4)
	m.StepsLeft = a - 1
	d = Fn4609(m, f+1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	g = l2 + d
	if l4 != 0 {
		goto d
	}
e:
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	k = 0
	*(*uint8)(unsafe.Add(c, uint32(d+f))) = uint8(k)
	m.G0 = b + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	base.MemoryCopy(m, d, l1, l2)
	goto c
d:
	base.MemoryCopy(m, g, l3, l4)
	goto e
f:
	base.MemoryCopy(m, g+l4, b+16, e)
	goto g
}
func Fn2116(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, i, d, p, j, e, f, g, q, c, r, s, t int32
	var h int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	i = *(*int32)(unsafe.Add(b, _consts[131]))
	if i != 0 {
		goto e
	}
	d = 11249224
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+20))
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = p * 24
	f = j
	g = j + 20
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if r&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn2861(m, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto g
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	d = i
	goto f
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 1
	goto i
}
func Fn2171(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, o, C, D, c, E, h, F, i, G, p, j, H, k, d int32
	var q, r, s, t, l, u, v, w, n, x, y, I, f, e, g, J int32
	var z, K int32
	_ = C
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[132]))
	if o == 0 {
		goto e
	}
	c = o
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E == 0 {
		goto g
	}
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
a:
	q = d - 5
	r = d - 4
h:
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
		goto h
	}
	w = t
	n = l
i:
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
		goto i
	}
	f = y
b:
	e = f - c
j:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(e+z))) = uint8(K)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	C = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	c = 8581403
	goto f
g:
	e = 0
	goto j
k:
	base.MemoryCopy(m, z, c, e)
	goto l
}
func Fn2202(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, f, l, c, n, o, d, p, q, e, r, s, g int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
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
	c = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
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
	Fn4111(m, e, r, s, g, k, j, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(u)
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn2238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, d, l, f, n, o, g, h, i, j int32
	e = *(*int32)(unsafe.Add(a, _consts[133]))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	g = o
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	i = h
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return j
a:
	i = 1
	j = -1
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto f
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(n)
	g = d
	h = 262
	goto c
e:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, f, k, c)
	goto g
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l int32
	m.StepsLeft = a - 1
	c = Fn4609(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(h)
	m.StepsLeft = a - 1
	e = Fn2243(m, c, l3, l4&-61456)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = l2
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn2246(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, e, k, l, n, o, f, p, q, r, g, h, s, i int32
	var t int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32))(m, k, l, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g & h
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s&h | g&1
e:
	i = 0
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | 1
	goto e
}
func Fn2253(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2238(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn2235(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[133]))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 16
	m.StepsLeft = a - 1
	Fn5906(m, 8463276, 8, 8561608, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5906(m, 8463276, 8, 8469748, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2254(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[133]))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn2238(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn2237(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[133]))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 16
	m.StepsLeft = a - 1
	Fn5906(m, 8463276, 8, 8561608, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	m.StepsLeft = a - 1
	Fn5906(m, 8463276, 8, 8480522, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, q, r int32
	_ = q
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	h = Fn2837(m, g, 8515538, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[133]))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if l == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn2262(m, d, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	m.StepsLeft = a - 1
	j = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto b
d:
	m.StepsLeft = a - 1
	n = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	Fn65(m, 1, 1394, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, V, e, x, y, z, A, o, f, p, g, q, B, W, X, r int32
	var C, D, E, s, t, Y, Z, aa, F, G, ab, c, ac, H, I, ad int32
	var k, ae, l, af, J, n, ag, u, d, K, L, N, O, v, P, Q int32
	var R, w, S, T, ah, h, U, ai, aj, ak, i int32
	_ = ai
	j = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(b, _consts[134]))
	if x == j {
		i = j
		goto a
	}
	y = 8519252
	if l1 == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 0 {
		goto g
	}
	E = y
h:
	s = E
	t = 0
e:
	m.StepsLeft = a - 1
	Y = Fn6049(m, t)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a - 1
	aa = Fn6049(m, Z)
	b = m.M
	a = m.StepsLeft
	F = Y - aa
i:
	if F == 0 {
		i = j
		goto a
	}
	m.StepsLeft = a - 1
	G = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if G == 0 {
		i = j
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4619(m, G)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	H = *(*int32)(unsafe.Add(b, _consts[135]))
	if H == 0 {
		i = c
		goto a
	}
	I = 3
	if c&I == 0 {
		d = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ad == 0 {
		goto j
	}
	k = c + 1
	if k&3 == 0 {
		d = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ae == 0 {
		h = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		d = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	J = 3
	n = c + J
	if n&J == 0 {
		d = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ag == 0 {
		h = n
		goto c
	}
	u = c + 4
	if u&3 != 0 {
		h = u
		goto c
	}
	d = u
b:
	K = d - 5
	L = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	v = L + N
	P = *(*int32)(unsafe.Add(b, uint32(v)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = v
		goto k
	}
	R = O
	w = v
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ah != 0 {
		R = T
		w = w + S
		goto l
	}
	h = T
c:
	U = h - c
m:
	m.StepsLeft = a - 1
	ai = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, l0, e+12, U, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = ak
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return i
f:
	F = 0
	goto i
g:
	A = 1
	o = l0 + A
	f = y
	p = l1 - A
	g = z
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = 0
	if base.B2i32(q == B)|base.B2i32(p == B) != 0 {
		s = f
		t = g
		goto e
	}
	if g != q {
		goto o
	}
p:
	r = 1
	C = f + r
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if D != 0 {
		o = o + r
		f = C
		p = p - r
		g = D
		goto n
	}
	E = C
	goto h
o:
	m.StepsLeft = a - 1
	W = Fn6049(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn6049(m, q)
	b = m.M
	a = m.StepsLeft
	if W != X {
		s = f
		t = g
		goto e
	}
	goto p
d:
	m.StepsLeft = a
	return 0
j:
	U = 0
	goto m
}
func Fn2291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, S, q, r, T, U, f, V, A, W, s, X, t, u, B, Y int32
	var v, C, D, Z, aa, j, E, ab, w, g, k, c, ac, ad, l, ae int32
	var n, af, F, o, ag, x, d, G, H, I, J, y, K, L, N, z int32
	var O, P, ah, h, e, i, ai, Q, aj, ak, p int32
	_, _ = V, ab
	m.StepsLeft = a - 1
	R = Fn2287(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		p = 0
		goto d
	}
	q = 0
	r = 8446267
	T = int32(*(*int8)(unsafe.Add(b, _consts[136])))
	m.StepsLeft = a - 1
	U = Fn6130(m, 8515888, T, 4)
	b = m.M
	a = m.StepsLeft
	if U == q {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	V = base.B2i32(f == 114)
	if f == 114 {
		goto g
	}
	A = 268435456
h:
	m.StepsLeft = a - 1
	W = Fn6135(m, r, 43)
	b = m.M
	a = m.StepsLeft
	if W != 0 {
		goto i
	}
	s = A
j:
	m.StepsLeft = a - 1
	X = Fn6135(m, r, 120)
	b = m.M
	a = m.StepsLeft
	if X != 0 {
		goto k
	}
	t = s
l:
	if f == 114 {
		goto m
	}
	u = t | 4096
n:
	if f == 119 {
		goto o
	}
	B = u
p:
	Y = m.G0
	v = Y - 16
	m.G0 = v
	m.StepsLeft = a - 1
	C = Fn5994(m, l0, v+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	D = -1
	if C == D {
		goto q
	}
	Z = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	aa = Fn5990(m, C, Z, B|base.B2i32(f == 97))
	b = m.M
	a = m.StepsLeft
	j = aa
r:
	m.G0 = v + 16
	if j < 0 {
		w = q
		goto e
	}
	m.StepsLeft = a - 1
	E = Fn6086(m, j, r)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		w = E
		goto e
	}
	m.StepsLeft = a - 1
	ab = Fn5982(m, j)
	b = m.M
	a = m.StepsLeft
	w = 0
e:
	g = w
s:
	if base.B2i32(l1 == q)|base.B2i32(g == 0) != 0 {
		p = g
		goto d
	}
	k = 0
	m.StepsLeft = a - 1
	c = Fn2292(m, l0, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		p = g
		goto d
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ad == 0 {
		goto t
	}
	l = c + 1
	if l&3 == 0 {
		d = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ae == 0 {
		h = l
		goto c
	}
	n = c + 2
	if n&3 == 0 {
		d = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if af == 0 {
		h = n
		goto c
	}
	F = 3
	o = c + F
	if o&F == 0 {
		d = o
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ag == 0 {
		h = o
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		h = x
		goto c
	}
	d = x
b:
	G = d - 5
	H = d - 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 4
	J = G + I
	y = H + I
	K = *(*int32)(unsafe.Add(b, uint32(y)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = y
		goto u
	}
	N = J
	z = y
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 1
	P = N + O
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ah != 0 {
		N = P
		z = z + O
		goto v
	}
	h = P
c:
	e = h - c
w:
	m.StepsLeft = a - 1
	i = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 94489280513
	Q = i + 16
	if e != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	aj = 0
	*(*uint8)(unsafe.Add(b, uint32(e+Q))) = uint8(aj)
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = g
d:
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, _consts[116])) = 28
	g = 0
	goto s
g:
	A = 67108864
	goto h
i:
	s = 335544320
	goto j
k:
	t = s | 16384
	goto l
m:
	u = t
	goto n
o:
	B = u | 32768
	goto p
q:
	*(*int32)(unsafe.Add(b, _consts[116])) = 44
	j = D
	goto r
t:
	e = 0
	goto w
x:
	base.MemoryCopy(m, Q, c, e)
	goto y
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, g, l, h, n, f, d, o, p, q, r, s, t int32
	var c int32
	if l2 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	e = 8556780
h:
	if l0 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 0 {
		goto c
	}
	if l3&4 != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	g = Fn2296(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != -1 {
		c = g
		goto b
	}
	if l3&2 != 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn5906(m, h, 8, 8390732, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = -1
	m.StepsLeft = a - 1
	d = Fn2294(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		c = f
		goto b
	}
	if l3&1 != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	s = Fn2296(m, d, e, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	m.StepsLeft = a
	return c
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
g:
	e = l1
	goto h
i:
	m.StepsLeft = a - 1
	j = Fn2287(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = -1
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	q = Fn2287(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
	goto d
	goto d
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, f, p, q, h, d, i, e, j, r, z, A, k, s, t int32
	var u, l, n, B, C, D, v, o, E, F, G, H, I, J, K, w int32
	var x, L, g int32
	y = m.G0
	c = y - 272
	m.G0 = c
	f = 0
	p = 8556296
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if q != 0 {
		goto d
	}
	u = p
e:
	l = u
	n = 0
c:
	m.StepsLeft = a - 1
	B = Fn6049(m, n)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	D = Fn6049(m, C)
	b = m.M
	a = m.StepsLeft
	if B-D != 0 {
		goto f
	}
	v = 7
g:
	o = l1 + v
	m.StepsLeft = a - 1
	E = Fn2287(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn6006(m, o)
	b = m.M
	a = m.StepsLeft
	if G == -1 {
		goto h
	}
	w = 1
	x = 0
	m.StepsLeft = a - 1
	Fn1988(m, w, x, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = w
b:
	m.G0 = c + 272
	m.StepsLeft = a
	return g
d:
	h = l1 + 1
	d = p
	i = 6
	e = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = 0
	if base.B2i32(j == r)|base.B2i32(i == r) != 0 {
		l = d
		n = e
		goto c
	}
	if e != j {
		goto j
	}
k:
	k = 1
	s = d + k
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 0 {
		h = h + k
		d = s
		i = i - k
		e = t
		goto i
	}
	u = s
	goto e
j:
	m.StepsLeft = a - 1
	z = Fn6049(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn6049(m, j)
	b = m.M
	a = m.StepsLeft
	if z != A {
		l = d
		n = e
		goto c
	}
	goto k
f:
	v = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	if l2&8 == 0 {
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	I = Fn1487(m, H, c+16, 256)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	Fn5907(m, o, 8435481, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = f
	goto b
}
func Fn2366(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var n, a, c, e, i, o, B, p, q, r, s, t, u, C, v, j int32
	var w, x, y, z, D, E, f, g, F, k, h, l, A int32
	n = 0
	a = l0
	c = l1
	e = n
	i = n
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c == 0 {
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if B == 0 {
		goto h
	}
	p = 0
	if a == p {
		g = p
		goto d
	}
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = base.I32_extend8_s(q)
	if 0 <= r {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, _consts[138]))
	if s != 0 {
		goto j
	}
	t = 28034768
	*(*int32)(unsafe.Add(b, _consts[138])) = t
	u = t
k:
	C = *(*int32)(unsafe.Add(b, uint32(u)))
	if C == 0 {
		f = 1
		goto b
	}
	v = q - 194
	if 50 < uint32(v) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[139])))
	w = 6
	if base.B2i32(j<<(uint(c*w-w)%32) < 0)&base.B2i32(uint32(c) <= 3) != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = int32(uint32(x) >> 3)
	if 7 < uint32(y-16|(y+j>>26)) {
		goto a
	}
	z = x - 128 | j<<6
	if 0 <= z {
		f = 2
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if 63 < uint32(D-128) {
		goto a
	}
	if 0 <= z<<6 {
		f = 3
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if 63 < uint32(E-128) {
		goto a
	}
	f = 4
b:
	g = f
d:
	switch g + 2 {
	case 0, 1:
		goto l
	case 2:
		goto c
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = F
	h = g
	l = e
e:
	a = a + h
	c = c - h
	e = k
	i = l
	goto g
m:
	switch e - 10 {
	case 0:
		goto n
	default:
		A = a
	case 3:
		goto f
	}
o:
	m.StepsLeft = d
	return A
c:
	goto m
h:
	k = 0
	h = o
	l = e
	goto e
l:
	k = e
	h = o
	l = i
	goto e
a:
	*(*int32)(unsafe.Add(b, _consts[116])) = 25
	f = -1
	goto b
i:
	g = base.B2i32(r != 0)
	goto d
j:
	u = s
	goto k
f:
	A = a - 1
	goto o
n:
	if i&255 != 13 {
		goto f
	}
	m.StepsLeft = d
	return a - 2
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, g, l, h, i, j, d, e, c int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(k)+32))
	if f != 0 {
		goto b
	}
c:
	switch l1 - 2 {
	case 0:
		goto d
	default:
		c = -2
	case 3:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if g != -2 {
		c = g
		goto a
	}
	goto c
f:
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if l2 == 0 {
		goto g
	}
	e = 0
	if d&2 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d & -3
	c = e
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto h
	}
	j = h
i:
	m.StepsLeft = a
	return j
h:
	j = i
	goto i
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d | 2
	m.StepsLeft = a
	return 0
}
func Fn2403(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, d, G, g, H, h, I, q, i, J, j, c, r, s, t, u int32
	var k, v, w, x, l, y, z, K, e, n, o, p, A, L, B, C int32
	var D, N, f, O, P, Q, R, S, E int32
	_ = P
	F = m.G0
	d = F - 16
	m.G0 = d
	if l0&3 == 0 {
		c = l0
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G == 0 {
		goto f
	}
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		e = h
		goto b
	}
	q = 3
	i = l0 + q
	if i&q == 0 {
		c = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
a:
	r = c - 5
	s = c - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto g
	}
	x = u
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if K != 0 {
		x = z
		l = l + y
		goto h
	}
	e = z
b:
	n = e - l0
i:
	o = l0
	p = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto k
	}
	A = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	L = Fn6037(m, A)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto l
	}
m:
	C = 1
	o = o + C
	p = p - C
	goto j
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	n = 0
	goto i
n:
	if D == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	f = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	P = Fn4452(m, 11249224, f, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)))
	E = S - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	if E != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
	goto c
e:
	goto n
k:
	D = 0
	goto e
l:
	B = A&255 - 43
	if base.B2i32(3 < uint32(B))|base.B2i32(B == 1) != 0 {
		D = -1
		goto e
	}
	goto m
d:
	m.StepsLeft = a
	return
}
func Fn2421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, ae, af, F, ag, ah, ai, j, G, aj, c, ak, o, p, H int32
	var e, d, i, I, al, am, an, ao, ap, aq, ar, as, f, J, g, at int32
	var K, q, au, L, r, av, N, s, aw, O, t, ax, P, u, ay, Q int32
	var R, az, v, S, aA, T, U, k, aB, w, aC, aD, x, aE, V, aF int32
	var aG, y, z, aH, W, A, X, l, n, aI, Y, aJ, aK, Z, B, aa int32
	var C, D, ab, aL, ac, ad int32
	_, _, _ = ak, aE, aF
	h = 0
	if l1 == h {
		c = h
		goto a
	}
	E = 8415514
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	af = Fn6144(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	F = Fn4426(m, ae, l0, af)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	ah = Fn6144(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn4426(m, ag, E, ah)
	a = m.M
	b = m.StepsLeft
	j = ai
o:
	if j == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 1 {
		c = h
		goto a
	}
	if G != 6 {
		ad = h
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	c = aj
a:
	if c == 0 {
		goto q
	}
	aE = 11247028
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto r
	}
	y = V
s:
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	aH = *(*int32)(unsafe.Add(a, _consts[141]))
	W = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if W == -1 {
		goto c
	}
	A = W + z
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == c {
		C = A
		goto d
	}
	l = A
	n = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aI != y) != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aJ {
		goto e
	}
	m.StepsLeft = b - 1
	aK = Fn6131(m, n+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = l
		goto d
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto c
	}
	B = Z + z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != c {
		l = B
		n = aa
		goto t
	}
	C = B
d:
	D = C
u:
	if D == 0 {
		goto f
	}
	ab = D
v:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aL
w:
	ad = ac
p:
	m.StepsLeft = b
	return ad
n:
	j = 0
	goto o
f:
	ac = 0
	goto w
q:
	ak = 11247028
	o = 8463123
	p = 9
	H = 0
	e = 5381
	d = H
	i = H
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = p + i
	if 8 <= uint32(I) {
		goto y
	}
	g = o - i
	switch I - 1 {
	case 0:
		goto z
	case 1:
		P = e
		u = g
		goto g
	case 2:
		goto A
	case 3:
		N = e
		s = g
		goto h
	case 4:
		goto B
	case 5:
		K = e
		q = g
		goto i
	case 6:
		goto C
	default:
		v = e
	}
D:
	S = *(*int32)(unsafe.Add(a, _consts[140]))
	aA = *(*int32)(unsafe.Add(a, _consts[141]))
	T = S + (aA|v)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto F
	}
	k = U + S
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aB != v|-2147483648 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aC != p {
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn6131(m, w+16, o, p)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		x = k
		goto j
	}
b:
	T = k + 12
	goto E
G:
	if x != 0 {
		ab = x
		goto v
	}
	goto f
y:
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
	f = 33
	J = 8
	e = al + (am+(an+(ao+(ap+(aq+(ar+(as+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + J
	i = i - J
	goto x
k:
	az = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	v = az + Q*33
	goto D
g:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	Q = ay + P*33
	R = u + 1
	goto k
l:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	P = ax + O*33
	u = t + 1
	goto g
h:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	O = aw + N*33
	t = s + 1
	goto l
m:
	av = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	N = av + L*33
	s = r + 1
	goto h
i:
	au = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	L = au + K*33
	r = q + 1
	goto m
C:
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
	K = at + e*33
	q = o - i + 1
	goto i
z:
	Q = e
	R = g
	goto k
A:
	O = e
	t = g
	goto l
B:
	L = e
	r = g
	goto m
j:
	goto G
F:
	x = 0
	goto j
r:
	m.StepsLeft = b - 1
	aF = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aG
	goto s
c:
	D = 0
	goto u
}
func Fn2438(m *base.Module, l0 int32) {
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
	f = d - 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6156(m, d-16)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = 2
	goto c
e:
	l = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	Fn2439(m, c+8, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = e - 1
		f = f + 16
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn2465(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, d, e, f, g, j, h, k, l, n int32
	m.StepsLeft = c - 1
	b = Fn4596(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	base.MemoryCopy(m, b, l0+48, int32(52))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = e & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 262145
	g = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if base.B2i32(e&67108864 == g)&base.B2i32(j == d) == g {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 67371009
	} else {
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1455
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	m.StepsLeft = c
	return b
}
func Fn2470(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, c, e, l, f, n, o, p int32
	m.StepsLeft = a - 1
	Fn2628(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch h - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+208)))
	if o != 0 {
		goto f
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if i&128 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn2437(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn2442(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn4337(m, l0+200)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, j, k, x, l, n, d, o, y, c, g, z, p, A int32
	var q, B, h, C, i, D, r, E, s, F, t, G, f, H, I, u int32
	var J int64
	_ = H
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w&64 != 0 {
		goto e
	}
	l = l1
	n = l1 + 8
f:
	d = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o&4194304 != 0 {
		goto h
	}
	if o&16777216 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(z)+260))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if g != A {
		goto a
	}
	q = 16
	m.StepsLeft = b - 1
	B = Fn4385(m, c+q, g, p+q, g)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C&2 != 0 {
		t = h
		goto d
	}
	f = h
b:
	m.StepsLeft = b - 1
	H = Fn2487(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
c:
	u = d + 8
	if uint32(u) < uint32(n) {
		d = u
		goto g
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	l = k
	n = k + x<<3
	goto f
h:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	m.StepsLeft = b - 1
	Fn2485(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto c
	}
i:
	m.StepsLeft = b
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = G
	goto b
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(D)+256))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i != E {
		f = c
		goto b
	}
	s = 16
	m.StepsLeft = b - 1
	F = Fn4385(m, c+s, i, r+s, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		f = c
		goto b
	}
	t = l0
	goto d
}
func Fn2503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, h, i, s, j, t, u, c, v, w, x, k, y, l, z int32
	var n, o, e, A, B, f, C, g, D, p, E, F, G, H, I, q int32
	_ = G
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = i
	j = 0
	m.StepsLeft = b - 1
	Fn4429(m, i, j, 1471, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	c = u
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v&4 != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = l + (z|l0)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto b
	}
	e = o + l
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == A {
		goto i
	}
j:
	n = e + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
e:
	c = h
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	if f != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn4429(m, g, p, 1472, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	G = Fn4464(m, F, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I | 524288
	q = g
	goto d
c:
	goto k
b:
	f = 0
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) <= uint32(l0) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = x + l0<<4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if y != 0 {
		f = k
		goto c
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B == 0 {
		f = e
		goto c
	}
	goto j
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	q = C
	goto d
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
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
	if e&2 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	if e&268435456 != 0 {
		goto f
	}
	d = 8416206
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + f
	m.StepsLeft = b - 1
	Fn4547(m, f, 8433349, c)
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
	d = 8406510
	goto b
e:
	d = 8495796
	goto b
f:
	d = 8461127
	goto b
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn4167(m, b+24, g)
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
	Fn4547(m, 64, 8432324, b)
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
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, d, j, k, c, l, n, o, p, q, r, e, s, t int32
	var g, u, v, w int32
	m.StepsLeft = a - 1
	h = Fn2551(m, l0)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		c = 1
		goto a
	}
	f = 0
	i = *(*int32)(unsafe.Add(b, _consts[96]))
	d = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if d == l3 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j&-1073741824 == 1073741824 {
		goto d
	}
e:
	c = 1
a:
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	e = 0
	m.StepsLeft = a - 1
	Fn4111(m, l2, l3, r, l4, e, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	if g == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4321(m, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	k = Fn70(m, d)
	b = m.M
	a = m.StepsLeft
	if k == l3 {
		c = f
		goto a
	}
	goto e
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if l&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	Fn2557(m, o, l1, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn2636(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return c
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, e, f, g, h, o, i, p, j, k, l, q int32
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 != 0 {
		e = 8480924
	} else {
		e = 8502116
	}
	if d&1 != 0 {
		f = 8514846
	} else {
		f = e
	}
	g = 8581403
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = o + 16
	} else {
		i = g
	}
	if l2 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = p + 16
		k = 8569694
	} else {
		j = g
		k = 8484771
	}
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b+l))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + l
	m.StepsLeft = c - 1
	Fn4551(m, 0, 8426863, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, d, n, e, o, p, q, f, r, s, g, h int32
	var t int32
	i = 11253624
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[153])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = l
	d = k * 24
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[152]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		t = *(*int32)(unsafe.Add(a, _consts[153]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 4
		m.StepsLeft = b
		return
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if n != 0 {
		goto b
	}
c:
	g = 24
	c = c + g
	d = d - g
	goto a
b:
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	if e == o {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = s + 16
	goto c
d:
	m.StepsLeft = b - 1
	Fn4333(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[153]))
		f = q
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn2617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, h, i, r, s, t, c, f, u, v, w, x, y, d int32
	var j, g, z, k, A, l, n, o int32
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	e = Fn2614(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 48
	i = e - h
	m.StepsLeft = b - 1
	Fn4484(m, i, l0-h, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-28)))
	t = *(*int32)(unsafe.Add(a, uint32(e-32)))
	c = t
	f = s * 24
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto e
	}
f:
	o = 24
	c = c + o
	f = f - o
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn2590(m, v<<3, i|1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(y != 10)|base.B2i32(j != 1) == 0 {
		goto g
	}
	l = j
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = l + 1
b:
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	l = A
	n = g
	goto h
}
func Fn2630(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	b = Fn4609(m, (e-int32(uint32(f^-1)>>30)&1)<<4+48)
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
	Fn2635(m, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if j&64 != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(b+l<<4+40))) = 0
	goto c
}
func Fn2659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, e, l, d, n, f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2652(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if k == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn2776(m, e, 8506228, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, f, i, j, k, g, l, c, n, o, d, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(h)+48))
	if e == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+5)))
	if k&16 != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn2776(m, g, 8493780, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	Fn2776(m, f, 8438609, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn4593(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn240(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10148720
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn2667(m *base.Module, l0 int32) int32 {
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
	if z != 0 {
		goto g
	}
h:
	e = e - 1
	f = f + (w<<1&8 ^ 24)
	goto f
a:
	m.StepsLeft = a
	return j
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	c = v
	goto d
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	d = A
i:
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
		goto j
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+136))
	E = *(*int32)(unsafe.Add(b, uint32(o)+8))
	F = *(*int32)(unsafe.Add(b, uint32(o)+16))
	G = *(*int32)(unsafe.Add(b, uint32(o)+20))
	g = G
	h = F
k:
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
	if H != 0 {
		goto l
	}
c:
	g = g - 1
	h = h + (E<<1&8 ^ 24)
	goto k
m:
	if i != 0 {
		j = q
		goto a
	}
	goto h
b:
	goto m
j:
	D = *(*int32)(unsafe.Add(b, uint32(d)+136))
	d = D
	goto i
l:
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	J = Fn2667(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
	goto c
	goto c
}
func Fn2675(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, i, f, e, j, k, l, n, o, g, p int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[156]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 3 {
		goto a
	}
b:
	f = 11164360
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 0 {
		goto d
	}
	l = 11252772
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, _consts[157])) = o
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == g {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, _consts[158])) = l0
	*(*int32)(unsafe.Add(a, _consts[156])) = d
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn290(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
g:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	f = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	goto f
}
func Fn2677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, f, j, k, g, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	if d != 0 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if h&8 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = f
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	if j != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k == 0 {
		goto g
	}
	g = 8501763
h:
	l = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	Fn4551(m, l, g, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = l0 + 48
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = i
	goto e
g:
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8498672, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 8397675
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn2705(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, p, f, q, g, d, r, h, s, t, i, j, k, l int32
	var u, n, v, w int32
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		n = d
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	s = Fn2829(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	i = h
	j = 9
	k = d
	l = 4
e:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = w
	goto f
d:
	n = c + 12
	goto a
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn2721(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, h, d, e, i, t int32
	var f, u, v, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn2837(m, k, 8533991, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if q&16 == 0 {
		goto e
	}
f:
	h = 11252760
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto i
	}
c:
	h = d + 32
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	r = Fn2842(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	goto f
j:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn2722(m, f, u, 0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn2722(m, f, w, 1, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	goto j
h:
	f = 0
	goto d
i:
	i = *(*int32)(unsafe.Add(b, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i|base.B2i32(t != 1) != 0 {
		f = i
		goto d
	}
	goto c
	goto c
}
func Fn2740(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[161]))
	h = *(*int32)(unsafe.Add(b, _consts[162]))
	d = n * 24
	e = h
	f = h + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn2861(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto g
}
func Fn2763(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn2837(m, w, 8523688, d)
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
	c = Fn4417(m, A, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto f
	}
	g = l
g:
	h = *(*int32)(unsafe.Add(a, _consts[163]))
	E = *(*int32)(unsafe.Add(a, _consts[164]))
	n = *(*int32)(unsafe.Add(a, uint32(h+(E|g)<<2)))
	if n == -1 {
		goto c
	}
	i = n + h
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == c {
		k = i
		goto d
	}
	e = i
	f = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(F != g) != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != G {
		goto e
	}
	m.StepsLeft = b - 1
	H = Fn6131(m, f+16, c+16, p)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		k = e
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == -1 {
		goto c
	}
	j = q + h
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != c {
		e = j
		f = r
		goto h
	}
	k = j
d:
	s = k
i:
	if s != 0 {
		goto j
	}
	t = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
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
f:
	m.StepsLeft = b - 1
	C = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto g
c:
	s = 0
	goto i
j:
	t = 3
	goto k
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	m.StepsLeft = a - 1
	c = Fn4527(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2772(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, h, C, i, D, o, j, E, k, d, p, q, r, s, l, t int32
	var u, v, n, w, x, F, f, e, g, G, y, H, c, I, J, z int32
	var K, A, L int32
	_ = I
	if l1 != 0 {
		goto e
	}
	c = 0
f:
	m.StepsLeft = a - 1
	I = Fn2777(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if z&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	A = K - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	if A != 0 {
		goto d
	}
	if z&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
e:
	if l1&3 == 0 {
		d = l1
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B == 0 {
		goto h
	}
	h = l1 + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = l1 + 2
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
	j = l1 + o
	if j&o == 0 {
		d = j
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
	d = k
a:
	p = d - 5
	q = d - 4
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
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
b:
	e = f - l1
k:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if e != 0 {
		goto l
	}
m:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(e+y))) = uint8(H)
	c = g
	goto f
h:
	e = 0
	goto k
c:
	m.StepsLeft = a
	return
l:
	base.MemoryCopy(m, y, l1, e)
	goto m
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	if l0 != 0 {
		goto c
	}
	d = g
d:
	m.StepsLeft = c - 1
	h = Fn2846(m, b+16, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn2770(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return v
c:
	d = l0
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto h
	}
	e = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+108))
	m.StepsLeft = c - 1
	Fn2907(m, d, k, n, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
h:
	e = 6
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+104))
	m.StepsLeft = c - 1
	Fn2907(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2780(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[167]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	h = Fn2837(m, f, 8568844, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(a)+28))
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	n = Fn2778(m, l0, j, k, l)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[166]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn2912(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4361(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4407(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 11250216
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 11250092
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn2785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[166]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+108))
	m.StepsLeft = b - 1
	g = Fn2912(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4361(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4407(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 11250216
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 11250092
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn2786(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, f, v int32
	var w, x, c, g, y, k, z int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	if h != e {
		goto c
	}
	j = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+104))
	m.StepsLeft = b - 1
	f = Fn2912(m, j, s, u, 0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w == 10 {
		goto f
	}
	c = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	q = Fn4407(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto h
	}
	i = 11250216
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto d
h:
	i = 11250092
	goto i
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto g
}
func Fn2787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, f, v int32
	var w, x, c, g, y, k, z int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	if h != e {
		goto c
	}
	j = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+120))
	m.StepsLeft = b - 1
	f = Fn2912(m, j, s, u, 0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w == 10 {
		goto f
	}
	c = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	q = Fn4407(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto h
	}
	i = 11250216
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto d
h:
	i = 11250092
	goto i
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto g
}
func Fn2788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, h, e, q, i, r, j, s, t, u, f, v int32
	var w, x, c, g, y, k, z int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	if h != e {
		goto c
	}
	j = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	m.StepsLeft = b - 1
	f = Fn2912(m, j, s, u, 0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w == 10 {
		goto f
	}
	c = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	q = Fn4407(m, h, e)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto h
	}
	i = 11250216
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto d
h:
	i = 11250092
	goto i
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto g
}
func Fn2790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, i, x, y, z int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[166]))
	if f != d {
		goto d
	}
	h = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+120))
	m.StepsLeft = b - 1
	e = Fn2912(m, h, q, s, 1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 10 {
		goto f
	}
	i = e
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn2789(m, x, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn4407(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 11250216
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto e
h:
	g = 11250092
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w + 8
	goto g
}
func Fn2800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, g, r, c, h, i, j, s, k, f, t, u, v int32
	var w, l, e, x, y, z, n, A int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = g
	h = g
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto g
	}
	k = l0
	f = i
h:
	switch f {
	case 0:
		l = 8464064
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn2802(m, f)
	a = m.M
	b = m.StepsLeft
	e = w
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8431172, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	h = q
	goto f
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	f = s
	goto h
d:
	e = l
	goto b
j:
	l = 8477836
	goto d
i:
	e = 8481809
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = v + 16
	goto b
}
func Fn2805(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, _consts[96]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	c = Fn4098(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	m.StepsLeft = a - 1
	Fn4554(m, 8459255, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, e, d, i, j, k, l, g, n int32
	h = m.G0
	b = h - 32
	m.G0 = b
	f = l1 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto b
	}
	if e&1 != 0 {
		goto c
	}
	if e&268435456 != 0 {
		goto d
	}
	d = 8415985
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i == 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+316))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + g
	m.StepsLeft = c - 1
	Fn4545(m, l0, 8561427, b+g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	d = 8406502
	goto a
c:
	d = 8495726
	goto a
d:
	d = 8461071
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn4545(m, l0, 8430205, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto g
	}
f:
	m.StepsLeft = c
	return
}
func Fn2833(m *base.Module, l0 int32) {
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
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 11253396 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = g
	*(*int32)(unsafe.Add(a, _consts[169])) = g
	goto e
}
func Fn2836(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, d, k, l, g, n int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		d = j + 16
	} else {
		d = 8581403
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
	Fn4547(m, 16, 8434909, b)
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
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn4459(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn4467(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn4459(m, k, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	w = Fn4467(m, k, v, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn2851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, k, l, h, s, n, f, t, i, j, o, p, d, g, u int32
	var v, q, e, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	if l3 != 0 {
		goto e
	}
	k = 2
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = d
	if l2 == g {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	q = (v - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 3
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	z = Fn4459(m, l, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((s-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	x = Fn4467(m, l, w, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = a
	return
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn4459(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn4467(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, k, l, h, t, n, f, u, i, j, o, p, d, g int32
	var v, w, q, e, x, y, z, A, B int32
	_, _ = y, A
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s&64 != 0 {
		goto e
	}
	k = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(u == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	if l2 == g {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	q = (w - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 6
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	A = Fn4459(m, l, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((t-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	y = Fn4467(m, l, x, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = b
	return
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, k, h, r, l, e, s, i, j, n, o, c, g, t, u int32
	var p, d, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	f = q - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = f + 12
	e = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		d = e
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		d = e
		goto a
	}
	c = j - 48
	g = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = c
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		d = e
		goto a
	}
	c = c*10 + p
	g = g + 1
	goto g
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn4459(m, k, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	w = Fn4467(m, k, v, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t == 45 {
		goto j
	}
	if c < 0 {
		d = e
		goto a
	}
k:
	d = 1
	goto a
j:
	if c-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - c
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn2858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, h, B, i, C, o, j, D, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, E, f, d, g, F, y, G, H, I int32
	var J int32
	_ = I
	z = m.G0
	e = z - 16
	m.G0 = e
	if l2&3 == 0 {
		c = l2
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 0 {
		goto d
	}
	h = l2 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B == 0 {
		f = h
		goto b
	}
	i = l2 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C == 0 {
		f = i
		goto b
	}
	o = 3
	j = l2 + o
	if j&o == 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		f = j
		goto b
	}
	k = l2 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if E != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l2
g:
	m.StepsLeft = a - 1
	g = Fn4609(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(G)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	I = Fn4467(m, H, l1, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l2, d)
	goto i
}
func Fn2862(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, h, B, i, C, o, j, D, k, c, p, q, r, s int32
	var l, t, u, v, n, w, x, E, f, d, g, F, y, G, H, I int32
	var J int32
	_ = I
	z = m.G0
	e = z - 16
	m.G0 = e
	if l1&3 == 0 {
		c = l1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if A == 0 {
		goto d
	}
	h = l1 + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		c = j
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	c = k
a:
	p = c - 5
	q = c - 4
e:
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
		goto e
	}
	v = s
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if E != 0 {
		v = x
		n = n + w
		goto f
	}
	f = x
b:
	d = f - l1
g:
	m.StepsLeft = a - 1
	g = Fn4609(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(G)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	I = Fn4465(m, H, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	d = 0
	goto g
c:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, y, l1, d)
	goto i
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, f, i, j, k, l, n, o, g, p int32
	_ = k
	m.StepsLeft = b - 1
	c = Fn4609(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l2 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c, l3, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, s, h, n, c, o, I, i, J, j, K, t, k, L, p, d int32
	var u, v, w, x, q, y, z, A, r, B, C, N, f, g, e, O int32
	var D, E, F, l, G, P, Q, R, S, T, U int32
	_ = S
	H = *(*int32)(unsafe.Add(b, _consts[170]))
	if l2 != 0 {
		goto d
	}
	s = H
e:
	h = l0
	n = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	o = 0
	if base.B2i32(c == o)|base.B2i32(base.B2i32(l1 == -1)|base.B2i32(n < l1) == o) == o {
		goto g
	}
	m.StepsLeft = a
	return
d:
	s = l2
	goto e
g:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		f = j
		goto b
	}
	t = 3
	k = c + t
	if k&t == 0 {
		d = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if L == 0 {
		f = k
		goto b
	}
	p = c + 4
	if p&3 != 0 {
		f = p
		goto b
	}
	d = p
a:
	u = d - 5
	v = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	q = v + w
	y = *(*int32)(unsafe.Add(b, uint32(q)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = q
		goto i
	}
	A = x
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	N = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if N != 0 {
		A = C
		r = r + B
		goto j
	}
	f = C
b:
	g = f - c
k:
	m.StepsLeft = a - 1
	e = Fn4609(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = g
	D = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	E = e + 16
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	l = D
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = F + l
	if uint32(G) < uint32(F+g) {
		goto m
	}
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(E+g))) = uint8(R)
	m.StepsLeft = a - 1
	S = Fn4472(m, s, e)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	h = h + 28
	n = n + 1
	goto f
h:
	g = 0
	goto k
c:
	m.StepsLeft = a
	return
m:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(E+l))) = uint8(Q)
	l = l + 1
	goto l
}
func Fn2888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, d, e, j, k, l, f, n, o, g, h, p, q, r, i int32
	var s, t, v, w, x, y int32
	u = m.G0
	c = u - 16
	m.G0 = c
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	w = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	Fn4474(m, w, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8563262, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if v == 1953069157 {
		goto b
	}
	goto a
f:
	g = l0
	h = 8485100
	p = 5
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto i
	}
	t = q - r
j:
	if t != 0 {
		goto a
	}
	goto b
d:
	d = l0
	e = 8490504
	j = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k == l {
		goto l
	}
	o = k - l
m:
	if o == 0 {
		goto b
	}
	goto a
l:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto k
	}
	o = 0
	goto m
i:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto h
	}
	t = 0
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o int32
	var p, q int64
	m.StepsLeft = b - 1
	e = Fn2965(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h != 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, e, l int32
	m.StepsLeft = a - 1
	c = Fn4609(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+d))) = uint8(g)
	m.StepsLeft = a - 1
	h = Fn2912(m, l0, l1, c, l4, l5)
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
	e = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn2920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, d, e, c, j, h, f int32
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	i = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	d = *(*int32)(unsafe.Add(a, _consts[173]))
	if uint32(d-16) <= uint32(l0) {
		e = (l0 + d + 15) & (0 - d)
	} else {
		e = d
	}
	m.StepsLeft = b - 1
	c = Fn4609(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[171])) = c
	h = e + c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	f = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, _consts[174])) = h
	*(*int32)(unsafe.Add(a, _consts[172])) = l0 + f
	m.StepsLeft = b
	return f
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, p, q, r, s, g, h, t, u, v, i, j, w, k int32
	var e, x, y, z, A, l, d, n int32
	var B int64
	o = m.G0
	f = 16
	c = o - f
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto c
	}
	g = 8581403
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	u = Fn4167(m, c+8, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	if l2 != 0 {
		goto f
	}
	n = 8485079
g:
	*(*int32)(unsafe.Add(a, uint32(l7))) = n
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8550478
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = s + 16
	goto d
e:
	m.StepsLeft = b
	return
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 10 {
		goto h
	}
	k = l2
	e = i
i:
	switch e {
	case 0:
		l = 8464064
		goto b
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	A = Fn2802(m, e)
	a = m.M
	b = m.StepsLeft
	d = A
a:
	n = d
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	e = w
	goto i
b:
	d = l
	goto a
k:
	l = 8477836
	goto b
j:
	d = 8481809
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = z + 16
	goto a
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, g, j, k, l, n, o, p, h, q, r, s, e int32
	var t int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if int32(uint32(f)>>(uint(g)%32))&d != 0 {
		e = d
		goto a
	}
	if base.B2i32(f&29360128 == 0)|base.B2i32(g != 8) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	t = *(*int64)(unsafe.Add(b, uint32(l0+24)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	m.StepsLeft = a - 1
	n = Fn2933(m, j, c+8, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = p
d:
	m.StepsLeft = a - 1
	q = Fn2923(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn2925(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	h = f
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, d, e, f, j, c, g, k, b, l, h int32
	var n int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&65280 == 0 {
		b = l2
		goto a
	}
	if d&255 == 10 {
		goto c
	}
	c = l2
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
e:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<4)+56)) = h
	return
b:
	h = 1
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if j == 0 {
		b = f
		goto a
	}
	c = f
	goto d
}
func Fn2939(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h == 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch d - 84 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	switch d - 93 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	if d == 27 {
		e = 8414750
		goto c
	}
	e = 8414702
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8435481, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[175])))
	e = k
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return
}
func Fn2964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, o, p, c, h, j, k, q, r, d, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto b
	}
	n = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return
b:
	i = 1
	if f&i == 0 {
		goto d
	}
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
	k = Fn4611(m, c, h<<3+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	d = k
	e = r
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e + l
	*(*int32)(unsafe.Add(a, uint32(d+e<<2)+8)) = l1
	n = d | l
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
		d = g
		e = i
		goto a
	}
e:
	m.StepsLeft = b
	return
}
func Fn3008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4371(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3009(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4371(m, l0+l, l0+i, f)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3011(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4371(m, l0+k, f, l0+l)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3015(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn3014(m, l0, l1, d, c)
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
	l = Fn3016(m, l0, l1)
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
func Fn3017(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn3014(m, l0, l1, d, c)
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
	l = Fn3016(m, l0, l1)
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
func Fn3018(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn3014(m, l0, l1, d, c)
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
	n = Fn3016(m, l0, l1)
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
func Fn3053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4368(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4368(m, l0+l, l0+i, f)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3056(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4368(m, l0+k, f, l0+l)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4374(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3068(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4374(m, l0+k, f, l0+l)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v int64
	_, _ = i, l
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if d != 8 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 6 {
		goto b
	}
	e = l0 + 8
	m.StepsLeft = a - 1
	i = Fn4384(m, e, e, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	f = l0 + 8
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[176])))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = Fn2965(m, l0, c, int32(uint32(p)>>31))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4337(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = t
	v = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	goto c
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int64
	_, _ = g, j
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if d != 8 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4384(m, l1, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[176])))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = Fn2932(m, l0, c, int32(uint32(n)>>31))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4337(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	t = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = t
	goto c
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, f, k, l int32
	var n int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		goto a
	}
	if l0 == l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	f = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
		d = c
		f = 2
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto e
}
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 12 {
		goto c
	}
	f = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn3284(m, f, l, d, l1, l0)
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
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, t)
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
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3296(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3295(m, l0+16, l0+g, c, l1, l0)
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
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, o)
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
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, n, c, o, p, h, q, r, d, s, i, t int32
	var j, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2963(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 11252440
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn3295(m, l0+16, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p
	goto f
}
func Fn3302(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3287(m, l0+h, l0+g, c, l1, l0)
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
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, p)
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
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, l, n, g, o, c, p, q, h, r, s, d, t, i int32
	var u, j, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2963(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 11252440
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn3287(m, k+l0, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f + 1
		if d < f {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			h = 1105199104
			i = 0
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3312(m, l0, l1)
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
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f - 1
		if f <= d {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			h = -1042284544
			i = 2097152
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3318(m, l0, l1)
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
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn4361(m, c)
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
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	o = Fn4361(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = q
e:
	m.StepsLeft = b
	return f + 28
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, q, r, d, s, f, t, g int32
	var u, v, w, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	o = Fn4361(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+q<<2))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = w
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = n
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	p = Fn4361(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+r<<2))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s
e:
	m.StepsLeft = b
	return f + 28
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, c, o, p, e, f, q, g, r, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn2982(m, l0+4, k, d+12, l+n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = p
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		if g&65280 != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		} else {
		}
		h = l1 + 28
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch j - 8 {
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
	Fn2957(m, l0)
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
func Fn3554(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3550(m, l0+i, l0+j, 6, l1, l0)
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
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, p)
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
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, u)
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
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, j, k, l, n, o, p, q, r, c int32
	_, _, _ = f, j, p
	f = 11252776
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	d = g + 1
	*(*int32)(unsafe.Add(a, _consts[177])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) < uint32(h) {
		c = l1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[177])) = e
	i = *(*int32)(unsafe.Add(a, _consts[178]))
	if i == e {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 11249944
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 11249944
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = r
a:
	m.StepsLeft = b
	return c + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, g, c, l, n, h, o, p, q, i, r, s, j int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e - 8 {
	case 0:
		c = d
		goto b
	default:
		i = e
	case 2:
		goto e
	}
f:
	if i == 0 {
		goto g
	}
c:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8414865, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
b:
	m.StepsLeft = b - 1
	Fn2768(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn2797(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2769(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g != 8 {
		i = g
		goto f
	}
	c = f + 8
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	goto i
g:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if s != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4545(m, 8, 8494224, 0)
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
	c = Fn4588(m)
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
	n = Fn3383(m, l0, l1)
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
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch d - 6 {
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
	Fn2956(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[46]))
	if n != 0 {
		goto d
	}
a:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8472805, g)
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
	Fn3663(m, h, f)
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
func Fn3705(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(l)>>(uint(g<<(uint(h)%32)+6)%32))&h != 0 {
		m.StepsLeft = b - 1
		n = Fn3703(m, l0, l1, g, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if i&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) <= uint32(g) {
		goto b
	}
	i = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+i<<4)+11)))
	if o&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3703(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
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
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if l&64 == 0 {
		goto a
	}
	i = h
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k == 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	m.StepsLeft = b
	return l1 + 28
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto a
c:
	m.StepsLeft = b - 1
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, f, g, j, t, u, v, w, k, e, h, x int32
	var y, l, z, n, A, o, B, p, C, D, E, i int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 7 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		i = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		i = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E
a:
	m.StepsLeft = b
	return i + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto h
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n == 0 {
		goto f
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	f = s + d*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if j == 255 {
		goto c
	}
	t = j - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(t)
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d != u {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	if v-1 == d {
		goto l
	}
m:
	goto i
j:
	m.StepsLeft = b - 1
	Fn4447(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	k = 12
	e = d
	h = w + d*k - k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto d
	}
	e = e - 1
	h = h - 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[179])) = e
	goto m
d:
	goto o
g:
	m.StepsLeft = b
	return 0
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, h, i, o, j, e, p, q, r, s, f, t, u int32
	var v, g, w, x, y, z, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 7 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	g = Fn3740(m, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = x
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = z + 28
	goto f
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 10 {
		goto g
	}
	j = c
	e = h
h:
	if e == 0 {
		goto i
	}
	if e == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn2802(m, e)
	a = m.M
	b = m.StepsLeft
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8489454, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = o
	goto h
i:
	f = 8464064
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = r + 16
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3758(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3755(m, c, f, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 28
a:
	m.StepsLeft = b
	return 0
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 15 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3325(m, e, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 1
	goto b
}
func Fn3768(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3765(m, c, f, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
a:
	m.StepsLeft = b
	return 0
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 15 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3327(m, e, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 1
	goto b
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, e, f, j, k, l, c, n, g, o, p, q, r, s, h int32
	var t, u int32
	_, _ = k, p
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4361(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, c, f, n, x, o, g, p, d, e, y, q int32
	var z, A, r, h, s, i, j, B, C, D, E, F, t, G, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	if w == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return l1 + 28
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
d:
	k = *(*int32)(unsafe.Add(a, _consts[180]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|x)<<2)))
	if o == -1 {
		goto a
	}
	g = o + f
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == c {
		i = g
		goto b
	}
	d = g
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(y != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != z {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn6131(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		i = d
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto a
	}
	h = r + f
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != c {
		d = h
		e = s
		goto g
	}
	i = h
b:
	j = i
h:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = Fn4166(m, j, l, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	if F != 0 {
		goto f
	}
	t = D
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = t
	goto e
a:
	j = 0
	goto h
i:
	t = 0
	goto k
j:
	m.StepsLeft = b
	return 0
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, n, z, c, f, o, A, p, g, q, d, e, B, r int32
	var C, D, s, h, t, i, u, j, E, F, G, H, v, I, J, K int32
	var k, L, N, w, O, P int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if l == 0 {
		goto d
	}
	w = l
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O))) = w
	m.StepsLeft = b
	return l1 + 28
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
d:
	n = *(*int32)(unsafe.Add(a, _consts[180]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(o|A)<<2)))
	if p == -1 {
		goto a
	}
	g = p + f
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == c {
		i = g
		goto b
	}
	d = g
	e = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(B != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != C {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn6131(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		i = d
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto a
	}
	h = s + f
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != c {
		d = h
		e = t
		goto g
	}
	i = h
b:
	u = i
h:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E&8 == 0 {
		goto i
	}
	k = j
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	w = k
	goto e
a:
	u = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if F == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	I = Fn2511(m, j, v, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	if K != 0 {
		goto f
	}
	k = I
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	v = H
	goto l
m:
	m.StepsLeft = b
	return 0
}
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, e, c, o, f, p, g, q, h, r, i, j, s, t int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	k = l1
c:
	m.StepsLeft = b
	return k + 28
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto e
	}
	i = c
	j = g
f:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t
	goto c
d:
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return 0
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = r
	goto f
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d == 12 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = l0 + k
	if d == 10 {
		f = c
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4545(m, 8, 8479160, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3626(m, c, e, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p + 28
b:
	m.StepsLeft = a - 1
	Fn3508(m, f, g, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = l0 + i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, l, n, c, o, g, p, q, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + h
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	f = j + e*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if k&6 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn4337(m, l0+l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
a:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, d, l, e, n, o, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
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
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn3828(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + o
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto d
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, e, f, l, g, n, o, p, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 2 <= uint32(i) {
		goto a
	}
	h = l1 + 28
b:
	m.StepsLeft = b
	return h
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + k
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if f&65280 != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if n != 1 {
		h = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn2986(m, l0, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = b
	return o
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn3870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, c, p, e, q, f, r, s, t, d, u int32
	var g, v, h, w, x, y int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn4391(m, l0+i, l0+j, l0+k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4391(m, l0+l, l0+i, f)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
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
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn4391(m, l0+k, f, l0+l)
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
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn2963(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, j, v, k, l, n, w, c, e, x, y, z, o, A, p int32
	var B, q, r, f, C, D, g, E, s, F, G, t, H, u, I, J int32
	var i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (B|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == C {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	I = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	i = I
	goto b
m:
	if g != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if H != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) <= uint32(e) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = z + e<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A != 0 {
		g = o
		goto c
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		g = f
		goto c
	}
	goto k
n:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if F == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn3899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, h, j, w, k, l, n, x, c, e, y, z, A, o, B int32
	var p, C, q, r, f, D, E, g, F, s, G, H, t, I, u, J int32
	var K, i int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 4 {
		n = d
		goto d
	}
	if h == 10 {
		goto f
	}
	k = d
	l = h
g:
	if l == 4 {
		n = k
		goto d
	}
	m.StepsLeft = b
	return l1 + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p + (C|e)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto a
	}
	f = r + p
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == D {
		goto j
	}
k:
	q = f + 12
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = w
	goto g
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	J = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	i = J
	goto b
m:
	if g != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if I != 1 {
		i = t
		goto b
	}
	u = t
	goto e
c:
	goto m
a:
	g = 0
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) <= uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = A + e<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B != 0 {
		g = o
		goto c
	}
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E == 0 {
		g = f
		goto c
	}
	goto k
n:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if G == 1 {
		u = s
		goto e
	}
	i = s
	goto b
l:
	m.StepsLeft = b
	return 0
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, c, q, r, g, s, t, e, u, v, k, l, w, n, h int32
	var x, y, z, A, o, f, B, C, i, j, D int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 8 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto e
	}
	n = c
	h = k
f:
	switch h {
	case 0:
		o = 8464064
		goto b
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	f = A
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + C
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return D + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		i = g
		j = 6
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	i = g
	j = 262
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = w
	goto f
b:
	f = o
	goto a
h:
	o = 8477836
	goto b
g:
	f = 8481809
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = z + 16
	goto a
j:
	m.StepsLeft = b
	return 0
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, e, n, o, c, p, q, f, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503264, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = 262
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if r == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
e:
	m.StepsLeft = b
	return l1 + 28
a:
	d = 0
	m.StepsLeft = b - 1
	Fn4551(m, d, 8415872, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
c:
	f = 6
	goto d
}
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, f, C, D, g, b, E, d, F, G, H, h, i, j, I int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 1 {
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
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto k
	}
	h = 6
	i = b
l:
	j = l0 + E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c
	return I + 28
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	B = Fn4143(m, A)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if B != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+188))
	g = D
	goto j
h:
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	b = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+116))
	b = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+176))
	b = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+172))
	b = r
	goto a
c:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	b = p
	goto a
b:
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+164))
	b = n
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(f)+184))
	b = C
	goto a
k:
	m.StepsLeft = c - 1
	d = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		G = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(G)
		J = *(*int64)(unsafe.Add(a, _consts[129]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
		H = *(*int32)(unsafe.Add(a, _consts[130]))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
		h = 262
		i = d
		goto l
	}
	m.StepsLeft = c
	return 0
}
func Fn3947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, d, c, j, k, f, l, g, n, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn4099(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	if k != 0 {
		goto c
	}
	f = 8452849
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	m.StepsLeft = a - 1
	Fn4553(m, 8450125, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
c:
	f = 8496501
	goto d
e:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e + 1
	if c < e {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
		g = 1105199104
		h = 0
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e - 1
	if e <= c {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
		g = -1042284544
		h = 2097152
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn4073(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(i)>>(uint(j<<1+6)%32))&3 != 0 {
		m.StepsLeft = b - 1
		k = Fn3404(m, l0, l1)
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
	if g&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn4078(m *base.Module, l0 int32) {
	a := m.M
	var h, o, i, p, q, r, s, t, u, b, v, w, e, x, y, d int32
	var z, f, A, j, k, B, C, D, E, l, g, n, F, c, G int32
	var H int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[182]))))
	i = *(*int32)(unsafe.Add(a, _consts[183]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+h<<2)+2)))
	if p&128 == 0 {
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		if uint32(r) <= uint32(q) {
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
			*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(t)
			*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
			H = *(*int64)(unsafe.Add(a, uint32(l0)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(H, int64(32))
		}
	}
	u = *(*int32)(unsafe.Add(a, _consts[184]))
	b = *(*int32)(unsafe.Add(a, uint32(i+o<<2)))
	if b&65536 != 0 {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[185])))
		e = w
	} else {
		e = 0
	}
	if b&131072 != 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[185])))
		d = y + e*5
	} else {
		d = e
	}
	if uint32(b) < 262144 {
		c = d
	} else {
		if b&524288 != 0 {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
			f = d<<1 | base.B2i32(z != 0)
			A = *(*int32)(unsafe.Add(a, _consts[186]))
			if A != -1 {
				j = f + 2
			} else {
				j = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				k = j
			} else {
				k = f
			}
			c = k
		} else {
			if b&1048576 != 0 {
				B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				c = d<<1 | base.B2i32(uint32(B) < 13)
			} else {
				if b&262144 != 0 {
					C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
					D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[185])))
					c = D + d*5
				} else {
					if b&16777216 != 0 {
						E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						l = 1
						c = E&l | d<<(uint(l)%32)
					} else {
						if b&2097152 != 0 {
							g = d * 3
							n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
							if n != 34 {
								if n != 18 {
									c = g
								} else {
									c = g + 1
								}
							} else {
								c = g + 2
							}
						} else {
							if b&33554432 == 0 {
								c = d
							} else {
								F = *(*int32)(unsafe.Add(a, _consts[186]))
								c = d<<1 | base.B2i32(F != -1)
							}
						}
					}
				}
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+(c+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	return
}
func Fn4081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, E, r, s, t, e, f, g, h, F, G, u, v, i int32
	var H, I, d, w, x, J, y, z, A, j, k, l, n, K, L, B int32
	var C, o, N, O, P, D int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+256))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c == E {
		goto e
	}
	d = c
	w = p
f:
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	J = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d != J {
		goto a
	}
	y = 16
	z = l0 + y
	A = x + y
	if z == A {
		goto g
	}
	j = z
	k = A
	l = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	n = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[13]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[13]))))
	if B == C {
		j = j + n
		k = k + n
		l = l - n
		goto h
	}
	o = B - C
b:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return N
c:
	m.StepsLeft = b
	return D
e:
	r = 16
	s = l0 + r
	t = q + r
	if s == t {
		goto j
	}
	e = s
	f = t
	g = c
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto l
	}
	h = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))))
	if u == v {
		e = e + h
		f = f + h
		g = g - h
		goto k
	}
	i = u - v
d:
	if i == 0 {
		D = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = I
	w = H
	goto f
j:
	i = 0
	goto d
l:
	i = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
a:
	m.StepsLeft = b - 1
	O = Fn4115(m, l0, 0, 128)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	D = O
	goto c
g:
	o = 0
	goto b
i:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
m:
	m.StepsLeft = b
	return 0
}
func Fn4094(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, d, n, g, o, p, q, r, c, s, h, i, e, j int32
	var t, k int32
	b = *(*int32)(unsafe.Add(a, _consts[96]))
	if b == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 1 {
		goto e
	}
	i = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l0 != 0 {
		goto g
	}
h:
	if e != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(e)+4))
		return t + 16
	}
a:
	return 8581403
b:
	k = 8581403
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return k
d:
	if l0 != 0 {
		goto b
	}
	goto a
i:
	if l0 == 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		c = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if o&252 != 204 {
		c = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[187]))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	c = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = 1
	if uint32(h) < uint32((s-h)&255) {
		goto i
	}
	i = c
	goto f
g:
	if e != 0 {
		goto j
	}
	j = 8581403
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
j:
	j = 8550478
	goto k
}
func Fn4099(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, d, l, n, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		f = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d
	goto b
c:
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn4162(m, g, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn4128(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, l, c, d, h, i, n, o, p, q, r, j, k int32
	_, _ = o, q
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(b, uint32(e)+76))
	c = l0 + 56
	d = l
	h = f << 2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn4453(m, g, i, c-8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
f:
	j = 4
	k = h - j
	if k != 0 {
		c = c + 16
		d = d + j
		h = k
		goto c
	}
	goto b
d:
	m.StepsLeft = a - 1
	o = Fn4472(m, g, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
e:
	m.StepsLeft = a
	return
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, d, h, i, j, k, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[188]))
	if e != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = a - 1
	d = Fn4587(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(d))) = 107374182401
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn4464(m, 11252816, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 16
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a
	return l
d:
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8396151, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if e == 2147483647 {
		goto d
	}
	f = e
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, o, e, d, f, p, B, q, C, r, s, g, t, D, u int32
	var h, E, i, j, v, F, k, G, w, x, y, H, l, z, I, J int32
	var n int32
	A = m.G0
	c = A - 32
	m.G0 = c
	if l0 != 0 {
		goto g
	}
h:
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if f == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 1 {
		goto j
	}
	s = p
k:
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d != 0 {
		goto l
	}
m:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = D + 16
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if j == i {
		l = i
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F == 1 {
		y = v
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn4095(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 1 {
	case 0:
		y = k
		goto e
	case 1:
		goto n
	default:
		l = i
	}
d:
	z = l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4553(m, 8493237, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto p
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = J
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(l2 == o)|base.B2i32(l3 == o) != 0 {
		goto q
	}
	goto h
a:
	h = 8581403
	goto c
f:
	u = 8581403
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	h = u
	goto c
i:
	if d != 0 {
		goto f
	}
	goto a
r:
	if d == 0 {
		goto a
	}
	goto f
j:
	m.StepsLeft = b - 1
	q = Fn4095(m, f)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = 1
	if uint32(r) < uint32((C-r)&255) {
		goto r
	}
	s = q
	goto k
l:
	if g != 0 {
		goto s
	}
	t = 8581403
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto m
s:
	t = 8550478
	goto t
e:
	H = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = H + 16
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w != 0 {
		goto u
	}
	x = 8456567
v:
	z = x
	goto o
u:
	x = w + 16
	goto v
p:
	m.StepsLeft = b
	return 0
}
func Fn4145(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, n, c, g, u, v, o, p, w, q, d, e, f, x, h, i int32
	var j, k, y, z, r, s, l int32
	t = m.G0
	n = 16
	c = t - n
	m.G0 = c
	g = l0 + n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn6132(m, g, 92, v)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 10169616
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x == d {
		goto f
	}
g:
	e = e + 8
	goto e
c:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + w - p
	goto d
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(f != 0)
a:
	goto h
f:
	if q == f {
		goto i
	}
	h = q
	i = f
	j = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	k = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[13]))))
	if r == s {
		h = h + k
		i = i + k
		j = j - k
		goto j
	}
	l = r - s
b:
	if l == 0 {
		goto a
	}
	goto g
i:
	l = 0
	goto b
k:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
}
func Fn4147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, c int32
	var d int64
	_ = f
	b = 0
	e = 11252160
	base.MemoryCopy(m, l0, e, int32(56))
	*(*int64)(unsafe.Add(a, _consts[189])) = -1
	*(*int64)(unsafe.Add(a, _consts[190])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[191])) = 64
	*(*uint16)(unsafe.Add(a, _consts[192])) = uint16(b)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[193])) = d
	*(*int64)(unsafe.Add(a, _consts[194])) = d
	*(*int32)(unsafe.Add(a, _consts[195])) = -1
	f = 11252164
	g = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[196])) = l1
	if g != 0 {
		c = l0
	} else {
		c = b
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	return
}
func Fn4152(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, _consts[198]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[199]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[200]))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn4479(m, 11252240)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4476(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[198]))
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, _consts[198])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4476(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[199]))
	m.StepsLeft = a - 1
	Fn4610(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[199])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4476(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[200]))
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[200])) = 0
	goto g
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, l, n, o, p, g, b, h, i, j, d, k int32
	e = l1 + l3 + 2
	f = e&-8 + 24
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn4609(m, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 22
	b = o
c:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(h)
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	i = 1
	*(*int32)(unsafe.Add(c, uint32(b))) = i
	j = b + 17
	d = l1 + i
	if d != 0 {
		goto d
	}
e:
	k = l3 + 1
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	l = Fn4614(m, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = 150
		b = l
		goto c
	}
b:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, j, l0, d)
	goto e
f:
	base.MemoryCopy(m, d+j, l2, k)
	goto g
}
func Fn4180(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, j, k, l, g, h, n, o, p, q, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[201]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&16785408 == 8192 {
		goto b
	}
c:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	if l0 != 0 {
		goto d
	}
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if e&4096 != 0 {
		goto f
	}
	h = 62
g:
	m.StepsLeft = b - 1
	n = Fn4182(m, 0, h, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	p = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 201
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(r)
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f-6))))
	if j&2 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4181(m, 0, f-16, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = 4
	goto e
f:
	h = 111
	goto g
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn4184(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn4184(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn6223(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn4183(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, i, j, g, k, h, d, l int32
	c = *(*int32)(unsafe.Add(a, _consts[201]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e + 1
	f = *(*int32)(unsafe.Add(a, _consts[191]))
	if uint32(e) < uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = f << 2
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	g = Fn4611(m, j, f*112)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	h = g
c:
	d = h + e*28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	m.StepsLeft = b
	return d
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = i
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn4184(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn4184(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn6223(m, l0, c, 2)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn4245(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, d, i, e, j, k, l, g, n int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 3
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(h)
	if l1 == f {
		goto b
	}
	c = l1 + 12
	d = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(i) <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4246(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if k == 262 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4219(m, l0, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	c = c + 4
	d = d + 1
	goto c
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4253(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(g)
	goto e
}
func Fn4267(m *base.Module, l0 int32, l1 int32) int32 {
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
	if 7 <= uint32(o) {
		goto e
	}
f:
	c = c - 1
	g = g + (u<<1&n ^ 24)
	goto d
a:
	m.StepsLeft = b
	return f
e:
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
g:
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
	if 7 <= uint32(s) {
		goto h
	}
c:
	d = d - 1
	i = i + (x<<1&r ^ 24)
	goto g
i:
	if e == 0 {
		f = h
		goto a
	}
	goto f
b:
	goto i
h:
	if s != 7 {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4267(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = j
		goto b
	}
	goto c
	goto c
}
func Fn4278(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[201]))
	if e == d {
		f = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if n&64 != 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[202]))
	if g == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	f = base.B2i32(p&2 == 0)
b:
	h = f
e:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[202]))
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
	Fn4547(m, 64, 8403653, 0)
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
	Fn4547(m, 64, 8477132, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = base.B2i32(o != 0)
	goto e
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
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, k, l, n, o, p, e int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	switch d - 512 {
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
	f = Fn4305(m, l0, l1, l2, 1)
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
	o = Fn4234(m, l0, l1, l2, 0)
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
	l = Fn4231(m, l0, l1, l2, l3, 1)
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
	c = Fn4287(m, l0, l1, l2)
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
	h = Fn4285(m, l0, l1, l2, l3)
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
func Fn4284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, f, e, j, d, k, l, n, o, p, g int32
	var q, r, s int64
	h = *(*int32)(unsafe.Add(a, _consts[203]))
	i = *(*int32)(unsafe.Add(a, _consts[204]))
	c = h + l0*28
	f = 0
	e = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == e {
		*(*int32)(unsafe.Add(a, _consts[204])) = l0
		m.StepsLeft = b
		return f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if j != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[201]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+64))
	p = *(*int32)(unsafe.Add(a, uint32(c+16)))
	g = o + p*28
c:
	c = c + 28
	f = g
	e = e - 1
	goto a
b:
	m.StepsLeft = b - 1
	d = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
		q = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
		r = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(d))) = s
		g = d
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, g, e, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 173 {
		b = 1
	} else {
		b = 3
	}
	switch l2 - 1 {
	case 0:
		f = b + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
		return
	case 1:
		g = b<<1 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
		return
	case 2:
		e = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		i = h + b*3
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
		return
	case 3:
		j = b<<2 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
		return
	case 4:
		k = b*5 + c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
		return
	default:
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
		return
	}
}
func Fn4307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, d, k, l, n, o, p, f, q, g, r, s int32
	var t, u int32
	_ = t
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[201]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn4182(m, e, 198, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[201]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+120))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = o + p<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
a:
	if l1 == 3 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	t = Fn60(m, 11252420, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s | 4
	goto d
}
func Fn4310(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, t, u, v, i, w, h, j, x, f, d int32
	var y, k, l, n, g, o, z, A, B, C, D int32
	_, _ = u, C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	m.StepsLeft = b - 1
	q = Fn4216(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn4417(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn4216(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn6132(m, i, 92, w)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
b:
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i + x - j
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	l = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + g
	if uint32(o) < uint32(n+f) {
		goto g
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f))) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn4216(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto f
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, e, i, r, j, k int32
	if l2 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[205]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 3 < uint32(d) {
		goto a
	}
	c = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if uint32(h) < uint32(d) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if uint32(d) < uint32(o) {
		goto b
	}
	if d != h {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[206]))
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = e + q
	if i == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if g == r {
		goto c
	}
	e = e + 4
	goto i
d:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto d
b:
	c = c + 8
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p&16384 != 0 {
		goto b
	}
	goto h
e:
	if j != -1 {
		k = c
		goto d
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	goto k
c:
	j = e >> 2
	goto e
j:
	j = -1
	goto e
	goto c
}
func Fn4322(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, k, f, d, e, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[207]))
	if uint32(c) < 1073741824 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[209])))
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8580533, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[209])) = uint8(i)
	j = 257
	*(*uint16)(unsafe.Add(b, _consts[210])) = uint16(j)
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, _consts[208]))
	f = 131072
	if uint32(c) < uint32(f) {
		goto c
	}
	d = c + f
d:
	if 1073741824 <= uint32(d) {
		goto e
	}
	e = d
f:
	m.StepsLeft = a - 1
	l = Fn4617(m, k, e<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, _consts[207])) = e
		*(*int32)(unsafe.Add(b, _consts[208])) = l
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	d = c << 1
	goto d
e:
	e = 1073741824
	goto f
}
func Fn4338(m *base.Module, l0 int32) {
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
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 26 {
		goto c
	}
	g = c
	h = e
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k&15<<2)+uint32(_consts[211])))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if o&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = p
	goto d
}
func Fn4340(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, c, j, e, k, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(i != 10)|base.B2i32(d != 1) == 0 {
		goto b
	}
	f = d
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if e&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	g = c
	goto c
}
func Fn4341(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, h, e, o, c, d, p, i, q, f, g int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 7 {
		goto b
	}
	h = 262
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	f = d
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = l
		g = 775
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	f = e
	g = h
	goto a
e:
	base.MemoryCopy(m, i, e+16, c)
	goto f
}
func Fn4363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, f, j, k, l, n, g, o, d, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4486(m, d, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == h {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(i) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4449(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto b
e:
	d = c
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn4377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, f, e, j, n, o, k, p, q, r, s, l, c int32
	g = 3
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if uint32(d) < uint32(g) {
		c = g
		goto a
	}
	if d == 3 {
		c = 2
		goto a
	}
	if d == 10 {
		goto d
	}
	e = l1
	j = d
e:
	if j != 8 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	k = *(*int32)(unsafe.Add(b, uint32(o)+92))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	r = Fn4375(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto g
	}
	l = 3
h:
	c = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
f:
	m.StepsLeft = a
	return 0
d:
	h = 3
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if uint32(f) < uint32(h) {
		c = h
		goto a
	}
	if f == 3 {
		c = 2
		goto a
	}
	e = i + 8
	j = f
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	l = 2
	goto h
}
func Fn4412(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, F, ah, G, H, I, c, ai, aj, k, ak, l, al, J, n int32
	var am, r, e, K, L, N, O, s, P, Q, R, t, S, T, an, g int32
	var h, u, d, ao, o, ap, p, aq, U, q, ar, v, f, V, W, X int32
	var Y, w, Z, aa, ab, x, ac, ad, as, i, j, at, ae, y, z, A int32
	var B, au, av, af, ag, C, aw, ax int32
	D = *(*int32)(unsafe.Add(b, _consts[138]))
	if D != 0 {
		goto g
	}
	E = 28034768
	*(*int32)(unsafe.Add(b, _consts[138])) = E
	F = E
h:
	ah = *(*int32)(unsafe.Add(b, uint32(F)))
	if ah != 0 {
		goto i
	}
	aw = 0
	*(*uint8)(unsafe.Add(b, _consts[212])) = uint8(aw)
j:
	ax = 1
	*(*uint8)(unsafe.Add(b, _consts[213])) = uint8(ax)
e:
	m.StepsLeft = a
	return
g:
	F = D
	goto h
i:
	G = *(*int32)(unsafe.Add(b, _consts[138]))
	if G != 0 {
		goto k
	}
	H = 28034768
	*(*int32)(unsafe.Add(b, _consts[138])) = H
	I = H
l:
	m.StepsLeft = a - 1
	c = Fn6052(m, 14, I)
	b = m.M
	a = m.StepsLeft
	ai = 1
	*(*uint16)(unsafe.Add(b, _consts[212])) = uint16(ai)
	if c == 0 {
		goto e
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aj == 0 {
		goto m
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ak == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if al == 0 {
		g = l
		goto b
	}
	J = 3
	n = c + J
	if n&J == 0 {
		e = n
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if am == 0 {
		g = n
		goto b
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto b
	}
	e = r
a:
	K = e - 5
	L = e - 4
n:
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
		goto n
	}
	R = O
	t = s
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	an = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if an != 0 {
		R = T
		t = t + S
		goto o
	}
	g = T
b:
	h = g - c
p:
	u = 10170656
q:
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
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ao == 0 {
		goto r
	}
	o = d + 1
	if o&3 == 0 {
		f = o
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ap == 0 {
		i = o
		goto d
	}
	p = d + 2
	if p&3 == 0 {
		f = p
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aq == 0 {
		i = p
		goto d
	}
	U = 3
	q = d + U
	if q&U == 0 {
		f = q
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ar == 0 {
		i = q
		goto d
	}
	v = d + 4
	if v&3 != 0 {
		i = v
		goto d
	}
	f = v
c:
	V = f - 5
	W = f - 4
s:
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
		goto s
	}
	ab = Y
	x = w
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 1
	ad = ab + ac
	as = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if as != 0 {
		ab = ad
		x = x + ac
		goto t
	}
	i = ad
d:
	j = i - d
u:
	if c == d {
		goto v
	}
	at = base.B2i32(uint32(h) < uint32(j))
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
	B = 1
	au = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[13]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[13]))))
	if af == ag {
		y = y + B
		z = z + B
		A = A - B
		goto y
	}
	C = af - ag
f:
	if C != 0 {
		u = u + 4
		goto q
	}
	goto j
k:
	I = G
	goto l
m:
	h = 0
	goto p
r:
	j = 0
	goto u
v:
	C = 0
	goto f
w:
	ae = h
	goto x
z:
	C = base.B2i32(uint32(j) < uint32(h)) - at
	goto f
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	var i, j int64
	m.StepsLeft = b - 1
	c = Fn4590(m)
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
	d = Fn4596(m)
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
func Fn4442(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var k, g, h, i, j, c, d, e, l, n, o, p, q, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	g = 24
	h = k * g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + h
	c = j - 12
	d = l1*g - h
	e = j
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(e-16))))
			if l != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n - 1
				o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				p = *(*int32)(unsafe.Add(a, uint32(c+4)))
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(i+(o|p)<<2))) = q
			} else {
			}
			f = 24
			c = c - f
			d = d + f
			e = e - f
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn4450(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, l, f, n, g, h, o int32
	i = *(*int32)(unsafe.Add(b, _consts[179]))
	c = 4
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, _consts[15]))
	e = j + c
	k = *(*int32)(unsafe.Add(b, uint32(e-4)))
	if l0 == k {
		goto b
	}
c:
	c = c + 12
	d = d - 1
	goto a
b:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn4445(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[15]))
		h = c + g + 4
		o = *(*int32)(unsafe.Add(b, uint32(h)))
		*(*int32)(unsafe.Add(b, uint32(g+f*12)+8)) = o
		*(*int32)(unsafe.Add(b, uint32(h))) = f
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn4487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, p, y, q, f, r, c, d, z, g, A, h, i, j, s, t int32
	var u, k, v, l, w, n, x, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e+(p|y)<<2)))
	if q == -1 {
		goto a
	}
	f = q + e
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == l1 {
		o = f
		goto b
	}
	c = f
	d = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(z != p) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != A {
		goto c
	}
	h = 0
	if g == h {
		l = h
		goto d
	}
	i = d + 16
	j = l1 + 16
	s = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto g
	}
	l = t - u
d:
	if l == 0 {
		o = c
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == -1 {
		goto a
	}
	n = w + e
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != l1 {
		c = n
		d = x
		goto e
	}
	o = n
b:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
g:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto f
	}
	l = h
	goto d
}
func Fn4488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, k, e, l, f, n, g, h, c, o, p, d int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i&4 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + (n|l1)<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == -1 {
		goto a
	}
	c = h + f
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 == o {
		goto f
	}
c:
	g = c + 12
	goto e
b:
	m.StepsLeft = b
	return d
a:
	d = 0
	goto b
d:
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
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		d = c
		goto b
	}
	goto c
	goto c
}
func Fn4490(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var i, c, j, g, d, k, l, h, e, n, o, f int32
	i = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if j&4 != 0 {
		goto c
	}
	h = 8
	e = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n+h))))
	if o != 0 {
		goto b
	}
	h = h + 24
	e = e + 1
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
c:
	g = 8
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == c {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k+g))))
	if l == 0 {
		g = g + 16
		d = d + 1
		goto e
	}
	f = d
	goto a
b:
	f = e
	goto a
	goto b
}
func Fn4491(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, d, e, i, l, n, f, g, j, o, p, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 != 0 {
		goto c
	}
	f = c
	g = c*24 - 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	j = f - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+g))))
	if p == 0 {
		f = j
		g = g - 24
		goto d
	}
	h = j
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return
a:
	h = c
	goto b
c:
	d = c
	e = c<<4 - 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	i = d - 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+e))))
	if n == 0 {
		d = i
		e = e - 16
		goto e
	}
	h = i
	goto b
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, n, d, e, j, o, p, f, g, k, q, r, h, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(c) < uint32(i) {
		goto c
	}
	l = -1
d:
	m.StepsLeft = a
	return l
c:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&4 != 0 {
		goto e
	}
	f = c
	g = c*24 - 16
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	k = f - 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+g))))
	if r == 0 {
		f = k
		g = g - 24
		goto f
	}
	h = k
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	l = 0
	goto d
a:
	h = i
	goto b
e:
	d = c
	e = c<<4 - 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = d - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	if p == 0 {
		d = j
		e = e - 16
		goto g
	}
	h = j
	goto b
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, l, c, n, d, o, e, p, f, g, q int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if h&4 != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	m.StepsLeft = a - 1
	Fn4502(m, l0, 5, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 26 {
		goto f
	}
	f = l0
	g = d
g:
	if g&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4321(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4436(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4478(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if o&2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = e
	g = p
	goto g
}
func Fn4518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, d, f, k, l, n, o, g, c, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d&-8 + 24
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = 22
	c = n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g | e&512
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(p)
	m.StepsLeft = b
	return c
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i - 1
	goto b
c:
	m.StepsLeft = b - 1
	k = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = 150
		c = k
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, l0+16, d)
	goto g
}
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, g, e, f, h int32
	d = l1 + l3 + l5
	m.StepsLeft = a - 1
	b = Fn4609(m, d&-8+24)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	e = b + 16
	if l1 != 0 {
		base.MemoryCopy(m, e, l0, l1)
	} else {
	}
	f = l1 + e
	if l3 != 0 {
		base.MemoryCopy(m, f, l2, l3)
	} else {
	}
	if l5 != 0 {
		base.MemoryCopy(m, f+l3, l4, l5)
	} else {
	}
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(e+d))) = uint8(h)
	m.StepsLeft = a
	return b
}
func Fn4525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, k, f, l, g, h, n, o, p, e int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[214]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = n
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	o = Fn4620(m, 8581403, 0)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	e = d
	goto a
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var j, v, w, x, y, k, l, e, f, z, A, n, o, p, q, c int32
	var g, B, d, C, D, E, F, r, h, G, s, t, u, i, H, I int32
	var J int32
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	j = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&30671 == 0) != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if v != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	if base.B2i32(y != 0) == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[216]))
	if k != 0 {
		goto g
	}
	l = 11252760
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto j
	}
k:
	l = e + 32
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = u
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	i = x
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, _consts[217]))
	if p == -1 {
		goto n
	}
	s = p
o:
	t = s
p:
	i = t
	goto b
g:
	n = k
q:
	o = n
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(f)+100))
	n = A
	goto q
i:
	o = 0
	goto d
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 1 {
		goto r
	}
	goto k
n:
	q = 11252760
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto u
	}
v:
	q = c + 32
	goto s
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	if D == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if E != 149 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[218]))
	if r != 0 {
		h = r
		goto e
	}
c:
	h = d
e:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = G
	goto o
t:
	t = 0
	goto p
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 1 {
		goto w
	}
	goto v
x:
	C = *(*int32)(unsafe.Add(a, uint32(g)+64))
	h = C
	goto e
l:
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto m
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, e, n, o, p int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	g = *(*int32)(unsafe.Add(b, _consts[46]))
	if g != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4547(m, 1, 8435481, c)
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
	h = *(*int32)(unsafe.Add(b, _consts[219]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	m.StepsLeft = a - 1
	i = Fn4525(m, c+8, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, _consts[96]))
	if k == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[215])))
	if l&1 != 0 {
		goto b
	}
	if l0 != 0 {
		goto e
	}
	e = h
f:
	m.StepsLeft = a - 1
	Fn2776(m, e, d, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	e = l0
	goto f
}
func Fn4556(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, j, k, l, n, d, f, w, e, x, y int32
	var z, A, o, g, B, p, q, h, i, C, D, E int32
	_ = C
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if s != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	if base.B2i32(v != 0) == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn4103(m)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	k = 8519145
g:
	l = *(*int32)(unsafe.Add(a, _consts[217]))
	if l == -1 {
		goto h
	}
	p = l
i:
	q = p
j:
	h = k
	i = q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	C = Fn4526(m, c+12, 8434949, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return E
d:
	t = *(*int32)(unsafe.Add(a, _consts[35]))
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	h = t + 16
	i = u
	goto b
e:
	h = 8449684
	i = 0
	goto b
f:
	k = j + 16
	goto g
h:
	n = 11252760
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto n
	}
o:
	n = d + 32
	goto l
p:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	if y == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if z != 149 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[218]))
	if o != 0 {
		g = o
		goto c
	}
a:
	g = e
c:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = B
	goto i
m:
	q = 0
	goto j
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 1 {
		goto p
	}
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(f)+64))
	g = x
	goto c
k:
	m.StepsLeft = b
	return 0
}
func Fn4570(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, f, i, j, e, k, l, n, o, g, p, q int32
	_ = l
	h = m.G0
	d = h - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+148))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f-i) < uint32(l0) {
		goto b
	}
c:
	m.StepsLeft = b - 1
	e = Fn6155(m, l0)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	k = *(*int32)(unsafe.Add(a, uint32(c)+220))
	m.StepsLeft = b - 1
	l = Fn4464(m, k, int32(uint32(e)>>3), d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = o + l0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.G0 = d + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn4572(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4571(m, c, 8559299, f, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if j == 0 {
		goto e
	}
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn4604(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, e, d, l, f, n int32
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == j {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - e
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l ^ (base.I32_rotr(d, int32(24))&f | base.I32_rotr(d&f, e))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	m.StepsLeft = b
	return
}
func Fn4605(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l int32
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 32
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b
	return
}
func Fn4606(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l int32
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 48
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	m.StepsLeft = b
	return
}
func Fn4607(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, e, l int32
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if c == i {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j - 160
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = k ^ (base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	m.StepsLeft = b
	return
}
func Fn4622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, j, k, l, f, g int32
	c = *(*int32)(unsafe.Add(a, _consts[220]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(l0) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l0
b:
	g = 0
c:
	m.StepsLeft = b
	return g
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if uint32(l0) < uint32(d-h<<21) {
		g = -1
		goto c
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+164))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = i
	m.StepsLeft = b - 1
	Fn4568(m, c, e, 2097152)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = k - 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f = l - 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	if uint32(l0) < uint32(f) {
		goto d
	}
	goto b
e:
	m.StepsLeft = b
	return 0
}
func Fn4628(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, o, p, q, e, f, g, h, i, r, s, j int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[220]))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+216))
		n = *(*int32)(unsafe.Add(a, uint32(b)+212))
		o = *(*int32)(unsafe.Add(a, uint32(b)+200))
		p = *(*int32)(unsafe.Add(a, uint32(b)+204))
		q = *(*int32)(unsafe.Add(a, uint32(b)+208))
		e = q
		f = o
		g = p
		h = l
		i = n
	} else {
		e = d
		f = d
		g = d
		h = d
		i = d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	r = Fn4567(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = c
		return 0
	}
	if e|g|f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
		j = 1
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c
	return r
}
func Fn4662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, j, h, c, i, k, d, e, f, l, n, o int32
	g = 0
	j = *(*int32)(unsafe.Add(b, _consts[221]))
	if g < j {
		goto a
	}
	h = g
b:
	c = g
	i = 10181840
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != h {
		goto d
	}
	d = h
e:
	e = l0
	f = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < f {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[222])))
	o = n | e
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	m.StepsLeft = a
	return d + 1
a:
	h = j
	goto b
h:
	c = c + 1
	i = i + 4
	goto c
d:
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	if k < l0 {
		goto h
	}
	d = c
	goto e
g:
	l = e&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(l)
	e = int32(uint32(e) >> 6)
	f = f - 1
	goto f
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		if b != l2 {
			e = b + (l0 + 20)
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			h = int32(*(*uint8)(unsafe.Add(c, uint32(b+(l1+f+512)))))
			i = g | (h ^ -1)
			*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(i)
			b = b + 1
			continue
		}
		break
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
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, c, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto b
	}
c:
	if l2 == 0 {
		goto d
	}
	if base.B2i32(b == 0)|base.B2i32(b != l3-16) != 0 {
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
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 - (g + h)
	goto c
d:
	e = l3
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2147090432
	d = l3 + 16
	c = l3
	goto e
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var f, g, a, c, h, i, j, k, e int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	a = l0
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = a + 1
	if l1-c < 2 {
		e = f
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch h - 91 {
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
	if g != h {
		a = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if k != 93 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	e = 1
b:
	m.StepsLeft = d
	return e
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j == g {
		e = f
		goto b
	}
	goto c
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i&254 == 92 {
		a = a + 2
		goto a
	}
	goto c
	goto c
}
func Fn4686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, p, k, d, l, n, o, e, f, c, g, q int32
	_, _ = p, q
	h = *(*int32)(unsafe.Add(b, uint32(l5)))
	if h != 0 {
		i = 0
		j = h - 1
		*(*int32)(unsafe.Add(b, uint32(l4)+152)) = j
		*(*int32)(unsafe.Add(b, uint32(l4)+148)) = i
		m.StepsLeft = a - 1
		p = Fn4692(m, l0, l1, l2, l3, l4, i, j)
		b = m.M
		a = m.StepsLeft
	} else {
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
		if l != -1 {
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
			if c == -1 {
				g = k
			} else {
				g = c - 1
			}
			*(*int32)(unsafe.Add(b, uint32(l4)+152)) = g
			*(*int32)(unsafe.Add(b, uint32(l4)+148)) = e
			m.StepsLeft = a - 1
			q = Fn4692(m, l0, l1, l2, l3, l4, e, g)
			b = m.M
			a = m.StepsLeft
			d = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn4735(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, o, C, c, D, h, E, i, F, p, j, G, k, d, q int32
	var r, s, t, l, u, v, w, n, x, y, H, f, e, g, I, z int32
	var J int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[223]))
	if uint32(o) <= 5 {
		goto d
	}
	c = 8439109
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if D == 0 {
		goto f
	}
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
	p = 3
	j = c + p
	if j&p == 0 {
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
a:
	q = d - 5
	r = d - 4
g:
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
		goto g
	}
	w = t
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if H != 0 {
		w = y
		n = n + x
		goto h
	}
	f = y
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	z = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(e+z))) = uint8(J)
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[224])))
	c = C
	goto e
f:
	e = 0
	goto i
k:
	base.MemoryCopy(m, z, c, e)
	goto l
}
func Fn4748(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, f, k, l int32
	m.StepsLeft = a - 1
	Fn4476(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[225]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[226]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[227]))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, _consts[228]))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn4476(m, 11255184)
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
	m.StepsLeft = a - 1
	Fn4648(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[225])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4648(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[226])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4648(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[227])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4696(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[228])) = 0
	goto i
}
func Fn4753(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4754(m, f, l1, 467, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 26) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn4756(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, c, o, f, p, g, h, i, d, j, k, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 1 {
		goto b
	}
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 6 {
		goto c
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4754(m, f, l1, 470, k, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == 127)|base.B2i32(uint32(j) < 32) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn4761(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, j, r, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 1 {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4754(m, f, l1, 475, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(j-33) <= 93 {
		goto g
	}
	k = 1
h:
	if k == 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	r = Fn6037(m, j)
	b = m.M
	a = m.StepsLeft
	k = r
	goto h
}
func Fn4764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, j, p int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4754(m, f, l1, 478, 1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn2806(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2807(m, 1, c, c, c, c)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) != 0 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn4798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, S, T, A, B, j, C, U, d, D, V, e, k, l, n, E int32
	var f, o, p, F, q, G, H, I, W, r, X, c, J, K, Y, g int32
	var L, Z, h, s, t, u, N, i, v, w, O, x, P, Q, R, aa int32
	var y int32
	_, _ = V, Z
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
			U = *(*int32)(unsafe.Add(a, uint32(C)))
			d = j & 7
			D = d << (uint(A) % 32)
			V = base.B2i32(uint32(d) < 4)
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
				f = l1 << (uint(D-32) % 32)
			}
			o = (int32(uint32(f)>>1)^f)&572662306*3 ^ f
			p = (int32(uint32(o)>>2)^o)&202116108*5 ^ o
			F = 4
			q = (int32(uint32(p)>>(uint(F)%32))^p)&15728880*17 ^ p
			G = (int32(uint32(q)>>8)^q)&65280*257 ^ q
			H = 16
			*(*int32)(unsafe.Add(a, uint32(C))) = U ^ (E&65535 | G<<(uint(H)%32))
			I = l0 + (j|F)&-4
			W = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = W ^ (G&-65536 | int32(uint32(E)>>(uint(H)%32)))
			if 0 <= base.I32_extend8_s(l1) {
				c = B - 1
			} else {
				r = B - 1
				X = *(*int32)(unsafe.Add(a, uint32(l0)+204))
				if r != X {
					c = r
				} else {
					m.StepsLeft = b - 1
					Fn4796(m, l0)
					a = m.M
					b = m.StepsLeft
					c = r
				}
			}
			J = 128
			K = l0 + c&-8
			Y = *(*int32)(unsafe.Add(a, uint32(K)))
			g = c & 7
			L = g << 3
			Z = base.B2i32(uint32(g) < 4)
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
				i = J << (uint(L-32) % 32)
			}
			v = (int32(uint32(i)>>1)^i)&572662306*3 ^ i
			w = (int32(uint32(v)>>2)^v)&202116108*5 ^ v
			O = 4
			x = (int32(uint32(w)>>(uint(O)%32))^w)&15728880*17 ^ w
			P = (int32(uint32(x)>>8)^x)&65280*257 ^ x
			Q = 16
			*(*int32)(unsafe.Add(a, uint32(K))) = Y ^ (N&65535 | P<<(uint(Q)%32))
			R = l0 + (c|O)&-4
			aa = *(*int32)(unsafe.Add(a, uint32(R)))
			*(*int32)(unsafe.Add(a, uint32(R))) = aa ^ (P&-65536 | int32(uint32(N)>>(uint(Q)%32)))
			m.StepsLeft = b - 1
			Fn4796(m, l0)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967296
			y = 0
		}
	}
	m.StepsLeft = b
	return y
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, k, x, y, l, L, N, c, g, d, r, s, n, o, z, i int32
	var O, A, B, C, D, E, P, t, Q, F, u, R, S, e, h, f int32
	var v, w, p, q, G, j, T, H, I, J, U int32
	K = m.G0
	k = K - 16
	m.G0 = k
	x = 3
	y = l2 << (uint(x) % 32)
	l = int32(uint32(y) >> (uint(x) % 32))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if L != 0 {
		D = 1
	} else {
		N = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(N) >> 3)
		g = l1
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l) <= uint32(d) {
				D = 0
				break
			}
			r = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			s = l - d
			if r|base.B2i32(uint32(s) < uint32(c)) == 0 {
				n = g
				o = 0 - d
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l+o) {
						m.StepsLeft = a - 1
						Fn4793(m, l0, n, 0, c)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn4796(m, l0)
						b = m.M
						a = m.StepsLeft
						n = n + c
						o = o - c
						continue
					}
					break
					break
				}
				g = n
				d = 0 - o
				continue
			}
			z = c - r
			if uint32(s) < uint32(z) {
				i = s
			} else {
				i = z
			}
			m.StepsLeft = a - 1
			Fn4793(m, l0, g, r, i)
			b = m.M
			a = m.StepsLeft
			O = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			A = O + i
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = A
			B = g + i
			C = d + i
			if c != A {
				g = B
				d = C
				continue
			}
			m.StepsLeft = a - 1
			Fn4796(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			g = B
			d = C
			continue
			break
		}
	}
	E = y & 7
	if D|base.B2i32(E == 0) != 0 {
	} else {
		P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
		t = P << (uint(E) % 32)
		Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
		F = int32(int64(t) | int64(Q))
		if uint32(t) <= 255 {
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(F)
		} else {
			*(*uint8)(unsafe.Add(b, uint32(k)+15)) = uint8(F)
			u = 1
			R = *(*int32)(unsafe.Add(b, uint32(l0)+208))
			if R != 0 {
			} else {
				S = *(*int32)(unsafe.Add(b, uint32(l0)+200))
				e = int32(uint32(S) >> 3)
				h = k + 15
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(u) <= uint32(f) {
						break
					}
					v = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					w = u - f
					if v|base.B2i32(uint32(w) < uint32(e)) == 0 {
						p = h
						q = 0 - f
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if uint32(e) <= uint32(u+q) {
								m.StepsLeft = a - 1
								Fn4793(m, l0, p, 0, e)
								b = m.M
								a = m.StepsLeft
								m.StepsLeft = a - 1
								Fn4796(m, l0)
								b = m.M
								a = m.StepsLeft
								p = p + e
								q = q - e
								continue
							}
							break
							break
						}
						h = p
						f = 0 - q
						continue
					}
					G = e - v
					if uint32(w) < uint32(G) {
						j = w
					} else {
						j = G
					}
					m.StepsLeft = a - 1
					Fn4793(m, l0, h, v, j)
					b = m.M
					a = m.StepsLeft
					T = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					H = T + j
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = H
					I = h + j
					J = f + j
					if e != H {
						h = I
						f = J
						continue
					}
					m.StepsLeft = a - 1
					Fn4796(m, l0)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
					h = I
					f = J
					continue
					break
				}
			}
			U = int32(uint32(t) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(U)
		}
	}
	m.G0 = k + 16
	m.StepsLeft = a
	return
}
func Fn4842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, h, N, O, P, aN, aO, aP, aQ, aR, aS, aT, aU, Q, R, S int32
	var T, U, V, W, X, p, q, r, s, t, u, v, Y, Z, aa, ab int32
	var ac, ad, w, ae, j, af, ag, f, g, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, k, K, l, L, c, d, ah, ai, aj, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, i, n, o, aV int32
	var aW, aX, aY, aZ int32
	var a0 int64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aM != 0 {
		h = -32
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 0 {
				N = *(*int32)(unsafe.Add(a, uint32(l1+73+h+32)))
				O = 16711935
				*(*int32)(unsafe.Add(a, uint32(l1+h - -64))) = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
				h = h + 4
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn4841(m, l1)
		a = m.M
		b = m.StepsLeft
		P = 32
		m.StepsLeft = b - 1
		Fn6129(m, l1+P, P)
		a = m.M
		b = m.StepsLeft
	} else {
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
	p = aO
	q = aP
	r = aQ
	s = aR
	t = aS
	u = aT
	v = aU
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
	ad = X
	w = aN
	ae = Q
	j = 0
	af = R
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if j != 8 {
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
			E = Y
			F = Z
			G = aa
			H = ab
			I = ac
			J = ad
			k = -16
			K = w
			l = ae
			L = af
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if k != 0 {
					c = 255
					d = 2
					ah = *(*int32)(unsafe.Add(a, uint32(g+l&c<<(uint(d)%32))))
					ai = ah ^ L
					aj = *(*int32)(unsafe.Add(a, uint32(g+ai&c<<(uint(d)%32))))
					ak = aj ^ E
					al = *(*int32)(unsafe.Add(a, uint32(f+ak&c<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
					am = al ^ F
					an = *(*int32)(unsafe.Add(a, uint32(f+am&c<<(uint(d)%32))))
					ao = an ^ G
					ap = *(*int32)(unsafe.Add(a, uint32(g+ao&c<<(uint(d)%32))))
					aq = ap ^ H
					ar = *(*int32)(unsafe.Add(a, uint32(g+aq&c<<(uint(d)%32))))
					as = ar ^ I
					at = *(*int32)(unsafe.Add(a, uint32(f+as&c<<(uint(d)%32))))
					au = at ^ J
					av = *(*int32)(unsafe.Add(a, uint32(f+au&c<<(uint(d)%32))))
					aw = av ^ D
					ax = *(*int32)(unsafe.Add(a, uint32(g+aw&c<<(uint(d)%32))))
					ay = ax ^ C
					az = *(*int32)(unsafe.Add(a, uint32(g+ay&c<<(uint(d)%32))))
					aA = az ^ B
					aB = *(*int32)(unsafe.Add(a, uint32(f+aA&c<<(uint(d)%32))))
					aC = aB ^ A
					aD = *(*int32)(unsafe.Add(a, uint32(f+aC&c<<(uint(d)%32))))
					aE = aD ^ z
					aF = *(*int32)(unsafe.Add(a, uint32(g+aE&c<<(uint(d)%32))))
					aG = aF ^ y
					aH = *(*int32)(unsafe.Add(a, uint32(g+aG&c<<(uint(d)%32))))
					aI = aH ^ x
					aJ = *(*int32)(unsafe.Add(a, uint32(f+aI&c<<(uint(d)%32))))
					aK = aJ ^ (ah ^ K)
					aL = *(*int32)(unsafe.Add(a, uint32(f+aK&c<<(uint(d)%32))))
					x = base.I32_rotr(aL^aI, e)
					y = base.I32_rotr(aJ^aG, e)
					z = base.I32_rotr(aH^aE, e)
					A = base.I32_rotr(aF^aC, e)
					B = base.I32_rotr(aD^aA, e)
					C = base.I32_rotr(aB^ay, e)
					D = base.I32_rotr(az^aw, e)
					E = base.I32_rotr(an^ak, e)
					F = base.I32_rotr(ap^am, e)
					G = base.I32_rotr(ar^ao, e)
					H = base.I32_rotr(at^aq, e)
					I = base.I32_rotr(av^as, e)
					J = base.I32_rotr(ax^au, e)
					k = k + 4
					K = base.I32_rotr(aK, e)
					l = base.I32_rotr(l^aj^aL, e)
					L = base.I32_rotr(al^ai, e)
					continue
				}
				break
				break
			}
			p = x
			q = y
			r = z
			s = A
			t = B
			u = C
			v = D
			Y = E
			Z = F
			aa = G
			ab = H
			ac = I
			ad = J
			w = K
			ae = l
			j = j + 1
			af = L
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v ^ X
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u ^ W
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t ^ V
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s ^ U
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r ^ T
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q ^ S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p ^ R
	*(*int32)(unsafe.Add(a, uint32(l1))) = w ^ Q
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 32 {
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
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(108))
	m.StepsLeft = b
	return
}
func Fn4897(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var f, h, c, g int32
	var d, i, j, k, e int64
	f = 0
	if l0 == f {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if i == l1 {
		goto c
	}
d:
	c = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 192 {
		goto f
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != e)
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 1
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 10372544
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 16
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if h == 0 {
		goto g
	}
	goto d
f:
	g = c + (l0 - -64)
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = j - l1
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(g))) = k + l1
	c = c + 16
	goto e
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	e := m.StepsLeft
	a := m.M
	var w, c, d, j, k, l int32
	var f, x, y, g, n, z, A, h, b, o, p, i, q, r, s, t int64
	var u, B, v int64
	w = m.G0
	c = w - 16
	m.G0 = c
	f = l2
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if d != 64 {
			j = l1 + d
			k = 8
			x = *(*int64)(unsafe.Add(a, uint32(j+k)))
			l = l0 + d
			y = *(*int64)(unsafe.Add(a, uint32(l+k)))
			g = x ^ y
			n = 0
			z = *(*int64)(unsafe.Add(a, uint32(j)))
			A = *(*int64)(unsafe.Add(a, uint32(l)))
			h = z ^ A
			b = 32
			o = int64(uint64(h) >> (uint(b) % 64))
			p = int64(uint64(g) >> (uint(b) % 64))
			i = 4294967295
			q = h & i
			r = g & i
			s = q * r
			t = int64(uint64(s)>>(uint(b)%64)) + q*p
			u = r*o + t&i
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = g*n + n*h + o*p + int64(uint64(t)>>(uint(b)%64)) + int64(uint64(u)>>(uint(b)%64))
			*(*int64)(unsafe.Add(a, uint32(c))) = s&i | u<<(uint(b)%64)
			B = *(*int64)(unsafe.Add(a, uint32(c)+8))
			f = B ^ g*h + f
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	v = (int64(uint64(f)>>37) ^ f) * 1609587791953885689
	m.StepsLeft = e
	return int64(uint64(v)>>32) ^ v
}
func Fn4930(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, j, k, u, v, w, d, e, h, x, l, y, z, A, B int32
	var n, o, C, p, q, D, E, f, g, i, F, r, G, H, I, J int32
	var s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	k = 2
	u = int32(uint32(j) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	w = v<<3&56 | j<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(w)
	d = c + 8
	e = l1 + 32
	h = k
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto c
	}
	o = 118
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(uint32(C)>>3) & 127
	if uint32(p) < uint32(o) {
		goto d
	}
	q = 246
e:
	m.StepsLeft = b - 1
	Fn4920(m, l1, 10374768, q-p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4920(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = l0
	g = l1
	i = 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(z)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(B)
	n = 4
	d = d + n
	e = e + n
	h = h - l
	goto b
d:
	q = o
	goto e
a:
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	r = 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(J)
	s = 4
	f = f + s
	g = g + s
	i = i - r
	goto f
}
func Fn4962(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, d, e, o, f, g, p, q, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[232]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	k = Fn2837(m, i, 8522544, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, e, f+g, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4988(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + 4
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(n) {
		i = d
		j = e
		k = g
		goto d
	}
	f = e
e:
	m.StepsLeft = a - 1
	Fn4634(m, l0, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = h
	j = f
	k = p
d:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = j
	c = c + 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	f = 4
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		if c != l1<<2 {
			a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
			k = a - 48
			if uint32(k&255) <= 9 {
				i = k
			} else {
				if uint32((a-65)&255) <= 5 {
					i = a - 55
				} else {
					if 6 <= uint32((a-97)&255) {
						l = -1
					} else {
						l = a - 87
					}
					i = l
				}
			}
			e = d - 1
			f = c + 4
			h = int32(int64(i<<(uint(c)%32)) | int64(g))
			d = e
			c = f
			g = h
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return g
}
func Fn5018(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn2846(m, l1, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l0
	*(*int32)(unsafe.Add(a, uint32(d-12))) = l0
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
func Fn5025(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, k, l, f, n, o, p, g, q, d, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if j == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-32)))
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
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto a
	}
	goto b
	goto b
}
func Fn5028(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, l, e, n, o, p, f, g, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if j == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c-32)))
	f = p + 48
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5018(m, g, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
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
e:
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[233]))
	if k == l {
		goto a
	}
	goto c
	goto c
}
func Fn5031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, f, g, k, l, h, n, o, d, p, e, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if f == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if o != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	Fn2463(m, l1, f, e, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto e
	}
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(c-32)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn5036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5040(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, e, l, f, n, g, o, p, q, h, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto c
	}
d:
	g = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b - 1
	Fn5041(m, l0, l1, o, 0, f, g, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto h
	}
	goto j
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&12582912 != 4194304 {
		g = 4
		goto e
	}
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = q
	goto g
}
func Fn5051(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[233]))
	if j == k {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	Fn5052(m, l1, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, o, p, c, E, h, F, i, G, q, j, H, k, d int32
	var r, s, t, u, l, v, w, x, n, y, z, I, f, e, g, J int32
	var A, K int32
	_ = C
	B = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	C = Fn2846(m, l0, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o-16))) = l1
	*(*int64)(unsafe.Add(a, uint32(o-12))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto d
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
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
a:
	r = d - 5
	s = d - 4
e:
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
		goto e
	}
	x = u
	n = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		x = z
		n = n + y
		goto f
	}
	f = z
b:
	e = f - c
g:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto h
	}
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	e = 0
	goto g
h:
	base.MemoryCopy(m, A, c, e)
	goto i
}
func Fn5059(m *base.Module, l0 int32, l1 int32) {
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
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i-32)))
	c = *(*int32)(unsafe.Add(b, uint32(j)+192))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if k&64 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5060(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = c - 48
	m.StepsLeft = a - 1
	Fn5060(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = a - 1
	Fn5061(m, e, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[235]))
	m.StepsLeft = b - 1
	i = Fn2846(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l0
	*(*int64)(unsafe.Add(a, uint32(c-12))) = 4294967296
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l&64 != 0 {
		g = 6
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
}
func Fn5063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, q, r, g, s, d, h, i, j, f, t int32
	var u, v, e, w int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-32)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g == 0 {
		goto f
	}
	f = g
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if t != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
a:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	Fn2776(m, p, 8438707, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	e = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if h != 0 {
		d = h
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	f = d
	goto g
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
	goto j
}
func Fn5073(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, e, f, n, o, g, p, h, i, j, q, r, d, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	j = Fn5050(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if r != 0 {
		goto d
	}
	d = 0
e:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5061(m, i, j, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
c:
	f = *(*int32)(unsafe.Add(b, _consts[46]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8408976, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[233]))
	if n == o {
		goto g
	}
	goto i
d:
	d = c - 32
	goto e
f:
	m.StepsLeft = a - 1
	Fn5060(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, g, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p&33554431 == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn5078(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[233]))
	if l == n {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn5079(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, e, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j-16)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if f&2097152 != 0 {
		goto c
	}
	if f&262141 == 128 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
f:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d != 0 {
		goto h
	}
i:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return
h:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[233]))
	if k == l {
		goto f
	}
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	g = 3
	goto e
}
func Fn5084(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, c, l, n, o, p, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	Fn5041(m, l0, l1, n, o+1, l, 32, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[233]))
	if i == j {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+100))
	g = q
	goto d
}
func Fn5087(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, r, h, s, e, t, u, v, w, i, j int32
	var x, y, c, f, z, A, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 1 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+64))
	c = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(f-63))&base.B2i32(f != 164) == 0 {
		goto f
	}
g:
	c = c + 28
	goto e
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[233]))
	if q == r {
		goto a
	}
	goto j
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if u&4 != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto l
	}
	i = 2
m:
	j = i
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return
k:
	j = 2
	goto n
l:
	i = 3
	goto m
o:
	if k != 0 {
		goto p
	}
	l = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
r:
	if f == 64 {
		goto s
	}
	k = 0
t:
	goto o
f:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z == x+1 {
		goto r
	}
	goto g
s:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = A
	goto t
p:
	l = 3
	goto q
}
func Fn5088(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, p, f, q, r, s int32
	var t, u, v, w int32
	_, _ = q, v
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn5089(m, l1, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if s != 11 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn4107(m, l1, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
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
d:
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[233]))
	if j == k {
		goto b
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(b, _consts[233]))
	f = 0
	m.StepsLeft = a - 1
	q = Fn2795(m, p, f, 8478282, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, k, l, n, o, p, c, f, q, r, d, g, s, h int32
	var t int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+64))
	c = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(f-63))&base.B2i32(f != 164) == 0 {
		goto d
	}
e:
	c = c + 28
	goto c
a:
	m.StepsLeft = b
	return -1
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if j&4 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn2918(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
f:
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
i:
	if f == 64 {
		goto j
	}
	d = 0
k:
	goto f
d:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == o+1 {
		goto i
	}
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = r
	goto k
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	goto h
}
func Fn5095(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, n, o, f, p, g, q, r, h int32
	var s int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if d == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	g = Fn5096(m, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[233]))
	if n == o {
		goto a
	}
	goto h
e:
	h = 6
	goto f
}
func Fn5098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, f, n, o, g, p, d, h, q, i, e int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&2097152 != 0 {
		goto d
	}
	h = 2
	if d&31457279 == 0 {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q != 0 {
		e = h
		goto a
	}
	if d&32768 != 0 {
		goto e
	}
	i = 3
f:
	e = i
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
h:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, _consts[46]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8408976, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[233]))
	if n == o {
		goto g
	}
	goto j
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	i = 2
	goto f
}
func Fn5119(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, e, p, q, f, r, s, g, t, d, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&12582912 == 4194304 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	h = d - 1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		d = h
		goto d
	}
	j = i
f:
	if j != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[46]))
	if e != 0 {
		goto k
	}
l:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8408976, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	m.StepsLeft = a
	return
k:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[233]))
	if p == q {
		goto i
	}
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	j = 0
	goto f
g:
	k = 3
	goto h
}
func Fn5126(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, f, n, o, g, p, h, q, r, i, s, t, j int32
	var d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto c
	}
	h = 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if q&32 == 0 {
		d = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-12)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if i == 0 {
		d = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == t {
		goto d
	}
	j = 2
e:
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[233]))
	if n == o {
		goto f
	}
	goto i
d:
	j = 3
	goto e
}
func Fn5127(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, h, i, v, w, j, x, k, y, l, n, c, d, e int32
	var f, z, A, o, p, g, q, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(u-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)+8))
	y = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if y == 10 {
		goto d
	}
	r = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[46]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = a - 1
	Fn4551(m, j, 8408976, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	m.StepsLeft = a
	return
h:
	v = *(*int32)(unsafe.Add(b, uint32(i)+16))
	w = *(*int32)(unsafe.Add(b, _consts[233]))
	if v == w {
		goto f
	}
	goto i
d:
	l = k + 16
	n = 8408299
	if l == n {
		goto j
	}
	c = l
	d = n
	e = 10
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto l
	}
	f = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[13]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[13]))))
	if o == p {
		c = c + f
		d = d + f
		e = e - f
		goto k
	}
	g = o - p
a:
	if g != 0 {
		goto m
	}
	q = 3
n:
	r = q
	goto e
j:
	g = 0
	goto a
l:
	g = 0
	goto a
m:
	q = 2
	goto n
}
func Fn5136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if o == 0 {
		goto c
	}
	e = d + 32
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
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
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8453499, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn5137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, k, l, f, n, o, p int32
	var q int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o&33554431 == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	Fn5078(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn5147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5156(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n, o, p, q, r int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a - 1
	o = Fn2842(m, c)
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
	Fn5157(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5157(m, c, 0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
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
e:
	d = *(*int32)(unsafe.Add(b, _consts[46]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8408976, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[233]))
	if i == j {
		goto b
	}
	goto c
	goto c
}
func Fn5162(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+316))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+312))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, B, l, n, C, D, o, E, p, c, q, F int32
	var G, g, h, H, r, i, s, e, f, I, t, J, K, u, j, v int32
	var k, w int32
	_ = F
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	z = Fn2837(m, y, 8523688, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if l == 0 {
		goto f
	}
	p = l + 128
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto g
	}
	g = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(H|g)<<2)))
	if r == -1 {
		goto c
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto d
	}
	e = i
	f = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(I != g) != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != J {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn6131(m, f+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		k = e
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto c
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		e = j
		f = v
		goto i
	}
	k = j
d:
	w = k
j:
	if w != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	if n != 0 {
		goto l
	}
m:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, _consts[233]))
	if C == D {
		goto a
	}
	goto m
g:
	m.StepsLeft = b - 1
	F = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = G
	goto h
c:
	w = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn5184(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&268435539 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o&1 | 2
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8408976, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto e
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
}
func Fn5253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto b
	}
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, g, k, l, h, n, c, o, d, p, q, i, r int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if f == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 2 {
		goto d
	}
	i = e
e:
	m.StepsLeft = b - 1
	Fn5041(m, l0, l1, o, 0, d, 8, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto f
	}
	goto h
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+316))
	i = q
	goto e
}
func Fn5255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, f, l, n, g, o, d, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[233]))
	if l == n {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn5078(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p&33554431 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5258(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, g, h, r, s, i, t, c, j, k, u, v, d, w int32
	var x, y, z, e, f, A, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&16 != 0 {
		goto e
	}
	if k&512 != 0 {
		e = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	e = y + (z-32)&-16
a:
	f = e
f:
	if f != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
j:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	m.StepsLeft = b
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, _consts[233]))
	if r == s {
		goto i
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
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
	goto f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 0 {
		goto m
	}
	l = 2
n:
	n = l
	goto h
m:
	l = 3
	goto n
}
func Fn5291(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5303(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, d, f, k, l, n, o, p, g, q, r, s int32
	_ = r
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn5133(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if l&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + g
	*(*int32)(unsafe.Add(a, uint32(c))) = o + g
	q = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	r = Fn2795(m, q, 0, 8481973, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5304(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, e, f, l, g, n, o, p, h, q, r, s int32
	_ = r
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn5303(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+304))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = p + h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + h
	q = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	r = Fn2795(m, q, 0, 8481935, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5309(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, d, l, f, n, o, p, g, e, c, h, q, r, s int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k-32)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+72))
	switch l {
	case 0, 3:
		goto a
	default:
	}
	o = *(*int32)(unsafe.Add(b, _consts[236]))
	if d != o {
		goto d
	}
	g = l0
e:
	e = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		e = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == 1 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
a:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8502443, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(d)+180))
	g = p
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn5311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, e, k, d, l, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if c != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8502524, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 3 {
		goto e
	}
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	goto g
}
func Fn5313(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5316(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, l, f, n, d, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	if k == l {
		goto a
	}
	goto b
	goto b
}
func Fn5317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8408976, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[233]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, n, o, c, p, A, B, h, i, C, q, j, r, f int32
	var g, D, s, E, F, t, k, u, l, v, e, G, H, I, w, x int32
	var J, K, L int32
	_, _ = A, K
	y = m.G0
	d = y - 16
	m.G0 = d
	if l2 != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto g
	}
	h = p
h:
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i+(C|h)<<2)))
	if q == -1 {
		goto a
	}
	j = q + i
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r == c {
		l = j
		goto b
	}
	f = j
	g = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(D != h) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != E {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn6131(m, g+16, c+16, s)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		l = f
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == -1 {
		goto a
	}
	k = t + i
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u != c {
		f = k
		g = u
		goto i
	}
	l = k
b:
	v = l
j:
	if v != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 == 0 {
		goto k
	}
	w = e
	x = 6
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	K = Fn4452(m, J, w, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto m
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 0
	if base.B2i32(z&l3 == n) == base.B2i32(n < l2) {
		goto d
	}
	goto f
g:
	m.StepsLeft = b - 1
	A = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = B
	goto h
a:
	v = 0
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = I
	x = 262
	goto l
m:
	m.StepsLeft = b
	return
}
func Fn5359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, e, l, f, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn2837(m, h, 8534200, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d-36))))
	if k != 0 {
		goto c
	}
	f = d + -64
	m.StepsLeft = a - 1
	n = Fn5335(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4449(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5354(m, l0+16, f, r, 0, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8502040, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5363(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, r, f, k, s, t, l, u, v, i, c, d, n, w, x int32
	var g, o, p, y, z, A, h, B, q int32
	j = 0
	m.StepsLeft = a - 1
	e = Fn5335(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if k&33554432 != 0 {
		goto e
	}
	if k&16777216 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	l = base.B2i32(t == 8)
g:
	if l != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+24))
	q = B
i:
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	f = s + -64
	goto d
f:
	l = 1
	goto g
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	i = u
	c = j
	d = v
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = c
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	g = x
	o = d + 24
l:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if p != 12 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if z == 0 {
		h = c
		goto a
	}
	if g == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if A == 0 {
		h = c
		goto a
	}
b:
	h = c + 1
a:
	i = i - 1
	c = h
	d = o
	n = g
	goto j
k:
	g = n
	o = d + 16
	goto l
m:
	if p != 0 {
		goto b
	}
	h = c
	goto a
}
func Fn5376(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, e, 8466389, a)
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
	Fn5354(m, l0+16, j+-64, k, f, base.B2i32(l == 1))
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
func Fn5393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 - 12
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5363(m, l0+-64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	k = Fn256(m, l0, j, e, 8402768, 5, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch n {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn4350(m, c, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	g = -1
	goto d
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto g
}
func Fn5395(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn5335(m, c+-64)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5335(m, d+-64)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4397(m, e, f)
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
	u = Fn2583(m, l0, l1)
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
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, e, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0-40))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn2585(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if j != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&64 != 0 {
		goto f
	}
	e = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = Fn5340(m, l0+-64, n, c, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn2567(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	e = 6
	goto g
}
func Fn5417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, f, g, j, h, k, l, n, o, p, q, r, s, c int32
	var t, u, v int32
	_ = t
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return -1
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e * 40
	f = e + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - 1
	if g < 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(j+d)))
	k = *(*int32)(unsafe.Add(b, uint32(h)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = d - 40
		f = g
		goto e
	}
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	c = 0
	m.StepsLeft = a - 1
	t = Fn256(m, r, s, l0+28, 8454090, 12, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(v)
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn5424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, c, j, k, l, d, n, o, p int32
	_ = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	c = f + i*40
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = 0
	m.StepsLeft = b - 1
	n = Fn256(m, k, l, c+32, 8459877, 11, l1, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn5425(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, f, g, j, k, c, l, n, o, d, p, q, r int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-88)))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(e-84)))
	c = f + k*40
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = 0
	m.StepsLeft = a - 1
	p = Fn256(m, n, o, c+36, 8459861, 11, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8507004, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
}
func Fn5434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, d, p, g, h, q, e, i, r, s, c, t int32
	var u, v, w, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k+l*40)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	d = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto c
	}
	e = d
	i = g
d:
	switch i - 6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	v = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
g:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		j = c
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return c
f:
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+204))
	m.StepsLeft = b
	return s
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	e = h + 8
	i = q
	goto d
}
func Fn5454(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w int32
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn5446(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5447(m, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	d = 0
	m.StepsLeft = a - 1
	k = Fn256(m, i, j, d, 8402196, 6, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[46]))
	if s != 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(b, uint32(e)+64))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	o = Fn4375(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[46]))
	if r == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn5459(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, j, f, k, l, n, d, o, p, q, r, s int32
	var t, u, v int32
	_, _ = o, t
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if j == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e-120)))
	n = *(*int32)(unsafe.Add(b, uint32(e-104)))
	d = 0
	m.StepsLeft = a - 1
	o = Fn256(m, l, n, d, 8459861, 11, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = Fn2847(m, l1, s, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8507004, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5467(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn2837(m, h, 8466404, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 5 <= uint32(d) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if l == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e-24))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8532462, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8507004, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, l, n, g, o, d, p, q int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if j == -1 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c-80))))
	if f != 7 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c-88)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if n != 0 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	o = *(*int32)(unsafe.Add(b, _consts[237]))
	d = 0
	m.StepsLeft = a - 1
	p = Fn256(m, c, o, d, 8402196, 6, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	g = 3
	goto f
}
func Fn5480(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn2837(m, g, 8466404, c)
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
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5477(m, d-120, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d-56)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8507004, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5495(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	_ = p
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if i == -1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d-39))))
	if k&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8507004, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 16
	o = *(*int32)(unsafe.Add(a, _consts[238]))
	m.StepsLeft = b - 1
	p = Fn2795(m, o, 0, 8559127, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5506(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, g, l, c, n, h, e, o, p, q, r, s, t int32
	var u, f, v, w, x, y, z, A int32
	_, _ = s, z
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto e
	}
	c = d - 120
	m.StepsLeft = a - 1
	Fn5452(m, c, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = d - 96
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+64))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5446(m, c, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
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
e:
	g = 0
	m.StepsLeft = a - 1
	Fn4551(m, g, 8507004, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5445(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+64))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn5446(m, c, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
}
func Fn5517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if o == -1 {
		goto c
	}
	e = d - 40
	h = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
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
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8507004, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn5520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, f, n, o, g, p, q, r, s, t, u int32
	var v, h, w, x, y, z, e int32
	_, _ = s, y
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	d = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 2
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	if n|base.B2i32(d == 0) != 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g != 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4465(m, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn2865(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	goto e
}
func Fn5525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, g, n, d, o, p, e, q, r, f, s, t, h int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if n&4 == 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, p, int32(152))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	f = d
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = 0
	m.StepsLeft = b - 1
	Fn4111(m, f, s, t, c, h, h, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4375(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 16
	if v != 0 {
		goto c
	}
	i = 2
d:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = 0
	goto d
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn2577(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if p != 0 {
		e = p
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(o-104)))
	if q == f {
		e = f
		goto a
	}
	r = o - 120
	s = q + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	g = t
g:
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if u == -1 {
		goto c
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		k = i
		goto d
	}
	c = i
	d = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != g) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != E {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn6131(m, d+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = c
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto c
	}
	j = x + h
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y != l1 {
		c = j
		d = y
		goto h
	}
	k = j
d:
	l = k
i:
	if l == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	e = N
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	A = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
	goto g
c:
	l = 0
	goto i
j:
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
		goto b
	}
	m.StepsLeft = b
	return K
}
func Fn5537(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, c, l, e, g, h, n, o, p, q, r, s, t, i int32
	var j, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = f - 88
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn4337(m, l0+48)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = f - 84
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if e <= 0 {
		goto e
	}
	h = g + e*40
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if n != 0 {
		goto f
	}
	i = e
g:
	j = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	e = j
	goto d
e:
	m.StepsLeft = a - 1
	u = Fn4611(m, g, 40)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	goto c
f:
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn241(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4337(m, q+r*40+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(c)))
		i = t
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn5557(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, o, D, p, E, c, F, h, G, i, H, q, j, I, k int32
	var d, r, s, t, u, l, v, w, x, n, y, z, J, f, e, g int32
	var K, A, L int32
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(b, uint32(o-4128)))
	if D == 0 {
		goto e
	}
	c = o - 4104
	if c&3 == 0 {
		d = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if F == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if G == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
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
	I = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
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
a:
	r = d - 5
	s = d - 4
g:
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
		goto g
	}
	x = u
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	J = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if J != 0 {
		x = z
		n = n + y
		goto h
	}
	f = z
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(e+A))) = uint8(L)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	p = 0
	m.StepsLeft = a - 1
	Fn4551(m, p, 8499515, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	e = 0
	goto i
j:
	base.MemoryCopy(m, A, c, e)
	goto k
}
func Fn5611(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, g, r, s int32
	var t int32
	_, _ = o, s
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	j = Fn2397(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5612(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = g
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if r&2 == g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5613(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8499515, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 16
	n = *(*int32)(unsafe.Add(b, _consts[239]))
	m.StepsLeft = a - 1
	o = Fn2795(m, n, 0, 8433153, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5616(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, e, j, f, k, l, c, n, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if i == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn5617(m, d-4168, f, 1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	e = 0
	m.StepsLeft = a - 1
	Fn4551(m, e, 8499515, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(d-4096)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn5635(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, e, f, l, n, o, p int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	m.StepsLeft = c - 1
	j = Fn2837(m, i, 8388914, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn2324(m, e, n, 1, o, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn4551(m, f, 8499515, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5638(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, e, k, f, l, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	i = Fn2837(m, h, 8462880, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = d - 4128
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5612(m, d-4168)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	r = Fn2397(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8499515, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5639(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, e, l, f, n, o, p, d, q, g, r, h, s, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 4128
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5612(m, c-4168)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn2391(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 10 {
		goto d
	}
	g = c - 4088
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = r + 1
e:
	h = *(*int32)(unsafe.Add(b, uint32(d&255<<2)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if s&64 != 0 {
		goto f
	}
	i = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if d != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	i = 6
	goto g
}
func Fn5647(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, d, k, f, l, g, h, n, o, p, c, q, r int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if k == 0 {
		goto c
	}
	g = d - 4096
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto d
	}
	c = h
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2805(m)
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
	f = 0
	m.StepsLeft = a - 1
	Fn4551(m, f, 8499515, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	n = Fn5613(m, e, d-4168, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	c = p
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn5649(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, c, n, g, o, p, h int32
	_, _ = k, o
	m.StepsLeft = a - 1
	Fn2629(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0-4148)))
	switch j - 1 {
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
	f = l0 - 4128
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+56)))
	if n&1 != 0 {
		goto e
	}
	g = 3
f:
	m.StepsLeft = a - 1
	o = Fn2379(m, c, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0-4072))) = h
	*(*int32)(unsafe.Add(b, uint32(f))) = h
	goto b
c:
	d = l0 - 4128
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn2379(m, e, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	m.StepsLeft = a
	return
e:
	g = 19
	goto f
}
func Fn5671(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, l, v, n, o, w, p, q, r, s, x, h, c, y, z int32
	var A, t, d, B, i, e, C, D, j, f, E, F, g int32
	_ = z
	k = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != k {
		goto d
	}
	o = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 8 {
		goto e
	}
	p = o
	q = 9
	r = 1
	s = 18
f:
	m.StepsLeft = a - 1
	Fn2807(m, q, r, 0, s, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h + -64
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	z = Fn5672(m, c, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	t = 0
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if B&4 != 0 {
		goto g
	}
	j = 8
	f = t
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == d {
		g = d
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+j))))
	if F != 0 {
		goto c
	}
	j = j + 24
	f = f + 1
	goto h
d:
	l = 1
	m.StepsLeft = a - 1
	Fn2806(m, l, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(h-20))) = 0
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(h-16))) = g
	goto i
g:
	i = 8
	e = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		g = d
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+i))))
	if D == 0 {
		i = i + 16
		e = e + 1
		goto j
	}
	g = e
	goto a
c:
	g = f
	goto a
	goto c
}
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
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
	if E == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn5668(m, e+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == -1 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if w == -1 {
		goto e
	}
	n = w + l
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto f
	}
	h = n
	i = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(S != k) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != T {
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn6131(m, i+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		p = h
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == -1 {
		goto e
	}
	o = z + l
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		h = o
		i = A
		goto l
	}
	p = o
f:
	B = p
m:
	q = base.B2i32(B != 0)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		d = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	d = q
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s + (J|f)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto b
	}
	g = u + s
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == K {
		goto p
	}
q:
	t = g + 12
	goto o
r:
	d = base.B2i32(j != 0)
	goto a
c:
	goto r
b:
	j = 0
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) <= uint32(f) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H + f<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		j = r
		goto c
	}
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto c
	}
	goto q
d:
	m.StepsLeft = b
	return 0
i:
	d = 1
	goto a
j:
	m.StepsLeft = b - 1
	P = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Q
	goto k
e:
	B = 0
	goto m
}
func Fn5702(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, U, J, c, h, K, i, V, u, j, W, X, v, k, Y, Z int32
	var l, w, d, x, aa, L, n, y, ab, ac, o, z, ad, ae, p, N int32
	var q, af, A, ag, O, P, ah, ai, r, aj, e, f, B, ak, Q, s int32
	var C, al, am, t, D, an, ao, g, E, F, R, ap, aq, G, H, S int32
	var ar, as, I int32
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = J + -64
	h = J - 16
	K = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if V&4 != 0 {
		goto m
	}
	v = 8
	k = K
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == i {
		l = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+v))))
	if Z != 0 {
		goto o
	}
	v = v + 24
	k = k + 1
	goto n
b:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
p:
	m.StepsLeft = a
	return
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(d) < uint32(w) {
		goto q
	}
	x = d
r:
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	L = aa & 4
	if L != 0 {
		goto s
	}
	o = d
	z = d*24 + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == x {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad+z))))
	if ae != 0 {
		p = o
		goto g
	}
	o = o + 1
	z = z + 24
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
	goto f
m:
	u = 8
	j = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == i {
		l = i
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+u))))
	if X == 0 {
		u = u + 16
		j = j + 1
		goto u
	}
	l = j
	goto a
o:
	l = k
	goto a
d:
	if q != 0 {
		goto v
	}
	A = 0
w:
	if A == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, _consts[46]))
	if ag != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(A)))
	P = *(*int32)(unsafe.Add(b, uint32(O)+16))
	ah = *(*int32)(unsafe.Add(b, uint32(P)+240))
	ai = *(*int32)(unsafe.Add(b, uint32(ah)+20))
	r = 0
	m.StepsLeft = a - 1
	Fn4111(m, ai, O, P, r, r, r, r)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto x
	}
	B = f
y:
	ak = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Q = ak & 4
	if Q != 0 {
		goto z
	}
	t = f
	D = f*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == B {
		goto e
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(an+D))))
	if ao != 0 {
		g = t
		goto h
	}
	t = t + 1
	D = D + 24
	goto A
q:
	x = w
	goto r
c:
	q = 0
	goto d
g:
	if uint32(w) <= uint32(p) {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if L != 0 {
		goto B
	}
	q = N + p*24
	goto d
s:
	n = d
	y = d<<4 | 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == x {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab+y))))
	if ac != 0 {
		p = n
		goto g
	}
	n = n + 1
	y = y + 16
	goto C
B:
	q = N + p<<4
	goto d
v:
	af = *(*int32)(unsafe.Add(b, uint32(q)))
	A = af
	goto w
i:
	goto f
x:
	B = e
	goto y
e:
	goto i
h:
	if uint32(e) <= uint32(g) {
		goto e
	}
	if Q != 0 {
		goto D
	}
	G = g
	H = g*24 + 32
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == e-1 {
		goto j
	}
	S = G + 1
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+H))))
	if as == 0 {
		G = S
		H = H + 24
		goto E
	}
	I = S
k:
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto i
z:
	s = f
	C = f<<4 | 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == B {
		goto e
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+C))))
	if am != 0 {
		g = s
		goto h
	}
	s = s + 1
	C = C + 16
	goto F
j:
	I = e
	goto k
D:
	E = g
	F = g<<4 + 24
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == e-1 {
		goto j
	}
	R = E + 1
	ap = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap+F))))
	if aq == 0 {
		E = R
		F = F + 16
		goto G
	}
	I = R
	goto k
}
func Fn5703(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, U, J, c, h, K, i, V, u, j, W, X, v, k, Y, Z int32
	var l, w, d, x, aa, L, n, y, ab, ac, o, z, ad, ae, p, N int32
	var q, af, A, ag, O, P, ah, ai, r, aj, e, f, B, ak, Q, s int32
	var C, al, am, t, D, an, ao, g, E, F, R, ap, aq, G, H, S int32
	var ar, as, I int32
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = J + -64
	h = J - 16
	K = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if V&4 != 0 {
		goto m
	}
	v = 8
	k = K
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == i {
		l = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+v))))
	if Z != 0 {
		goto o
	}
	v = v + 24
	k = k + 1
	goto n
b:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
p:
	m.StepsLeft = a
	return
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(d) < uint32(w) {
		goto q
	}
	x = d
r:
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	L = aa & 4
	if L != 0 {
		goto s
	}
	o = d
	z = d*24 + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == x {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad+z))))
	if ae != 0 {
		p = o
		goto g
	}
	o = o + 1
	z = z + 24
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
	goto f
m:
	u = 8
	j = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == i {
		l = i
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+u))))
	if X == 0 {
		u = u + 16
		j = j + 1
		goto u
	}
	l = j
	goto a
o:
	l = k
	goto a
d:
	if q != 0 {
		goto v
	}
	A = 0
w:
	if A == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, _consts[46]))
	if ag != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(A)))
	P = *(*int32)(unsafe.Add(b, uint32(O)+16))
	ah = *(*int32)(unsafe.Add(b, uint32(P)+240))
	ai = *(*int32)(unsafe.Add(b, uint32(ah)+16))
	r = 0
	m.StepsLeft = a - 1
	Fn4111(m, ai, O, P, r, r, r, r)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(f) < uint32(e) {
		goto x
	}
	B = f
y:
	ak = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Q = ak & 4
	if Q != 0 {
		goto z
	}
	t = f
	D = f*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == B {
		goto e
	}
	an = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(an+D))))
	if ao != 0 {
		g = t
		goto h
	}
	t = t + 1
	D = D + 24
	goto A
q:
	x = w
	goto r
c:
	q = 0
	goto d
g:
	if uint32(w) <= uint32(p) {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if L != 0 {
		goto B
	}
	q = N + p*24
	goto d
s:
	n = d
	y = d<<4 | 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == x {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab+y))))
	if ac != 0 {
		p = n
		goto g
	}
	n = n + 1
	y = y + 16
	goto C
B:
	q = N + p<<4
	goto d
v:
	af = *(*int32)(unsafe.Add(b, uint32(q)))
	A = af
	goto w
i:
	goto f
x:
	B = e
	goto y
e:
	goto i
h:
	if uint32(e) <= uint32(g) {
		goto e
	}
	if Q != 0 {
		goto D
	}
	G = g
	H = g*24 + 32
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == e-1 {
		goto j
	}
	S = G + 1
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+H))))
	if as == 0 {
		G = S
		H = H + 24
		goto E
	}
	I = S
k:
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto i
z:
	s = f
	C = f<<4 | 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == B {
		goto e
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+C))))
	if am != 0 {
		g = s
		goto h
	}
	s = s + 1
	C = C + 16
	goto F
j:
	I = e
	goto k
D:
	E = g
	F = g<<4 + 24
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == e-1 {
		goto j
	}
	R = E + 1
	ap = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap+F))))
	if aq == 0 {
		E = R
		F = F + 16
		goto G
	}
	I = R
	goto k
}
func Fn5709(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn2583(m, l0, l1)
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
	r = *(*int32)(unsafe.Add(a, _consts[241]))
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
	t = Fn4504(m, c+h, d+h, 3553, 0)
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
func Fn5722(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, g, i, d, j, k, e, l int32
	m.StepsLeft = c - 1
	b = Fn4587(m)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if g&65280 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = k
	} else {
		e = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	m.StepsLeft = c
	return
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn4610(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn5727(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn4610(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn5732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 - 8
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	k = Fn256(m, l0, j, e, 8402768, 5, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn4350(m, c, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto g
}
func Fn5733(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, f, g, d, h, p, q, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn2837(m, k, 8466404, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = o - 28
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f & 4
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(g == d)|base.B2i32((f^h)&2 == d) == d {
		goto c
	}
	i = h&3 | g
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn2776(m, p, 8456861, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5747(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, e, g, h, i, p, f, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-36)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
e:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto f
	}
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = f
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 0 {
		goto e
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	f = i
	goto g
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, c, i, j, f, k, l, d, n, o int32
	if l2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn240(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10404448
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	l = *(*int32)(unsafe.Add(a, uint32(e-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	d = *(*int32)(unsafe.Add(a, uint32(e-36)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n & 3
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return c
b:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8494068, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o + 1
	goto d
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, c, k, f, l, n, o, d, p, q, g, r, s int32
	var t int32
	var u int64
	h = 11253624
	i = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[153])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	e = j
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	m.StepsLeft = b - 1
	s = Fn2535(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = b
	return s
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if k != 0 {
		goto d
	}
e:
	e = c + 4
	goto a
d:
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	l = *(*int32)(unsafe.Add(a, _consts[154]))
	if f == l {
		goto f
	}
	d = f
g:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = q + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4333(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[153]))
		d = o
		goto g
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, f, n, g, o, h, p, q, i, r, s, e int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 != 3 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn5796(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = 11252440
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[242]))
	if d == f {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+244))
	g = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if f == o {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	h = c
f:
	m.StepsLeft = a - 1
	Fn4111(m, g, l0, d, l3, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
	if q != 0 {
		goto g
	}
	i = 11252440
h:
	e = i
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	r = Fn5783(m, l0-16, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto c
e:
	h = l1
	goto f
g:
	i = l3
	goto h
}
func Fn5795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, d, i, j, k, l, n, f, o, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0-4)))
	if e != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn4111(m, e, l0, h, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn4350(m, c, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = l
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn4337(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto a
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k
	goto f
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, c, n, f, g, h, i, o, p, q, j, k, r, s, d int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[46]))
	if n != 0 {
		d = e
		goto a
	}
	f = 16
	g = l1 + f
	h = l0 + f
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	o = *(*int32)(unsafe.Add(b, uint32(i-8)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn5816(m, l2, i-16, h, g, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == -1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 0
	d = base.B2i32(k < j) - base.B2i32(j < k)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	r = Fn4392(m, h, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5821(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, d, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	g = Fn2837(m, f, 8466404, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i & 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l-12))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn2776(m, j, 8474651, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[46]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn5816(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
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
	o = Fn4392(m, l0, l1)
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
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[46]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn5816(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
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
	o = Fn4392(m, l1, l0)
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
func Fn5832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, f, o, c, g, h, i, p, e, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n-16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto d
	}
	e = c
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
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	e = i
	goto e
}
func Fn5845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 - 4
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	k = Fn256(m, l0, j, e, 8402768, 5, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn4350(m, c, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto g
}
func Fn5867(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, l, n, o, p, e, q, f, r int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn2837(m, h, 8523688, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn4417(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	o = Fn5868(m, n, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	f = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, f, k, l, t, u, v, n, o, w int32
	var p, q, r, s int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	n = l2 + l3
	if l1 != 0 {
		o = n
		goto b
	}
	q = n
	r = 0
d:
	*(*int32)(unsafe.Add(b, uint32(q))) = r
	s = 0
e:
	m.StepsLeft = a
	return s
b:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w != 0 {
		goto f
	}
	p = 0
g:
	q = o
	r = p
	goto d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 6 {
		goto h
	}
i:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[243]))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2287(m, l1+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	if u != 0 {
		s = -1
		goto e
	}
a:
	o = l2 + l3
	goto b
h:
	d = l1 + 16
	e = 8470652
	h = 6
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto l
	}
	l = i - j
m:
	if l == 0 {
		goto a
	}
	goto i
l:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto k
	}
	l = 0
	goto m
j:
	m.StepsLeft = a
	return 0
f:
	p = l1 + 16
	goto g
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, d, e, o, f, g, h, i int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	d = l2 + l3
	if l1 != 0 {
		e = d
		goto a
	}
	g = d
	h = 0
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	i = 0
e:
	m.StepsLeft = a
	return i
a:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o != 0 {
		goto f
	}
	f = 0
g:
	g = e
	h = f
	goto d
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[243]))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2287(m, l1+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l != 0 {
		i = -1
		goto e
	}
b:
	e = l2 + l3
	goto a
h:
	m.StepsLeft = a
	return 0
f:
	f = l1 + 16
	goto g
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, P, s, t, f, g, u, v, w, h, x, y, i, j, z, A int32
	var B, k, C, D, l, n, E, F, G, o, H, I, p, q, J, K int32
	var L, r, N, O, e, c int32
	d = -1
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch P - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, _consts[244])) = e
	c = 0
	goto a
f:
	p = t
	q = 8396228
	J = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if K == L {
		goto h
	}
	O = K - L
i:
	if O != 0 {
		c = d
		goto a
	}
	e = s
	goto b
d:
	l = l1 + 16
	n = 8468687
	E = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == G {
		goto k
	}
	I = F - G
l:
	if I != 0 {
		c = d
		goto a
	}
	e = 2
	goto b
e:
	i = l1 + 16
	j = 8463145
	z = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto n
	}
	D = A - B
o:
	if D != 0 {
		c = d
		goto a
	}
	e = 1
	goto b
c:
	s = 3
	t = l1 + 16
	f = t
	g = 8464623
	u = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v == w {
		goto q
	}
	y = v - w
r:
	if y != 0 {
		goto f
	}
	e = 0
	goto b
q:
	h = 1
	x = u - h
	if x != 0 {
		f = f + h
		g = g + h
		u = x
		goto p
	}
	y = 0
	goto r
n:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto m
	}
	D = 0
	goto o
k:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto j
	}
	I = 0
	goto l
h:
	r = 1
	N = J - r
	if N != 0 {
		p = p + r
		q = q + r
		J = N
		goto g
	}
	O = 0
	goto i
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var j, b, c, e, k, f, h, l, n, g, i, o, p int32
	j = m.G0
	b = j - 256
	m.G0 = b
	if l4&73728|base.B2i32(l2 <= l3) != 0 {
		goto a
	}
	c = l2 - l3
	e = 256
	k = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto b
	}
	f = e
c:
	if f != 0 {
		goto d
	}
e:
	if k == 0 {
		goto f
	}
	i = c
g:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if o&32 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6109(m, b, i, l0)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
a:
	m.G0 = b + 256
	m.StepsLeft = a
	return
b:
	f = c
	goto c
d:
	base.MemoryFill(m, b, l1, f)
	goto e
f:
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if l&32 == 0 {
		goto j
	}
k:
	g = h - 256
	if 255 < uint32(g) {
		h = g
		goto i
	}
	i = g
	goto g
j:
	m.StepsLeft = a - 1
	Fn6109(m, b, 256, l0)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto k
	}
h:
	m.StepsLeft = a
	return
}
func Fn5991(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, f int32
	m.StepsLeft = a - 1
	c = Fn6155(m, 40)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	d = Fn6155(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn5986(m, l0, d, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c
	goto b
c:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[116])) = e
	m.StepsLeft = a
	return 0
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, K, k, o, p, L, N, b, q, r, i, O, s, P, l, t int32
	var Q, c, u, v, j, R, w, S, n int32
	var e, T, U, V, W, x, g, y, z, A, B, C, X, Y, Z, f int64
	var aa, ab, ac, ad, D, h, E, F, G, H, I, ae, af, ag int64
	if l0 != -2 {
		goto c
	}
d:
	K = m.G0
	k = K - 16
	m.G0 = k
	m.StepsLeft = d - 1
	o = Fn5994(m, l1, k+12, 28034728, 28034732, 1)
	a = m.M
	d = m.StepsLeft
	p = -1
	if o == p {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[137]))
	N = m.G0
	b = N + -64
	m.G0 = b
	q = -1
	m.StepsLeft = d - 1
	r = Fn5988(m, o, (l3^q)&1, L, b)
	a = m.M
	d = m.StepsLeft
	if r != 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	g = 1000000000
	y = base.I64_div_u_s(x, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	A = base.I64_div_u_s(z, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	C = base.I64_div_u_s(B, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = C
	X = B - C*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(X)
	Y = z - A*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(Y)
	Z = x - y*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	s = (O - 2) & 255
	if 5 < uint32(s) {
		l = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = P
	l = i
a:
	m.G0 = b - -64
	t = l
g:
	m.G0 = k + 16
	m.StepsLeft = d
	return t
h:
	Q = m.G0
	c = Q + -64
	m.G0 = c
	u = -1
	m.StepsLeft = d - 1
	v = Fn5988(m, l0, (l3^u)&1, l1, c)
	a = m.M
	d = m.StepsLeft
	if v != 0 {
		goto i
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = f
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = j
	D = *(*int64)(unsafe.Add(a, uint32(c)+56))
	h = 1000000000
	E = base.I64_div_u_s(D, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+48))
	G = base.I64_div_u_s(F, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = base.I64_div_u_s(H, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = I
	ae = H - I*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(ae)
	af = F - G*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(af)
	ag = D - E*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(ag)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = j
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = (R - 2) & 255
	if 5 < uint32(w) {
		n = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = S
	n = j
b:
	m.G0 = c - -64
	m.StepsLeft = d
	return n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 47 {
		goto h
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[116])) = 44
	t = p
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[116])) = r
	l = q
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	n = u
	goto b
}
func Fn6006(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, i, n, o, c, E, f, F, g, G, p, h, H, j, d, q int32
	var r, s, t, k, u, v, w, l, x, y, I, e, z, J, A, B int32
	var C int32
	D = m.G0
	i = D - 16
	m.G0 = i
	m.StepsLeft = a - 1
	n = Fn5994(m, l0, i+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	o = -1
	if n == o {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[137]))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E == 0 {
		goto d
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
		e = g
		goto b
	}
	p = 3
	h = c + p
	if h&p == 0 {
		d = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if H == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	q = d - 5
	r = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto e
	}
	w = t
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto f
	}
	e = y
b:
	z = e - c
g:
	m.StepsLeft = a - 1
	J = m.Wasi_snapshot_preview1.Path_unlink_file(m, n, c, z)
	b = m.M
	a = m.StepsLeft
	A = J & 65535
	if A != 0 {
		goto h
	}
	B = 0
i:
	C = B
j:
	m.G0 = i + 16
	m.StepsLeft = a
	return C
c:
	*(*int32)(unsafe.Add(b, _consts[116])) = 44
	C = o
	goto j
d:
	z = 0
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[116])) = A
	B = -1
	goto i
}
func Fn6007(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, i, n, o, c, E, f, F, g, G, p, h, H, j, d, q int32
	var r, s, t, k, u, v, w, l, x, y, I, e, z, J, A, B int32
	var C int32
	D = m.G0
	i = D - 16
	m.G0 = i
	m.StepsLeft = a - 1
	n = Fn5994(m, l0, i+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	o = -1
	if n == o {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[137]))
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E == 0 {
		goto d
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
		e = g
		goto b
	}
	p = 3
	h = c + p
	if h&p == 0 {
		d = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if H == 0 {
		e = h
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	q = d - 5
	r = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto e
	}
	w = t
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto f
	}
	e = y
b:
	z = e - c
g:
	m.StepsLeft = a - 1
	J = m.Wasi_snapshot_preview1.Path_create_directory(m, n, c, z)
	b = m.M
	a = m.StepsLeft
	A = J & 65535
	if A != 0 {
		goto h
	}
	B = 0
i:
	C = B
j:
	m.G0 = i + 16
	m.StepsLeft = a
	return C
c:
	*(*int32)(unsafe.Add(b, _consts[116])) = 44
	C = o
	goto j
d:
	z = 0
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[116])) = A
	B = -1
	goto i
}
func Fn6008(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, i, o, d, c, g, j, p, k, e, q, h, l int32
	_ = q
	n = m.G0
	f = n - 16
	m.G0 = f
	m.StepsLeft = a - 1
	i = Fn5994(m, l0, f+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if i == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	d = Fn5990(m, i, o, 67117060)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		h = 0
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6155(m, 40)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto d
	}
	k = 0
e:
	e = k
b:
	if e != 0 {
		h = e
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn5982(m, d)
	b = m.M
	a = m.StepsLeft
	h = 0
a:
	l = h
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return l
c:
	*(*int32)(unsafe.Add(b, _consts[116])) = 44
	l = 0
	goto f
d:
	m.StepsLeft = a - 1
	g = Fn6155(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn5986(m, d, g, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	k = c
	goto e
g:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn6156(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[116])) = j
	e = 0
	goto b
}
func Fn6015(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ab, A, g, B, h, C, D, i, E, c, p, F, q, G, H int32
	var I, r, s, J, t, K, j, L, d, k, l, ac, u, N, n, v int32
	var O, P, w, o, x, y, Q, R, z, S, T, U, V, W, X, ad int32
	var Y, Z, ae, aa, e int32
	f = 0
	ab = *(*int32)(unsafe.Add(b, _consts[246]))
	if ab == -1 {
		goto g
	}
h:
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto i
	}
	if A != 61 {
		goto j
	}
	k = l0
d:
	if l0 == k {
		goto k
	}
	l = k - l0
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ac != 0 {
		e = f
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[246]))
	if u == 0 {
		e = f
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(u)))
	if N == 0 {
		e = f
		goto c
	}
	n = N
	v = u + 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O == 0 {
		goto n
	}
	P = 1
	w = l0 + P
	o = n
	x = l - P
	y = O
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == Q)|(base.B2i32(y != R)|base.B2i32(R == Q)) != 0 {
		U = o
		V = y
		goto p
	}
	z = 1
	S = o + z
	T = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if T != 0 {
		w = w + z
		o = S
		x = x - z
		y = T
		goto o
	}
	U = S
	V = 0
p:
	W = U
	X = V
q:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	Y = X - ad
r:
	if Y == 0 {
		goto s
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(v)))
	if aa != 0 {
		n = aa
		v = v + 4
		goto l
	}
	e = f
c:
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn5997(m)
	b = m.M
	a = m.StepsLeft
	goto h
b:
	k = d
	goto d
a:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = c
		goto f
	}
	q = c
	G = p
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ 1027423549
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto f
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto t
	}
	t = r
f:
	K = t - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		d = j
		goto b
	}
	if L != 61 {
		K = j
		goto u
	}
	d = j
	goto b
j:
	g = l0 + 1
	if g&3 == 0 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto w
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = h
		goto b
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto x
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
i:
	k = l0
	goto d
v:
	c = g
	goto a
w:
	c = h
	goto a
x:
	c = i
	goto a
k:
	m.StepsLeft = a
	return 0
y:
	e = Z + 1
	goto c
m:
	Y = 0
	goto r
n:
	W = n
	X = 0
	goto q
s:
	Z = n + l
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ae == 61 {
		goto y
	}
	goto e
	goto e
}
func Fn6018(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[138]))
	if c == 0 {
		d = 28034768
		*(*int32)(unsafe.Add(b, _consts[138])) = d
		e = d
	} else {
		e = c
	}
	if uint32(l0) <= 76 {
		f = l0
	} else {
		f = 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[247]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn6051(m, g+10414028, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn6022(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[253])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	h = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = h
	i = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return 0
}
func Fn6035(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, f, b, t, u, h, i, j, k, v, w, l, n, c, d, o int32
	var p, q, r, g int32
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[253])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = h
	l = 0
	if l1 == l {
		g = l
		goto a
	}
	n = 65
	if uint32(n) <= uint32(l1) {
		goto b
	}
	c = l1
c:
	d = 0
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+(f+75)))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(o)
	if o == 0 {
		q = d
		goto e
	}
	p = d + 1
	if c != p {
		d = p
		goto d
	}
	q = c
e:
	if q != c {
		g = 0
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c-1))) = uint8(r)
	g = r
a:
	m.G0 = f + 400
	m.StepsLeft = e
	return g
b:
	c = n
	goto c
}
func Fn6036(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[116])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[256]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn6060(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn6062(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn6077(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn6093(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, e, i, j, k, c, l, n, f int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d - 1 | d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != h {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&4 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return c << 27 >> 31
a:
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 32
	m.StepsLeft = b
	return -1
}
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, c, h, l, n, o, i, p, j, q, k, r, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != c {
		goto d
	}
	i = f
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= j {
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
c:
	m.StepsLeft = b
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	h = g - c
	m.StepsLeft = b - 1
	l = Fn6101(m, l0, c, h)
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
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn6108(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, e, f, q, g, h, i, j, r int32
	var c, d, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n&128 != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, 0, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if c < 0 {
		k = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		d = c
		goto f
	}
	i = h
	j = 20
g:
	r = *(*int32)(unsafe.Add(a, uint32(j+l0)))
	d = c + base.I64_extend_i32_s(r-i)
f:
	if d < 2147483648 {
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 61
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == p {
		goto h
	}
	e = 2
i:
	f = e
	goto c
h:
	e = 1
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	i = g
	j = 4
	goto g
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var l, n, g, c, h, a, d, o, p, q, i, r, s, t, j, e int32
	var u, k, v int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if l != 0 {
		goto c
	}
	t = l1
d:
	j = t
	e = 0
a:
	if uint32(e-65) < 26 {
		goto e
	}
	u = e
f:
	k = int32(*(*uint8)(unsafe.Add(f, uint32(j))))
	if uint32(k-65) < 26 {
		goto g
	}
	v = k
h:
	m.StepsLeft = b
	return u - v
b:
	m.StepsLeft = b
	return 0
c:
	n = 1
	g = l0 + n
	c = l1
	h = l2 - n
	a = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	o = 0
	if base.B2i32(d == o)|base.B2i32(h == o) != 0 {
		j = c
		e = a
		goto a
	}
	if a != d {
		goto j
	}
k:
	i = 1
	r = c + i
	s = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if s != 0 {
		g = g + i
		c = r
		h = h - i
		a = s
		goto i
	}
	t = r
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	p = a
m:
	if uint32(d-65) < 26 {
		goto n
	}
	q = d
o:
	if p != q {
		j = c
		e = a
		goto a
	}
	goto k
l:
	p = a | 32
	goto m
n:
	q = d | 32
	goto o
e:
	u = e | 32
	goto f
g:
	v = k | 32
	goto h
}
func Fn6166(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	} else {
		n = 0
		o = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn6175(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, p, f, q, g, d, r, h, s, t, i, j, k, l int32
	var u, n int32
	var v float64
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		n = d
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	s = Fn2825(m, d, c+8, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	i = h
	j = 9
	k = d
	l = 20
e:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	v = *(*float64)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_div(v, l3), l2)
	goto f
d:
	n = c + 8
	goto a
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, f, r, g, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn2829(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
	n = 4
f:
	m.StepsLeft = a - 1
	Fn2807(m, l, j, 0, n, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn882(m, o, l2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = 0
		j = g
		k = 0
		l = e
		n = g
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn6184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = n * 24
	e = h
	f = h + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o != 0 {
		goto e
	}
f:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto d
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn2861(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto h
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l3) < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= uint32(l14) {
		goto c
	}
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if uint32(l0) < uint32(l6) {
		goto d
	}
	if uint32(l0) < uint32(l4) {
		a = 65535
		goto a
	}
	if l0 == l3 {
		a = 65535
		goto a
	}
	b = l2
	c = l1
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-l13) < uint32(l12) {
		goto e
	}
	if uint32(l0) <= uint32(l9) {
		a = 65535
		goto a
	}
	b = l8
	c = l7
	goto b
e:
	b = l11
	c = l10
	goto b
d:
	b = l5
	c = -39936
	goto b
}
func Fn6197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, f, r, g, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn2829(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
	n = 4
f:
	m.StepsLeft = a - 1
	Fn2807(m, l, j, 0, n, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1993(m, o, l2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = 0
		j = g
		k = 0
		l = e
		n = g
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, h, C, i, D, o, j, E, k, d, p, q, r int32
	var s, l, t, u, v, n, w, x, F, f, e, g, G, y, H int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
d:
	if c&3 == 0 {
		d = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		f = h
		goto b
	}
	i = c + 2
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
	j = c + o
	if j&o == 0 {
		d = j
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	p = d - 5
	q = d - 4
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
b:
	e = f - c
i:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(e+y))) = uint8(H)
	m.StepsLeft = a
	return
f:
	e = 0
	goto i
j:
	base.MemoryCopy(m, y, c, e)
	goto k
}
