package p57

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p51"
	"unsafe"
)

func Fn52(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, l, t, J, K, L, N, u, v, w int64
	var O, c, x, y, z, A, f, P, i, Q, R, n, o, S, T, B int32
	var g, U, d, V, W, X, Y, Z, aa, h, C, D, ab, ac, j, E int32
	var p, k, F, q, e, r, G, H, I int32
	_, _ = L, U
	s = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	x = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	y = l0
	z = x
	l = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(y) {
		goto b
	}
	A = 16
	f = c + A
	P = m.G0
	i = P - A
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(R) <= uint32(Q) {
		o = 0
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn46(m, f, i+8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		o = n
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	J = int64(uint64(t) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(t) & 7
	o = n
c:
	m.G0 = i + 16
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 1 {
		goto e
	}
	d = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 5:
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aa
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	C = h
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(D) < uint32(C) {
		goto k
	}
l:
	u = l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = ac
	z = ab
	l = u
	goto d
n:
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	k = c + 4
	F = 8546492
	m.StepsLeft = b - 1
	q = Fn10596(m, F)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto p
	}
q:
	e = k
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	v = base.I64_extend_i32_u(G) | base.I64_extend_i32_u(r)<<32
t:
	w = v
u:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto v
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
b:
	goto n
e:
	T = m.G0
	B = 16
	g = T - B
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	U = Fn46(m, f, g+8)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + B
	u = K
	goto m
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Z + 4
	goto a
h:
	m.StepsLeft = b - 1
	N = Fn40(m, d)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Y + base.I32_wrap_i64(N)
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	h = X + 8
	goto a
f:
	m.StepsLeft = b - 1
	L = Fn40(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	C = W
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	j = c + 4
	E = 8556421
	m.StepsLeft = b - 1
	p = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto x
	}
y:
	e = j
	goto r
x:
	m.StepsLeft = b - 1
	Fn47(m, j, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn48(m, j, base.I64_extend_i32_u(p))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn49(m, j, E, p)
	a = m.M
	b = m.StepsLeft
	goto y
p:
	m.StepsLeft = b - 1
	Fn47(m, k, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn48(m, k, base.I64_extend_i32_u(q))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn49(m, k, F, q)
	a = m.M
	b = m.StepsLeft
	goto q
s:
	if r == 0 {
		v = 0
		goto t
	}
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	w = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn10608(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto w
}
func Fn87(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, i, d, j, k, l, n, o, e, p, g, q, r int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= h {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == n {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn81(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o - 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p ^ (c + 20 ^ (base.I32_rotr(e, int32(24))&g | base.I32_rotr(e&g, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	goto b
}
func Fn118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, g, n, o, p, c, h, q, r, e, f, s, i int32
	var t int32
	var u int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+244))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn3205(m, l, g, n, l1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b - 1
	Fn4974(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, c, h, i, j, e, p, q, k, r, s, t, u, v, l int32
	var w, f, x, y, n, z, A, g int32
	_ = z
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	e = Fn114(m, i, j, d, 8532610, 9, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		f = h
		goto c
	case 1:
		g = h
		goto b
	default:
		l = h
	case 6:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = l
c:
	if f != -1 {
		g = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	n = 0
	m.StepsLeft = b - 1
	z = Fn527(m, n, n, 8635625, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	s = Fn4988(m, k+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = s
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v
		l = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn144(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, c, j, k, f, l, n, g, h, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if i&4 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto a
	}
	if c&1 != 0 {
		goto b
	}
	f = c
c:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		goto d
	}
	g = e
e:
	h = f + g<<2
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 3 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn142(m, l0, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c)))
	f = k
	goto c
d:
	g = l
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn187(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, d, f, o, g, p, c, q, h, r, s int32
	var t int32
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch j - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	h = q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	e = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if k&128 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn154(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn159(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, f, p, q, r, d, s, g, t, h, i, j, u int32
	var v, e, w, x, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	j = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if u != 2 {
		c = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if v&128 != 0 {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e&1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	c = x
a:
	m.StepsLeft = b
	return c
b:
	l = 12717112
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == p {
		goto d
	}
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 16
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	i = (t - g) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn4643(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		d = r
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if B == 0 {
		goto c
	}
	h = e + 56
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if B == 0 {
		goto c
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, j, v, d, k, l, n, g, w, x, y, e, z, h int32
	var o, p, q, A, i, r, B, f, C, s int32
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn211(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if u == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if z == 0 {
		goto g
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto c
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	f = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	s = C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto f
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto m
g:
	s = 1
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		f = q
		goto c
	}
	i = q
	goto i
}
func Fn287(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, f, n, o, g, p, q, r int32
	var d int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i != 2 {
		m.G0 = b + 32
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	m.StepsLeft = c - 1
	e = Fn4362(m, 12622168)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = k | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int32)(unsafe.Add(a, _consts[8])) = l0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn271(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = n
	goto c
}
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, s, t, k, u, v, l, n, o, p, w int32
	var e int32
	var q, x, r, f int64
	g = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c <= g {
		goto b
	}
	h = c
c:
	d = l0 + 20
	i = h
	q = base.I64_extend_i32_s(l2)
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint32)(unsafe.Add(b, uint32(d))))
	r = x*base.I64_extend_i32_s(l1) + q
	*(*uint32)(unsafe.Add(b, uint32(d))) = uint32(r)
	f = int64(uint64(r) >> 32)
	j = i - 1
	if j != 0 {
		d = d + 4
		i = j
		q = f
		goto d
	}
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c < s {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn289(m, t+1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = v<<2 + 8
	if l != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
a:
	e = k
k:
	*(*uint32)(unsafe.Add(b, uint32(e+c<<2+20))) = uint32(f)
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + 1
	m.StepsLeft = a
	return e
b:
	h = g
	goto c
e:
	m.StepsLeft = a
	return l0
f:
	e = l0
	goto k
g:
	m.StepsLeft = a
	return 0
h:
	n = 12
	base.MemoryCopy(m, k+n, l0+n, l)
	goto i
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= o) {
		p = o << 2
		w = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = w
		*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[11]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, y, z, A, f, l, n, o, B, p, q, r, s, g, h, c int32
	var i, d, C, D, t, u, E, e, j, v, w, F, x int32
	k = l1 & 3
	if k != 0 {
		goto e
	}
	f = l0
f:
	l = int32(uint32(l1) >> 2)
	if l == 0 {
		x = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[12]))
	if n == 0 {
		goto g
	}
	p = n
	q = 1
h:
	r = f
	s = l
	g = p
	h = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto i
	}
	c = r
	i = s
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&1 != 0 {
		goto k
	}
	e = c
l:
	j = int32(uint32(i) >> 1)
	if j == 0 {
		x = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		c = e
		i = j
		d = v
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn294(m, d, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	r = e
	s = j
	g = w
	h = 0
	goto c
e:
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[13])))
	m.StepsLeft = a - 1
	z = Fn290(m, l0, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = z
		goto f
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return x
g:
	m.StepsLeft = a - 1
	o = Fn292(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[12])) = o
	p = o
	q = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	h = 1
	goto c
k:
	m.StepsLeft = a - 1
	C = Fn294(m, c, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
d:
	e = C
	goto l
m:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if !(8 <= t) {
		u = t << 2
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[11]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn303(m *base.Module, l0 int32) int32 {
	t := m.M
	var a, n, f, o, g, c, p, h, d, q, i, e, r, j, b, s int32
	var k, l int32
	a = *(*int32)(unsafe.Add(t, uint32(l0)))
	if a&7 != 0 {
		goto b
	}
	o = a & 65528
	if o != 0 {
		goto c
	}
	g = 16
d:
	if o != 0 {
		goto e
	}
	c = int32(uint32(a) >> 16)
f:
	p = c & 255
	if p != 0 {
		goto g
	}
	h = g | 8
h:
	if p != 0 {
		goto i
	}
	d = int32(uint32(c) >> 8)
j:
	q = d & 15
	if q != 0 {
		goto k
	}
	i = h | 4
l:
	if q != 0 {
		goto m
	}
	e = int32(uint32(d) >> 4)
n:
	r = e & 3
	if r != 0 {
		goto o
	}
	j = i | 2
p:
	if r != 0 {
		goto q
	}
	b = int32(uint32(e) >> 2)
r:
	if b&1 != 0 {
		k = b
		l = j
		goto a
	}
	if b == 0 {
		goto s
	}
	s = 1
	k = int32(uint32(b) >> (uint(s) % 32))
	l = j + s
a:
	*(*int32)(unsafe.Add(t, uint32(l0))) = k
	return l
s:
	return 32
b:
	if a&1 != 0 {
		goto t
	}
	n = 2
	if a&n != 0 {
		goto u
	}
	f = n
v:
	k = int32(uint32(a) >> (uint(f) % 32))
	l = f
	goto a
t:
	return 0
u:
	f = 1
	goto v
c:
	g = 0
	goto d
e:
	c = a
	goto f
g:
	h = g
	goto h
i:
	d = c
	goto j
k:
	i = h
	goto l
m:
	e = d
	goto n
o:
	j = i
	goto p
q:
	b = e
	goto r
}
func Fn333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, f, d, k, l, n, o, p, q, r, s, g int32
	var t, u, v, w, x int32
	_, _, _, _ = n, r, u, w
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if i != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = j
d:
	d = f + 16
	k = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if k == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	q = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	g = *(*int32)(unsafe.Add(b, _consts[14]))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if t == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 8536367, 8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto f
	}
	f = e
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	l = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 8648926, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	u = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 8649060, 15)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn437(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, C, j, D, e, E, F, k, l, G, f, g, H, I, n, o int32
	var J, p, q, r, s, t, u, K, h, v, w, c, x, d, L, y int32
	var z, A, B int32
	i = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 2 {
		goto c
	}
	e = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn689(m, e, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		p = e
		q = k
		goto e
	}
	f = l
f:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 6 {
		goto g
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, g, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = n
e:
	r = 4
	s = p
	t = q
	u = 9
h:
	m.StepsLeft = a - 1
	Fn672(m, u, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = 16
	w = f + v
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = h + v
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if w == x {
		goto i
	}
	L = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto j
	}
	y = d
k:
	m.StepsLeft = a - 1
	z = Fn10583(m, w, x, y)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	A = base.B2i32(uint32(d) < uint32(c)) - L
m:
	B = A
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	m.StepsLeft = a
	return
c:
	j = 2
	m.StepsLeft = a - 1
	Fn671(m, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		r = 0
		s = i
		t = i
		u = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto f
g:
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	h = I
	goto b
i:
	B = 0
	goto n
j:
	y = c
	goto k
l:
	A = z
	goto m
}
func Fn439(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, G, p, H, e, I, J, q, r, K, f, g, L, N, s, t int32
	var O, u, v, w, x, y, z, P, h, A, B, c, C, d, Q, D int32
	var i, j, k, l, R, S, E, F, n int32
	o = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn689(m, e, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		u = e
		v = q
		goto f
	}
	f = r
g:
	g = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn689(m, g, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto b
	}
	u = g
	v = s
f:
	w = 4
	x = u
	y = v
	z = 9
i:
	m.StepsLeft = a - 1
	Fn672(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = 16
	B = f + A
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	C = h + A
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if B == C {
		goto j
	}
	Q = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto k
	}
	D = d
l:
	i = B
	j = C
	k = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto n
	}
	l = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[17]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[17]))))
	if E == F {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
	n = E - F
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
d:
	p = 2
	m.StepsLeft = a - 1
	Fn671(m, p, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		w = 0
		x = o
		y = o
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(e)))
	f = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	h = N
	goto b
j:
	n = 0
	goto c
k:
	D = c
	goto l
n:
	n = base.B2i32(uint32(d) < uint32(c)) - Q
	goto c
}
func Fn443(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, d, h, e, i, r, f, j, s, k, t, l int32
	var u, v, w, g, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = p
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		g = h
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if e == 0 {
		goto b
	}
	if e == 10 {
		goto d
	}
	f = c
	j = e
e:
	if j != 7 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if s == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if t&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn443(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if v == 0 {
		g = h
		goto a
	}
b:
	c = c + (o<<1&8 ^ 24)
	d = d - 1
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & -33
	m.StepsLeft = b
	return g
a:
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	f = i + 8
	j = r
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	Fn679(m, 2, 8397969, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = l
		goto a
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn455(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, g, p, h, i, q, j, k, l, n, r, d, e, s, t int32
	var u, v, w, f, x, y int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto c
	}
	i = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 8 {
		goto d
	}
	j = 18
	k = i
	l = 9
	n = 1
e:
	m.StepsLeft = a - 1
	Fn672(m, l, n, 0, j, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	e = Fn4386(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+24))
	if u != 0 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if v != 10388308 {
		f = c
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	f = int32(uint32(w&32) >> 5)
b:
	m.StepsLeft = a - 1
	x = Fn4594(m, e, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 0
		j = h
		k = 0
		l = c
		n = h
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10397548
	m.StepsLeft = a
	return
}
func Fn471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, z, A, B, k, l, n, g, h, C, D int32
	var o, p, q, r, d, i, E, e, F, G, H, I, s, j, J, t int32
	var u, K, L, N int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	x = Fn709(m, w, 8508374, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.I32_popcnt(f) != 1 {
		goto g
	}
	switch base.I32_ctz(f) - 8 {
	case 0:
		goto h
	case 1, 2, 6:
		k = f
		goto d
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8645925, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l != 0 {
		goto i
	}
	n = 12716208
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto l
	}
m:
	n = g + 32
	goto j
h:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599607, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if q == -1 {
		goto n
	}
	t = q
o:
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4459(m, k, p, u, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	o = l
q:
	p = o
	goto e
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = D
	goto q
k:
	p = 0
	goto e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto r
	}
	goto m
n:
	r = 12716208
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto u
	}
v:
	r = d + 32
	goto s
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H != 149 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	if s != 0 {
		j = s
		goto f
	}
c:
	j = e
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = J
	goto o
t:
	u = 0
	goto p
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 1 {
		goto w
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)+68))
	j = F
	goto f
}
func Fn483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, l, c, n, o, p, e, q, f, r, g, s int32
	var t, u int32
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	m.StepsLeft = b - 1
	c = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8395296, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto a
}
func Fn487(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, l, n, o, p, q, r, d, e, s, t int32
	var u, v, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(g)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	j = Fn709(m, i, 8607212, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if o == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[21]))
	r = *(*int32)(unsafe.Add(b, _consts[22]))
	d = r
	e = q * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if s != 0 {
		goto f
	}
c:
	f = 24
	d = d + f
	e = e - f
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn74(m, 12712716, 160, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+20))
	m.StepsLeft = a - 1
	Fn735(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x int32
	_ = t
	e = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn709(m, i, 8509529, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn491(m, c+8, 1, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn521(m, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, f, o, g, B, h, i, p, q, r, j, s, t, k, l int32
	var u, v, w, n, x, y, d, e, C, D, z, E int32
	A = m.G0
	c = A - 16
	m.G0 = c
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o != 0 {
		f = o
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	B = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch B - 5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d&2 != 0 {
		goto g
	}
	if d&1 != 0 {
		goto h
	}
	if d&268435456 != 0 {
		goto i
	}
	e = 8437543
a:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if d&268435456 != 0 {
		goto j
	}
	z = 8599171
k:
	m.StepsLeft = a - 1
	Fn4466(m, 1, z, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
f:
	k = g + 16
	l = 8486643
	u = 9
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v == w {
		goto n
	}
	y = v - w
o:
	if y == 0 {
		goto c
	}
	goto b
e:
	h = g + 16
	i = 8467279
	p = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == r {
		goto q
	}
	t = q - r
r:
	if t != 0 {
		goto b
	}
	goto c
q:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto p
	}
	t = 0
	goto r
n:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto m
	}
	y = 0
	goto o
g:
	e = 8420919
	goto a
h:
	e = 8569804
	goto a
i:
	e = 8505365
	goto a
j:
	z = 8625349
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn533(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, j, k, l, h, e, f, n, i, o, p, q int32
	g = *(*int32)(unsafe.Add(b, _consts[23]))
	c = g
	d = g<<2 - 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < c {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[23]))
	e = h
	f = h<<2 - 4
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[23])) = 0
	q = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*int32)(unsafe.Add(b, _consts[25])) = q
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[24]))
	k = *(*int32)(unsafe.Add(b, uint32(j+d)))
	m.StepsLeft = a - 1
	Fn394(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = c - 1
		d = d - 4
		goto a
	}
e:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, _consts[24]))
	i = *(*int32)(unsafe.Add(b, uint32(n+f)))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
g:
	e = e - 1
	f = f - 4
	goto c
f:
	m.StepsLeft = a - 1
	Fn10608(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn624(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, T, U, k, V, W, h, e, y, z, A, l, B, X, Y int32
	var Z, f, n, C, aa, D, ab, ac, ad, i, E, F, ae, G, af, H int32
	var j, ag, ah, ai, aj, I, ak, J, K, o, p, q, r, al, am, L int32
	var N, s, O, an, P, Q, t, u, v, w, ao, ap, R, S, x, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if T != 515 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if U&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V != 64 {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if W != 6 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	l = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == l {
		goto e
	}
	f = y
	n = z
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)+264))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa == f {
		goto g
	}
	i = f
	E = n
h:
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ae != i {
		goto i
	}
	G = 16
	m.StepsLeft = b - 1
	af = Fn4695(m, e+G, i, F+G, i)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto j
	}
	H = 3
k:
	j = H
b:
	if j != 2 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ah != 64 {
		c = d
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ai != 64 {
		c = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aj != 6 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ak != 3 {
		c = d
		goto a
	}
	J = I + 16
	K = 8423612
	if J == K {
		goto l
	}
	o = J
	p = K
	q = 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	r = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[17]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[17]))))
	if L == N {
		o = o + r
		p = p + r
		q = q - r
		goto m
	}
	s = L - N
c:
	if s == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if an != 3 {
		c = d
		goto a
	}
	P = O + 16
	Q = 8422890
	if P == Q {
		goto p
	}
	t = P
	u = Q
	v = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
	w = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[17]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[17]))))
	if R == S {
		t = t + w
		u = u + w
		v = v - w
		goto q
	}
	x = R - S
d:
	c = base.B2i32(x == 0)
a:
	m.StepsLeft = b
	return c
e:
	B = 16
	m.StepsLeft = b - 1
	X = Fn4695(m, e+B, l, A+B, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[27]))
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = Z
		n = Y
		goto f
	}
	j = 1
	goto b
g:
	D = 16
	m.StepsLeft = b - 1
	ab = Fn4695(m, e+D, f, C+D, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[27]))
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = ad
		E = ac
		goto h
	}
	j = 2
	goto b
i:
	j = 0
	goto b
j:
	H = 0
	goto k
l:
	s = 0
	goto c
n:
	s = 0
	goto c
o:
	m.StepsLeft = b
	return 1
p:
	x = 0
	goto d
r:
	x = 0
	goto d
}
func Fn671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, d, o, p, g, h, f, i, q, j, r, k, s int32
	_ = p
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	d = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = base.B2i32(uint32(e) < uint32(l0))
	if uint32(e) < uint32(l0) {
		goto c
	}
	g = 8404636
d:
	if l0 == l1 {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if uint32(e) < uint32(l0) {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 1 {
		goto i
	}
	i = 8461380
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn4473(m, 8500200, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	k = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 8408348
	goto d
e:
	h = 8394277
	goto f
g:
	f = l0
	goto h
i:
	i = 8762000
	goto j
k:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, p, C, q, i, D, E, r, s, F, t, u, v, w, G int32
	var e, x, d, H, y, z, I, c, f, g, h, j, k, J, K, L int32
	var N, O, P, l, n, A, Q int32
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto e
	}
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, i, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto c
	}
	t = r
	u = 9
	v = i
	w = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = e + z
	f = I
	g = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = d + z + g
	if f == 0 {
		goto i
	}
	j = f - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 43 {
		goto j
	}
	if base.B2i32(k != 37)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	L = Fn10496(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn10496(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn846(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	l = c + 2
	n = f - 3
d:
	A = 1
	c = l + A
	f = n
	g = g + A
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = 0
		t = q
		u = o
		v = 0
		w = q
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	e = E
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = b
	return
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto k
j:
	J = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(J)
	l = c
	n = j
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	l = c
	n = j
	goto d
}
func Fn852(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, k, C, l, h, D, E, n, o, F, p, q, r, s, G int32
	var e, t, d, H, u, v, I, c, f, g, i, w, x, J, K, L int32
	var N, O, y, z, A, P int32
	j = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != j {
		goto d
	}
	h = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, h, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	p = n
	q = 9
	r = h
	s = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	d = Fn4978(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	v = 16
	I = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = e + v
	f = I
	g = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + v + g
	if f == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = f - 1
	if base.B2i32(w != 37)|base.B2i32(uint32(x) < 2) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	K = Fn10496(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn10496(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn846(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(O)
	y = c + 2
	z = f - 3
i:
	A = 1
	c = y + A
	f = z
	g = g + A
	goto g
d:
	k = 1
	m.StepsLeft = a - 1
	Fn671(m, k, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = 0
		p = l
		q = j
		r = 0
		s = l
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = E
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	m.StepsLeft = a
	return
h:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(P)
	goto j
b:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	y = c
	z = x
	goto i
}
func Fn869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, c, t, d, h, i, u, j, k, l, v int32
	var n, w, x, y, e, z, A, B, o, C int32
	_ = A
	p = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 775
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	if d == 0 {
		e = c
		goto c
	}
	h = 69
	m.StepsLeft = b - 1
	i = Fn10588(m, d, h)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == h {
		goto d
	}
	j = 0
e:
	if j == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, 12726016)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	e = y
c:
	m.StepsLeft = b - 1
	Fn872(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn4537(m, 12716056, l0, 12726016)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[30]))
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = i
	goto e
f:
	k = 101
	m.StepsLeft = b - 1
	l = Fn10588(m, d, k)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == k {
		goto h
	}
	n = 0
i:
	if n == 0 {
		e = c
		goto c
	}
	goto g
h:
	n = l
	goto i
}
func Fn886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, e, g, h, i, j, k, l, o, p, q, n, r, s int32
	var t, u, v int32
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	f = base.I32_extend8_s(d)
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b
	case 9, 10, 11, 12, 13:
		goto c
	default:
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
	if d == 39 {
		goto d
	}
b:
	e = 0
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g & 255
	i = h - 9
	if int32(1)<<(uint(i)%32)&8388639 != 0 {
		goto h
	}
	j = 0
i:
	k = 0
	if j|base.B2i32(h == k) == k {
		goto j
	}
	m.StepsLeft = a - 1
	p = Fn896(m, b, e, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
c:
	b = b + 1
	goto e
f:
	m.StepsLeft = a - 1
	u = Fn4987(m, 8762000)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	n = b + 1
	m.StepsLeft = a - 1
	r = Fn10596(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn896(m, n, r, f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
h:
	j = base.B2i32(uint32(i) <= 23)
	goto i
j:
	l = 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(e+b+l))))
	e = e + l
	g = o
	goto g
a:
	m.StepsLeft = a
	return 0
}
func Fn902(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, c, d, e, g, q, f, r, p, s, h, i int32
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	l = k - 97
	if base.B2i32(22 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&4325377 == j) != 0 {
		goto b
	}
	n = k
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 0
	c = o
	d = o
	e = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 3 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
	f = 1
h:
	if e != 0 {
		goto i
	}
	p = f
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(s)
	m.StepsLeft = b
	return
b:
	n = 119
	goto c
a:
	c = c + 1
	d = h
	e = i
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+67)))))
	if g != 43 {
		goto k
	}
	h = d
	i = 1
	goto a
l:
	if g != 0 {
		h = d
		i = e
		goto a
	}
	goto f
k:
	if g != 98 {
		goto l
	}
	h = 1
	i = e
	goto a
g:
	q = 98
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(q)
	f = 2
	goto h
i:
	r = 43
	*(*uint8)(unsafe.Add(a, uint32(f+l1))) = uint8(r)
	p = f + 1
	goto j
}
func Fn934(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, p, j, e, f, k, l, n, q, r, o, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 60 {
		goto c
	}
	j = 1
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == 0 {
		goto a
	}
	if k != 62 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + l
	n = e - l
	if n <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4988(m, c+j, n)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
f:
	o = d - 1
	if o <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn4988(m, c, o)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return s
c:
	d = 1
	h = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 25 < uint32((h&223-65)&255) {
		goto f
	}
	i = d + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = d + 1
	h = p
	goto g
e:
	e = e + 1
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, o, p, q, r, c, g, h, i, s, j, t, d, u int32
	var v, e, w, x, y, z int32
	var k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = 20
	*(*int32)(unsafe.Add(a, uint32(l+n*f))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o+p*f)+4)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	r = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = r + c
	h = g + 1
	m.StepsLeft = b - 1
	i = Fn4979(m, q, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	m.StepsLeft = b - 1
	j = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		base.MemoryCopy(m, c+i, l3, j)
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(d)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 20
	*(*int32)(unsafe.Add(a, uint32(u+v*e)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(w+x*e)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(y+z*e)+16)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
}
func Fn950(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, e, f, a, r, s, g, t, d, h, u, v, i, j, k, l int64
	var n, o, w, p, q, x int64
	c = l0 + 719468
	if c < 0 {
		e = l0 + 573372
	} else {
		e = c
	}
	f = base.I64_div_s(e, int64(146097))
	a = f*-146097 + c
	r = base.I64_div_u_s(a, int64(36524))
	s = base.I64_div_u_s(a, int64(146096))
	g = 1460
	t = base.I64_div_u_s(a, g)
	d = r + a - (s + t)
	h = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = h + f*400
	u = base.I64_div_u_s(d, g)
	v = base.I64_div_u_s(d, int64(36500))
	i = a - u + v + h*-365
	j = 5
	k = 2
	l = i*j + k
	n = 153
	o = base.I64_div_u_s(l, n)
	w = base.I64_div_u_s(o*n+k, j)
	*(*int64)(unsafe.Add(b, uint32(l3))) = i - w + 1
	if uint64(l) < 1530 {
		p = 3
	} else {
		p = -9
	}
	q = p + o
	*(*int64)(unsafe.Add(b, uint32(l2))) = q
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = x + base.I64_extend_i32_u(base.B2i32(q < 3))
	return
}
func Fn953(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, k, l, N, n, e, o, p, O, P, Q, q, r, s, R int32
	var f, t, S, g, u, v, T, U, V, h, w, x, W, X, Y, y int32
	var c, i, z, A, B, C, Z, aa, j, D, E, F, G, H, I, J int64
	var K int64
	L = m.G0
	d = L - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch N - 1 {
	case 0, 1:
		n = 3600
		i = base.I64_extend_i32_s(k*n) + (c + base.I64_extend_i32_s(l))
		e = 0
		m.StepsLeft = b - 1
		Fn951(m, i, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
		z = 86400
		A = base.I64_rem_s(i, z)
		B = A>>63&z + A
		o = base.I32_wrap_i64(B)
		p = 60
		O = base.I32_rem_u_s(o, p)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(O)
		P = base.I32_div_u_s(o, n)
		C = base.I64_extend_i32_u(P)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		Q = base.I32_div_s(base.I32_wrap_i64(C*4294963696+B), p)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Q)
	case 2:
		q = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		s = d + 12
		R = m.G0
		f = R - 16
		m.G0 = f
		if r == q {
		} else {
			m.StepsLeft = b - 1
			t = Fn947(m, r, c, f+8)
			a = m.M
			b = m.StepsLeft
			if t == 0 {
			} else {
				if s != 0 {
					S = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(s))) = S
				} else {
				}
			}
		}
		m.G0 = f + 16
		Z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aa = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
		j = Z + aa
		g = 0
		m.StepsLeft = b - 1
		Fn951(m, j, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		D = 86400
		E = base.I64_rem_s(j, D)
		F = E>>63&D + E
		u = base.I32_wrap_i64(F)
		v = 60
		T = base.I32_rem_u_s(u, v)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(T)
		U = base.I32_div_u_s(u, int32(3600))
		G = base.I64_extend_i32_u(U)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		V = base.I32_div_s(base.I32_wrap_i64(G*4294963696+F), v)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(V)
	default:
		h = 0
		m.StepsLeft = b - 1
		Fn951(m, c, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
		H = 86400
		I = base.I64_rem_s(c, H)
		J = I>>63&H + I
		w = base.I32_wrap_i64(J)
		x = 60
		W = base.I32_rem_u_s(w, x)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(W)
		X = base.I32_div_u_s(w, int32(3600))
		K = base.I64_extend_i32_u(X)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
		Y = base.I32_div_s(base.I32_wrap_i64(K*4294963696+J), x)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Y)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn954(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, j, k, d, l, n, A, B, C, o, c, D, e, p, q int32
	var E, F, G, H, I, J, K, L, f int32
	var g, r, s, t, u, N, h, v, w, x, y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch z - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	m.StepsLeft = b
	return
b:
	f = 1
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn948(m, l1, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	h = l1 + N
	e = 0
	m.StepsLeft = b - 1
	Fn951(m, h, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(h, v)
	x = w>>63&v + w
	p = base.I32_wrap_i64(x)
	q = 60
	E = base.I32_rem_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(p, int32(3600))
	y = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	G = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), q)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn979(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn981(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 3600
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = base.I64_extend_i32_s(i*j) + (l1 + base.I64_extend_i32_s(k))
	d = 0
	m.StepsLeft = b - 1
	Fn951(m, g, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	r = 86400
	s = base.I64_rem_s(g, r)
	t = s>>63&r + s
	l = base.I32_wrap_i64(t)
	n = 60
	A = base.I32_rem_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(A)
	B = base.I32_div_u_s(l, j)
	u = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	C = base.I32_div_s(base.I32_wrap_i64(u*4294963696+t), n)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn1008(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, e, u, h, v, w, x, d, i, y, j int32
	var k, l, n, o, z, p, q, A int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto b
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn696(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = 9
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = x
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn679(m, i, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn672(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = 1000000000
	q = base.I32_div_u_s(d, p)
	m.StepsLeft = a - 1
	Fn1005(m, l1, q, d-q*p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, h, i, l, j, f, g, n, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if 246 <= uint32((e-58)&255) {
		goto c
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -9999999
e:
	f = c - 1
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	g = Fn4986(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	q = Fn10578(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	c = 1
	h = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((h-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	c = c + 1
	h = l
	goto j
d:
	j = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	d = j
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, g, d, f)
	goto i
}
func Fn1044(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var J, c, n, g, o, p, K, d, h, L, q, r, s, t, i, u int32
	var j, v, w, e, x, N, y, z, A, B, k, O, f, l, C, P int32
	var D, E int32
	var F, G, H, I int64
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = J + 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 8480812
	g = int32(*(*int8)(unsafe.Add(b, uint32(c-1))))
	o = 5
	p = g & 255
	K = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	if base.B2i32(p == K)|0 == 0 {
		goto b
	}
	u = n
	j = o
c:
	if j == 0 {
		goto d
	}
	v = u
	w = j
e:
	e = v
	x = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g&255 == N {
		goto g
	}
	y = 1
	z = x - y
	if z != 0 {
		e = e + y
		x = z
		goto f
	}
d:
	A = 0
h:
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B == 46 {
		goto j
	}
	f = c
	l = B
k:
	if l|32 != 109 {
		goto l
	}
	C = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	D = P
	E = C
m:
	if D == 46 {
		goto n
	}
o:
	if l1 == 12 {
		goto p
	}
	F = 0
q:
	G = 12
	if l1 != G {
		goto r
	}
	H = 0
s:
	if g&255|32 == 97 {
		goto t
	}
	I = H
u:
	m.StepsLeft = a
	return I
b:
	d = n
	h = o
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	q = L ^ p*16843009
	r = -2139062144
	if (16843008-q|q)&r != r {
		v = d
		w = h
		goto e
	}
	s = 4
	t = d + s
	i = h - s
	if 3 < uint32(i) {
		d = t
		h = i
		goto v
	}
	u = t
	j = i
	goto c
g:
	A = e
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto a
j:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	f = k
	l = O
	goto k
l:
	D = l
	E = f
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = E + 1
	goto o
p:
	F = -12
	goto q
r:
	H = G
	goto s
t:
	I = F
	goto u
}
func Fn1065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, w, x, h, y, z, A, B, i, d, e, j, C, D int32
	var E, F, G, H, c, I, J, K, L, f, k, l, n, o, p int32
	var q, r, s, t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto c
	}
b:
	m.StepsLeft = b - 1
	A = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
c:
	i = g - 8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn4470(m, C, 8425681, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E == 0 {
		goto g
	}
	c = j
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if I == 0 {
		goto i
	}
	f = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(k)+176))
	r = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if q == r {
		goto k
	}
	if q < r {
		goto l
	}
	n = 1
m:
	o = n
n:
	p = o
o:
	m.StepsLeft = b
	return p
d:
	e = h - 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto f
	}
	goto e
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	Fn970(m, d, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	c = H
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn970(m, c, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = L
	goto j
k:
	s = *(*int64)(unsafe.Add(a, uint32(k)+48))
	t = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if s == t {
		o = 0
		goto n
	}
	if s < t {
		goto p
	}
	l = 1
q:
	p = l
	goto o
p:
	l = -1
	goto q
l:
	n = -1
	goto m
}
func Fn1133(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, e, f, g, h, k, l, n, o, p, q int32
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	Fn4470(m, p, 8462617, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto e
	}
	if e == 2 {
		d = f
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, _consts[34]))
	if e != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn4470(m, h, 8462723, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn4470(m, h, 8462846, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1157(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, l, e, n, o, p, f, d, q, r, s, t, u int32
	var g, v, w, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	n = Fn710(m, j, e, 8454009, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = c - 1
	g = Fn1104(m, s, t, d, base.B2i32(u != 0))
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = c - 1
	Fn1133(m, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 6
	goto g
}
func Fn1161(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, h, r, d, s, t, i, j, u, k, l, n int32
	var o, v, e, w, x, y, z, A, B, C, D int32
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != g {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, d, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto c
	}
	k = 9
	l = d
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, k, n, 0, o, l)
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
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	y = Fn1066(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = y
	m.StepsLeft = a - 1
	A = Fn1159(m, c, e+16, w, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto c
g:
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1181(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, o, p, q, r, s, d int32
	var t int32
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if i == 8 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, h, f, 8508357, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1182(m, n, o, p, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1244(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ad, e, f, x, y, z, g, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, o, p, N, O, P, q int32
	var Q, R, S, r, s, T, U, V, t, W, X, c, u, v, Y, Z int32
	var aa, w, ab, ac int32
	var ae int64
	d = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ad - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 8:
		goto g
	case 13:
		goto h
	case 15:
		goto i
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
i:
	u = l0 + 16
	v = 8540985
	Y = 18
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Z == aa {
		goto k
	}
	ac = Z - aa
l:
	m.StepsLeft = a
	return base.B2i32(ac == 0)
h:
	S = 16
	r = l0 + S
	s = 8541004
	T = S
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U == V {
		goto n
	}
	X = U - V
o:
	c = base.B2i32(X == 0)
	goto a
g:
	o = l0 + 16
	p = 8451868
	N = 11
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O == P {
		goto q
	}
	R = O - P
r:
	if R == 0 {
		goto b
	}
	c = d
	goto a
f:
	ae = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	if ae == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
c:
	k = l0 + 16
	l = 8574407
	H = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto t
	}
	L = I - J
u:
	if L == 0 {
		goto b
	}
	c = d
	goto a
e:
	h = l0 + 16
	i = 8414415
	C = 7
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto w
	}
	G = D - E
x:
	if G == 0 {
		goto b
	}
	c = d
	goto a
d:
	e = l0 + 16
	f = 8409814
	x = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == z {
		goto z
	}
	B = y - z
A:
	if B != 0 {
		c = d
		goto a
	}
	goto b
z:
	g = 1
	A = x - g
	if A != 0 {
		e = e + g
		f = f + g
		x = A
		goto y
	}
	B = 0
	goto A
w:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto v
	}
	G = 0
	goto x
t:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto s
	}
	L = 0
	goto u
q:
	q = 1
	Q = N - q
	if Q != 0 {
		o = o + q
		p = p + q
		N = Q
		goto p
	}
	R = 0
	goto r
n:
	t = 1
	W = T - t
	if W != 0 {
		r = r + t
		s = s + t
		T = W
		goto m
	}
	X = 0
	goto o
k:
	w = 1
	ab = Y - w
	if ab != 0 {
		u = u + w
		v = v + w
		Y = ab
		goto j
	}
	ac = 0
	goto l
}
func Fn1302(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, e, o, p, d, q, r, s, t, c, f int32
	var u, g, v int32
	_, _, _ = j, n, q
	h = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if h&16 != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn1303(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	j = 12623552
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = k ^ 1048576
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	if l == 0 {
		goto c
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 12623520
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	if e <= 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	d = o + p*(e-1)
j:
	if d == 0 {
		goto c
	}
	q = 12623520
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = r - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	m.StepsLeft = b - 1
	Fn1304(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn419(m, 12623520)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
i:
	d = 0
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	goto g
k:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, z, c, d, A, p, g, B, q, r, h, e, i, f, j, s int32
	var C, D, k, t, u, v, l, n, E, F, G, w, x, y, H, I int32
	var J, K int32
	_ = J
	o = 0
	z = *(*int32)(unsafe.Add(b, _consts[44]))
	c = z
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(A) <= uint32(l1) {
		c = d
		goto a
	}
	p = c + 8
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g+l1))))
	if base.B2i32(B != 58)&base.B2i32(base.B2i32(l2 != o)&base.B2i32(uint32(l2) < uint32(l1)) == o) != 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q != 0 {
		goto e
	}
	v = l0
f:
	l = v
	n = 0
b:
	m.StepsLeft = a - 1
	E = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn10497(m, F)
	b = m.M
	a = m.StepsLeft
	w = E - G
g:
	if w != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = d
i:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = y
k:
	m.StepsLeft = a - 1
	Fn394(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = 12623928
	K = *(*int32)(unsafe.Add(b, _consts[46]))
	*(*int32)(unsafe.Add(b, _consts[46])) = K - 1
	c = d
	goto a
d:
	w = 0
	goto g
e:
	r = 1
	h = g + r
	e = l0
	i = l1 - r
	f = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(j == s)|base.B2i32(i == s) != 0 {
		l = e
		n = f
		goto b
	}
	if f != j {
		goto m
	}
n:
	k = 1
	t = e + k
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u != 0 {
		h = h + k
		e = t
		i = i - k
		f = u
		goto l
	}
	v = t
	goto f
m:
	m.StepsLeft = a - 1
	C = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	if C != D {
		l = e
		n = f
		goto b
	}
	goto n
h:
	*(*int32)(unsafe.Add(b, uint32(x))) = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y
	goto k
c:
	m.StepsLeft = a
	return
}
func Fn1376(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, d, j, k, q, r, s, t, u, v, w, x, c int32
	var y, l, z, A, B, C, D, f, n, E, o, F int32
	var p, G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	d = e
b:
	if d == 0 {
		goto e
	}
	k = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = h
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto g
	}
	k = j
	goto f
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	l = base.I32_wrap_i64(p)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if z == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn4978(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto l
	}
m:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	Fn1378(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b - 1
	u = Fn4928(m, 28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	A = Fn4928(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, f, E, n)
	goto m
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, d, i, e, o, c, p, q, r, s, f, t, g, u int32
	var v, j, w, k int32
	l = l1
	n = m.G0
	h = 16
	d = n - h
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	i = 8
	*(*int32)(unsafe.Add(b, _consts[47])) = d + i
	e = -1
	o = m.G0
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	p = Fn550(m, l0, c+12, c+i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn1432(m, l2, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[49])) = f
	*(*int32)(unsafe.Add(b, _consts[50])) = f
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[51])) = f + t
	g = 0
b:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	k = e
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(l)
	m.StepsLeft = a - 1
	u = Fn1437(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a - 1
	Fn1431(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = j
	goto d
e:
	j = -1
	goto f
}
func Fn1444(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, d, i, j, g, k, l, n, o, p, q, e, r, s int32
	var t, u, v int32
	_ = n
	h = m.G0
	c = h - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[52]))
	if f != 0 {
		goto c
	}
	d = 8483349
d:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn4987(m, 8739576)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
f:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if r == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8461360, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	i = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4978(m, i+j+128)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[53]))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a - 1
	n = Fn10565(m, g, 8727910, c+32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = g
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	s = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	Fn10554(m, s, 8461187, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, c, e, l, g, n, f, h, i, o, j int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if k != 34 {
		goto a
	}
	d = l1
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if e != 92 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if l != 92 {
		goto a
	}
	g = d + 2
e:
	if l0 != 0 {
		goto f
	}
g:
	d = g
	c = c + 1
	goto c
b:
	m.StepsLeft = a
	return j
a:
	if l0 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	j = o
	goto b
i:
	if l0 == 0 {
		j = c
		goto b
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(n)
	m.StepsLeft = a
	return c
d:
	if e == 34 {
		goto i
	}
	if base.B2i32(e == 39)|base.B2i32(e == 44) != 0 {
		goto a
	}
	g = d + 1
	goto e
f:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(e)
	goto g
h:
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	*(*uint8)(unsafe.Add(b, uint32(l0+f))) = uint8(h)
	i = f + 1
	if h != 0 {
		f = i
		goto j
	}
	m.StepsLeft = a
	return i - 1
}
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, T, e, t, U, V, W, u, X, v, Y, w, x, j, Z, aa int32
	var f, ab, o, ac, y, z, ad, A, g, k, p, B, C, D, E, q int32
	var F, G, H, ae, r, af, ag, I, ah, J, ai, K, L, l, aj, ak int32
	var h, al, N, s, am, an, O, ao, P, ap, Q, R, n, aq, ar, i int32
	var as, S, d int32
	c = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if T != 626 {
		d = c
		goto a
	}
	e = c
	t = l0 + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto k
	}
	r = 624
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&4 != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = J + (ai|r)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto b
	}
	l = L + J
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == aj {
		goto n
	}
o:
	K = l + 12
	goto m
a:
	m.StepsLeft = b
	return d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if U&4 != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = v + (Y|e)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto c
	}
	j = x + v
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == Z {
		goto r
	}
s:
	w = j + 12
	goto q
t:
	if f == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab != 6 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac != 8 {
		d = c
		goto a
	}
	y = 1
	z = t + 4
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	A = int32(uint32(ad) >> (uint(y) % 32))
	g = 0
	k = o + 17
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == A {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	B = p & 223
	C = B - 65 ^ (B - 71)
	D = 31
	if int32(uint32(C)>>(uint(D)%32))|(p^48-10)>>(uint(D)%32) == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = E & 223
	F = q - 65 ^ (q - 71)
	G = 31
	if int32(uint32(F)>>(uint(G)%32))|(E^48-10)>>(uint(G)%32) == 0 {
		goto d
	}
	H = 31
	ae = q + F>>(uint(H)%32)&217 - 16 | (C>>(uint(H)%32)&9+p)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(ae)
	g = g + 1
	k = k + 2
	goto u
e:
	goto t
c:
	f = 0
	goto e
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(e) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = W + e<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if X != 0 {
		f = u
		goto e
	}
	goto c
r:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aa == 0 {
		f = j
		goto e
	}
	goto s
v:
	if uint32(A) <= uint32(g) {
		e = e + y
		t = z
		goto j
	}
	d = c
	goto a
d:
	goto v
w:
	if h == 0 {
		d = c
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if al != 4 {
		d = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if 624 < uint32(N) {
		d = c
		goto a
	}
	s = 625
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am&4 != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = P + (ap|s)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto f
	}
	n = R + P
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if s == aq {
		goto z
	}
i:
	Q = n + 12
	goto y
g:
	goto w
b:
	h = 0
	goto g
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ag) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[55]))))
	if ah != 0 {
		h = I + 9984
		goto g
	}
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ak == 0 {
		h = l
		goto g
	}
	goto o
A:
	if i == 0 {
		d = c
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 4 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	d = base.B2i32(uint32(S) < 2)
	goto a
h:
	goto A
f:
	i = 0
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(an) <= uint32(s) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[56]))))
	if ao != 0 {
		i = O + 10000
		goto h
	}
	goto f
z:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar == 0 {
		i = n
		goto h
	}
	goto i
	goto i
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1531(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1531(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1604(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, o, H, d, I, J, p, q, K, e, f, L, N, r, s int32
	var O, t, u, v, w, x, y, P, g, h, Q, z, i, j, k, A int32
	var B, C, l, D, n, E, F int32
	c = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = a - 1
	q = Fn689(m, d, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		t = d
		u = p
		goto f
	}
	e = q
g:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn689(m, f, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto b
	}
	t = f
	u = r
f:
	v = t
	w = 4
	x = u
	y = 9
i:
	m.StepsLeft = a - 1
	Fn672(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(h) <= uint32(Q) {
		goto j
	}
	F = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = F
	m.StepsLeft = a
	return
d:
	o = 2
	m.StepsLeft = a - 1
	Fn671(m, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	e = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = N
	goto b
j:
	z = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = e + z
	k = g + z
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B == C {
		goto m
	}
	n = B - C
c:
	if n != 0 {
		goto n
	}
	E = 3
o:
	F = E
	goto k
m:
	l = 1
	D = A - l
	if D != 0 {
		j = j + l
		k = k + l
		A = D
		goto l
	}
	n = i
	goto c
n:
	E = 2
	goto o
}
func Fn1606(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, H, o, I, e, J, K, p, q, L, f, g, N, O, r, s int32
	var P, t, u, v, w, x, y, Q, h, z, c, A, i, j, k, B int32
	var C, D, l, E, n, F, G int32
	d = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != 2 {
		goto d
	}
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = a - 1
	q = Fn689(m, e, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		t = e
		u = p
		goto f
	}
	f = q
g:
	g = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if N == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn689(m, g, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto b
	}
	t = g
	u = r
f:
	v = t
	w = 4
	x = u
	y = 9
i:
	m.StepsLeft = a - 1
	Fn672(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(c) <= uint32(z) {
		goto j
	}
	G = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G
	m.StepsLeft = a
	return
d:
	o = 2
	m.StepsLeft = a - 1
	Fn671(m, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		v = d
		w = d
		x = d
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	K = *(*int32)(unsafe.Add(b, uint32(e)))
	f = K
	goto g
h:
	O = *(*int32)(unsafe.Add(b, uint32(g)))
	h = O
	goto b
j:
	A = 16
	i = 0
	if c == i {
		n = i
		goto c
	}
	j = z + f - c + A
	k = h + A
	B = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if C == D {
		goto m
	}
	n = C - D
c:
	if n != 0 {
		goto n
	}
	F = 3
o:
	G = F
	goto k
m:
	l = 1
	E = B - l
	if E != 0 {
		j = j + l
		k = k + l
		B = E
		goto l
	}
	n = i
	goto c
n:
	F = 2
	goto o
}
func Fn1623(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, d, t, h, i, u, v, j, k, l, n int32
	var w, x, e, o, y, z, p, A int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	u = Fn696(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
f:
	n = 0
	m.StepsLeft = a - 1
	Fn672(m, l, j, n, n, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	if 256 <= uint32(e) {
		goto h
	}
	p = e
i:
	A = *(*int32)(unsafe.Add(b, uint32(p&255<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	e = h
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	Fn10345(m, o, 8192, 8667930, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	p = z
	goto i
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, h, v, c, w, x, i, j, y, d, e, z, A, k, l int32
	var B, n, o, p, q, r, s, C, f, t, D, E, F int32
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, c, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		n = c
		o = i
		goto e
	}
	d = j
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn689(m, e, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto b
	}
	n = e
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = a - 1
	Fn672(m, s, r, 0, p, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	t = 16
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	F = Fn1555(m, d+t, D, f+t, E, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = 0
		q = g
		r = g
		s = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	f = A
	goto b
}
func Fn1700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var p, g, a, c, e, h, i, j, k, f, l, n, o, q int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	g = int32(uint32(p) >> 1)
	a = 0
	c = l0 + 17
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == g {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c-1))))
		h = e & 223
		i = h - 65 ^ (h - 71)
		j = 31
		if int32(uint32(i)>>(uint(j)%32))|(e^48-10)>>(uint(j)%32) == 0 {
			break
		}
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		f = k & 223
		l = f - 65 ^ (f - 71)
		n = 31
		if int32(uint32(l)>>(uint(n)%32))|(k^48-10)>>(uint(n)%32) == 0 {
			break
		}
		o = 31
		q = f + l>>(uint(o)%32)&217 - 16 | (i>>(uint(o)%32)&9+e)<<4
		*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(q)
		a = a + 1
		c = c + 2
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(a))
}
func Fn1735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, g, h, u, i, j, e, v, w, k, l, n, x, o, p int32
	var f, y, z, q, r, s, c int32
	m.StepsLeft = b - 1
	d = Fn4702(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto d
	}
	i = l1
	j = g
e:
	if j == 8 {
		goto f
	}
	if d != 0 {
		c = d
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = base.B2i32(uint32(s) < uint32(r)) - base.B2i32(uint32(r) < uint32(s))
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = u
	goto e
f:
	switch d {
	case 0:
		goto b
	case 1:
	default:
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	if w&16 == 0 {
		c = 1
		goto a
	}
	k = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto g
	}
	o = l0
	p = l
h:
	if p&255 != 8 {
		c = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	if z&16 == 0 {
		c = k
		goto a
	}
	if f == e {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto i
	}
	q = 1
j:
	m.StepsLeft = b
	return q
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = x
	goto h
i:
	q = -1
	goto j
}
func Fn1893(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, g, n, c, s, h, t, u, v, w, d, e, i, j, o int32
	var p, q, r, k int32
	f = 0
	if l0 == f {
		k = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		k = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	c = Fn4970(m, 4088)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c
	e = w
g:
	i = d + 8
	j = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j <= e {
		goto i
	}
	k = i + e<<4
a:
	m.StepsLeft = b
	return k
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n < 255 {
		d = g
		e = n
		goto g
	}
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto f
i:
	o = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i+j<<(uint(o)%32))+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(i+q<<(uint(o)%32))+12)) = p
	j = r
	goto h
}
func Fn1921(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, t, d, u, v, h, i, w, e, x, j, y, k, l int32
	var n, o, p, q, r, z, A, s, B int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	k = d
	l = h
	n = 4
f:
	o = 9
	p = k
	q = n
	r = l
g:
	m.StepsLeft = a - 1
	Fn672(m, o, r, 0, q, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn1920(m, l1, e+16, x, s, 8532469)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	s = A
	goto c
d:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, 2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		o = g
		p = c
		q = c
		r = c
		goto g
	}
a:
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 1 {
		s = 0
		goto c
	}
	j = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto h
	}
	k = j
	l = 2
	n = 6
	goto f
e:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, d, k, f, c, l, n, g, o, e, p, q, t, u, v int32
	var w, x, y, z, h, A, B, C, D, r, E, i int32
	j = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		goto g
	}
	if l5&2 != 0 {
		goto h
	}
b:
	if l4 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
i:
	i = 2
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn1378(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	e = g
e:
	if e == 0 {
		goto k
	}
	q = e
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	x = Fn1940(m, k, l0, l3, u, v, d+12, w&1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1378(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = c
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	e = n
	goto e
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto m
	}
	q = p
	goto l
a:
	m.StepsLeft = b
	return 0
n:
	r = c
	goto d
o:
	if f == 0 {
		i = h
		goto c
	}
	r = f
	goto d
h:
	h = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	B = Fn1940(m, k, l0, l3, h, h, d+12, A&1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto o
	}
	goto b
	goto b
}
func Fn1974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, i, c, o, j, p, q, r, k, e, f, g, s, d, t int32
	var u, v, h int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[58]))
	if i != 0 {
		goto f
	}
	c = 12624264
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn4514(m, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = r * 24
	f = k
	g = k + 20
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn734(m, l1, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto h
e:
	m.StepsLeft = a - 1
	Fn670(m)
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
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10397548
	goto c
f:
	c = i
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
	goto j
}
func Fn1981(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, e, n, o, f, p, q, r, g, s, h int32
	var t, u, v int32
	_ = q
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn1979(m, l0+48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn4953(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+23)) = uint8(e)
	n = *(*int32)(unsafe.Add(b, _consts[59]))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	o = *(*int32)(unsafe.Add(b, _consts[60]))
	*(*int32)(unsafe.Add(b, uint32(c)+19)) = o
	f = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn3207(m, p, c, d, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4647(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2075(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, x, h, y, c, z, A, i, j, B, k, d, C, D, l, n int32
	var E, o, p, q, r, s, t, F, e, u, G, v, H, I, w, f int32
	g = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, c, i)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		o = c
		p = i
		goto f
	}
	k = j
g:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	l = 2
	m.StepsLeft = a - 1
	n = Fn689(m, d, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	o = d
	p = l
f:
	q = 4
	r = o
	s = p
	t = 9
i:
	m.StepsLeft = a - 1
	Fn672(m, t, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	u = Fn2071(m, e, 9397904)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		f = 2
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v == 0 {
		f = 3
		goto c
	}
	m.StepsLeft = a - 1
	H = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	w = 2
k:
	f = w
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
d:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = 0
		r = g
		s = g
		t = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	k = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	e = D
	goto b
j:
	w = 3
	goto k
}
func Fn2104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, o, p, q, r, i, s, j, g, t, e, k, h, u, f, l int32
	var n, v, w, c int32
	b = 0
	m.StepsLeft = a - 1
	o = Fn3139(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3132(m, l0)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = b
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn3132(m, l0)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i < 0 {
		c = b
		goto a
	}
	if i&128 != 0 {
		goto c
	}
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3132(m, l0)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		c = b
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		c = b
		goto a
	}
	if g&128 != 0 {
		j = e
		goto d
	}
	k = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	h = Fn3132(m, l0)
	d = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if h < 0 {
		c = b
		goto a
	}
	f = h&127 | k<<7
	if 2048 < uint32(f) {
		c = b
		goto a
	}
	if h&128 != 0 {
		k = f
		goto e
	}
	l = 0
	if base.B2i32(e == l)|base.B2i32(f == l) != 0 {
		c = b
		goto a
	}
	n = 15
	if l2 != 0 {
		c = n
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(v))) = e
	w = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(w)+4)) = f
	c = n
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn2154(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, u, g, v, e, w, h, i, x, y, c, j, k, z, l int32
	var n, o, p, q, r, A, s, B, C, t, D int32
	d = 0
	f = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != f {
		goto b
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w != 6 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	c = y
d:
	j = 16
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn10596(m, c+j)
	b = m.M
	a = m.StepsLeft
	if k == z {
		goto e
	}
	l = 1
	n = j
f:
	o = 9
	p = e
	q = l
	r = n
g:
	m.StepsLeft = a - 1
	Fn672(m, o, q, 0, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	D = *(*int32)(unsafe.Add(b, _consts[61]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
b:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = f
		p = d
		q = d
		r = d
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, e, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto d
	}
	l = h
	n = 16
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn2150(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	C = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if C&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
i:
	t = 6
	goto j
}
func Fn2174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, o, p, q, r, s, t, f, g int32
	var u, d, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn718(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn740(m, l2, 8403582, 7)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn739(m, l2, 8403582, 7, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4647(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, g, u, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2208(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
		goto a
	case 1:
		goto b
	case 2:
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
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn2279(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, f, g, h, i, j, q, r, s, e, t, u, v, c, w int32
	var x, y, z, A, d, B, C, k, D, l, E, F, n int32
	_ = q
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+172)))
	if o == 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if F != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = a
	return l0 + n
d:
	p = m.G0
	f = p - 96
	m.G0 = f
	g = 0
	h = l0 + 168
	if base.B2i32(l0 == g)|base.B2i32(h == g) == g {
		goto h
	}
i:
	m.G0 = f + 96
	s = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if s == 0 {
		goto c
	}
	e = l0 + 84
	m.StepsLeft = a - 1
	t = Fn2300(m, e, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	c = 0
	w = *(*int32)(unsafe.Add(b, _consts[62]))
	if w == c {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[63]))
	if x == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[64]))
	if y == 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[65]))
	if z == 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[66]))
	d = base.B2i32(A != 0)
a:
	if d == 1 {
		goto k
	}
	k = 10
l:
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2250(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = 0
	base.MemoryFill(m, e, l, int32(84))
	m.StepsLeft = a
	return l
h:
	i = f + 12
	base.MemoryCopy(m, i, l0, int32(84))
	j = 0
	m.StepsLeft = a - 1
	q = Fn2217(m, i, j, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return 0
c:
	E = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+172)) = uint8(E)
	goto e
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	B = Fn2217(m, e, v, 0, 9406752)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
	goto l
f:
	n = 84
	goto g
}
func Fn2287(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, j, l, f, g, s, n, t, u, v, w, x, y, k, z int32
	var o, A, p, d, c, B, C, D, q, h, E, F, G, i int32
	_ = F
	e = 0
	r = m.G0
	j = r - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == e {
		i = e
		goto a
	}
	f = l0 + 16
	g = f + l
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 91 {
		goto g
	}
	k = 0
	z = m.G0
	o = z - 16
	m.G0 = o
	if base.B2i32(f == k)|base.B2i32(g == k) == k {
		goto h
	}
	p = k
i:
	m.G0 = o + 16
	if p == 1 {
		i = e
		goto a
	}
	d = 0
	if base.B2i32(f == d)|base.B2i32(g == d) != 0 {
		h = d
		goto b
	}
	c = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(c) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch B - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto e
	default:
		h = d
	case 4:
		goto l
	}
b:
	if h == 1 {
		i = e
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8404970
	E = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	F = Fn527(m, E, 0, 8591232, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	i = -1
a:
	m.G0 = j + 16
	m.StepsLeft = a
	return i
g:
	n = g - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 93 {
		goto c
	}
	if l == 1 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if u|32 != 118 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2267(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	i = e
	goto a
f:
	m.StepsLeft = a - 1
	x = Fn2265(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto c
	}
	i = e
	goto a
d:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	A = Fn2235(m, o+12, f, g)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(A == 0)
	goto i
k:
	h = 1
	goto b
e:
	c = q + 1
	goto j
l:
	if g-c < 3 {
		h = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto e
	default:
		h = d
		goto b
	}
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, o, p, q, c, r, j, s, e, t, u, v, k, w, d int32
	var l, x, y, f, g, z, A, B, h int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn4665(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn2269(m, l0, j, j+s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	l = 12710952
	switch d {
	case 0:
		h = d
		goto c
	case 1:
		goto f
	default:
	}
	if d != 13 {
		goto g
	}
	f = l
	g = 8404891
d:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn506(m, z, g, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = -1
c:
	m.StepsLeft = a
	return h
e:
	i = 0
	m.StepsLeft = a - 1
	o = Fn2269(m, l0, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	x = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = -1
		goto c
	}
	f = 12710928
	g = 8409440
	goto d
f:
	f = l
	g = 8591164
	goto d
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, G, c, x, d, l, Y, H, n, y, o, Z, I, p, z int32
	var q, aa, A, r, B, s, ab, J, K, e, f, j, ac, t, C, ad int32
	var L, N, O, P, D, Q, E, g, h, u, R, ae, S, T, v, i int32
	var k, af, U, ag, ah, V, W, F int32
	m.StepsLeft = a - 1
	w = Fn2278(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	G = 1
	c = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if c == 0 {
		F = G
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if x == 0 {
		F = G
		goto d
	}
	d = x - c
	l = 0
	if base.B2i32(c&3 == l)|base.B2i32(d == l) == l {
		goto h
	}
	e = c
	f = d
	j = base.B2i32(d != l)
b:
	if j == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(58 == ac)|base.B2i32(uint32(f) < 4) == 0 {
		goto i
	}
	Q = e
	E = f
j:
	if E == 0 {
		goto e
	}
	g = Q
	h = E
a:
	u = g
	R = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if 58 == ae {
		goto l
	}
	S = 1
	T = R - S
	if T != 0 {
		u = u + S
		R = T
		goto k
	}
e:
	v = 0
m:
	if v == 0 {
		goto f
	}
	i = x + (v ^ -1)
	if i <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn4978(m, i&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	U = k + 16
	if i != 0 {
		goto n
	}
o:
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(i+U))) = uint8(ag)
	V = k
	W = 262
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	F = W
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = F
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return -1
f:
	ah = *(*int32)(unsafe.Add(b, _consts[61]))
	V = ah
	W = 6
	goto p
h:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y == 58 {
		goto q
	}
	H = 1
	n = d - H
	y = 0
	o = c + H
	if base.B2i32(o&3 == y)|base.B2i32(n == y) != 0 {
		e = o
		f = n
		j = base.B2i32(n != y)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Z == 58 {
		g = o
		h = n
		goto a
	}
	I = 2
	p = d - I
	z = 0
	q = c + I
	if base.B2i32(q&3 == z)|base.B2i32(p == z) != 0 {
		e = q
		f = p
		j = base.B2i32(p != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aa == 58 {
		g = q
		h = p
		goto a
	}
	A = 3
	r = d - A
	B = 0
	s = c + A
	if base.B2i32(s&A == B)|base.B2i32(r == B) != 0 {
		e = s
		f = r
		j = base.B2i32(r != B)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ab == 58 {
		g = s
		h = r
		goto a
	}
	J = 4
	K = d - J
	e = c + J
	f = K
	j = base.B2i32(K != 0)
	goto b
q:
	g = c
	h = d
	goto a
i:
	t = e
	C = f
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(b, uint32(t)))
	L = ad ^ 976894522
	N = -2139062144
	if (16843008-L|L)&N != N {
		g = t
		h = C
		goto a
	}
	O = 4
	P = t + O
	D = C - O
	if 3 < uint32(D) {
		t = P
		C = D
		goto r
	}
	Q = P
	E = D
	goto j
l:
	v = u
	goto m
n:
	base.MemoryCopy(m, U, v+1, i)
	goto o
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, i, d, g, o, p, j, q, r, e, f, s, k, t, l int32
	var h int32
	m.StepsLeft = b - 1
	c = Fn2278(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		h = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto d
	}
e:
	j = 1
	m.StepsLeft = b - 1
	q = Fn4499(m, 8614381, j, d, g-d, 8614305, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	h = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return -1
g:
	e = g - d
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto h
	}
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(t)
	l = f
	goto f
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p == 0 {
		goto g
	}
	goto e
h:
	base.MemoryCopy(m, k, d, e)
	goto i
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, d, i, j, k, w, l, n, o, p int32
	var x, q, e, y, r, s, z int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto f
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn689(m, d, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
g:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	m.StepsLeft = a - 1
	Fn2320(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	s = 1
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&64 != 0 {
		goto i
	}
	r = 262
j:
	s = r
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q == 0 {
		goto b
	}
	e = q
	goto c
e:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
i:
	r = 6
	goto j
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, l, n, o, f, g, p, q, r, s, t, h, i, u int32
	var j, e, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(l1) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(c) {
		goto e
	}
	h = c
f:
	i = (h - l1) << 2
	if i != 0 {
		goto g
	}
h:
	e = 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v+l1<<2))) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + e
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 2
d:
	d = l1 - c + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) <= uint32(l1) {
		goto i
	}
	f = c
j:
	g = d << 2
	if g == 0 {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, p+f<<2, int32(0), g)
	e = d
	goto a
i:
	m.StepsLeft = b - 1
	l = Fn2337(m, l0, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = o
	goto j
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	r = Fn2337(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = u + l1<<2
	base.MemoryCopy(m, j+4, j, i)
	goto h
}
func Fn2401(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var l, c, b, d, s, a, g, h, t, n, o, p, i, q, j, k int32
	var u, r int32
	l = 0
	if l0 != 59335 {
		goto c
	}
	r = 7457
d:
	m.StepsLeft = e
	return r
c:
	c = 207
	b = l
	d = l
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto e
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[68])))
	if uint32(g) < uint32(l0) {
		goto f
	}
	if uint32(l0) < uint32(g) {
		goto g
	}
	n = a
	o = g
h:
	j = o
	k = n
b:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[69])))
	r = u + l0 - j
	goto d
g:
	p = 0
	i = a - 1
	if i == p {
		c = p
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[68])))
	if uint32(l0) < uint32(q) {
		c = i
		b = a
		goto a
	}
	j = q
	k = i
	goto b
e:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[68])))
	n = b
	o = s
	goto h
f:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[68])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto b
}
func Fn2595(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = 1
	if uint32(g-c) <= uint32(c) {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto o
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+76, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	A = Fn2361(m, z, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
d:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+16, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+32, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+40, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+52, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2570(m, l0+68, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, g, k, l, f, d, h, n, i, o, p int32
	var q, r int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		f = c
		goto a
	}
	if c == 0 {
		goto d
	}
	if 2 < uint32(e) {
		f = c
		goto a
	}
	if uint32(c) <= 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2570(m, l1+4, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	if base.B2i32(d == h)|base.B2i32(d == 5) == h {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	i = 4
	m.StepsLeft = b - 1
	o = Fn2608(m, l0+i, l1+i, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b
	return o
d:
	if uint32(e) <= 2 {
		goto h
	}
i:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b - 1
	Fn2570(m, l1+4, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
f:
	if uint32(d) <= 2 {
		goto c
	}
	if d != 4 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
		goto g
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = r
	m.StepsLeft = b
	return 0
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, l, n, o, p, q, a, f, r, d, e, g, h, s, t, i int32
	var j, u, v int32
	_ = u
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 2 <= uint32(k-1) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = m.G0
	a = q - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = a
	m.StepsLeft = c - 1
	f = Fn2559(m, l0, o, p, 826, a)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	i = f
e:
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if a != j {
		goto f
	}
b:
	m.G0 = a + 4112
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	l = Fn2618(m, l1, l2)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if uint32(e) < uint32(d) {
		goto g
	}
	h = d
h:
	m.StepsLeft = c - 1
	s = Fn2649(m, e, h-e, l2)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto e
g:
	g = d - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = g
	h = g
	goto h
f:
	m.StepsLeft = c - 1
	u = Fn2325(m, j)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2635(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, k, l, n, e, o, p, f, q, r, g, s, t, u, v int32
	var w, x, h, y, z, i, A, B, C, D, j int32
	_ = C
	d = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	c = Fn2359(m, d, 88)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	j = 0
e:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = d
	m.StepsLeft = a - 1
	l = Fn2611(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 32
	m.StepsLeft = a - 1
	o = Fn2608(m, l0+e, c+e, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = 40
	m.StepsLeft = a - 1
	q = Fn2608(m, l0+f, c+f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = 12
	m.StepsLeft = a - 1
	s = Fn2604(m, l0+g, c+g, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+48)))
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	*(*uint8)(unsafe.Add(b, uint32(c)+50)) = uint8(v)
	m.StepsLeft = a - 1
	w = Fn2609(m, l0, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	h = 68
	m.StepsLeft = a - 1
	y = Fn2608(m, l0+h, c+h, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	i = 76
	m.StepsLeft = a - 1
	A = Fn2608(m, l0+i, c+i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		j = c
		goto e
	}
b:
	m.StepsLeft = a - 1
	C = Fn2595(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2636(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, l, e, f, g, n, h, o, p, q, r, s int32
	var t int32
	var u int64
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn2624(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[75]))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto d
	}
	e = 8762000
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto f
	}
	f = 8762000
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto h
	}
	g = 8762000
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	n = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	h = Fn527(m, n, 0, 8454355, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn785(m, p, h, 8438180, 6, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4647(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5007(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 8702574
	goto e
f:
	f = d
	goto g
h:
	g = 8702443
	goto i
j:
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = s
	u = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	goto b
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 8762000
	d = g
d:
	m.StepsLeft = a - 1
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 68
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2570(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 63)
	m.StepsLeft = a - 1
	p = Fn2594(m, l0, 0, c+o, d-o, 20, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 12710528 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 8762000
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2570(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2636(m, l2, 8525445)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 8762000
	d = g
d:
	m.StepsLeft = a - 1
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 76
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2570(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 35)
	m.StepsLeft = a - 1
	p = Fn2594(m, l0, 0, c+o, d-o, 21, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 12710528 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 8762000
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2570(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2636(m, l2, 8416687)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn4981(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto g
	}
	h = 262
h:
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[57])))
	e = p
	goto a
j:
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	e = n
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto j
	}
	i = 1
	goto i
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryCopy(m, g, f, b)
	goto f
g:
	h = 6
	goto h
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, e, r, h, f, i, c, d, s, j, t, g, k int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-4)))
	m.StepsLeft = b - 1
	e = Fn2278(m, q, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	k = -1
f:
	if k == -1 {
		goto g
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	h = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		g = h
		goto c
	}
	c = i - f
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	k = 0
	goto f
h:
	base.MemoryCopy(m, j, f, c)
	goto i
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8578756, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, h, r, d, s, i, j, t, u, k, l, e int32
	var v, w, n, o, x int32
	f = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != g {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	t = Fn696(m, d, c+28, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	k = d
	l = 9
	e = j
h:
	m.StepsLeft = a - 1
	Fn672(m, l, e, 0, e, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn2320(m, l0, l1, 4, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	o = 4
	goto b
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = w
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = g
		e = f
		goto h
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	o = 1
	goto b
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	n = i
	goto c
}
func Fn2740(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, q, c, e, r, g, h, i, j, k, f, l, s int32
	var t int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	c = d + 32
	e = q << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 6
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = i
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4358(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	goto e
}
func Fn2754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, e int32
	var f int64
	_, _ = l, p
	m.StepsLeft = a - 1
	g = Fn2355(m, 12710528, 8192)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[77])) = 0
	*(*int64)(unsafe.Add(b, _consts[78])) = 0
	*(*int32)(unsafe.Add(b, _consts[74])) = 12710528
	m.StepsLeft = a - 1
	i = Fn2555(m, 12710816)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	base.MemoryCopy(m, int32(12710560), int32(10332832), int32(256))
	k = 255
	*(*uint8)(unsafe.Add(b, _consts[79])) = uint8(k)
	d = 0
c:
	if d == -1 {
		goto d
	}
	e = 0
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	l = Fn2557(m, 12710816, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.MemoryFill(m, int32(12710816), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, _consts[78])) = f
	*(*int64)(unsafe.Add(b, _consts[80])) = f
	c = 0
	*(*int32)(unsafe.Add(b, _consts[77])) = c
	m.StepsLeft = a - 1
	p = Fn2357(m, 12710528, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int64)(unsafe.Add(b, _consts[81])) = 0
		*(*int32)(unsafe.Add(b, _consts[82])) = 0
		d = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	e = -1
	goto e
}
func Fn2769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, g, f, i int32
	h = *(*int32)(unsafe.Add(e, uint32(l1)))
	b = h + l0 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if uint32(b) < uint32(l0) {
		goto e
	}
	switch c - 9 {
	case 0:
		goto a
	case 1, 4:
		goto f
	case 2, 3:
		goto g
	default:
	}
	if c == 32 {
		goto a
	}
g:
	f = b + 1
b:
	i = 0
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(i)
	*(*int32)(unsafe.Add(e, uint32(l1))) = f - l0
	m.StepsLeft = a
	return base.B2i32(c == 32) | base.B2i32(c == 9)
a:
	d = b - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	if base.B2i32(g != 32)&base.B2i32(g != 9) != 0 {
		goto c
	}
	d = d - 1
	goto h
e:
	if base.B2i32(c == 9)|base.B2i32(c == 32) != 0 {
		goto a
	}
	f = b + 1
	goto b
f:
	b = b - 1
	goto d
i:
	f = d + 1
	goto b
c:
	goto i
}
func Fn2830(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, g, z, h, d, k, l, n, o, i, j, p int32
	var q, r, s, A, B, C, D, t, e, f, E, u, F int32
	v = m.G0
	c = v - 272
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	y = m.G0
	g = y - 400
	m.G0 = g
	m.StepsLeft = b - 1
	z = Fn10469(m, g+10)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		i = -1
		goto a
	}
	h = 65
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+(g+75)))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+d))) = uint8(k)
	if k == 0 {
		n = d
		goto f
	}
	l = d + 1
	if h != l {
		d = l
		goto e
	}
	n = h
f:
	if n != h {
		i = 0
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81-1))) = uint8(o)
	i = o
a:
	m.G0 = g + 400
	if i != 0 {
		goto g
	}
	t = c + 16
	m.StepsLeft = b - 1
	e = Fn10596(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(F)
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[83]))
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	if p == 0 {
		goto j
	}
	r = p
k:
	if uint32(j) <= 76 {
		goto l
	}
	s = 0
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[85]))))
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	C = Fn10499(m, A+11740984, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8459818, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	q = 29503808
	*(*int32)(unsafe.Add(a, _consts[84])) = q
	r = q
	goto k
l:
	s = j
	goto m
h:
	base.MemoryCopy(m, u, t, e)
	goto i
}
func Fn2838(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, t, c, u, v, o, p, w, f, g, x, q, h, i int32
	var j, k, y, z, r, l, A, B, s int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn689(m, c, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	h = 9
	i = o
	j = c
	k = 4
c:
	m.StepsLeft = a - 1
	Fn672(m, h, i, 0, k, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto g
	}
	r = 0
h:
	m.StepsLeft = a - 1
	l = Fn2839(m, f+16, z, r, g, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	n = 1
	m.StepsLeft = a - 1
	Fn671(m, n, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = n
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	g = e - 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if x&8 == 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	q = 1
l:
	h = 10
	i = q
	j = c
	k = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	f = v
	goto b
k:
	q = e
	goto l
g:
	r = l0 - -64
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	B = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if B&64 != 0 {
		goto m
	}
	s = 262
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto j
m:
	s = 6
	goto n
}
func Fn2907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, t, h, i, j, k, l, n, o, p, u, v, c, q int32
	var r, w, d, x, y, z, s, A int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	if f == 0 {
		c = e
		goto a
	}
	i = l0 + 48
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == j {
		goto e
	}
	if k == 1 {
		c = e
		goto a
	}
	l = 9
	n = i
	o = j
	p = 1
f:
	m.StepsLeft = b - 1
	Fn672(m, l, p, 0, o, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	if q == 0 {
		goto g
	}
	d = q
h:
	if c != 0 {
		goto i
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
j:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
	goto a
d:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		l = g
		n = h
		o = e
		p = h
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	r = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = r
	d = r
	goto h
i:
	m.StepsLeft = b - 1
	x = Fn2900(m, d, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == -1 {
		goto j
	}
	goto c
	goto c
}
func Fn2922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, t, l, u, c, v, n, o, w, p, d, q, x, y, f int32
	var g, h, i, z, r, A, j, B, C, s int32
	e = 0
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		d = p
		goto c
	}
	r = 0
f:
	A = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	j = m.T0[A].(func(*base.Module, int32) int32)(m, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = k
		g = e
		h = e
		i = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn10596(m, d+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = d
		goto f
	}
	f = 9
	g = c
	h = 1
	i = q
	goto b
e:
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, c, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	f = 9
	g = c
	h = n
	i = 16
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	C = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if C&64 != 0 {
		goto h
	}
	s = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
h:
	s = 6
	goto i
}
func Fn2924(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3129(m, p, 6, 0, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[88]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[89]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn2961(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, g, k, h, l, n, e, o, p, q, r, s, c, t int32
	var i, u, v, w int32
	var x, y, z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	if f == 0 {
		goto c
	}
	e = f
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	r = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	i = Fn4551(m, e, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(i != 0)
c:
	m.StepsLeft = b - 1
	g = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = g
	h = 0
	m.StepsLeft = b - 1
	Fn4504(m, g, h, 1144, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[90]))
		e = n
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	p = Fn4928(m, 28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto f
g:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2980(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, h, l, n, c, o, i, p, q, r, s, d, t, j int32
	var u, v, w, x int32
	var k int64
	g = 0
	e = g
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(l) <= uint32(e) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4647(m, h+f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4630(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn708(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4369(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4369(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, l, r, d, h, n, s, e, g, t, u, v, o, w int32
	var x, y, z, f, A, i, B, j, p int32
	q = m.G0
	c = q - 272
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 <= l {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	y = Fn10561(m, l1, 1, l2, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if A != 1 {
		j = f
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn2994(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = f
c:
	p = j
e:
	m.G0 = c + 272
	m.StepsLeft = b
	return p
d:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	h = Fn10431(m, l, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = s
g:
	m.G0 = d + 16
	if 0 <= e {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	if g == 6 {
		p = 0
		goto e
	}
	if g == 27 {
		j = e
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if t&1 != 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn824(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	o = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, o, 8, o, 4, 8457826, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
	goto b
f:
	if h == 76 {
		goto h
	}
	n = h
i:
	*(*int32)(unsafe.Add(a, _consts[83])) = n
	e = -1
	goto g
h:
	n = 8
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, d, o, p, q int32
	e = l1 & 3
	if e == 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4648(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[92])))
	m.StepsLeft = a - 1
	k = Fn3129(m, l0, 6, j|l1&4, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 3
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn679(m, l2, 8633234, 0)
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
e:
	m.StepsLeft = a - 1
	Fn774(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
f:
	if l3 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[83]))
	if n != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4648(m, d+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 2
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn774(m, d, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3128(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[88]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[89]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 3
	goto l
}
func Fn3083(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, D, q int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3137(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[88]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[89]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn3084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, e, t, f, g, u, v, c, w, x, y, z, h, i, j int32
	var k, l, n, o, A, p, B, q, C, D, E, r int32
	d = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != d {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	C = Fn3139(m, p, q, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == -1 {
		goto k
	}
	r = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, _consts[88]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[89]))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	r = 2
	goto l
}
func Fn3091(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B, C int32
	d = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != d {
		goto c
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn3144(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, _consts[88]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[89]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bF, aP, bG, bH, c, d, C, D, bI, aQ, E, an, F, bJ, aR, G int32
	var ao, H, bK, ap, I, aq, J, bL, aS, aT, e, f, w, bM, K, ar int32
	var bN, aU, aV, aW, aX, as, aY, at, n, o, L, aZ, bO, a0, a1, x int32
	var y, bP, a2, N, au, O, bQ, a3, P, av, Q, bR, aw, R, ax, S int32
	var bS, a4, a5, g, h, z, bT, T, ay, bU, a6, a7, a8, a9, az, ba int32
	var aA, p, q, U, bb, bV, bc, bd, r, be, V, bW, bf, W, aB, X int32
	var bX, bg, Y, aC, Z, bY, aD, aa, aE, ab, bZ, bh, bi, i, j, A int32
	var b0, ac, aF, b1, bj, bk, bl, bm, aG, bn, aH, s, t, ad, bo, b2 int32
	var bp, bq, br, ae, b3, bs, af, aI, ag, b4, bt, ah, aJ, ai, b5, aK int32
	var aj, aL, ak, b6, bu, bv, k, l, B, b7, al, aM, b8, bw, bx, by int32
	var bz, aN, bA, aO, u, v, am, bB, b9, bC, bD, bE int32
	if l1 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = bH
	d = l1 + 16
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if C&4 != 0 {
		goto o
	}
	if C&8 != 0 {
		goto p
	}
	ae = 0
	if base.B2i32(d&3 == ae)|base.B2i32(c == ae) == ae {
		goto q
	}
	k = d
	l = c
	B = base.B2i32(c != ae)
e:
	if B == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(10 == b7)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bA = k
	aO = l
s:
	if aO == 0 {
		goto i
	}
	u = bA
	v = aO
a:
	am = u
	bB = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if 10 == b9 {
		goto u
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		am = am + bC
		bB = bD
		goto t
	}
i:
	bE = 0
v:
	m.StepsLeft = a
	return bE
m:
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	c = bF - aP
	d = bG + aP
	goto n
o:
	D = 0
	if base.B2i32(d&3 == D)|base.B2i32(c == D) == D {
		goto w
	}
	e = d
	f = c
	w = base.B2i32(c != D)
f:
	if w == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(13 == bM)|base.B2i32(uint32(f) < 4) == 0 {
		goto x
	}
	aY = e
	at = f
y:
	if at == 0 {
		goto j
	}
	n = aY
	o = at
b:
	L = n
	aZ = o
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if 13 == bO {
		goto A
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		L = L + a0
		aZ = a1
		goto z
	}
j:
	x = 0
B:
	y = 0
	if base.B2i32(d&3 == y)|base.B2i32(c == y) == y {
		goto C
	}
	g = d
	h = c
	z = base.B2i32(c != y)
g:
	if z == 0 {
		goto k
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(10 == bT)|base.B2i32(uint32(h) < 4) == 0 {
		goto D
	}
	ba = g
	aA = h
E:
	if aA == 0 {
		goto k
	}
	p = ba
	q = aA
c:
	U = p
	bb = q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 10 == bV {
		goto G
	}
	bc = 1
	bd = bb - bc
	if bd != 0 {
		U = U + bc
		bb = bd
		goto F
	}
k:
	r = 0
H:
	if base.B2i32(x == y)|base.B2i32(r == x+1) == 0 {
		goto I
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
J:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C & -5
	m.StepsLeft = a
	return r
w:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bI == 13 {
		goto K
	}
	aQ = 1
	E = c - aQ
	an = 0
	F = d + aQ
	if base.B2i32(F&3 == an)|base.B2i32(E == an) != 0 {
		e = F
		f = E
		w = base.B2i32(E != an)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bJ == 13 {
		n = F
		o = E
		goto b
	}
	aR = 2
	G = c - aR
	ao = 0
	H = d + aR
	if base.B2i32(H&3 == ao)|base.B2i32(G == ao) != 0 {
		e = H
		f = G
		w = base.B2i32(G != ao)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 13 {
		n = H
		o = G
		goto b
	}
	ap = 3
	I = c - ap
	aq = 0
	J = d + ap
	if base.B2i32(J&ap == aq)|base.B2i32(I == aq) != 0 {
		e = J
		f = I
		w = base.B2i32(I != aq)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bL == 13 {
		n = J
		o = I
		goto b
	}
	aS = 4
	aT = c - aS
	e = d + aS
	f = aT
	w = base.B2i32(aT != 0)
	goto f
K:
	n = d
	o = c
	goto b
x:
	K = e
	ar = f
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(K)))
	aU = bN ^ 218959117
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		n = K
		o = ar
		goto b
	}
	aW = 4
	aX = K + aW
	as = ar - aW
	if 3 < uint32(as) {
		K = aX
		ar = as
		goto L
	}
	aY = aX
	at = as
	goto y
A:
	x = L
	goto B
C:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bP == 10 {
		goto M
	}
	a2 = 1
	N = c - a2
	au = 0
	O = d + a2
	if base.B2i32(O&3 == au)|base.B2i32(N == au) != 0 {
		g = O
		h = N
		z = base.B2i32(N != au)
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bQ == 10 {
		p = O
		q = N
		goto c
	}
	a3 = 2
	P = c - a3
	av = 0
	Q = d + a3
	if base.B2i32(Q&3 == av)|base.B2i32(P == av) != 0 {
		g = Q
		h = P
		z = base.B2i32(P != av)
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bR == 10 {
		p = Q
		q = P
		goto c
	}
	aw = 3
	R = c - aw
	ax = 0
	S = d + aw
	if base.B2i32(S&aw == ax)|base.B2i32(R == ax) != 0 {
		g = S
		h = R
		z = base.B2i32(R != ax)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bS == 10 {
		p = S
		q = R
		goto c
	}
	a4 = 4
	a5 = c - a4
	g = d + a4
	h = a5
	z = base.B2i32(a5 != 0)
	goto g
M:
	p = d
	q = c
	goto c
D:
	T = g
	ay = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = *(*int32)(unsafe.Add(b, uint32(T)))
	a6 = bU ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		p = T
		q = ay
		goto c
	}
	a8 = 4
	a9 = T + a8
	az = ay - a8
	if 3 < uint32(az) {
		T = a9
		ay = az
		goto N
	}
	ba = a9
	aA = az
	goto E
G:
	r = U
	goto H
I:
	if uint32(r) < uint32(x) {
		goto O
	}
	be = 0
P:
	if be != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C&-13 | 8
	m.StepsLeft = a
	return x
O:
	be = r
	goto P
p:
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(c == V) == V {
		goto Q
	}
	i = d
	j = c
	A = base.B2i32(c != V)
h:
	if A == 0 {
		goto l
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(13 == b0)|base.B2i32(uint32(j) < 4) == 0 {
		goto R
	}
	bn = i
	aH = j
S:
	if aH == 0 {
		goto l
	}
	s = bn
	t = aH
d:
	ad = s
	bo = t
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if 13 == b2 {
		goto U
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ad = ad + bp
		bo = bq
		goto T
	}
l:
	br = 0
V:
	m.StepsLeft = a
	return br
Q:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bW == 13 {
		goto W
	}
	bf = 1
	W = c - bf
	aB = 0
	X = d + bf
	if base.B2i32(X&3 == aB)|base.B2i32(W == aB) != 0 {
		i = X
		j = W
		A = base.B2i32(W != aB)
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bX == 13 {
		s = X
		t = W
		goto d
	}
	bg = 2
	Y = c - bg
	aC = 0
	Z = d + bg
	if base.B2i32(Z&3 == aC)|base.B2i32(Y == aC) != 0 {
		i = Z
		j = Y
		A = base.B2i32(Y != aC)
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bY == 13 {
		s = Z
		t = Y
		goto d
	}
	aD = 3
	aa = c - aD
	aE = 0
	ab = d + aD
	if base.B2i32(ab&aD == aE)|base.B2i32(aa == aE) != 0 {
		i = ab
		j = aa
		A = base.B2i32(aa != aE)
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bZ == 13 {
		s = ab
		t = aa
		goto d
	}
	bh = 4
	bi = c - bh
	i = d + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
W:
	s = d
	t = c
	goto d
R:
	ac = i
	aF = j
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(ac)))
	bj = b1 ^ 218959117
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		s = ac
		t = aF
		goto d
	}
	bl = 4
	bm = ac + bl
	aG = aF - bl
	if 3 < uint32(aG) {
		ac = bm
		aF = aG
		goto X
	}
	bn = bm
	aH = aG
	goto S
U:
	br = ad
	goto V
q:
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b3 == 10 {
		goto Y
	}
	bs = 1
	af = c - bs
	aI = 0
	ag = d + bs
	if base.B2i32(ag&3 == aI)|base.B2i32(af == aI) != 0 {
		k = ag
		l = af
		B = base.B2i32(af != aI)
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if b4 == 10 {
		u = ag
		v = af
		goto a
	}
	bt = 2
	ah = c - bt
	aJ = 0
	ai = d + bt
	if base.B2i32(ai&3 == aJ)|base.B2i32(ah == aJ) != 0 {
		k = ai
		l = ah
		B = base.B2i32(ah != aJ)
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b5 == 10 {
		u = ai
		v = ah
		goto a
	}
	aK = 3
	aj = c - aK
	aL = 0
	ak = d + aK
	if base.B2i32(ak&aK == aL)|base.B2i32(aj == aL) != 0 {
		k = ak
		l = aj
		B = base.B2i32(aj != aL)
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if b6 == 10 {
		u = ak
		v = aj
		goto a
	}
	bu = 4
	bv = c - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto e
Y:
	u = d
	v = c
	goto a
r:
	al = k
	aM = l
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(al)))
	bw = b8 ^ 168430090
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		u = al
		v = aM
		goto a
	}
	by = 4
	bz = al + by
	aN = aM - by
	if 3 < uint32(aN) {
		al = bz
		aM = aN
		goto Z
	}
	bA = bz
	aO = aN
	goto s
u:
	bE = am
	goto v
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, l, e, g, c, h, n, o, p, q, r, s, t, i int32
	var j, u int32
	_ = l
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	l = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto b
	}
	e = 4096
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = f | e
	if l5 == 1 {
		goto d
	}
	g = 36
e:
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = (f^j)&e ^ j
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	e = 2048
	goto c
d:
	g = 32
	goto e
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = u
	goto f
g:
	h = *(*int32)(unsafe.Add(b, uint32(c+g)))
	if base.B2i32(h != 2)&base.B2i32(l2&base.B2i32(h == 1) == 0) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if p != -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8591955, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = -1
		goto h
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn3166(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, d, e, l, n, o, p, q, c, r, h, s, t, u int32
	var v, f, i, w, x, y int32
	_ = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 8508648
	m.StepsLeft = b - 1
	k = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4501(m, j, g, k)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q - 1
a:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(r) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		f = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = v
c:
	i = 8552416
	m.StepsLeft = b - 1
	w = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn4561(m, f, i, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return
f:
	f = c
	goto c
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, i, o, p, j, q, d, r, s, e, t, u, f int32
	var g, v, w, x, y, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&64 != 0 {
		goto c
	}
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	i = 0
	m.StepsLeft = b - 1
	o = Fn769(m, c+32, l0, 2, i, c+12, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if q&4 == 0 {
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, s, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = d
b:
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn3205(m, f, v, w, l2, l3, l4, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = g
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return k
c:
	h = 6
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	k = -1
	goto f
}
func Fn3216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, i, j, w, L, k, N, x, l, n, y, O, g, P, z int32
	var Q, R, S, c, o, T, U, p, V, W, X, q, r, Y, A, B int32
	var C, s, D, Z, aa, ab, d, t, E, ac, F, ad, ae, af, h, G int32
	var H, ag, I, ah, J, e, K, ai, aj, f int32
	u = l1 & 15
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch u - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
n:
	m.StepsLeft = a - 1
	K = Fn3209(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto b
	}
	m.StepsLeft = a - 1
	Fn3218(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
m:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(b, _consts[27]))
	C = *(*int32)(unsafe.Add(b, uint32(B)+260))
	s = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if A == s {
		goto o
	}
	d = A
	t = B
p:
	E = *(*int32)(unsafe.Add(b, uint32(t)+264))
	ac = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if ac == d {
		goto q
	}
	h = d
	G = t
r:
	H = *(*int32)(unsafe.Add(b, uint32(G)+84))
	ag = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if ag != h {
		goto s
	}
	I = 16
	m.StepsLeft = a - 1
	ah = Fn4695(m, l0+I, h, H+I, h)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto t
	}
	J = 3
u:
	e = J
c:
	if e != 0 {
		u = e
		goto i
	}
	goto n
l:
	S = *(*int32)(unsafe.Add(b, _consts[9]))
	c = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if T == 8 {
		goto w
	}
	if o != 0 {
		q = o
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto x
	}
y:
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = X
	goto v
k:
	x = 12716208
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(x)))
	if l == 0 {
		goto A
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n != 0 {
		goto B
	}
C:
	x = l + 32
	goto z
j:
	v = 12716208
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)))
	if i == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto F
	}
G:
	v = i + 32
	goto D
H:
	if k != 0 {
		f = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn3217(m, l1, 8533642, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	goto H
E:
	k = 0
	goto f
F:
	w = *(*int32)(unsafe.Add(b, uint32(j)+12))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w|base.B2i32(L != 1) != 0 {
		k = w
		goto f
	}
	goto G
a:
	m.StepsLeft = a
	return 0
I:
	if g == 0 {
		goto J
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if z != 0 {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	Fn3217(m, l1, 8414540, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return R
g:
	goto I
A:
	g = 0
	goto g
B:
	y = *(*int32)(unsafe.Add(b, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y|base.B2i32(O != 1) != 0 {
		g = y
		goto g
	}
	goto C
J:
	m.StepsLeft = a - 1
	Fn3217(m, l1, 8533442, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if r != 0 {
		f = r
		goto b
	}
	m.StepsLeft = a - 1
	Fn3217(m, l1, 8533794, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	r = 0
	goto h
K:
	r = q
	goto h
d:
	goto K
w:
	U = *(*int32)(unsafe.Add(b, uint32(o)+16))
	q = U
	goto d
x:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if W != 0 {
		q = 0
		goto d
	}
	goto y
o:
	D = 16
	m.StepsLeft = a - 1
	Z = Fn4695(m, l0+D, s, C+D, s)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(b, _consts[27]))
		ab = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = ab
		t = aa
		goto p
	}
	e = 1
	goto c
q:
	F = 16
	m.StepsLeft = a - 1
	ad = Fn4695(m, l0+F, d, E+F, d)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(b, _consts[27]))
		af = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = af
		G = ae
		goto r
	}
	e = 2
	goto c
s:
	e = 0
	goto c
t:
	J = 0
	goto u
}
func Fn3236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, d, f, s, t, g, u, v, w, h, j, e, k int32
	var l, n, x, y, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	if i == 0 {
		goto d
	}
	e = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4096 == 0 {
		goto f
	}
	n = 8688511
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
	o = 12714048
i:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A
	if e != 0 {
		goto j
	}
	p = 8549784
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619223, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if s == 8 {
		goto n
	}
	if f != 0 {
		h = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = w
	goto m
c:
	e = j
	goto e
b:
	j = 0
	goto c
q:
	j = h
	goto c
a:
	goto q
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = t
	goto a
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		h = 0
		goto a
	}
	goto p
f:
	if k&128 != 0 {
		goto r
	}
	l = 8688524
s:
	n = l
	goto g
r:
	l = 8394695
	goto s
h:
	o = e + 4
	goto i
j:
	p = 8721650
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn3239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, g, h, q, i, f, r, s, t, u, j, e int32
	var v, w, x, y, z, A, B, k, C, l, D int32
	var E int64
	_ = y
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	d = Fn4765(m, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto e
	}
	i = l1
	f = g
f:
	switch f {
	case 0:
		j = 8510066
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
	u = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn4767(m, x, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn4472(m, 8624503, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = q
	goto f
d:
	e = j
	goto c
h:
	j = 8535465
	goto d
g:
	e = 8542427
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = t + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, r, d, f, g, s, h, t int32
	var i, u int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	n = Fn3248(m, k, l, c+28)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if q&64 != 0 {
		goto c
	}
	f = 8419099
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if p == 1 {
		goto e
	}
	g = 16384
f:
	m.StepsLeft = b - 1
	Fn4464(m, g, 8619346, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 8542807
	goto d
e:
	g = 8192
	goto f
g:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, n, o, e, p, q, r, s, c, f, t int32
	var g, u int32
	d = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h&64 == d {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3256(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	switch e {
	case 0:
		goto i
	case 1:
		goto c
	default:
		c = d
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		goto d
	}
	if f&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4539(m, l0, l1, 12715888)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
i:
	m.StepsLeft = b - 1
	Fn4565(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
	goto b
j:
	m.StepsLeft = b - 1
	Fn10608(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
}
func Fn3282(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, d, i, g, j, k, h, c, q, l, f, n, o, r int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = (p + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[94]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(i-g) {
		goto a
	}
	j = e + 16
	k = i - d
	if uint32(k) < uint32(j) {
		goto b
	}
	h = k
c:
	m.StepsLeft = b - 1
	c = Fn4978(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l + e
	f = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + e
	f = g
	goto e
b:
	h = j
	goto c
d:
	m.StepsLeft = b
	return
f:
	base.MemoryFill(m, f, int32(0), n)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = f
	m.StepsLeft = b
	return
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	c = Fn3225(m, (n+(l2<<4-l0))&-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 262144
	if l1 != 0 {
		goto c
	}
d:
	r = 12716200
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == f+16 {
		goto e
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	g = 48
	h = l1
	d = c + g
	e = l0 + g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	i = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	j = 16
	k = h - 1
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto f
	}
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4672(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4676(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4677(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4683(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4692(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4693(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4689(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4690(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4691(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 12715888
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12715888
	goto g
}
func Fn3560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, q, r, d, s, t, h, u, v, e, w, i int32
	var x, j, y, z, A, f, B, k, C, l, D, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	g = c
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 12 {
		goto f
	}
	h = d
g:
	m.StepsLeft = b - 1
	Fn3561(m, g, q, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, g, p, q, d, r, s, t, e, u, h, v, i int32
	var w, x, y, f, z, j, A, k, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	g = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3564(m, g, l0+p, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if u == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4719(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4352(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4721(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, e, o, p, q, g, c, r, h, f, s, i, t int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = p + q
	m.StepsLeft = b - 1
	c = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		base.MemoryCopy(m, h, e+16, f)
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = s + 1
	if i != 0 {
		base.MemoryCopy(m, h+f, d+16, i)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l&o&512 | 22
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	m.StepsLeft = b
	return l1 + 28
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, h, i, r, e, j, k, s, l, n, t, u, v, w int32
	var x, y, z, f, g, A, o, B, p, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 12 {
		goto e
	}
	e = d
	j = h
f:
	switch j - 8 {
	case 0:
		l = e
		goto a
	default:
		f = c
	case 2:
		goto g
	}
b:
	g = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if A == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
a:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, n, t, u+v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = z
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if s != 8 {
		f = c
		goto b
	}
	l = k + 8
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	e = i
	j = r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, c, g, h, q, r, s, t, u, i, v int32
	var w, f, x, j, y, k, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn4668(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	g = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3782(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 12 {
		goto d
	}
	h = d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn3782(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3803(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 12 {
		goto d
	}
	h = d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn3803(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3759(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3781(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3761(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3783(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3762(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3769(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3790(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3770(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3791(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3771(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3792(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3884(m, h, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, g, j, k, d, l, n, h, o, p, q int32
	var r int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	if e == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = h
b:
	m.StepsLeft = b - 1
	Fn3932(m, l0, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
c:
	if e == 0 {
		goto b
	}
	if f != 10 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = k
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, q, r, s, i, t, u, j, c, e, k, v, l int32
	var w, n, x, o, p, y, z int32
	d = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(g)>>(uint(q)%32))&d == 0 {
		c = d
		e = f
		goto a
	}
	if g == 512 {
		goto c
	}
d:
	c = 0
	e = 3
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto e
	}
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if w != 1 {
		o = l
		goto b
	}
	p = l
g:
	m.StepsLeft = b - 1
	y = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	m.StepsLeft = b
	return y
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn4575(m, 12620148, s)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = u
j:
	if j == 0 {
		c = d
		e = f
		goto a
	}
	goto d
i:
	j = 0
	goto j
b:
	m.StepsLeft = b
	return o
k:
	if c != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if x == 1 {
		p = n
		goto g
	}
	o = n
	goto b
e:
	if k == 34 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = e
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return 0
}
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, f, g, o, p, q, c, r, h, s, t, u, v, w int32
	var i, x, y, e, z, j, A, k, B, C, D int32
	_, _ = p, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c+16, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, f, k, d, l, n, o, p, g, q, e, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	o = Fn4536(m, n, l, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4759(m, v, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
a:
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if g != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4758(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = d + 16
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto f
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, c, e, p, f, q, g, r, h, i, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d)+8)))
	if j == 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = o & 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn3293(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b - 1
	Fn3270(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return h
i:
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if r == 1 {
		i = g
		goto g
	}
	h = g
	goto a
e:
	if e == 34 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = c | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, f, r, g, s, t, h, i, j, u, k, v int32
	var d, w, l, x, n, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 12 {
		goto d
	}
	f = l1 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + r
	if e == 10 {
		h = c
		i = g
		j = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8537232, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3900(m, c, g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	m.StepsLeft = b - 1
	Fn3782(m, h, i, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = j
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	i = l0 + p
	j = l1 + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, d, q, r, e, s, t int32
	var f int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if n&16 != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn4101(m, l0, l1)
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
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
}
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, d, s, h, t, e, f, u, g, i, v, j int32
	var w, x, y, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		k = e
		goto a
	}
	g = f
	i = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	l = i
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	m.StepsLeft = b
	return l1 + 28
a:
	l = k
	n = 6
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8437232, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		g = d
		i = c
		goto d
	}
	k = c
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, h, o, p, e, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, i, H, I, j, c, J, d, K, L int32
	var N, k, l, n, O int32
	var P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 12715888
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		j = 0
	}
m:
	c = j
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto n
	}
	k = 6
	l = c
o:
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
d:
	if h != 10 {
		e = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	e = o + 8
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn94(m, F)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if G != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+192))
	j = I
	goto m
k:
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+180))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+176))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+172))
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	c = s
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(i)+188))
	c = H
	goto a
n:
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(L)
	P = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	N = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = 262
	l = d
	goto o
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, e, f, n, g, o, h, p, q, r, s, t, u, i int32
	var j, v, w, x, k int32
	d = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) <= uint32(e) {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch p & 3 {
	case 0:
		goto f
	case 1:
		i = d
		goto g
	default:
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if v == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return l1 + 28
d:
	if e != 10 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 2 <= uint32(n) {
		goto b
	}
	g = f + 8
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	w = Fn3293(m, l0, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = w
	goto i
}
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, e, p, q, f, r, g, s, t, u int32
	var v, h, w, x, y, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + q
	m.StepsLeft = b - 1
	Fn4647(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(k+c)))
	d = l
	goto c
d:
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
g:
	m.StepsLeft = b - 1
	x = Fn3293(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn4230(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, n, g, h, o, p, q, r, i, j, s, d, t, e, u int32
	var v, b, k, w int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l + n
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == f {
		goto a
	}
	j = h
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = e + d
	b = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	m.StepsLeft = c
	return l1 + 28
a:
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p+r*24)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	u = Fn3225(m, d)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		b = u
		k = 262144
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn4278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4708(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4708(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4708(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4708(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3293(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		goto a
	}
	b = 12716880
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8423610
d:
	m.StepsLeft = c - 1
	l = Fn4499(m, 8708082, 1, l2+16, k, e, 5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 0
	f = base.B2i32(l1 != d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if l1 != 0 {
		goto f
	}
	g = 2727
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 12713872
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn4986(m, 1, 92)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	m.StepsLeft = c
	return 0
c:
	e = 8422680
	goto d
f:
	g = 2726
	goto g
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, l, n, e, o, p, f, q, g, r, s int32
	_ = o
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if i == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[103]))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l2
	m.StepsLeft = a - 1
	d = Fn4446(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[9]))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	if n&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if l0 != 0 {
		goto d
	}
	e = j
e:
	m.StepsLeft = a - 1
	o = Fn527(m, e, 0, 8625854, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8625854, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l0
	goto e
}
func Fn4477(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, q, r, s, d, t, u, v, e, f, g, h, H, I, w int32
	var x, i, J, K, c, y, z, L, A, B, C, j, k, l, n, N int32
	var O, D, E, o, F, P, Q int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p&96 != 64 {
		goto a
	}
	if p&256 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+260))
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if q == d {
		goto g
	}
	c = q
	y = r
h:
	z = *(*int32)(unsafe.Add(a, uint32(y)+264))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if L == c {
		goto i
	}
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if uint32(F) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q | 32
a:
	m.StepsLeft = b
	return
e:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if G&1 != 0 {
		goto a
	}
	goto f
g:
	t = 16
	u = l0 + t
	v = s + t
	if u == v {
		goto k
	}
	e = u
	f = v
	g = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto m
	}
	h = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[17]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[17]))))
	if w == x {
		e = e + h
		f = f + h
		g = g - h
		goto l
	}
	i = w - x
c:
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = K
	y = J
	goto h
k:
	i = 0
	goto c
m:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
i:
	A = 16
	B = l0 + A
	C = z + A
	if B == C {
		goto n
	}
	j = B
	k = C
	l = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto p
	}
	n = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[17]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	if D == E {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = D - E
d:
	if o == 0 {
		goto a
	}
	goto b
n:
	o = 0
	goto d
p:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
j:
	m.StepsLeft = b
	return
}
func Fn4509(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn4990(m, 44)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10397548
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(l0) {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = b
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = c - 1
	Fn4925(m, 1, 8688086, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	Fn4930(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	if 33554432 < uint32(l0) {
		goto g
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
	goto f
}
func Fn4583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, h, p, k, e, i, q, r, f, j, s, t, g, u, l int32
	var v, w, n, o int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(d) {
		goto c
	}
	h = c
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = p & 4
	if k == 0 {
		goto e
	}
	f = c
	j = c<<4 | 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s+j))))
	if t != 0 {
		g = f
		goto b
	}
	f = f + 1
	j = j + 16
	goto f
c:
	h = d
	goto d
a:
	m.StepsLeft = a
	return 3
b:
	u = base.B2i32(uint32(d) <= uint32(g))
	if uint32(d) <= uint32(g) {
		goto g
	}
	l = 2
h:
	if u|k != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v+g*24)+20))
	if w != 0 {
		goto j
	}
	n = 2
k:
	o = n
l:
	m.StepsLeft = a
	return o
e:
	e = c
	i = c*24 + 8
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+i))))
	if r != 0 {
		g = e
		goto b
	}
	e = e + 1
	i = i + 24
	goto m
g:
	l = 3
	goto h
i:
	o = l
	goto l
j:
	n = 1
	goto k
}
func Fn4584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, n, k, d, i, o, p, e, j, q, r, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = n & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+j))))
	if r != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto g
	}
	m.StepsLeft = a
	return l + f*24
e:
	d = c
	i = c<<4 | 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+i))))
	if p != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto h
g:
	m.StepsLeft = a
	return l + f<<4
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	c := m.M
	var d, l, g, h, i, j, a, f, n, o, k, b int32
	d = 0
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	g = base.B2i32(l == 45)
	h = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	if base.B2i32(h == 48)&base.B2i32(2 <= uint32(l1)) != 0 {
		b = d
		goto a
	}
	i = l1 - g
	j = 10
	if base.B2i32(j < i)|base.B2i32(i == j)&base.B2i32(51 <= h) != 0 {
		b = d
		goto a
	}
	a = h - 48
	f = g + 1
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = a
	if l1 == f {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l0+f))))
	k = (o - 48) & 255
	if 9 < uint32(k) {
		b = d
		goto a
	}
	a = a*10 + k
	f = f + 1
	goto b
a:
	m.StepsLeft = e
	return b
c:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if n == 45 {
		goto d
	}
	if a < 0 {
		b = d
		goto a
	}
e:
	b = 1
	goto a
d:
	if a-1 < 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0 - a
	goto e
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, c, d, f, o, p, g, q, r, s, e, t, u int32
	var h, i, v int32
	var w int64
	j = 12717112
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (v - i) >> 4
		m.StepsLeft = b
		return 0
	}
	f = c + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == q {
		goto c
	}
	e = g
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = u + 16
a:
	h = 24
	c = c + h
	d = d - h
	goto b
c:
	m.StepsLeft = b - 1
	Fn4643(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[6]))
		e = s
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn4629(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, f, o, e, p, g int32
	var d, h, i, j, k, q, r, s int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	if n != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, _consts[107])) = d
		*(*int64)(unsafe.Add(a, _consts[108])) = d
		*(*int64)(unsafe.Add(a, _consts[109])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[110])) = d
		*(*int64)(unsafe.Add(a, _consts[111])) = d
		*(*int64)(unsafe.Add(a, _consts[112])) = d
		*(*int32)(unsafe.Add(a, _consts[113])) = 1
		f = 0
		*(*int32)(unsafe.Add(a, _consts[114])) = f
		*(*int32)(unsafe.Add(a, _consts[115])) = f
		*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(f)
	} else {
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = c - 1
	g = Fn10427(m, p, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[83])) = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		i = *(*int64)(unsafe.Add(a, uint32(e)+8))
		j = 1000000000
		k = base.I64_div_u_s(i, j)
		*(*int64)(unsafe.Add(a, uint32(b))) = k
		q = i - k*j
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(q)
	}
	m.G0 = e + 16
	r = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[118])) = r + s*1000000000
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, d, n, e, o, p, f, q, g, r, s int32
	if l0 == l1 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 == 0 {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	c = Fn4591(m, l0, l1, 2807, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto i
	}
	if d&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if g == 0 {
		goto j
	}
	if f&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4630(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn4646(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn4646(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, f, h, i, o, c, j, p, d, k, q, r, s, l, n int32
	var t, u int32
	g = 0
	if l1 == g {
		goto a
	}
	e = l0 + l1
	f = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = f + (e - 1)
	if uint32(h) < uint32(l0) {
		goto c
	}
	i = f - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if o == 47 {
		f = i
		goto b
	}
	c = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c + e
	if uint32(l0) <= uint32(j) {
		goto e
	}
	r = 46
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(r)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	u = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(u)
	m.StepsLeft = a
	return 1
f:
	l = l1 + d
	n = 1
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l+n))) = uint8(t)
	m.StepsLeft = a
	return l + n
g:
	s = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(s)
	m.StepsLeft = a
	return 1
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 47 {
		c = c - 1
		goto d
	}
	d = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d + e
	if uint32(k) < uint32(l0) {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != 47 {
		goto f
	}
	d = d - 1
	goto h
}
func Fn4778(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, i, l, j, n, o, k, p, q, r, s, h int32
	var t int64
	_ = q
	c = *(*int32)(unsafe.Add(a, _consts[119]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	e = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(e) <= uint32(d) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+124))
	k = o
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p == 6 {
		goto e
	}
a:
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = k + d<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b
	return d
c:
	f = e
	g = e << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	j = Fn4979(m, l, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = j
	k = j
	goto d
g:
	i = f + 16
	*(*int32)(unsafe.Add(a, _consts[120])) = i
	f = i
	g = g + 256
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4751(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, c, E, F, e, G, d, k, f, H, t, u, g, l, n int32
	var v, I, w, o, x, h, p, q, y, J, z, i, r, K, L, N int32
	var O, A, P, j, s, Q, B, R int32
	_ = L
	C = l2
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(C)
	m.StepsLeft = a - 1
	Fn4785(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4786(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if G != 64 {
		goto c
	}
	j = e
d:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, uint32(j)+12))
	B = *(*int32)(unsafe.Add(b, uint32(j)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	if B&65280 != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = e
	k = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if f != 3 {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+16))
	d = H
	k = k + 24
	goto g
i:
	m.StepsLeft = a - 1
	r = Fn4978(m, i+k+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn601(m, e, r+8)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(r))) = 115964116993
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 267
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn602(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn578(m, c+8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	j = A
	goto d
b:
	goto i
j:
	i = 12
	goto b
k:
	i = 24
	goto b
l:
	if f&128 != 0 {
		goto m
	}
	o = 8
	x = int32(uint32(f) >> (uint(o) % 32))
	h = x<<2 + o
	p = x
	q = d + o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		i = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(q)))
	if y != 0 {
		goto o
	}
	z = h
p:
	h = z
	p = p - 1
	q = q + 4
	goto n
h:
	switch f + -64 {
	case 0, 1:
		goto k
	case 2:
		goto j
	default:
	}
	goto l
m:
	t = 12
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = u<<2 + t
	l = u
	n = d + t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		i = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	if v != 0 {
		goto r
	}
	w = g
s:
	g = w
	l = l - 1
	n = n + 4
	goto q
r:
	m.StepsLeft = a - 1
	I = Fn600(m, v)
	b = m.M
	a = m.StepsLeft
	w = I + g
	goto s
o:
	m.StepsLeft = a - 1
	J = Fn600(m, y)
	b = m.M
	a = m.StepsLeft
	z = J + h
	goto p
e:
	R = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = R + 1
	goto f
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, v, o, w, x, p, y, z, A, d, e, B, q, f int32
	var g, h, r, s, t, i, u, j, C, k, D, E, F, G, H, I int32
	var J int32
	l = *(*int32)(unsafe.Add(a, _consts[119]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if n == 0 {
		goto d
	}
	p = n
e:
	m.StepsLeft = b - 1
	y = Fn4537(m, p, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	d = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if d != l0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8558832, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	o = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = o
	p = o
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v | 16384
	goto i
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	k = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 2231
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn4819(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+76))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - J | l2
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != B {
		goto b
	}
	q = 16
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = l0 + q
	h = d + q
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto k
	}
	j = s - t
c:
	if j != 0 {
		goto b
	}
	goto g
k:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto j
	}
	j = f
	goto c
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, s, g, h, t, u, c, v, i, w int32
	var x, y, j, z, k, l, n, A, B int32
	_, _ = q, A
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(base.B2i32(uint32(d-512) < 4)|base.B2i32(uint32(d-768) < 3) == 0)&base.B2i32(1 < uint32((d-263)&65535)) != 0 {
		goto a
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if o < 0 {
		goto a
	}
	e = l1 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	if l0 == p {
		goto a
	}
	q = 12715808
	f = *(*int32)(unsafe.Add(a, _consts[121]))
	if f <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	g = r + s*(f-1)
d:
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+68))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + u*28
	v = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(i)
	if i == 1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	j = y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if k == 263 {
		goto g
	}
	l = 0
h:
	if k == 264 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z | n
	A = 12715808
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = B - 1
	goto b
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4778(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		j = w
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = 2
	goto h
i:
	n = 1
	goto j
}
func Fn4893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, w, p, g, j, k, x, h, q, e, y, l, n, r, s int32
	var c, i, z, A, t, d, B, C, D, E, F, G, H, o, u, I int32
	var J, K int32
	_, _ = B, E
	v = m.G0
	f = v - 16
	m.G0 = f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w != 6 {
		goto a
	}
	p = l1 + 8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j <= 47 {
		goto c
	}
d:
	h = g + 16
	q = f + 12
	e = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = e
		goto b
	}
	r = k - l
	s = 10
	if base.B2i32(s < r)|base.B2i32(r == s)&base.B2i32(51 <= n) != 0 {
		d = e
		goto b
	}
	c = n - 48
	i = l + 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if k == i {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	t = (A - 48) & 255
	if 9 < uint32(t) {
		d = e
		goto b
	}
	c = c*10 + t
	i = i + 1
	goto e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	if j != 45 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((x-58)&255) < 246 {
		goto a
	}
	goto d
g:
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4778(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 12715476
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	u = G + H<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(J+K<<(uint(o)%32))+12)) = 1
	goto a
b:
	goto g
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto i
	}
	if c < 0 {
		d = e
		goto b
	}
j:
	d = 1
	goto b
i:
	if c-1 < 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - c
	goto j
h:
	m.StepsLeft = b
	return
}
func Fn4924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, d, e, q, r, s, f, g, h, t int32
	var u, v, i int32
	if l2 == 0 {
		goto c
	}
	l = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(c)
	if c == 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(d)
	e = l3 + 8
	if d == 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(g)
	h = l1 + 8
	if g == 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	m.StepsLeft = b
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	k = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
	goto a
d:
	m.StepsLeft = b - 1
	n = Fn4778(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4778(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = q
	goto f
g:
	m.StepsLeft = b - 1
	t = Fn4778(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = t
	goto h
}
func Fn4997(m *base.Module, l0 int32) {
	g := m.M
	var a, h, i, j, b, d, c, k, l, q, n, o, e, p, f int32
	a = *(*int32)(unsafe.Add(g, uint32(l0)+148))
	h = *(*int32)(unsafe.Add(g, uint32(l0)+156))
	if h != -1 {
		b = h
		goto a
	}
	if uint32(a) < 1073741825 {
		b = 200
		goto a
	}
	i = 1073741824
	if i < a {
		goto c
	}
	j = a + i
d:
	f = j
b:
	*(*int32)(unsafe.Add(g, uint32(l0)+152)) = f
	return
a:
	d = base.I32_div_u_s(a, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b)*base.I64_extend_i32_u(d))>>32)) != 0 {
		f = 2147483647
		goto b
	}
	c = 100
	k = base.I32_div_u_s(b, c)
	l = a - d*c
	q = base.I32_div_u_s((b-k*c)*l&65535, c)
	n = k*l + q
	o = n + b*d
	if uint32(o) < uint32(n) {
		goto e
	}
	e = o
f:
	if 2147483647 <= uint32(e) {
		goto g
	}
	p = e
h:
	f = p
	goto b
c:
	j = 2147483647
	goto d
e:
	e = -1
	goto f
g:
	p = 2147483647
	goto h
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, d, i, f, j, l, n, o, p, c, q, k, r, s, t int32
	var u, g int32
	e = (l1 + 4112) & -4096
	h = e - 17
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = q + 16
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn4980(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
d:
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
b:
	i = 239
	if uint32(l1) <= uint32(i) {
		goto g
	}
	f = h
h:
	j = f&-24 + 24
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn4978(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
j:
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 1
g:
	f = i
	goto h
i:
	m.StepsLeft = a - 1
	l = Fn4990(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	r = Fn4994(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto d
}
func Fn5033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, g, h, i, n, o, c, j, p, d, q, r, k, s, l int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = 0
	if h < e {
		goto d
	}
	i = h
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[124]))))
	c = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j&255)+uint32(_consts[124]))))
	if p != o {
		goto b
	}
	if c == l1 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c+d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[124]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[124]))))
	if r != s {
		goto b
	}
	if d == i-1 {
		goto i
	}
	if k != 0 {
		d = d + 1
		goto h
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l0
d:
	i = e
	goto e
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 0 {
		c = c + 1
		j = l
		goto f
	}
	goto a
g:
	m.StepsLeft = a
	return c
i:
	m.StepsLeft = a
	return c
}
func Fn5038(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var i, j, b, c, k, l, g, t, n, o, u, p, v, d, h, q int32
	var r, s, e int32
	i = 0
	if l0 == i {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto d
	}
	b = l0
	c = j
	k = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = b + 1
	if 0 <= base.I32_extend8_s(c) {
		d = l
		goto b
	}
	g = -1
	t = int32(*(*int8)(unsafe.Add(f, uint32(l))))
	if -65 < t {
		e = g
		goto a
	}
	n = b + 2
	o = 224
	if c&o != o {
		d = n
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(f, uint32(n))))
	if -65 < u {
		e = g
		goto a
	}
	p = 240
	if c&p == p {
		goto f
	}
	d = b + 3
b:
	h = k + 1
	q = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if q != 0 {
		b = d
		c = q
		k = h
		goto e
	}
	r = 0
	if r < h {
		goto g
	}
	s = r
h:
	e = s
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
f:
	if c&248 != 240 {
		e = g
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(f, uint32(b)+3)))
	if -65 < v {
		e = g
		goto a
	}
	d = b + 4
	goto b
g:
	s = h
	goto h
}
func Fn5040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, e, f, n, o, k, g, w, p, q, h, r, s, t, u int32
	var v, b, x, i, y, z, l int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 < d) != 0 {
		l = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	b = d
d:
	x = *(*int32)(unsafe.Add(c, _consts[125]))
	m.StepsLeft = a - 1
	i = m.T0[x].(func(*base.Module, int32) int32)(m, b+1)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if i == 0 {
		l = 0
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(c, uint32(i+b))) = uint8(z)
	l = i
a:
	m.StepsLeft = a
	return l
c:
	j = l1
	e = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if f == 0 {
		s = e
		goto i
	}
	n = e + 1
	o = 0
	if base.B2i32(f&64 == o)|base.B2i32(o <= base.I32_extend8_s(f)) != 0 {
		h = n
		goto b
	}
	k = f
	g = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if w == 0 {
		h = g
		goto b
	}
	p = 1
	q = g + p
	if k&32 != 0 {
		k = k << (uint(p) % 32)
		g = q
		goto j
	}
	h = q
b:
	r = 1
	if r < j {
		j = j - r
		e = h
		goto h
	}
	s = h
i:
	t = s - l0
	u = 0
	if u < t {
		goto k
	}
	v = u
l:
	b = v
	goto d
k:
	v = t
	goto l
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, i, l0, b)
	goto g
}
func Fn5081(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, l, j, g, n, o, h, p, d, q, r, k, e, f, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i < c {
		goto b
	}
	if c <= 0 {
		goto c
	}
	if 268435455 < uint32(c) {
		goto d
	}
	j = 1
	g = int32(uint32(c+j)>>(uint(j)%32)) + c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	h = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, g<<3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = h
	e = r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e + 1
	*(*int64)(unsafe.Add(a, uint32(k+e<<3))) = -1
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = l
	e = i
	goto g
c:
	g = 4
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	d = 0
	m.StepsLeft = b - 1
	Fn5484(m, d, d, d, 14, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, o, i, j, c, p, q, f, r, g, s, t, u, v int32
	var k, w, x, y, z, A, l, h int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		h = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn5100(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		h = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto f
	}
c:
	h = e
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+16)))
	f = c + 4
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	v = *(*int32)(unsafe.Add(b, uint32(c+12)))
	k = 0
	m.StepsLeft = a - 1
	w = Fn5105(m, e, t, u, v, g, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, g, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn5102(m, e, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	l = c + 20
	if uint32(l) < uint32(j+i*20) {
		c = l
		goto g
	}
	goto c
	goto c
}
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, e, l, n, o, p, g, f, q, r int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == -1) != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b == 0 {
		f = d
		goto a
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = c - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l1+1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	if l1 != 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	f = b
a:
	m.StepsLeft = c
	return f
c:
	q = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = c
		return 0
	}
b:
	m.StepsLeft = c
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	g = l0
	goto g
e:
	base.MemoryCopy(m, e, l0, l1)
	goto f
}
func Fn5145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, k, C, l, n, am, an, D, ao, E, F, G, H, I, c, e int32
	var o, ap, p, J, q, r, aq, ar, K, as, L, N, O, P, s, Q int32
	var t, u, at, au, R, av, S, T, U, V, g, v, W, w, x, aw int32
	var ax, X, ay, Y, Z, aa, ab, i, az, aA, y, ac, z, A, aB, aC int32
	var ad, aD, ae, af, ag, ah, ai, f, d, aj, B, ak, al, j int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 8609020
	if k != C {
		goto c
	}
d:
	G = 0
e:
	H = G
f:
	if H != 0 {
		j = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		j = h
		goto b
	}
	c = I
	e = h
	o = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		f = e
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = 8421909
	if p != J {
		goto h
	}
i:
	O = 0
j:
	P = O
k:
	if P == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 8412904
	if s != Q {
		goto m
	}
n:
	U = 0
o:
	V = U
p:
	if V != 0 {
		goto q
	}
	g = c
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = 8401395
	if v != W {
		goto s
	}
t:
	aa = 0
u:
	ab = aa
v:
	if ab != 0 {
		f = e
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		f = e
		d = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if az != 3 {
		f = e
		d = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aA != 0 {
		f = e
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ac = 8549171
	if y != ac {
		goto w
	}
x:
	ag = 0
y:
	ah = ag
z:
	if ah != 0 {
		goto A
	}
	ai = 1
B:
	f = ai
	d = g
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj != 0 {
		c = aj
		e = f
		o = d
		goto g
	}
	B = 0
	if base.B2i32(f == B)|base.B2i32(d == B) != 0 {
		j = B
		goto b
	}
	ak = 1
	al = d
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	j = al
b:
	m.StepsLeft = b
	return j
c:
	if k == 0 {
		goto D
	}
	l = k
	n = C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[124]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[124]))))
	E = an - ao
	if E != 0 {
		G = E
		goto e
	}
	F = 1
	if D != 0 {
		l = l + F
		n = n + F
		goto E
	}
	goto d
D:
	H = -1
	goto f
h:
	if p == 0 {
		goto F
	}
	q = p
	r = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[124]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[124]))))
	L = ar - as
	if L != 0 {
		O = L
		goto j
	}
	N = 1
	if K != 0 {
		q = q + N
		r = r + N
		goto G
	}
	goto i
F:
	P = -1
	goto k
l:
	ak = 0
	al = c
	goto C
m:
	if s == 0 {
		goto H
	}
	t = s
	u = Q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[124]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[124]))))
	S = au - av
	if S != 0 {
		U = S
		goto o
	}
	T = 1
	if R != 0 {
		t = t + T
		u = u + T
		goto I
	}
	goto n
H:
	V = -1
	goto p
q:
	g = o
	goto r
s:
	if v == 0 {
		goto J
	}
	w = v
	x = W
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[124]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[124]))))
	Y = ax - ay
	if Y != 0 {
		aa = Y
		goto u
	}
	Z = 1
	if X != 0 {
		w = w + Z
		x = x + Z
		goto K
	}
	goto t
J:
	ab = -1
	goto v
w:
	if y == 0 {
		goto L
	}
	z = y
	A = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[124]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[124]))))
	ae = aC - aD
	if ae != 0 {
		ag = ae
		goto y
	}
	af = 1
	if ad != 0 {
		z = z + af
		A = A + af
		goto M
	}
	goto x
L:
	ah = -1
	goto z
A:
	ai = e
	goto B
}
func Fn5207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, f, t, d, e, u, g, h int32
	var i, j int32
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn5419(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = t
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	h = 65535
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	d = s
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	d = q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto h
i:
	j = h
	goto j
}
func Fn5211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, f, t, d, e, u, g, h int32
	var i, j int32
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn5413(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = t
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	h = 65535
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	d = s
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	d = q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto h
i:
	j = h
	goto j
}
func Fn5212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, f, t, d, e, u, g, h int32
	var i, j int32
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn5422(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = t
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	h = 65535
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	d = s
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	d = q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto h
i:
	j = h
	goto j
}
func Fn5267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, s, c, t, d, f, g, h, i, j, u, k, l int32
	var v, n, w, o, x, y, z int32
	_ = q
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 1
	g = 2
	if base.B2i32(uint32(d-f) < uint32(g))|base.B2i32(uint32(d-115) < uint32(g)) != 0 {
		h = f
		goto f
	}
	h = base.B2i32(uint32(d-1500) < 100)
f:
	if h != 0 {
		goto b
	}
	if c < 0 {
		goto g
	}
	i = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = u
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b - 1
	q = Fn5268(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = 1500
	goto h
i:
	k = 0 - j
	goto j
k:
	m.StepsLeft = b - 1
	Fn5126(m, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn5245(m, n)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5126(m, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto p
}
func Fn5286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, d, g, p, q, h, e, r, i, s, t, j, u, v, k int32
	var l, n, w, x, y, c int32
	f = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 < f {
		c = f
		goto a
	}
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		c = g
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	x = Fn5136(m, w, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = l1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	i = h
f:
	m.StepsLeft = a - 1
	s = Fn5136(m, i, l2, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	j = -1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	u = Fn5243(m, l0, d+12, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = j
		goto a
	}
	k = 2147483647
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(k) <= uint32(l) {
		goto g
	}
	n = l
h:
	c = n
	goto a
e:
	m.StepsLeft = a - 1
	e = Fn5123(m, 50)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	if e == 0 {
		goto c
	}
	i = e
	goto f
b:
	m.StepsLeft = a
	return 0
g:
	n = k
	goto h
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, k, h, l, n, o, p, i, q, r, s, d, t, u int32
	var f, v, w, x, g int32
	_ = v
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if l3 == e {
		g = e
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	if l1 != k {
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn5347(m, l3, l2, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h < 0 {
		goto d
	}
	if base.B2i32(l0 == 0)|h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	f = 0
	m.StepsLeft = a - 1
	v = Fn5330(m, l0, u, 513, 2, l2, f, f, f, 8744289, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = x
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	if l0 != 0 {
		goto e
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 23, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if n&2 != 0 {
		goto f
	}
	i = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5484(m, i, q, r, 23, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6013(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, e, p, A, B, t, C, f, g, q, u, h, D, n, E int32
	var F, v, G, H, I, J, i, w, j, r, x, k, K, o, L, N int32
	var y, O, P, Q, R, l, z, S, d int32
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	e = l0
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p == 0 {
		goto g
	}
h:
	if l1 == 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 13 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t != 0 {
		goto i
	}
	f = 0
j:
	if p == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 0
	D = m.G0
	n = D - 16
	m.G0 = n
	if base.B2i32(g == h)|base.B2i32(q == h) != 0 {
		i = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 0 {
		i = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = 0
	m.StepsLeft = b - 1
	G = Fn5106(m, F, q, f, u, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn5107(m, g, q, f, u, G, n+12)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if I == v {
		i = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	i = J
b:
	m.G0 = n + 16
	if i != 0 {
		z = i
		goto k
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if j == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	K = m.G0
	o = K - 16
	m.G0 = o
	if base.B2i32(j == k)|base.B2i32(r == k) != 0 {
		l = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		l = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = 0
	m.StepsLeft = b - 1
	O = Fn5106(m, N, r, f, x, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn5107(m, j, r, f, x, O, o+12)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == y {
		l = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = R
c:
	m.G0 = o + 16
	if l == 0 {
		d = c
		goto a
	}
	z = l
k:
	S = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d = base.B2i32(uint32(S-3) < 2)
a:
	m.StepsLeft = b
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == 0 {
		d = c
		goto a
	}
	e = s
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if A == 0 {
		d = c
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = C
	goto j
}
func Fn5379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, h, o, i, j, p, e, f, k, q, l, r, s, g int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		g = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h != 0 {
		goto g
	}
h:
	i = l0 + 36
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn5115(m, j, 2900, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = i
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if k != 0 {
		goto i
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5115(m, l, 2900, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	g = s
b:
	m.StepsLeft = b
	return g
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if n == 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = l0 + 36
	goto c
g:
	m.StepsLeft = b - 1
	Fn5115(m, h, 2899, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn5115(m, k, 2899, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, X, v, g, w, x, Y, d, y, z, A, B, C, D, Z, l int32
	var h, n, E, F, G, H, aa, o, c, ab, i, I, ac, e, J, K int32
	var L, N, O, P, ad, p, j, q, Q, R, S, T, ae, r, f, s int32
	var t, U, V, af, W, u int32
	if l0 == 0 {
		goto g
	}
	if l1 == 0 {
		g = l0
		goto d
	}
	k = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = X - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		g = k
		goto d
	}
	k = k + 1
	goto h
g:
	m.StepsLeft = a
	return -1
d:
	w = 1
	x = -1
	Y = m.G0
	d = Y - 16
	m.G0 = d
	y = 58
	z = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if z < 0 {
		goto i
	}
	B = z & 255
	if y == B {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	C = B
j:
	D = 0
	m.StepsLeft = a - 1
	Z = Fn6069(m, C, D)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(x) < uint32(l) {
		goto e
	}
	h = g + l
	n = x - l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if 0 <= E {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	G = Fn5039(m, h, d+12)
	b = m.M
	a = m.StepsLeft
	if G < 0 {
		c = h
		goto a
	}
	H = G
m:
	m.StepsLeft = a - 1
	aa = Fn6068(m, H, D)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(n) < uint32(o) {
		goto e
	}
	h = h + o
	n = n - o
	goto k
c:
	m.StepsLeft = a
	return u
n:
	if base.B2i32(c == 0)|base.B2i32(g == c) != 0 {
		u = w
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 58 {
		goto o
	}
	s = c
p:
	if l1 != 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	W = af
r:
	u = base.B2i32(W&255 != 0)
	goto c
a:
	m.G0 = d + 16
	goto n
i:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	A = Fn5039(m, g, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= A {
		C = A
		goto j
	}
	c = g
	goto a
e:
	c = 0
	goto a
l:
	F = E & 255
	if y == F {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	H = F
	goto m
o:
	i = c + 1
	I = -1
	ac = m.G0
	e = ac - 16
	m.G0 = e
	J = 58
	K = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	if K < 0 {
		goto s
	}
	N = K & 255
	if J == N {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	O = N
t:
	P = 0
	m.StepsLeft = a - 1
	ad = Fn6069(m, O, P)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		f = i
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(I) < uint32(p) {
		goto f
	}
	j = i + p
	q = I - p
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if 0 <= Q {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	S = Fn5039(m, j, e+12)
	b = m.M
	a = m.StepsLeft
	if S < 0 {
		f = j
		goto b
	}
	T = S
w:
	m.StepsLeft = a - 1
	ae = Fn6068(m, T, P)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		f = j
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(q) < uint32(r) {
		goto f
	}
	j = j + r
	q = q - r
	goto u
x:
	if base.B2i32(f == 0)|base.B2i32(i == f) != 0 {
		u = w
		goto c
	}
	s = f
	goto p
b:
	m.G0 = e + 16
	goto x
s:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	L = Fn5039(m, i, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= L {
		O = L
		goto t
	}
	f = i
	goto b
f:
	f = 0
	goto b
v:
	R = Q & 255
	if J == R {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	T = R
	goto w
q:
	t = s
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	V = U - 9
	if base.B2i32(23 < uint32(V))|base.B2i32(int32(1)<<(uint(V)%32)&8388627 == 0) != 0 {
		W = U
		goto r
	}
	t = t + 1
	goto y
}
func Fn5411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, f, g, j, k, l, n, e, o, p, q, r, s int32
	var d int64
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5506(m, g, l1, -1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5399(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = b - 1
	l = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return c
j:
	m.StepsLeft = b
	return c
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, k, l, n, o, p, g int32
	var d int64
	h = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = c
	return g
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == e {
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn5021(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5395(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = b
	goto e
}
func Fn5441(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, n, g, o, p, q, r, h, s, t, u int32
	var v, w, x, y, e, z, A, B, C, D, f int32
	c = 0
	if l0 == c {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch i - 1 {
	case 0, 1, 10, 16:
		goto d
	case 2, 3, 6, 7:
		goto e
	case 4, 8, 12:
		goto c
	default:
		f = c
	case 17:
		goto f
	}
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	e = Fn5123(m, 50)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn5405(m, e, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5125(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5126(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = B
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	x = Fn5022(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 1 < uint32(l-3) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if g == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	q = Fn5022(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
h:
	m.StepsLeft = a - 1
	j = Fn5022(m, 8762000)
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
i:
	m.StepsLeft = a - 1
	o = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
g:
	m.StepsLeft = a - 1
	s = Fn5022(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
}
func Fn5445(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, g, o, h, p, i, q, r, j, s, t, u, v int32
	var d, k int32
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto d
	}
	k = f
e:
	m.StepsLeft = b
	return k
d:
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	m.StepsLeft = b - 1
	g = Fn5022(m, 8568525)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	k = d
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	h = Fn5022(m, 8509289)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	d = c
	goto b
}
func Fn5486(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, n, f, o, p, g, q, r, h, s, t int32
	var c int64
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5563(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, e, f, k, r, g, s, t, h, u, o, l, n, p, v int32
	var q, i, w, x, y, z, b int32
	d = 0
	if base.B2i32(l0 == d)|l1 != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 20 < uint32(f) {
		b = d
		goto a
	}
	if int32(1)<<(uint(f)%32)&1823226 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == 32 {
		b = d
		goto a
	}
	o = 8419773
	if h == o {
		goto f
	}
	if h == 0 {
		goto g
	}
	l = h
	n = o
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p != v {
		goto i
	}
	q = 1
	if p != 0 {
		l = l + q
		n = n + q
		goto h
	}
	i = 1
b:
	if i != 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = c
	return y
a:
	m.StepsLeft = c
	return b
j:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = z
	goto a
c:
	if f == 2 {
		goto j
	}
	if f != 18 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r != 18 {
		b = k
		goto a
	}
	goto l
d:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c
	return s
e:
	m.StepsLeft = c
	return g
f:
	i = 1
	goto b
g:
	i = 0
	goto b
i:
	i = 0
	goto b
}
func Fn5565(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, i, r, j, s, e, k, t, f, u, g, v, o, l, n, p int32
	var w, q, h, x, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == l1 {
		goto d
	}
	if j == l1 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(e) {
		b = c
		goto a
	}
	if int32(1)<<(uint(e)%32)&1823226 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u != 1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 32 {
		b = c
		goto a
	}
	o = 8419773
	if g == o {
		goto g
	}
	if g == 0 {
		goto h
	}
	l = g
	n = o
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p != w {
		goto j
	}
	q = 1
	if p != 0 {
		l = l + q
		n = n + q
		goto i
	}
	h = 1
b:
	if h != 0 {
		b = c
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = x
a:
	m.StepsLeft = d
	return b
c:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = d
	return r
d:
	m.StepsLeft = d
	return j
e:
	if e == 2 {
		goto k
	}
	if e != 18 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto l
	}
m:
	m.StepsLeft = d
	return 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t != 18 {
		b = k
		goto a
	}
	goto m
f:
	m.StepsLeft = d
	return f
g:
	h = 1
	goto b
h:
	h = 0
	goto b
j:
	h = 0
	goto b
}
func Fn5593(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, n, o, f, p int32
	g = m.G0
	c = g - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 2 {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5558(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 2 {
		f = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.B2i32(p == 0)
	goto a
}
func Fn5598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, n, o, f int32
	var p float64
	g = m.G0
	c = g - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 3 {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 3 {
		f = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	p = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_floor(p)
	goto a
}
func Fn5599(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, n, o, f int32
	var p float64
	g = m.G0
	c = g - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 3 {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 3 {
		f = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	p = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_ceil(p)
	goto a
}
func Fn5625(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, r, c, s, j, t, k, u, v, l, w, x int32
	var y, z, A, d, n, o, p, q, B int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= h {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	e = h
	f = g
	i = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if c == 0 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 18 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t == 18 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto i
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = A
a:
	n = 1
	o = i + n
	p = d - n
	if o < p {
		e = d
		f = f + 4
		i = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	goto e
g:
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto h
	}
c:
	m.StepsLeft = b
	return
i:
	w = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, f, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, g int32
	d = l2
	if l1 == 0 {
		goto d
	}
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	switch h - 4 {
	case 0:
		goto f
	default:
	case 7, 9:
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	u = Fn5696(m, l0, t, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	if e == 0 {
		goto h
	}
c:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return 0
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	r = Fn5696(m, l0, q, d+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
g:
	f = int32(*(*int16)(unsafe.Add(b, uint32(c)+48)))
	if f == -1 {
		goto i
	}
	if d != f {
		e = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, l0, n, 1099, 8731722, o, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
i:
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(d)
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	j = Fn5696(m, l0, i, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = 65534
		*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(l)
		e = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	g = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if g != 0 {
		c = g
		goto e
	}
	goto c
	goto c
}
func Fn5716(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, h, n, c, d, i, f, j, x, o, p, q, r, s, t int32
	var u, v, e, k, w, y, z, A int32
	_ = z
	l = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == l {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+8))
	c = -1
	d = 1000000
	i = n
	f = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		e = c
		k = d
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if x != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)+16))
	t = base.B2i32(c == -1) | base.B2i32(s < d)
	if t != 0 {
		goto e
	}
	u = d
f:
	if t != 0 {
		goto g
	}
	v = c
h:
	e = v
	k = u
b:
	w = f + 1
	if h != w {
		c = e
		d = k
		i = i + 4
		f = w
		goto c
	}
	if uint32(h) <= uint32(e) {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(n+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = y
	m.StepsLeft = a - 1
	z = Fn5714(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return
d:
	o = 100000
	p = base.B2i32(c == -1) | base.B2i32(o < d)
	if p != 0 {
		goto j
	}
	q = d
k:
	if p != 0 {
		goto l
	}
	r = c
m:
	e = r
	k = q
	goto b
j:
	q = o
	goto k
l:
	r = f
	goto m
e:
	u = s
	goto f
g:
	v = f
	goto h
i:
	m.StepsLeft = a
	return
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, p, c, i, q, j, k, r, s, l, t, u, n int32
	var v, e, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 < f {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	if l1 <= 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	g = f
	d = l1*24 + 20
	h = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = p + d
	i = c - 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q&1 != 0 {
		goto f
	}
	e = g
g:
	o = h + 1
	if o < e {
		g = e
		d = d + 24
		h = o
		goto e
	}
	goto b
f:
	j = c - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto j
	}
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = v
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto i
	}
l:
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
}
func Fn5756(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, g, k, c, h, l, n, i, e, o, p, q, r, s, t int32
	var u, v, d int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		d = f
		goto a
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == g {
		d = g
		goto a
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 1 < l {
		d = c
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		d = c
		goto a
	}
	i = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		i = e
		goto e
	}
	d = c
a:
	m.StepsLeft = b
	return d
b:
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b
	return v
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p < q {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 3 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5755(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	if s < 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 3 {
		goto d
	}
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn5793(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, h, o, p, i, q, e, r, j, s, k, t, l, u int32
	var f, v, w, x, y, g int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	if l0 == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn5456(m, 0, h, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		g = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	k = Fn5506(m, s, j, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto h
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto e
h:
	m.StepsLeft = a - 1
	Fn6013(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
f:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto j
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5484(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto g
j:
	m.StepsLeft = a - 1
	Fn6013(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, e, p, j, q, k, f, l, g, r, n, o, c int32
	h = 0
	d = -1
	if base.B2i32(l0 == h)|base.B2i32(l1|l2 == h) != 0 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if e == 0 {
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	j = 0
	if l2 == j {
		c = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		c = d
		goto a
	}
	f = 0
	if l2 == f {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn5450(m, k, 0)
	a = m.M
	b = m.StepsLeft
	if l <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	g = f
c:
	if l1 != 0 {
		goto k
	}
l:
	c = g
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto i
j:
	g = -1
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if n == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if o == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto l
}
func Fn5822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, q, g, h, d, r, e, s, t, u, i, v, w, x int32
	var j, k, l, y, n, z, A, o, B, C int32
	_ = s
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if l2|base.B2i32(l3 == f) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q != 1 {
		goto c
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	switch h - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		e = g
		goto d
	case 2, 3, 12:
		d = 36
		goto b
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if h != 2000 {
		e = g
		goto d
	}
k:
	d = 20
b:
	r = *(*int32)(unsafe.Add(b, uint32(l3+d)))
	e = r
d:
	m.StepsLeft = a - 1
	s = Fn5831(m, c+12, l3, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	i = Fn5036(m, u, 8723688)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = e
	k = i
l:
	m.StepsLeft = a - 1
	l = Fn5036(m, k, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	m.StepsLeft = a - 1
	n = Fn5036(m, l, 8756649)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, j, 0, n, l5, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		goto m
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5832(m, c+12, l0, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = l2
	k = x
	goto l
i:
	d = 32
	goto b
g:
	d = 16
	goto b
j:
	d = 24
	goto b
f:
	d = 12
	goto b
h:
	d = 52
	goto b
a:
	m.StepsLeft = a
	return
m:
	B = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, f, u, h, i, j, d, v, g int32
	var k, e, w, x, l, y, z, A, B int32
	_ = o
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	o = Fn5831(m, c+28, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5022(m, 8723385)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5036(m, q, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5036(m, s, 8756649)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l2 == h)|l3 == h {
		goto e
	}
	k = l3
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l7
	m.StepsLeft = b - 1
	Fn5839(m, l0, k, l1, 2, e, e, e, f, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch j - 2 {
	case 0, 19, 20, 21, 22:
		goto j
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		g = i
		goto d
	case 2, 3, 12:
		d = 36
		goto b
	case 4, 5, 6:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 15, 23:
		goto n
	case 24:
		goto o
	default:
	}
	if j != 2000 {
		g = i
		goto d
	}
o:
	d = 20
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2+d)))
	g = v
d:
	k = g
	goto f
m:
	d = 32
	goto b
k:
	d = 16
	goto b
n:
	d = 24
	goto b
j:
	d = 12
	goto b
l:
	d = 52
	goto b
g:
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto h
i:
	A = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, y, H, i, c, s, z, o, I, J, d, t, n, u, A, K int32
	var j, e, v, B, p, L, N, f, w, C, D, E, O, P, Q, g int32
	var k, F, q, R, S, T, h, l, G, x int32
	r = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < y {
		goto f
	}
g:
	x = 0
c:
	m.StepsLeft = b
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = y
	c = H
	s = r
	z = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+s)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 2000 {
		h = i
		l = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J != 16 {
		h = i
		l = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		h = i
		l = c
		goto a
	}
	if l0 == d {
		x = o
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if t&4|base.B2i32(t&16 == 0) != 0 {
		h = i
		l = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if n == 0 {
		h = i
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t | 4
	u = 0
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u < A {
		goto i
	}
d:
	q = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R ^ 4
	if q != 0 {
		x = q
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = S
	l = T
a:
	G = z + 1
	if G < h {
		i = h
		c = l
		s = s + 4
		z = G
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = A
	e = K
	v = u
	B = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+v)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 2000 {
		g = j
		k = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if N != 16 {
		g = j
		k = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f == 0 {
		g = j
		k = e
		goto b
	}
	if l0 == f {
		q = p
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w&4|base.B2i32(w&16 == 0) != 0 {
		g = j
		k = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if C == 0 {
		g = j
		k = e
		goto b
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w | D
	m.StepsLeft = b - 1
	E = Fn5873(m, l0, C)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = O ^ D
	if E != 0 {
		q = E
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	g = P
	k = Q
b:
	F = B + 1
	if F < g {
		j = g
		e = k
		v = v + 4
		B = F
		goto j
	}
	goto d
	goto d
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 25
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n = Fn5861(m, l+48, 10, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, g, h, i, 16, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return c
}
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 2000
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n = Fn5861(m, l+48, 10, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, g, h, i, 16, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return c
}
func Fn5945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w int32
	var d int64
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 26
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	o = Fn5861(m, n+48, 10, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, r, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, h, i, j, 16, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return c
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, k, c, l, n, o, e, p, q, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch h - 1 {
	case 0:
		goto e
	default:
	case 3:
		e = l1
		goto a
	}
f:
	if l1 == l2 {
		f = g
		goto b
	}
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) < 2 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if j&2 == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	p = Fn5950(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	f = p
	goto b
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	if i != 45 {
		e = l1
		goto a
	}
	goto f
h:
	e = c
	goto a
d:
	if l3&1 == 0 {
		goto i
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if k&4 != 0 {
		m.StepsLeft = a
		return 1
	}
i:
	c = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if c == l2 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l - 1 {
	case 0:
		goto j
	default:
	case 4:
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if o == 45 {
		d = c
		goto c
	}
	goto h
j:
	n = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if n != 45 {
		e = c
		goto a
	}
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 0
}
func Fn6078(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, c, k, l, n, o, p, q, g, r, s, t, h, u, d int32
	var v, w, x, y, i, z, A, f int32
	_ = o
	j = m.G0
	e = j - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if k&64 != 0 {
		g = c
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if 249 < l-n {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6020(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = q
c:
	r = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if s != 38 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6062(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(b, uint32(w)+16))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if y != 59 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = 8741795
	d = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, 1, 68, 3, d, d, d, d, 8461360, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = d
	goto b
e:
	i = 0
	m.StepsLeft = a - 1
	Fn6018(m, l0, 23, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = i
	goto b
}
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, n, o, e, c, f, p, g, h, i, q, r, s, j int32
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6123(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto d
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l2 & c
	f = int32(uint32(l2) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l2)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l2)>>4) & c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = p&8087648 | l2&133921791
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l2)>>24)&g
	h = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
e:
	m.StepsLeft = b - 1
	i = Fn6033(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	j = 0
g:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	d = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = n&6889572 | l2&74000869
	if d != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5503(m, e, 0)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 2855
	goto j
f:
	m.StepsLeft = b - 1
	r = Fn6126(m, l0, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = r
	goto g
}
func Fn6169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, f, g, h, q, i, j, k, l, r, s, t, u int32
	var v, w, n, x, c, y int32
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto d
	}
	g = l0 + 48
	h = 9
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == h {
		goto e
	}
	i = g
	j = h
	k = 14
	l = 1
f:
	m.StepsLeft = b - 1
	Fn672(m, j, l, 0, k, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	t = Fn85(m, g, 8403716, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if v != 0 {
		goto g
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[131])) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[132])) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[133])) = c
	if n&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
b:
	m.StepsLeft = b
	return
d:
	e = 1
	m.StepsLeft = b - 1
	Fn671(m, e, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4647(m, 12718384)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6175(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, c, o, p, q, d, r, s int32
	var t, u, v int32
	_ = f
	e = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	f = Fn718(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn738(m, l0, 8511524, 5, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn738(m, l0, 8564371, 4, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	Fn738(m, l0, 8495790, 6, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8561255, 7, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8555876, 4, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn738(m, l0, 8550559, 4, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn742(m, l0, 8561255, 7, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn742(m, l0, 8555876, 4, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var t, e, n, u, d, o, v, w, x, c, y, z, p, i, q, j int32
	var f, k, A, l, g, h, B, C, D, r, s, E, F int32
	t = m.G0
	e = t - 16
	m.G0 = e
	n = l0 + 20
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != l2 {
		goto c
	}
	if l2 == 32 {
		goto a
	}
	c = 128
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 256 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+int32(uint32(c)>>3))+512)))
	if int32(uint32(z)>>(uint(c&7)%32))&1 != 0 {
		goto e
	}
f:
	c = c + 1
	goto d
c:
	o = d + n
	v = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d+(l1+u+512)))))
	x = v | w
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(x)
	d = d + 1
	goto b
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	p = e + 10
	i = 0
	q = *(*int32)(unsafe.Add(b, _consts[135]))
	if i < q {
		goto g
	}
	j = i
h:
	f = i
	k = 10469120
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != j {
		goto j
	}
	l = j
k:
	g = c
	h = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < h {
		goto m
	}
	C = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[136])))
	D = C | g
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(D)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+10)))
	s = n + int32(uint32(r)>>3)
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	F = int32(int64(E) | int64(int32(1)<<(uint(r&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto f
g:
	j = q
	goto h
n:
	f = f + 1
	k = k + 4
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	if A < c {
		goto n
	}
	l = f
	goto k
m:
	B = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(p+h))) = uint8(B)
	g = int32(uint32(g) >> 6)
	h = h - 1
	goto l
}
func Fn6247(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, p, f, g, h, i, e, j, k, q, l, r, b, n, o, s int32
	_ = p
	if 100 <= l0 {
		goto a
	}
	d = 0
	p = base.B2i32(l0 < d)
	if l0 < d {
		goto b
	}
	f = 1
c:
	if l0 < d {
		goto d
	}
	g = 10601269
e:
	h = f
	i = g
f:
	e = i
	j = h + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j - 1
	if k <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn10596(m, e)
	c = m.M
	a = m.StepsLeft
	l = q + e + 1
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r != 0 {
		e = l
		j = k
		goto g
	}
	m.StepsLeft = a
	return
a:
	h = l0 - 100
	i = 10594208
	goto f
b:
	f = d - l0
	goto c
d:
	g = 10598752
	goto e
h:
	b = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(e+b))))
	if n == 0 {
		goto j
	}
	if b != 127 {
		goto k
	}
	o = 127
l:
	s = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+o))) = uint8(s)
	m.StepsLeft = a
	return
k:
	*(*uint8)(unsafe.Add(c, uint32(l1+b))) = uint8(n)
	b = b + 1
	goto i
j:
	o = b
	goto l
}
func Fn6359(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, e, d, h, i, c, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[137]))
	if e != 15 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	if e != 31 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1885960807
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn6362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, p, q, e, r, f, g, s, h, i, d, t int32
	var u, v, w, x, j int32
	_ = w
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(k)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 23
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8607202, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if q != 0 {
		goto d
	}
	e = 8
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	if f == 0 {
		goto f
	}
	h = f
g:
	i = 0
	m.StepsLeft = b - 1
	d = Fn6342(m, i, r, 8608286, e, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	j = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto c
d:
	e = 9
	goto e
f:
	m.StepsLeft = b - 1
	g = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = g
	h = g
	goto g
h:
	m.StepsLeft = b - 1
	u = Fn3144(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn3120(m, d, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	j = 4
	goto i
}
func Fn6393(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	d = m.G0
	c = d - 80
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8409034
	m.StepsLeft = a - 1
	Fn1396(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8682386
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8470721
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8540548
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8469292
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8670145
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8495044
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8670145
	*(*int32)(unsafe.Add(b, uint32(c))) = 8495061
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1449(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 80
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	b := m.M
	var r, g, h, i, j, c, d, k, l, s, t, u, B, v, e, n int32
	var o, C, D, E, w, x, f, p, q, y, z, A, F int32
	r = 0
	g = l5
	h = l4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 0 {
			*(*int32)(unsafe.Add(b, uint32(h))) = 0
			g = g - 1
			h = h + 4
			continue
		}
		break
		break
	}
	i = r
	j = l4
	c = r
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if l1 == c {
			break
		}
		if 42 <= uint32(i) {
			d = l4
			k = l5 - 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if k != 0 {
					l = d + 4
					s = *(*int32)(unsafe.Add(b, uint32(d)))
					t = 10000
					u = base.I32_div_u_s(s, t)
					B = *(*int32)(unsafe.Add(b, uint32(l)))
					*(*int32)(unsafe.Add(b, uint32(l))) = u + B
					*(*int32)(unsafe.Add(b, uint32(d))) = s - u*t
					d = l
					k = k - 1
					continue
				}
				break
				break
			}
			v = 0
		} else {
			v = i
		}
		e = j
		n = l3
		o = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if n != 0 {
				C = *(*int32)(unsafe.Add(b, uint32(e)))
				D = *(*int32)(unsafe.Add(b, uint32(o)))
				E = *(*int32)(unsafe.Add(b, uint32(l0+c<<2)))
				*(*int32)(unsafe.Add(b, uint32(e))) = C + D*E
				w = 4
				e = e + w
				n = n - 1
				o = o + w
				continue
			}
			break
			break
		}
		x = 1
		i = v + x
		j = j + 4
		c = c + x
		continue
		break
	}
	f = l4
	p = l5 - 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if p != 0 {
			q = f + 4
			y = *(*int32)(unsafe.Add(b, uint32(f)))
			z = 10000
			A = base.I32_div_u_s(y, z)
			F = *(*int32)(unsafe.Add(b, uint32(q)))
			*(*int32)(unsafe.Add(b, uint32(q))) = A + F
			*(*int32)(unsafe.Add(b, uint32(f))) = y - A*z
			f = q
			p = p - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, A, B, g, r, s, t, h, i, j, k, e, u int32
	var f, l, n, C, D, E, v, w, x, o, y, z, F, G int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l4)))
	d = l1 + l3
	q = 1
	if base.B2i32(l1 != q)|base.B2i32(l3 != q) == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l2)))
		B = *(*int32)(unsafe.Add(b, uint32(p)))
		g = A * B
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		if d != 2 {
		} else {
			r = 10000
			s = base.I32_div_u_s(g, r)
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
			*(*int32)(unsafe.Add(b, uint32(c))) = g - s*r
		}
	} else {
		t = 0
		h = d
		i = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if h != 0 {
				*(*int32)(unsafe.Add(b, uint32(i))) = 0
				h = h - 1
				i = i + 4
				continue
			}
			break
			break
		}
		j = t
		k = c
		e = t
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if l1 == e {
				break
			}
			if 42 <= uint32(j) {
				m.StepsLeft = a - 1
				Fn6422(m, c, d)
				b = m.M
				a = m.StepsLeft
				u = 0
			} else {
				u = j
			}
			f = k
			l = l3
			n = l2
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if l != 0 {
					C = *(*int32)(unsafe.Add(b, uint32(f)))
					D = *(*int32)(unsafe.Add(b, uint32(n)))
					E = *(*int32)(unsafe.Add(b, uint32(p+e<<2)))
					*(*int32)(unsafe.Add(b, uint32(f))) = C + D*E
					v = 4
					f = f + v
					l = l - 1
					n = n + v
					continue
				}
				break
				break
			}
			w = 1
			j = u + w
			k = k + 4
			e = e + w
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn6422(m, c, d)
		b = m.M
		a = m.StepsLeft
	}
	x = *(*int32)(unsafe.Add(b, uint32(l4)))
	o = x + d<<2 - 4
	y = d + 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		z = y - 1
		F = *(*int32)(unsafe.Add(b, uint32(o)))
		if F == 0 {
			o = o - 4
			y = z
			continue
		}
		break
		break
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	*(*int32)(unsafe.Add(b, uint32(l4))) = G
	m.StepsLeft = a
	return z
}
func Fn6433(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, i, j, t, f, c, k, l, n, o, u, v, p, g, w int32
	var x, q, y, h, e, z, r int32
	s = m.G0
	d = s - 32
	m.G0 = d
	i = l1 >> 31
	j = l1 ^ i - i
	t = base.I32_rem_u_s(j, int32(10))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(t)
	f = j
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + d
	if 10 <= uint32(f) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6401(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	g = Fn6398(m, c+1, p, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if l1 < 0 {
		goto d
	}
	q = g
e:
	y = *(*int32)(unsafe.Add(b, uint32(q)+8))
	h = y
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e+c+1 {
		goto g
	}
	m.G0 = d + 32
	m.StepsLeft = a
	return
c:
	l = 1
	n = 10
	o = base.I32_div_u_s(f, n)
	u = base.I32_rem_u_s(o, n)
	*(*uint8)(unsafe.Add(b, uint32(k+l))) = uint8(u)
	f = o
	c = c + l
	goto b
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = x
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(z)
	r = 1
	h = h + r
	e = e - r
	goto f
}
func Fn6536(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, e, n, h, f, o, d, i, j, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != g+k*24 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	c = c + 24
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e&1 != 0 {
		goto e
	}
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	if h <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = o
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
b:
	m.StepsLeft = b - 1
	Fn5390(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e&-2)+36)) = n
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	goto h
i:
	m.StepsLeft = b
	return
}
func Fn6542(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, n, o, g, p, h, q, i, j, f, r, s, d, k int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if c == 0 {
		goto a
	}
	e = base.I32_rotl(l1, int32(29))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l&4 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = h + (q|e)<<2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == -1 {
		goto b
	}
	f = j + h
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if e == r {
		goto g
	}
h:
	i = f + 12
	goto f
a:
	m.StepsLeft = a
	return
i:
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4558(m, t, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6543(m, l0, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5395(m, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
d:
	goto i
b:
	d = 0
	goto d
e:
	n = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(n) <= uint32(e) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	g = o + e<<4
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if p != 0 {
		d = g
		goto d
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if s == 0 {
		d = f
		goto d
	}
	goto h
c:
	m.StepsLeft = a
	return
}
func Fn6543(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, j, k, b, l, n, o, h, d, i, e, f, p int32
	g = *(*int32)(unsafe.Add(c, uint32(l0)+60))
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(g)+24))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	b = k
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if l != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6542(m, l0, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if o != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if h != 0 {
		b = h
		goto a
	}
c:
	d = b
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(c, uint32(d)+24))
	if i != 0 {
		b = i
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if l1 == e {
		goto f
	}
	if e != 0 {
		d = e
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8686027, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	b = f
	goto a
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	b = 0
	goto a
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, h, j, k, l, n, s, i, o, t, g, f, u, p, q int32
	var v, w, x, y, c, d int32
	e = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l3 < r {
		c = l3
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		c = l3
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		c = l3
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		c = l3
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		c = l3
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(n != s)|base.B2i32(n == -1) != 0 {
		c = l3
		d = e
		goto a
	}
	i = 0
	if h == i {
		g = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		g = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	g = t
b:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = l3 - y
	d = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	c = l3
	d = e
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = u - 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	q = f + 16
	if p == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if w&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4369(m, q)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return
}
func Fn6640(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, k, d, l, c, n, i, o, p, e, f, q, r, s, j int32
	var t, u, v, w, x, y int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	k = *(*int32)(unsafe.Add(b, uint32(g)+20))
	d = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h+k*24 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4563(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4930(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = p
	f = o << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = d + 24
	goto c
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if q == 13 {
		goto g
	}
h:
	j = 16
	e = e + j
	f = f - j
	goto e
g:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn4930(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, q, r, B, s, i, e, j, k, t, u, f, g, C, c int32
	var D, v, h, w, E, F, G, l, n, x, H, I, J, o, p, y int32
	var z int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l3 != 0 {
		goto f
	}
	d = 8762000
g:
	m.StepsLeft = a - 1
	q = Fn4501(m, A, d, l4)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	B = *(*int32)(unsafe.Add(b, uint32(r)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	i = B + s<<4
	e = 0
	j = s
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = i
	t = 0 - j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	f = t + u
	if f == u {
		y = e
		goto j
	}
	g = k - 16
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k-8))))
	if C == 0 {
		k = g
		t = f
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	D = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn4501(m, l1, c, D)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto k
	}
l:
	x = 1
	if l2 == c {
		o = x
		goto b
	}
	if l2 == 0 {
		goto m
	}
	if c == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn10589(m, l2, c)
	b = m.M
	a = m.StepsLeft
	o = base.B2i32(J == 0)
b:
	p = o
c:
	if p == 0 {
		goto o
	}
	y = c
j:
	m.StepsLeft = a
	return y
f:
	d = l3
	goto g
h:
	m.StepsLeft = a
	return 0
o:
	if e != 0 {
		goto p
	}
	z = c
q:
	i = g
	e = z
	j = 0 - f
	goto a
k:
	h = *(*int32)(unsafe.Add(b, uint32(v)))
	w = 1
	if h == d {
		l = w
		goto d
	}
	if h == 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	G = Fn10589(m, h, d)
	b = m.M
	a = m.StepsLeft
	l = base.B2i32(G == 0)
d:
	n = l
e:
	if n == 0 {
		i = g
		j = 0 - f
		goto a
	}
	goto l
r:
	if d == 0 {
		l = w
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = base.B2i32(E == 0)
	goto e
s:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	n = base.B2i32(F == 0)
	goto e
m:
	if c == 0 {
		o = x
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = base.B2i32(H == 0)
	goto c
n:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	p = base.B2i32(I == 0)
	goto c
p:
	z = e
	goto q
}
func Fn6647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, l, f, e, n, g, o, p, q, r, s, t int32
	var u, v, w, x, y, c int32
	d = -1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	i = Fn5291(m, l0, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn5260(m, l0, 2, 8716243)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		c = d
		goto b
	}
	f = l1 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)))
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch n - 3 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
c:
	f = e + 24
	goto d
g:
	m.StepsLeft = a - 1
	q = Fn5260(m, l0, 1, 8707933)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	t = Fn6645(m, l0, s, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn5260(m, l0, 1, 8664704)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		c = d
		goto b
	}
	goto c
f:
	g = *(*int32)(unsafe.Add(b, uint32(e)+40))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6645(m, l0, g, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto c
	}
	c = d
	goto b
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, c, h, i, o, p, e, q, r, d, s, j int32
	f = 0
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l3+l2-1))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	l = *(*int32)(unsafe.Add(b, _consts[140]))
	n = base.I32_rem_u_s(k*(g*g)+l3, l)
	c = n<<4 + 10614624
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == 0 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l3 == i {
		goto c
	}
	if uint32(l3) < uint32(i) {
		e = f
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = p<<4 + 10614608
	goto b
e:
	if e != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	d = Fn6657(m, l0, r, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = a
	return j
a:
	goto e
c:
	m.StepsLeft = a - 1
	o = Fn10583(m, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(o == 0) == 0 {
		goto d
	}
	e = c
	goto a
f:
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a
	return q
g:
	m.StepsLeft = a
	return 0
h:
	if l1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = l1
k:
	j = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = d
	goto k
}
func Fn6883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, k, l, n, o, p, q, r, d, g, s, h, t int32
	var u, v, w, x, y, z, A, B, e int32
	i = m.G0
	c = i - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch f - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto b
	case 3:
		goto i
	case 4:
		goto c
	default:
	}
	if f == 101 {
		goto c
	}
	if f != 138 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z == 0 {
		goto k
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = 3
	e = 1
	goto d
e:
	e = 1
	goto d
b:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = b - 1
	w = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto d
h:
	base.MemoryCopy(m, c, l1, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + r
	if uint32(q) <= uint32(g) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = s - 9
	if base.B2i32(23 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&8388627 == 0) != 0 {
		goto f
	}
	d = d + 1
	goto m
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	n = Fn6915(m, l0, l1, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	goto j
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != v {
		goto b
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + d
	goto n
f:
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto l
}
func Fn6890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, D, c, k, l, n, e, f, o, p, q, E, r, d, s int32
	var t, F, u, v, G, H, w, x, I, J, y, g, K, L, z, h int32
	var A, B, N, O, C, P int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	c = D + j<<2 - 4
	k = j + 1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k - 1
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if base.B2i32(f != o)|base.B2i32(e != 2) == 0 {
		goto b
	}
	if base.B2i32(197 < uint32(f))|base.B2i32(7 < uint32(e)) == 0 {
		goto e
	}
	C = 0
f:
	if base.B2i32(C != 0) == 0 {
		c = c - 4
		k = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(E+q<<2-4)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = d - 142
	if int32(1)<<(uint(s)%32)&61451 != 0 {
		goto h
	}
	t = 0
i:
	if base.B2i32(t|(base.B2i32(d == 44)|base.B2i32(d == 113)) == 0)&base.B2i32(d != 53) != 0 {
		goto a
	}
	if o == d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v != 0 {
		goto m
	}
	w = 0
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != x {
		goto o
	}
	y = x
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	z = g
	h = K
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h - 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+B<<2)))
	if N != y {
		z = A
		h = B
		goto q
	}
r:
	m.StepsLeft = b
	return
a:
	goto l
h:
	t = base.B2i32(uint32(s) <= 15)
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if F == 2 {
		goto a
	}
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(G+v<<2-4)))
	w = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		y = J
		goto p
	}
g:
	m.StepsLeft = b
	return
e:
	O = *(*int32)(unsafe.Add(a, uint32(f<<5+12487520+e<<2)))
	C = O & 2
	goto f
}
func Fn6898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, w, x, y, j, k, l, n, o, z, A, B, C, p, q int32
	var r, d, e, f, D, g, E, F, s, h, t, u, G, v, H, I int32
	var J, K int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c == 0 {
		goto c
	}
	j = c - 1
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = k + j<<2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if o != z {
		goto d
	}
	p = n
	q = o
e:
	r = 2
	d = p
	e = c<<(uint(r)%32) + k - 8
	f = c - r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == D {
		goto g
	}
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if H != 2 {
		d = v
		e = e - 4
		f = f - 1
		goto f
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b
	return J
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	p = C
	q = B
	goto e
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	s = g
	h = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F+u<<2)))
	if G != d {
		s = t
		h = u
		goto h
	}
i:
	m.StepsLeft = b
	return 1
}
func Fn6927(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, o, p, q, r, s, t, u, f, d, g, h, i, j, k int32
	var v int32
	var l, n int64
	e = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 3420
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn2356(m, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn2343(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn2343(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto l
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3538
	v = 256
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = n
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto m
}
func Fn6930(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, o, p, b, g, h, i, q, r, s, t, j, u, v, w int32
	var x, y, k, z, l, n, d int32
	_ = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if f != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	i = h + g
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, b, h, i)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if uint32(r) < uint32(i) {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if j != 0 {
		d = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, u, int32(0), int32(48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, b, w, x)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k|l != 0 {
		d = l
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	d = n
b:
	m.StepsLeft = c
	return d
c:
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, f, n, o, p, d, q, r, g, s, h, t, u, v int32
	var w, x, i, j, y, k, z, A, B, C int32
	e = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn2345(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	g = d
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = Fn2345(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(e)
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b
	return C
b:
	i = f
	goto e
c:
	m.StepsLeft = b - 1
	n = Fn6957(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = n
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn6984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, l, n, o, d, f, p, g, q, r, s, c, t int32
	var u, v, h, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		l = *(*int32)(unsafe.Add(a, uint32(e)+20))
		if l == 0 {
			m.StepsLeft = b
			return 0
		}
		n = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3551
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
		g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
		q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		m.StepsLeft = b
		return q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn2345(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)+48))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	m.StepsLeft = b
	return c
}
func Fn6996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, g, f, l, c, n, o, p, h, q, r, s, i, t, u int32
	var v, w, x, d, y, z, A, B, C, j int32
	_, _ = t, B
	e = 0
	k = m.G0
	g = 16
	f = k - g
	m.G0 = f
	l = m.G0
	c = l - g
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	n = Fn6995(m, l1, 3559, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn2322(m, p+1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	r = Fn6995(m, l1, 3560, c+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(i+v))) = uint8(w)
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = x
b:
	m.G0 = c + 16
	if d != 0 {
		goto d
	}
	j = e
e:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	t = Fn2325(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto b
d:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(f))) = l2
	m.StepsLeft = a - 1
	z = Fn6990(m, y, 10779184, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn2325(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = z
	goto e
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, p, d, q, r, g, s, t, e, c, u, v int32
	var w, x, y, h, z, i, j, A, B, C int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != 10 {
		d = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	m.StepsLeft = b
	return base.B2i32(p != 0)
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+51)))
	if r != 1 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn7018(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto c
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 1 {
		goto d
	}
	i = c - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	m.StepsLeft = b
	return 1
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if v != 28 {
		goto f
	}
	h = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h - 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 3602
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	w = Fn7018(m, l0, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = y
	goto g
}
func Fn7140(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, f, o, p, q, g, r, s, h, t int32
	var u, v, w, i int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn7135(m, e, g, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	v = Fn7141(m, g, h, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	i = 3
	goto f
}
func Fn7166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, f, o, p, q, r, s, e, t, u, g int32
	var h, i, v, w, x, y, z int32
	j = m.G0
	c = j - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 39
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8608274, c+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	e = Fn5469(m, r, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if g != 0 {
		goto g
	}
c:
	i = 10786296
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 8, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	y = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	Fn7132(m, e, x, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u != 16 {
		goto i
	}
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		i = h
		goto h
	}
	goto c
	goto c
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, i, p, j, q, r, f, k, s, c, d, t, l, u int32
	var g, e, v, w, x, y, z, A, B, C, D, E int32
	_ = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if o&255 == 2 {
		goto f
	}
	i = 12720360
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = p
h:
	m.StepsLeft = b - 1
	q = Fn7219(m, l1, l2, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	f = 0
	if l0 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		c = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	c = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t + 1
	if l == 0 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
d:
	m.StepsLeft = b - 1
	e = Fn7208(m, g, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	y = Fn7209(m, w, c, e, 0, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7215(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	j = n
	goto h
f:
	i = 12720408
	goto g
a:
	m.StepsLeft = b
	return
i:
	g = 0
	goto d
j:
	m.StepsLeft = b - 1
	Fn7646(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	C = Fn7213(m, B, e, c, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn7229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, d, k, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, g, h, y, z, A, i int32
	_, _, _, _, _ = n, r, u, w, z
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn5291(m, f, 8664353)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	z = Fn5291(m, g, 8718236)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = 1
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
c:
	e = l0
	goto d
e:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn7224(m, l1, d, 115, d, 8728909, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		i = d
		goto i
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	n = Fn5291(m, f, 8664811)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	r = Fn5291(m, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn5291(m, t, 8664587)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn5292(m, g, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, n, c, o, i, j, g, p, d, e, q, k, l int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	c = n
a:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(18 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&262150 == 0) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	m.StepsLeft = b
	return l
f:
	base.MemoryCopy(m, k, g, d)
	goto g
}
func Fn7292(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, s, F, h, d, t, c, G, e, H, u, v, i, j, w int32
	var x, I, J, y, f, z, g, A, K, B, k, C, D, L, l, n int32
	var o, p, q, N, O int32
	r = 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != r {
		goto e
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 8 {
		goto f
	}
	B = t
g:
	k = 1
	if B == k {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[144]))
	if D == C {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(D)+4))
	l = k
	n = L + 16
	o = 4
	p = d
	q = 0
c:
	m.StepsLeft = a - 1
	Fn672(m, o, l, n, q, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn7291(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		h = 0
		l = h
		n = h
		o = r
		p = 0
		q = h
		goto c
	}
d:
	m.StepsLeft = a
	return
f:
	c = *(*int32)(unsafe.Add(b, _consts[144]))
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(G)+16))
	if e == c {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if H&1 != 0 {
		goto j
	}
	y = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto k
	}
	g = z
b:
	A = g
l:
	if A != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	B = K
	goto g
j:
	u = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if u == 0 {
		goto m
	}
	v = u + 1
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		g = x
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+288))
	J = *(*int32)(unsafe.Add(b, uint32(I+i)))
	if J != c {
		v = j
		i = i + 4
		goto n
	}
	g = x
	goto b
m:
	A = 0
	goto l
i:
	l = k
	n = C
	o = 9
	p = d
	q = 19
	goto c
}
func Fn7329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, o, c, p, h, q, i, r, s, j, k, d, e, t, l int32
	var n int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	c = o
a:
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if q != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn7238(m, c, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&64 != 0 {
		goto e
	}
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
c:
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(n)
	m.StepsLeft = b
	return n
e:
	j = 6
	goto f
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, e, f, q, r, s, t, u, g, v, h int32
	var i, j, w, x, y, k, z, A, B int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 0
	m.StepsLeft = b - 1
	v = Fn10729(m, u, g, g)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn5419(m, t, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7586(m, k, l1, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if h != 0 {
		goto f
	}
g:
	j = 10786296
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 5, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		j = i
		goto h
	}
	goto g
e:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, d, p, g, h, i, q, r, s, e, t, j, k, u int32
	var v, w, f, x, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = o
	d = n * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		m.StepsLeft = b
		return
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == u {
		goto e
	}
	f = k
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 16
a:
	l = 24
	c = c + l
	d = d - l
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == q {
		goto g
	}
	e = i
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 16
	goto d
g:
	m.StepsLeft = b - 1
	Fn4643(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = s
		goto h
	}
i:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4643(m, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = w
	goto f
}
func Fn7482(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, h, s, d, t, i, j, u, v, k, l, n int32
	var o, w, x, e, y, z, p, A, B, C int32
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	u = Fn696(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	k = d
	l = 9
	n = j
g:
	o = 0
	m.StepsLeft = a - 1
	Fn672(m, l, n, o, o, k)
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
c:
	if e < 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(z-16)))
	A = *(*int32)(unsafe.Add(b, uint32(p)+36))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, p, e, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = f
		l = g
		n = f
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	e = i
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn679(m, 1, 8604362, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, g, d, h, q, e, r, f, s, t, u int32
	var v, w, i, x, j, y, z, A, B, C int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8666661
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8478083, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 0
	if g == d {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn2583(m, 10329312, p, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = q
c:
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn7654(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8528602, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	u = Fn5022(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = u
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	i = Fn7626(m, l1, w, f, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10784316
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn6538(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	goto b
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aZ, l, p, b, h, y, n, J, a0, K, L, a1, N, O, P, a2 int32
	var a3, a4, u, Q, q, v, R, S, z, a5, A, T, U, V, a6, a7 int32
	var a8, W, X, a9, ba, Y, Z, aa, ab, ac, ad, ae, af, w, B, r int32
	var C, ag, d, e, i, f, o, g, bb, ah, ai, aj, bc, bd, be, ak int32
	var al, am, an, D, ao, ap, aq, bf, bg, bh, ar, E, as, at, au, bi int32
	var bj, bk, av, aw, ax, F, ay, az, aA, bl, bm, bn, aB, G, aC, aD int32
	var aE, bo, bp, bq, aF, aG, aH, aI, br, bs, bt, k, x, aJ, aK, aL int32
	var aM, aN, aO, bu, bv, bw, bx, aP, aQ, aR, H, by, aS, aT, aU, s int32
	var t, I, aV, bz, j, aW, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aX, bP, aY int32
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	p = l1 + l2
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = l + 12
	y = 0
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	J = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a0 == J {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u != 0 {
		goto t
	}
	W = y
	X = y
u:
	ab = n
	ac = W
	ad = u
	ae = X
	af = 0
v:
	w = ab
	B = af
	r = ac
	C = ad
	ag = ae
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto w
	}
	k = w
	x = C
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(p) <= uint32(k) {
		goto y
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if -64 <= aK {
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = aK&63 | bx<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = 1
	aR = k + aQ
	H = x - aQ
	if H != 0 {
		k = aR
		x = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(by+r<<2))) = aP
	aS = aR
	aT = H
A:
	w = aS
	B = 0
	C = aT
	goto i
j:
	m.G0 = l + 16
	m.StepsLeft = c
	return aY
B:
	aY = -1
	goto j
a:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, bC, l+8, aW+bB<<2)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, bH, bI, bK)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto k
	}
	if bM != 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 0
	if bF == 15 {
		goto C
	}
	aX = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aX
	if j == 15 {
		goto q
	}
	aY = aX
	goto j
f:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bz)
	j = 15
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	goto f
b:
	j = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	j = 15
	goto a
h:
	j = I
	goto a
r:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == K {
		I = J
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a1) < uint32(N+O) {
		goto f
	}
	P = N << 2
	if P != 0 {
		goto D
	}
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + a4
	goto s
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, a2+O<<2, L, P)
	goto E
m:
	ab = Z
	ac = q
	ad = aa
	ae = v
	af = 1
	goto v
F:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z&63 | ba<<6
	Y = 1
	Z = n + Y
	aa = u - Y
	goto m
t:
	if uint32(p) <= uint32(n) {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(v) <= uint32(q) {
		I = 15
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S == R {
		Z = n
		aa = u
		goto m
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(S) <= uint32(z) {
		goto H
	}
I:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == A {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(U+q) {
		aV = n
		goto l
	}
	V = U << 2
	if V != 0 {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + a8
	W = q
	X = v
	goto u
G:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	j = Q
	goto a
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(z) <= uint32(a5) {
		goto F
	}
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, a6+q<<2, T, V)
	goto K
d:
	w = t
	B = 1
	r = e
	C = s
	ag = i
	goto i
n:
	s = aU
	t = d + 1
	goto d
w:
	d = w
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(d) < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		I = 0
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i) <= uint32(e) {
		goto g
	}
	f = d + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g = o & 255
	if 0 <= o {
		goto L
	}
	if uint32(o) <= 4294967263 {
		goto M
	}
	if uint32(o) <= 4294967279 {
		goto N
	}
	if uint32(o) <= 4294967284 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(aH+e) {
		goto g
	}
	aI = aH << 2
	if aI != 0 {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs + bt
	d = f
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bb+e<<2))) = g
	d = f
	goto c
M:
	if !(uint32(o) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 31
		ak = 1
		s = ak
		t = d + ak
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(ai+e) {
		goto g
	}
	aj = ai << 2
	if aj != 0 {
		goto R
	}
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + be
	d = f
	goto c
R:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bc+e<<2, ah, aj)
	goto S
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 15
	if p == f {
		goto T
	}
	if g != 237 {
		goto U
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -96 <= ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar&31 | 832
	s = 1
	t = d + 2
	goto d
T:
	if g == 224 {
		goto W
	}
	if g != 237 {
		goto X
	}
	al = 159
	am = 128
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(am)
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934606
	j = 14
	goto a
W:
	al = 191
	am = 160
	goto Y
U:
	if g != 224 {
		goto Z
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((an - -64)&255) <= 223 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an & 63
	s = 1
	t = d + 2
	goto d
Z:
	aU = 2
	goto n
aa:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(D)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == D {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(ap+e) {
		goto e
	}
	aq = ap << 2
	if aq != 0 {
		goto ab
	}
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg + bh
	d = f
	goto c
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bf+e<<2, ao, aq)
	goto ac
V:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == E {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(at+e) {
		goto e
	}
	au = at << 2
	if au != 0 {
		goto ad
	}
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + bk
	d = f
	goto c
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bi+e<<2, as, au)
	goto ae
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g & 7
	if p == f {
		goto af
	}
	switch g - 240 {
	case 0:
		goto ag
	default:
		aU = 3
		goto n
	case 4:
		goto ah
	}
af:
	switch g - 240 {
	case 0:
		av = 191
		aw = 144
		goto o
	default:
	case 4:
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12884901902
	j = 14
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aw)
	goto aj
ai:
	av = 143
	aw = 128
	goto o
p:
	aF = 2
	s = aF
	t = d + aF
	goto d
ah:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -112 <= aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB&15 | 256
	goto p
ag:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if !(uint32((ax - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax & 63
		goto p
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay == F {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(az+e) {
		goto e
	}
	aA = az << 2
	if aA != 0 {
		goto al
	}
am:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + bn
	d = f
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bl+e<<2, ay, aA)
	goto am
ak:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(G)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == G {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(aD+e) {
		goto e
	}
	aE = aD << 2
	if aE != 0 {
		goto an
	}
ao:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp + bq
	d = f
	goto c
an:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bo+e<<2, aC, aE)
	goto ao
P:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, br+e<<2, aG, aI)
	goto Q
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	aJ = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	j = aJ
	goto a
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == aL {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ag) < uint32(aN+r) {
		aV = k
		goto l
	}
	aO = aN << 2
	if aO != 0 {
		goto ap
	}
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv + bw
	aS = k
	aT = x
	goto A
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bu+r<<2, aM, aO)
	goto aq
k:
	m.StepsLeft = c
	return 0
}
func Fn7588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, d, j, c, k, l, n, o, p, q, r, s, i, t int32
	var g, u, v, w, x, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	d = Fn7576(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 10786296
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto f
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = h
	goto e
f:
	m.StepsLeft = b - 1
	i = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	g = 0
	m.StepsLeft = b - 1
	Fn4504(m, i, g, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4571(m, v, w, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, l, n, o, e, p, q, r, s, t, g, u int32
	var h, v, w, x, d int32
	i = m.G0
	c = i - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto d
	}
	e = l1
e:
	m.StepsLeft = b - 1
	p = Fn7621(m, e, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, h, g, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8422052, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + 8
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6603(m, r, s, 0, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = l3
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn4474(m, 8604362, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn7661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l int32
	var d int64
	_ = j
	e = m.G0
	c = e - 256
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto c
	}
	if l1&256 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
a:
	m.G0 = c + 256
	m.StepsLeft = a
	return 0
c:
	base.MemoryFill(m, c, int32(0), int32(256))
	m.StepsLeft = a - 1
	Fn7656(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l1&64 != 0 {
		goto d
	}
e:
	if l1&16 != 0 {
		goto f
	}
g:
	if l1&32 != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	j = Fn7657(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	i = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+38)) = uint8(i)
	goto e
f:
	d = 72340172838076673
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	goto g
h:
	base.MemoryFill(m, c+127, int32(1), int32(129))
	goto i
}
func Fn7716(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, a, h, c, i, f, j, k, d, l, n, g, o float32
	var p, q, r int32
	b = *(*float32)(unsafe.Add(e, uint32(l0)+4))
	a = *(*float32)(unsafe.Add(e, uint32(l0)+8))
	if base.F32_lt(a, b) != 0 {
		h = b
	} else {
		h = a
	}
	c = *(*float32)(unsafe.Add(e, uint32(l0)))
	if base.F32_lt(a, c) != 0 {
		i = c
	} else {
		i = a
	}
	p = base.F32_gt(b, c)
	if p != 0 {
		f = h
	} else {
		f = i
	}
	if base.F32_gt(a, c) != 0 {
		j = c
	} else {
		j = a
	}
	if base.F32_gt(a, b) != 0 {
		k = b
	} else {
		k = a
	}
	if p != 0 {
		d = j
	} else {
		d = k
	}
	if base.F32_ne(f, d) != 0 {
		q = base.F32_eq(b, d)
		if q != 0 {
			l = float32(5)
		} else {
			l = float32(1)
		}
		r = base.F32_eq(c, d)
		if r != 0 {
			n = float32(3)
		} else {
			n = l
		}
		if r != 0 {
			g = base.F32_sub(b, a)
		} else {
			if q != 0 {
				g = base.F32_sub(a, c)
			} else {
				g = base.F32_sub(c, b)
			}
		}
		o = base.F32_sub(n, base.F32_div(g, base.F32_sub(f, d)))
	} else {
		o = float32(-1)
	}
	*(*float32)(unsafe.Add(e, uint32(l1)+4)) = d
	*(*float32)(unsafe.Add(e, uint32(l1))) = o
	*(*float32)(unsafe.Add(e, uint32(l1)+8)) = base.F32_sub(float32(1), f)
	return l1
}
func Fn7720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, o, c, i, j, k, d, f, p, g, l, e, n int32
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[146])))
	if o != h {
		m.StepsLeft = b
		return l2<<8 + l1<<16 + l3 + l4<<24
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	if i < c {
		goto a
	}
	j = i
b:
	k = l0 + 3088
	d = h
	f = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != j {
		goto d
	}
	if c == 256 {
		n = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	g = c
f:
	l = g << 2
	*(*int32)(unsafe.Add(a, uint32(k+l))) = 0
	e = l0 + l
	*(*int32)(unsafe.Add(a, uint32(e+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(e+2064))) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))) = l4
	n = g
e:
	m.StepsLeft = b
	return n
a:
	j = c
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		g = d
		goto f
	}
	d = d + 1
	f = f + 4
	goto c
}
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, r, i, j, f, k, l, g, s, n, o, h, p, q, b, c int32
	if base.B2i32(l1 != l3)|base.B2i32(l2 != l4) == 0 {
		m.StepsLeft = a - 1
		Fn7725(m, l0, l1, l2, l5)
		d = m.M
		a = m.StepsLeft
	} else {
		if l4 < l2 {
			e = l2
		} else {
			e = l4
		}
		r = *(*int32)(unsafe.Add(d, uint32(l0)+8))
		i = r - 1
		if e < i {
			j = e
		} else {
			j = i
		}
		if l2 < l4 {
			f = l2
		} else {
			f = l4
		}
		k = 0
		if k < f {
			l = f
		} else {
			l = k
		}
		if l3 < l1 {
			g = l1
		} else {
			g = l3
		}
		s = *(*int32)(unsafe.Add(d, uint32(l0)+4))
		n = s - 1
		if g < n {
			o = g
		} else {
			o = n
		}
		if l1 < l3 {
			h = l1
		} else {
			h = l3
		}
		p = 0
		if p < h {
			q = h
		} else {
			q = p
		}
		b = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if j < b {
				break
			}
			c = q
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c <= o {
					m.StepsLeft = a - 1
					Fn7725(m, l0, c, b, l5)
					d = m.M
					a = m.StepsLeft
					c = c + 1
					continue
				}
				break
				break
			}
			b = b + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d, i, b, j, k, l, o, p, q, c, e, h, n, f, r int32
	d = 0
	if l2 != 0 {
		goto e
	}
	i = 1
f:
	b = 0
	if base.B2i32(i == b)|(base.B2i32(l4 == b)|(base.B2i32(l2 < b)|base.B2i32(l3 <= b))) == b {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7785(m, l0, 8605196)
	g = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = l1
	goto f
g:
	if uint32(l2^2147483647) < uint32(l3) {
		f = d
		goto a
	}
	j = l2 + l3
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(l4)*base.I64_extend_i32_u(j))>>32)) != 0 {
		f = d
		goto a
	}
	k = l4 * j
	if l0 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(g, uint32(l0)+756))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, k)
	g = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
h:
	if c == 0 {
		f = d
		goto a
	}
	if l2 == 0 {
		h = d
		goto d
	}
	e = l2 * l4
	if e == 0 {
		h = e
		goto d
	}
	base.MemoryCopy(m, c, l1, e)
	h = e
d:
	n = l3 * l4
	if n != 0 {
		goto i
	}
j:
	f = c
a:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	q = Fn10607(m, k)
	g = m.M
	a = m.StepsLeft
	c = q
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	base.MemoryFill(m, c+h, int32(0), n)
	goto j
}
func Fn7831(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, f, g, j, h, k, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((d-13)&255) < 244 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((e-32)&255) < 225 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if 23 < uint32(f) {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if uint32(g) < 61 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	Fn7787(m, l0, 8514313)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(h)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(k)
	l = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(l)
	m.StepsLeft = c - 1
	Fn7822(m, l0, 1950960965, b+9, 7)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
c:
	m.StepsLeft = c
	return
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var k, l, C, n, o, c, d, g, p, D, h, q, i, r, s, e int32
	var j, t, f, E, u, v, w, x, y, z, A, B int32
	_ = E
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = l + C
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	if 2 <= uint32(k) {
		o = 1
		c = l
		d = l1 + o
		g = l2 + o
		p = n
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			q = p & 255
			i = q - c
			r = 31
			s = i >> (uint(r) % 32)
			e = i ^ s - s
			j = h - c
			t = j >> (uint(r) % 32)
			f = j ^ t - t
			E = base.B2i32(uint32(e) < uint32(f))
			if uint32(e) < uint32(f) {
				u = h
			} else {
				u = q
			}
			v = j + i
			w = v >> 31
			if uint32(e) < uint32(f) {
				x = e
			} else {
				x = f
			}
			if uint32(v^w-w) < uint32(x) {
				y = c
			} else {
				y = u
			}
			z = D + y
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
			A = 1
			B = d + A
			if uint32(B) < uint32(l1+k) {
				c = h
				d = B
				g = g + A
				p = z
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, g, h, u, i, j, v, k, w, x, e, y, z, l, d int32
	var n, o, p, q, r, f, A, B, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	e = 0
	m.StepsLeft = b - 1
	y = Fn7840(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	s = e
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
c:
	g = 8
	h = c + g
	m.StepsLeft = b - 1
	Fn7833(m, l0, h, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if v&32 != 0 {
		goto g
	}
	k = base.B2i32(i&2048 == 0)
h:
	if k == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	x = Fn2088(m, w, h, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
i:
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	k = base.B2i32(i&j != j)
	goto h
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(l&d, n) | base.I32_rotr(l, o)&d
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = base.I32_rotr(q&d, n) | base.I32_rotr(q, o)&d
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto j
	}
k:
	s = 3
	goto f
j:
	if p|r < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B | 262144
b:
	goto k
l:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8420385)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, h, i, q, j, r, s, d, t, u, v, k, w int32
	var x, y, z, l, f, A, n, B, e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	t = Fn7840(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	k = v << 24
	if k < 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	l = x | y<<16 | z<<8 | k
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto f
	}
g:
	n = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if B != 0 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = l
	e = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	g = c + 12
	m.StepsLeft = b - 1
	Fn7833(m, l0, g, 4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	s = Fn2088(m, r, g, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
j:
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8575918)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A | 1
	goto g
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, f, i, j, k int32
	m.StepsLeft = b - 1
	d = Fn4990(m, 36)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4089
	*(*int32)(unsafe.Add(a, uint32(d))) = 4090
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4091
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4092
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4093
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4094
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4095
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn4990(m, 24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	if l1 != 0 {
		goto g
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	m.StepsLeft = b - 1
	f = Fn4990(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	goto b
}
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, g, h, i, b, c, d, j, e, k float64
	l = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(base.F64_mul(d, j), base.F64_mul(e, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_mul(b, j), base.F64_mul(c, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_mul(h, d), base.F64_mul(i, e))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_mul(h, b), base.F64_mul(i, c))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(n, base.F64_add(base.F64_mul(d, f), base.F64_mul(e, g)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(l, base.F64_add(base.F64_mul(b, f), base.F64_mul(c, g)))
	return 1
}
func Fn7994(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, g, l, n, o, p, q, r, d, s, h, i, e, f int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	m.StepsLeft = a - 1
	c = Fn7758(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[146])))
	if k != 0 {
		goto e
	}
	g = 65535
f:
	m.StepsLeft = a - 1
	Fn7766(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7766(m, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7766(m, p, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7993(m, l0, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d < s {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	g = 65534
	goto f
h:
	h = 0
	i = d << 2
	e = h
	f = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(e < t) {
		d = d + 1
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[146])))
	if u != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(z+i)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+e))))
	m.StepsLeft = a - 1
	Fn7765(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	e = e + 1
	f = f + 4
	goto i
j:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[148])))
	w = *(*int32)(unsafe.Add(b, uint32(v+i)))
	x = *(*int32)(unsafe.Add(b, uint32(w+f)))
	m.StepsLeft = a - 1
	Fn7767(m, x, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e, j, k, l, h, n, i int32
	a = l2
	if uint32(a) <= 128 {
		goto a
	}
	i = 0
b:
	m.StepsLeft = c
	return i
a:
	if l1|base.B2i32(2 < uint32(a)) == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+1))) = uint8(a)
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(l)
	h = l0 + 2
	if a != 0 {
		goto e
	}
f:
	if a&1 == 0 {
		goto g
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(h+a))) = uint8(n)
	m.StepsLeft = c
	return a + 3
h:
	i = a << 1
	goto b
c:
	d = l0
	f = a
	g = l3
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 0 {
		goto h
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(j)
	d = d + 2
	f = f - e
	g = g + e
	goto i
d:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(k)
	m.StepsLeft = c
	return 2
e:
	base.MemoryCopy(m, h, l3, a)
	goto f
g:
	m.StepsLeft = c
	return a + 2
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, c, i, d, g, f, l, n, o, p, q, r, s, t, j int32
	var u, v, w, e int32
	h = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if h < l2 {
		goto d
	}
	i = h
e:
	d = l0 + 3088
	g = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	f = 1
	m.StepsLeft = a - 1
	l = Fn7769(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn7769(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn7769(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = f
		goto a
	}
	if l3 != 0 {
		goto h
	}
c:
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d-3072))) = u
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(d-2048))) = v
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(d-1024))) = w
	d = d + 4
	g = g - j
	goto f
d:
	i = l2
	goto e
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	goto i
g:
	e = 0
	goto a
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	s = Fn7769(m, c, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = f
		goto a
	}
	goto c
	goto c
}
func Fn8052(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, F, u, G, v, d, c, H, i, e, I, w, x, j, k int32
	var y, z, J, K, A, f, B, g, C, L, l, N, O, D, P, n int32
	var E, Q, o, p, q, r, s, R int32
	h = 0
	t = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[149]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto e
	}
	n = c
f:
	E = 1
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = E
	p = 3
	q = d
	r = Q + 16
	s = 0
b:
	m.StepsLeft = a - 1
	Fn672(m, p, o, r, s, q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	m.StepsLeft = a
	return
d:
	u = 1
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto i
	}
	A = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	l = L
c:
	N = *(*int32)(unsafe.Add(b, uint32(l-40)))
	O = *(*int32)(unsafe.Add(b, uint32(N)+uint32(_consts[146])))
	if O != 0 {
		goto m
	}
	D = 2
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = D
	m.StepsLeft = a
	return
l:
	P = *(*int32)(unsafe.Add(b, _consts[149]))
	n = P
	goto f
i:
	w = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if w == 0 {
		goto o
	}
	x = w + 1
	j = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(e)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+j)))
	if K != c {
		x = k
		j = j + 4
		goto p
	}
	g = z
	goto a
o:
	C = 0
	goto k
m:
	D = 3
	goto n
g:
	o = E
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8054(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, F, u, G, v, d, c, H, i, e, I, w, x, j, k int32
	var y, z, J, K, A, f, B, g, C, L, l, N, O, P, D, Q int32
	var n, E, R, o, p, q, r, s, S int32
	h = 0
	t = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != t {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[149]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	n = c
g:
	E = 1
	if n == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = E
	p = 3
	q = d
	r = R + 16
	s = 0
b:
	m.StepsLeft = a - 1
	Fn672(m, p, o, r, s, q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	m.StepsLeft = a
	return
e:
	u = 1
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
c:
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		l = i
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if e == c {
		l = i
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto i
	}
	A = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	l = L
d:
	N = *(*int32)(unsafe.Add(b, uint32(l-40)))
	m.StepsLeft = a - 1
	O = Fn7757(m, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		goto m
	}
	D = 2
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = D
	m.StepsLeft = a
	return
l:
	Q = *(*int32)(unsafe.Add(b, _consts[149]))
	n = Q
	goto g
i:
	w = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if w == 0 {
		goto o
	}
	x = w + 1
	j = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(e)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+j)))
	if K != c {
		x = k
		j = j + 4
		goto p
	}
	g = z
	goto a
o:
	C = 0
	goto k
m:
	D = 3
	goto n
h:
	o = E
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var bi, bX, bY, b8, bj, aF, bZ, b9, b, aG, W, p, b0, X, ca, bk int32
	var bl, bm, bn, bo, i, Y, aH, Z, k, aa, aI, ab, ac, bp, bq, br int32
	var bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak, bx, by, bz int32
	var al, q, r, d, s, aJ, t, l, u, aK, v, w, x, y, z, A int32
	var B, C, D, E, am, bA, bB, b1, e, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, bC, b2, an, cb, c, aZ, ao, F, b3 int32
	var ap, cc, bD, bE, bF, bG, bH, j, aq, a0, ar, n, as, a1, at, au int32
	var bI, bJ, bK, bL, av, aw, ax, ay, bM, bN, bO, bP, az, aA, aB, aC int32
	var bQ, bR, bS, aD, G, H, f, I, a2, J, o, K, a3, L, N, O int32
	var P, Q, R, S, T, U, V, aE, bT, bU, b4, g, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bV, b5, bW, b6, b7 int32
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = 3
	bY = bi + l2<<(uint(bX)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + base.B2i32(uint32(bY) < uint32(bi)) + int32(uint32(l2)>>29)
	bj = int32(uint32(bi)>>(uint(bX)%32)) & 63
	aF = 64 - bj
	if uint32(l2) < uint32(aF) {
		bW = 0
		b6 = bj
	} else {
		bZ = l0 + 24
		if aF != 0 {
			base.MemoryCopy(m, bj+bZ, l1, aF)
		} else {
		}
		b9 = m.G0
		b = b9 + -64
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		X = 0
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if X != 64 {
				ca = *(*int32)(unsafe.Add(a, uint32(bZ+X)))
				*(*int32)(unsafe.Add(a, uint32(X+b))) = ca
				X = X + 4
				continue
			}
			break
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bn = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 3
		Y = base.I32_rotl(bn+((W^aG)&p^aG+b0), i)
		aH = 7
		Z = base.I32_rotl(aG+bl+(Y&(p^W)^W), aH)
		k = 11
		aa = base.I32_rotl(W+bm+(Z&(Y^p)^p), k)
		aI = 19
		ab = base.I32_rotl(p+bk+(aa&(Y^Z)^Y), aI)
		ac = base.I32_rotl(bo+Y+(ab&(Z^aa)^Z), i)
		bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
		br = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
		ae = base.I32_rotl(aa+br+(ad&(ab^ac)^ab), k)
		af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
		ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), i)
		bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ah = base.I32_rotl(ad+bw+(ag&(ae^af)^ae), aH)
		ai = base.I32_rotl(ae+bv+(ah&(af^ag)^af), k)
		aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
		ak = base.I32_rotl(ag+bt+(aj&(ah^ai)^ah), i)
		bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
		by = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
		al = base.I32_rotl(ah+bz+(ak&(ai^aj)^ai), aH)
		q = base.I32_rotl(ai+by+(al&(aj^ak)^aj), k)
		r = base.I32_rotl(aj+bx+(q&(ak^al)^ak), aI)
		d = 1518500249
		s = base.I32_rotl(bn+ak+(r&(q|al)|q&al)+d, i)
		aJ = 5
		t = base.I32_rotl(al+bo+(s&(q|r)|q&r)+d, aJ)
		l = 9
		u = base.I32_rotl(q+bp+(t&(s|r)|s&r)+d, l)
		aK = 13
		v = base.I32_rotl(r+bt+(u&(t|s)|t&s)+d, aK)
		w = base.I32_rotl(bl+s+(v&(t|u)|t&u)+d, i)
		x = base.I32_rotl(t+bs+(w&(v|u)|v&u)+d, aJ)
		y = base.I32_rotl(u+bw+(x&(v|w)|v&w)+d, l)
		z = base.I32_rotl(v+bz+(y&(x|w)|x&w)+d, aK)
		A = base.I32_rotl(bm+w+(z&(x|y)|x&y)+d, i)
		B = base.I32_rotl(x+br+(A&(z|y)|z&y)+d, aJ)
		C = base.I32_rotl(y+bv+(B&(z|A)|z&A)+d, l)
		D = base.I32_rotl(z+by+(C&(B|A)|B&A)+d, aK)
		E = base.I32_rotl(bk+A+(D&(B|C)|B&C)+d, i)
		am = base.I32_rotl(B+bq+(E&(D|C)|D&C)+d, aJ)
		bA = base.I32_rotl(C+bu+(am&(D|E)|D&E)+d, l)
		bB = base.I32_rotl(D+bx+(bA&(am|E)|am&E)+d, aK)
		b1 = bB ^ bA
		e = 1859775393
		aL = base.I32_rotl(bn+E+(b1^am)+e, i)
		aM = base.I32_rotl(am+bp+(aL^b1)+e, l)
		aN = base.I32_rotl(bA+bo+(aM^(aL^bB))+e, k)
		aO = 15
		aP = base.I32_rotl(bB+bt+(aM^aL^aN)+e, aO)
		aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, i)
		aR = base.I32_rotl(aM+bv+(aN^aP^aQ)+e, l)
		aS = base.I32_rotl(aN+br+(aR^(aP^aQ))+e, k)
		aT = base.I32_rotl(aP+by+(aR^aQ^aS)+e, aO)
		aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, i)
		aV = base.I32_rotl(aR+bw+(aS^aT^aU)+e, l)
		aW = base.I32_rotl(aS+bs+(aV^(aT^aU))+e, k)
		aX = base.I32_rotl(aT+bz+(aV^aU^aW)+e, aO)
		aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = b0 + aY
		bC = base.I32_rotl(aV+bu+(aW^aX^aY)+e, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + aG
		b2 = base.I32_rotl(aW+bq+(aX^aY^bC)+e, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + b2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(aX+bx+(bC^aY^b2)+e, aO) + p
		an = aF
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if uint32(l2) <= uint32(an+63) {
				break
			}
			cb = m.G0
			c = cb + -64
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
			ap = 0
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				if ap != 64 {
					cc = *(*int32)(unsafe.Add(a, uint32(l1+an+ap)))
					*(*int32)(unsafe.Add(a, uint32(ap+c))) = cc
					ap = ap + 4
					continue
				}
				break
				break
			}
			bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
			bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
			bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
			bG = *(*int32)(unsafe.Add(a, uint32(c)))
			bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
			j = 3
			aq = base.I32_rotl(bG+((ao^aZ)&F^aZ+b3), j)
			a0 = 7
			ar = base.I32_rotl(aZ+bE+(aq&(F^ao)^ao), a0)
			n = 11
			as = base.I32_rotl(ao+bF+(ar&(aq^F)^F), n)
			a1 = 19
			at = base.I32_rotl(F+bD+(as&(aq^ar)^aq), a1)
			au = base.I32_rotl(bH+aq+(at&(ar^as)^ar), j)
			bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
			bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
			bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
			bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
			av = base.I32_rotl(ar+bL+(au&(at^as)^as), a0)
			aw = base.I32_rotl(as+bK+(av&(at^au)^at), n)
			ax = base.I32_rotl(at+bJ+(aw&(av^au)^au), a1)
			ay = base.I32_rotl(au+bI+(ax&(aw^av)^av), j)
			bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
			bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
			bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
			bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
			az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), a0)
			aA = base.I32_rotl(aw+bO+(az&(ax^ay)^ax), n)
			aB = base.I32_rotl(ax+bN+(aA&(az^ay)^ay), a1)
			aC = base.I32_rotl(ay+bM+(aB&(az^aA)^az), j)
			bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
			bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
			bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
			aD = base.I32_rotl(az+bS+(aC&(aA^aB)^aA), a0)
			G = base.I32_rotl(aA+bR+(aD&(aB^aC)^aB), n)
			H = base.I32_rotl(aB+bQ+(G&(aC^aD)^aC), a1)
			f = 1518500249
			I = base.I32_rotl(bG+aC+(H&(G|aD)|G&aD)+f, j)
			a2 = 5
			J = base.I32_rotl(aD+bH+(I&(G|H)|G&H)+f, a2)
			o = 9
			K = base.I32_rotl(G+bI+(J&(I|H)|I&H)+f, o)
			a3 = 13
			L = base.I32_rotl(H+bM+(K&(J|I)|J&I)+f, a3)
			N = base.I32_rotl(bE+I+(L&(J|K)|J&K)+f, j)
			O = base.I32_rotl(J+bL+(N&(L|K)|L&K)+f, a2)
			P = base.I32_rotl(K+bP+(O&(L|N)|L&N)+f, o)
			Q = base.I32_rotl(L+bS+(P&(O|N)|O&N)+f, a3)
			R = base.I32_rotl(bF+N+(Q&(O|P)|O&P)+f, j)
			S = base.I32_rotl(O+bK+(R&(Q|P)|Q&P)+f, a2)
			T = base.I32_rotl(P+bO+(S&(Q|R)|Q&R)+f, o)
			U = base.I32_rotl(Q+bR+(T&(S|R)|S&R)+f, a3)
			V = base.I32_rotl(bD+R+(U&(S|T)|S&T)+f, j)
			aE = base.I32_rotl(S+bJ+(V&(U|T)|U&T)+f, a2)
			bT = base.I32_rotl(T+bN+(aE&(U|V)|U&V)+f, o)
			bU = base.I32_rotl(U+bQ+(bT&(aE|V)|aE&V)+f, a3)
			b4 = bU ^ bT
			g = 1859775393
			a4 = base.I32_rotl(bG+V+(b4^aE)+g, j)
			a5 = base.I32_rotl(aE+bI+(a4^b4)+g, o)
			a6 = base.I32_rotl(bT+bH+(a5^(a4^bU))+g, n)
			a7 = 15
			a8 = base.I32_rotl(bU+bM+(a5^a4^a6)+g, a7)
			a9 = base.I32_rotl(bF+a4+(a6^a5^a8)+g, j)
			ba = base.I32_rotl(a5+bO+(a6^a8^a9)+g, o)
			bb = base.I32_rotl(a6+bK+(ba^(a8^a9))+g, n)
			bc = base.I32_rotl(a8+bR+(ba^a9^bb)+g, a7)
			bd = base.I32_rotl(bE+a9+(bb^ba^bc)+g, j)
			be = base.I32_rotl(ba+bP+(bb^bc^bd)+g, o)
			bf = base.I32_rotl(bb+bL+(be^(bc^bd))+g, n)
			bg = base.I32_rotl(bc+bS+(be^bd^bf)+g, a7)
			bh = base.I32_rotl(bD+bd+(bf^be^bg)+g, j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + bh
			bV = base.I32_rotl(be+bN+(bf^bg^bh)+g, o)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV + aZ
			b5 = base.I32_rotl(bf+bJ+(bg^bh^bV)+g, n)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao + b5
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bg+bQ+(bV^bh^b5)+g, a7) + F
			an = an - -64
			continue
			break
		}
		bW = an
		b6 = 0
	}
	b7 = l2 - bW
	if b7 != 0 {
		base.MemoryCopy(m, l0+b6+24, l1+bW, b7)
	} else {
	}
	m.StepsLeft = h
	return
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8185(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8185(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, g, j, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(h) < uint64(e) {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	} else {
	}
	d = 128 - f
	if uint32(l2) < uint32(d) {
		g = 0
		j = f
	} else {
		i = l0 + 80
		if d != 0 {
			base.MemoryCopy(m, f+i, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8191(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+127) {
				break
			}
			m.StepsLeft = a - 1
			Fn8191(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c + 128
			continue
			break
		}
		g = c
		j = 0
	}
	k = l2 - g
	if k != 0 {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 24
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8217(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8217(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+24, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8221(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8221(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8225(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8225(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 48
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8229(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8229(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+48, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, o, g, h, d, i, p int32
	var j, k, l, n int64
	if l1 != 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn4501(m, l1, 8595691, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 10 {
		goto c
	}
	g = c
	h = e
d:
	if h == 4 {
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	Fn10345(m, i, 8192, 8680515, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = o
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn8293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, l, h, i, j, n, d, k int32
	e = 0
	base.MemoryFill(m, l0, e, int32(48))
	if l1 == e {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4501(m, l1, 8595691, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto b
	}
	h = c
	i = f
c:
	if i == 4 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn10345(m, j, 8192, 8680515, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	k = 1640531535
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 606290984
	k = d + 1640531535
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = l
	goto c
e:
	m.StepsLeft = b
	return
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, u, d, f, k, l, n, N, v, w, o, x, y, g, e int32
	var z, A, p, B, C, h, D, E, O, q, F, P, r, s, i, j int32
	var G, H, t int32
	var Q, I, J, R, S, T, K int64
	L = m.G0
	c = L + -64
	m.G0 = c
	u = 64
	base.MemoryCopy(m, l0, l1, u)
	d = *(*int32)(unsafe.Add(b, uint32(l1)+512))
	if uint32(u) <= uint32(d) {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+520))
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		k = *(*int32)(unsafe.Add(b, uint32(l1)+536))
		l = l1 + 256
		n = int32(uint32(d-1) >> 6)
		N = *(*int32)(unsafe.Add(b, uint32(l1)+540))
		v = l2 + f<<3
		w = k - f
		if uint32(n) < uint32(w) {
			C = l
			h = n
			D = v
			E = f
		} else {
			o = l
			x = n
			y = v
			g = w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn8321(m, l0, o, y, g)
				b = m.M
				a = m.StepsLeft
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if e != 64 {
						z = l0 + e
						Q = *(*int64)(unsafe.Add(b, uint32(l2+N+e)))
						I = *(*int64)(unsafe.Add(b, uint32(z)))
						*(*int64)(unsafe.Add(b, uint32(z))) = (Q ^ int64(uint64(I)>>47) ^ I) * 2654435761
						e = e + 8
						continue
					}
					break
					break
				}
				A = o + g<<6
				p = x - g
				if uint32(k) <= uint32(p) {
					o = A
					x = p
					y = l2
					g = k
					continue
				}
				break
				break
			}
			B = 0
			*(*int32)(unsafe.Add(b, uint32(c))) = B
			C = A
			h = p
			D = l2
			E = B
		}
		if h != 0 {
			m.StepsLeft = a - 1
			Fn8321(m, l0, C, D, h)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c))) = h + E
		} else {
		}
		O = *(*int32)(unsafe.Add(b, uint32(l1)+512))
		F = l + O + -64
	} else {
		q = 64 - d
		if q != 0 {
			base.MemoryCopy(m, c, l1+d+448, q)
		} else {
		}
		if d != 0 {
			base.MemoryCopy(m, q+c, l1+256, d)
		} else {
		}
		F = c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+540))
	r = F
	s = l2 + P - 7
	i = l0
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if j != 8 {
			G = 1
			H = l0 + (j^G)<<3
			J = *(*int64)(unsafe.Add(b, uint32(r)))
			R = *(*int64)(unsafe.Add(b, uint32(H)))
			*(*int64)(unsafe.Add(b, uint32(H))) = J + R
			S = *(*int64)(unsafe.Add(b, uint32(i)))
			T = *(*int64)(unsafe.Add(b, uint32(s)))
			K = J ^ T
			*(*int64)(unsafe.Add(b, uint32(i))) = S + K&4294967295*int64(uint64(K)>>32)
			t = 8
			r = r + t
			s = s + t
			i = i + t
			j = j + G
			continue
		}
		break
		break
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
}
func Fn8314(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != b)
	c = l3 + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(c) >> 3)
	return
}
func Fn8327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, o, p, c, q, r, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 127
	d = 128 - f
	if uint32(l2) < uint32(d) {
		goto c
	}
	j = l0 + 40
	if d != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c+127) {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1+c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = c + 128
	goto f
b:
	l = l2 - g
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
c:
	g = 0
	k = f
	goto b
d:
	base.MemoryCopy(m, f+j, l1, d)
	goto e
a:
	m.StepsLeft = a
	return
g:
	g = c
	k = 0
	goto b
h:
	base.MemoryCopy(m, l0+k+40, l1+g, l)
	goto i
}
func Fn8391(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, e, i, j, w, k, x, l, y, d, f, n int32
	var g, z, h, A, B, o, C, p, q, r, D int32
	_, _ = u, A
	s = m.G0
	c = s - 1088
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	u = Fn310(m, l1, t, 46, 101, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	if l2&1024 == 0 {
		d = e
		goto b
	}
	i = 46
	m.StepsLeft = b - 1
	j = Fn10588(m, c, i)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == i {
		goto c
	}
	k = 0
d:
	if k|base.B2i32(1074 < uint32(e)) != 0 {
		d = e
		goto b
	}
	x = 12334
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(x)
	l = e + 2
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(y)
	d = l
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = b - 1
	A = Fn5011(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = C
g:
	if d != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	m.G0 = c + 1088
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = j
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto g
	}
	h = g
	goto f
h:
	base.MemoryCopy(m, q+r+16, c, d)
	goto i
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, r, i, s, j, t, u, c, v, d, k, e, w, f int32
	var x, y, l, z, n, o, p, A int32
	_, _ = t, x
	if l1&128 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b - 1
	t = Fn5011(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	c = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = k + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(w) {
		n = d
		o = e
		p = k
		goto h
	}
	f = e
i:
	m.StepsLeft = b - 1
	x = Fn5011(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l
	o = f
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(n+p)+16)) = 538976288
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	c = c + 1
	goto f
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = r + g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(s) {
		goto e
	}
	j = i
	goto d
b:
	m.StepsLeft = b
	return
g:
	f = 4
	goto i
}
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, K, s, t, u, v, w, L, N, x, y, O, z, A, f, e int32
	var d, P, Q, R, S, j, B, C, T, h, k, l, U, D, E, V int32
	var F, G, g, c, n, W, o, p, H, I, X, i, q, r, Y int32
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(K) < 4 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = 16711935
	w = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
	if w == -131072 {
		goto f
	}
	if w != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L - 4
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	x = l2 + l3<<2
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = O & -4
	A = y + z
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = y + f
	d = l2 + f
	if base.B2i32(uint32(A) <= uint32(e))|base.B2i32(uint32(x) <= uint32(d)) == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != z {
		h = e
		k = d
		l = j
		goto c
	}
	B = 0
	if base.B2i32(j&3 == B)|base.B2i32(uint32(x) <= uint32(d)) == B {
		goto i
	}
	h = A
	k = d
	l = j
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U - h + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return (k - l2) >> 2
a:
	D = l2 + l3<<2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = V & -4
	G = E + F
	g = E
	c = l2
	n = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(D) <= uint32(c))|base.B2i32(uint32(G) <= uint32(g)) == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		i = g
		q = c
		r = p
		goto d
	}
	H = 0
	if base.B2i32(p&3 == H)|base.B2i32(uint32(D) <= uint32(c)) == H {
		goto l
	}
	i = G
	q = c
	r = p
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - i + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return (q - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N - 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(d))) = P | (Q<<16 | R<<24 | S<<8)
	f = f + 4
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = C + T
	k = d + 4
	l = C
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	o = 4
	g = g + o
	c = c + o
	n = n - o
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = I + X
	q = c + 4
	r = I
	goto d
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, r, n, o, c, b, f, s, g, h, p, q, t, e, i int32
	var j, u int32
	k = l2 + l3<<2
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = r & -4
	o = l + n
	c = l
	b = l2
	f = n
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(uint32(k) <= uint32(b))|base.B2i32(uint32(o) <= uint32(c)) == 0 {
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			g = 4
			c = c + g
			b = b + g
			f = f - g
			continue
		}
		break
		break
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		e = c
		i = b
		j = h
	} else {
		p = 0
		if base.B2i32(h&3 == p)|base.B2i32(uint32(k) <= uint32(b)) == p {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			q = *(*int32)(unsafe.Add(a, uint32(l1)))
			t = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = q + t
			i = b + 4
			j = q
		} else {
			e = o
			i = b
			j = h
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - e + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = d
	return (i - l2) >> 2
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, q, n, f, c, b, g, r, s, o, h, p, t, e, i int32
	var j, u int32
	k = l2 + l3<<2
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = q & -2
	f = l + n
	c = l
	b = l2
	g = n
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(uint32(k) <= uint32(b))|base.B2i32(uint32(f) <= uint32(c)) == 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r | s<<8
			o = 2
			c = c + o
			b = b + 4
			g = g - o
			continue
		}
		break
		break
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		e = c
		i = b
		j = h
	} else {
		p = 0
		if base.B2i32(h&1 == p)|base.B2i32(uint32(k) <= uint32(b)) == p {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			t = *(*int32)(unsafe.Add(a, uint32(l1)))
			e = f + 1
			i = b + 4
			j = t
		} else {
			e = f
			i = b
			j = h
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - e + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = d
	return (i - l2) >> 2
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, l, q, n, f, c, b, g, r, o, h, p, s, e, i, j int32
	var t int32
	k = l2 + l3<<2
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = q & -2
	f = l + n
	c = l
	b = l2
	g = n
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(uint32(k) <= uint32(b))|base.B2i32(uint32(f) <= uint32(c)) == 0 {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			o = 2
			c = c + o
			b = b + 4
			g = g - o
			continue
		}
		break
		break
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		e = c
		i = b
		j = h
	} else {
		p = 0
		if base.B2i32(h&1 == p)|base.B2i32(uint32(k) <= uint32(b)) == p {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			s = *(*int32)(unsafe.Add(a, uint32(l1)))
			e = f + 1
			i = b + 4
			j = s
		} else {
			e = f
			i = b
			j = h
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t - e + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = d
	return (i - l2) >> 2
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, U, r, s, t, u, v, V, W, w, x, X, y, z, g, e int32
	var c, A, Y, Z, B, aa, ab, C, D, E, k, F, G, ac, i, l int32
	var n, ad, H, I, ae, J, K, h, f, d, L, af, ag, N, ah, ai int32
	var O, P, Q, o, R, S, aj, j, p, q, ak int32
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch T - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(U) < 4 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = 16711935
	v = base.I32_rotr(t&u, int32(8)) | base.I32_rotr(t, int32(24))&u
	if v == -131072 {
		goto f
	}
	if v != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V - 4
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	w = l2 + l3<<2
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = X & -4
	z = x + y
	g = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = x + g
	c = l2 + g
	if base.B2i32(uint32(z) <= uint32(e))|base.B2i32(uint32(w) <= uint32(c)) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != y {
		i = e
		l = c
		n = k
		goto c
	}
	F = 0
	if base.B2i32(k&3 == F)|base.B2i32(uint32(w) <= uint32(c)) == F {
		goto i
	}
	i = z
	l = c
	n = k
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad - i + n
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return (l - l2) >> 2
a:
	H = l2 + l3<<2
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = ae & -4
	K = I + J
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + h
	d = l2 + h
	if base.B2i32(uint32(K) <= uint32(f))|base.B2i32(uint32(H) <= uint32(d)) == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != J {
		j = f
		p = d
		q = o
		goto d
	}
	R = 0
	if base.B2i32(o&3 == R)|base.B2i32(uint32(H) <= uint32(d)) == R {
		goto l
	}
	j = K
	p = d
	q = o
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak - j + q
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return (p - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W - 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto a
h:
	A = -1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = Y<<16 | Z<<24
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	C = B | (aa | ab<<8)
	if 4294965248 <= uint32(C-57344) {
		goto m
	}
	D = C
n:
	if 1114112 <= uint32(B) {
		goto o
	}
	E = D
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	g = g + 4
	goto g
m:
	D = A
	goto n
o:
	E = A
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = G + ac
	l = c + 4
	n = G
	goto c
k:
	L = -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	N = af<<24 | ag<<16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	O = N | (ah | ai<<8)
	if 4294965248 <= uint32(O-57344) {
		goto q
	}
	P = O
r:
	if 1114112 <= uint32(N) {
		goto s
	}
	Q = P
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	h = h + 4
	goto j
q:
	P = L
	goto r
s:
	Q = L
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = S + aj
	p = d + 4
	q = S
	goto d
}
func Fn8693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, e, g, h, i, j, k, l, o, p, q, n, r, s int32
	var t, u, v int32
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	f = base.I32_extend8_s(d)
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b
	case 9, 10, 11, 12, 13:
		goto c
	default:
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
	if d == 39 {
		goto d
	}
b:
	e = 0
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g & 255
	i = h - 9
	if int32(1)<<(uint(i)%32)&8388639 != 0 {
		goto h
	}
	j = 0
i:
	k = 0
	if j|base.B2i32(h == k) == k {
		goto j
	}
	m.StepsLeft = a - 1
	p = Fn8706(m, l0, b, e, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
c:
	b = b + 1
	goto e
f:
	m.StepsLeft = a - 1
	u = Fn4987(m, 8762000)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
d:
	n = b + 1
	m.StepsLeft = a - 1
	r = Fn10596(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn8706(m, l0, n, r, f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
h:
	j = base.B2i32(uint32(i) <= 23)
	goto i
j:
	l = 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b+e+l))))
	e = e + l
	g = o
	goto g
a:
	m.StepsLeft = a
	return 0
}
func Fn8697(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, q, c, e, r, n, s, t, f, o, u, g, d, v, h, i int32
	var w, j, k, p, x int32
	l = 0
	q = *(*int32)(unsafe.Add(b, _consts[151]))
	if q == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[152]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4981(m, c, 4, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = c << 2
	if n == 0 {
		j = c
		k = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[151]))
	base.MemoryCopy(m, e, s, n)
	j = c
	k = e
c:
	p = *(*int32)(unsafe.Add(b, _consts[153]))
	if p != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(b, _consts[154])) = j
	*(*int32)(unsafe.Add(b, _consts[153])) = k
	m.StepsLeft = a
	return
b:
	t = *(*int32)(unsafe.Add(b, _consts[155]))
	f = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	o = Fn4981(m, f, 4, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		j = f
		k = o
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d+t)))
	h = 12617728
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(o+d))) = i
	g = g - 1
	d = d + 4
	goto f
a:
	m.StepsLeft = a
	return
h:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	if w != v {
		h = h + 4
		goto g
	}
	goto i
e:
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, v, c, d, f, o, h, p, q, w, x, r, s, t, i int32
	var u, g, e, j, y, k, z int32
	l = l3 & 255
	m.StepsLeft = a - 1
	n = Fn4978(m, l2+2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	c = n
	d = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		goto b
	}
	f = l1 + d
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == l {
		goto b
	}
	if o != 92 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	p = 0
	if base.B2i32(h != 92)&base.B2i32(base.B2i32(h == l)&base.B2i32(l3 != p) == p) != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(h)
	c = c + 1
	d = d + 2
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(z)
	m.StepsLeft = a
	return n
b:
	goto g
c:
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 0 {
		goto h
	}
	r = 2
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s&r != 0 {
		i = r
		goto e
	}
	t = 4
	if s&t != 0 {
		i = t
		goto e
	}
d:
	i = 1
e:
	u = i
i:
	g = c
	e = d
	j = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(j == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		c = g
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(y)
	k = 1
	g = g + k
	e = e + k
	j = j - k
	goto j
h:
	if f == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q+w))))
	u = x
	goto i
}
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, h, q, r, s, t, i, j, d, e, u, k, l, f int32
	var n, v, w, x, y, g int32
	o = m.G0
	c = o - 528
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	h = p & 7
	if h != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 4 < uint32(s-21) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if t&2 == 0 {
		goto a
	}
	i = l0 + 16
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = i
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(i+j) {
		goto e
	}
	g = e
b:
	m.G0 = c + 528
	m.StepsLeft = a
	return g
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = base.I32_div_u_s(q, h)
	g = r
	goto b
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 16
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	f = l
	n = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		g = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+8, c+16, 128, c+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w + f
	n = y
	goto f
e:
	u = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	d = d + 1
	e = e - base.B2i32(u < -64)
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn8835(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, e, l, n, f, g, o, p, h, i, q, r int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn709(m, e, 8646779, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto c
	}
	h = g
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn8836(m, l0+16, f-56, q, i, base.B2i32(h == 1))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = p
	goto d
}
func Fn8868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, c, B, C, D, r, s, E, F, t, G, j, d, k, H int32
	var u, f, l, I, J, g, n, K, L, h, v, e, w, x, N, y int32
	var o, O, P, z, Q, A, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = i - 56
	m.StepsLeft = b - 1
	c = Fn8817(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto f
	}
	r = i - 36
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto g
	}
	t = s
h:
	G = *(*int32)(unsafe.Add(a, _consts[158]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(G+t*12+4)))
	if uint32(d) < uint32(j) {
		goto i
	}
	k = d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = H & 4
	if u != 0 {
		goto k
	}
	g = d
	n = d*24 + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L != 0 {
		h = g
		goto d
	}
	g = g + 1
	n = n + 24
	goto l
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn8831(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	t = F
	goto h
c:
	if e == 0 {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 12 {
		goto n
	}
	y = e
	o = w
o:
	if o == 10 {
		goto p
	}
	z = o
q:
	switch z - 7 {
	case 0:
		p = 3
		goto e
	case 1:
		goto r
	default:
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b
	return
i:
	k = j
	goto j
b:
	e = 0
	goto c
d:
	if uint32(j) <= uint32(h) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto s
	}
	e = v + h*24
	goto c
k:
	f = d
	l = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J != 0 {
		h = f
		goto d
	}
	f = f + 1
	l = l + 16
	goto t
s:
	e = v + h<<4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	y = x
	o = N
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	z = P
	goto q
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if Q&4 != 0 {
		goto u
	}
	A = 3
v:
	p = A
	goto e
u:
	A = 2
	goto v
}
func Fn8901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, s, t, c, u, j, k, l, v int32
	var e, n, w, d, x int32
	var y int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = *(*int32)(unsafe.Add(a, uint32(g+r*40)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8591515, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto b
	}
	if j&255 == 10 {
		goto g
	}
	e = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if v == 0 {
		d = l
		goto b
	}
	e = l
	goto h
}
func Fn8930(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, l, n, o, c, f, p, g, q, r, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto e
	}
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o&-2 != 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0+88)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4647(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4647(m, l0+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn8976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, c, k, f, l, n, o, p, q, r, s, e, t int32
	var g, u int32
	_ = r
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if k == -1 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-39))))
	if n&1 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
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
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8591515, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	r = Fn527(m, q, 0, 8688618, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, g, q, r, s, h, t, e, i, j, k, u, f int32
	var l, v, d, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if p == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn8929(m, c-120, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = c - 80
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591515, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	e = c - 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		d = e
		goto b
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = f
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	f = k
	goto g
}
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto d
	}
	if c != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != 0 {
		goto e
	}
	f = 0
f:
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if e != 0 {
		goto g
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 2 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A == 0 {
		goto c
	}
	goto a
g:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto a
	}
	goto c
e:
	f = -1
	goto f
}
func Fn9008(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, l, n, o, p, q int32
	var e int64
	f = m.G0
	a = f - 112
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[160]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	i = Fn709(m, g, 8718583, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	n = Fn9002(m, l, 4843, a+24)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, d)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	q = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
b:
	m.G0 = a + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn708(m, d)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, p, B, C, q, D, E, r, F, h, G, H, s, t int32
	var I, J, i, j, K, u, k, v, d, e, L, w, N, O, x, l int32
	var y, n, o, z, P, Q, R, S, T, U, f int32
	_ = I
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-84)))
	m.StepsLeft = b - 1
	r = Fn4428(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		f = r
		goto a
	}
	h = p + E*40
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	s = H + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	i = t
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if u == -1 {
		goto c
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == l1 {
		n = k
		goto d
	}
	d = k
	e = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(L != i) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn10583(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != l1 {
		d = l
		e = y
		goto i
	}
	n = l
d:
	o = n
j:
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	f = T
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8394285, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	I = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = J
	goto h
c:
	o = 0
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = R
	goto a
}
func Fn9014(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn8894(m, l0-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = -32
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == -8 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = e + 4
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn9050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, e, j, g, k, l, d, n, o, p, q, f, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 4168
	j = *(*int32)(unsafe.Add(a, uint32(c-4144)))
	g = j & 240
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn9048(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn9051(m, f, e, f, f, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
d:
	if g != 32 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn9048(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, d, j, k, l, n, f, o, g, p, q, r, h, s int32
	var t, u, v, w, x int32
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8686498, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if n == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = b - 1
	p = Fn9115(m, d-4168, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-4096)))
	h = 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn1556(m, r+h, s+h, t, u, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10742(m, 8698557)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, A, i int32
	_ = v
	j = m.G0
	c = j - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	l = Fn709(m, k, 8513353, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn3129(m, f, 10, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	z = Fn3143(m, x, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8576671, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(b, uint32(d-4152)))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	u = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	v = Fn527(m, u, 0, 8625210, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn9145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, g, c, d, k, h, l, n, o, f, p, q, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j&3840 == 256 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn9048(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p&64 != 0 {
		i = 6
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
e:
	i = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
c:
	m.StepsLeft = b
	return
b:
	g = e - -64
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(l)
	goto e
a:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, h, g, c)
	goto g
}
func Fn9185(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[1]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+20))
	i = 0
	m.StepsLeft = a - 1
	Fn3205(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4630(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4369(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn9186(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[1]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+16))
	i = 0
	m.StepsLeft = a - 1
	Fn3205(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4630(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4369(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn9224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, g, l, n, f, o, p, q, r, s, h int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	if l3&2 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto e
	}
f:
	if l3&1 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - g
	if l3&g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9208(m, l2, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j + 1
	goto i
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o + 1
	goto f
g:
	m.StepsLeft = b - 1
	Fn9210(m, l2, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9240(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, g, h, d, p, q, r, s, t, c, i, u, v, j int32
	var w, x, k, f, y, l, z, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l0 - 24
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
e:
	k = l0 - 20
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	l = y - 1
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = l
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn4930(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn9208(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	d = s
	goto f
h:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn4647(m, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j != 0 {
		c = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn9365(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, o, d, p, q, r, s, t, u, v, g, w, x, y, z int32
	var A, B, h, i, C, D, E, F, G, H, I, J, j, K, k, L int32
	var N, l, n, O, e int32
	b = l0
	f = l1
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f&1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if o == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	d = Fn9363(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	if d != b {
		b = d
		f = 1
		goto d
	}
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if q&1 != 0 {
		goto e
	}
	g = b + 72
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	switch w {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k|base.B2i32(L == 2) != 0 {
		e = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = 0
	m.StepsLeft = c - 1
	n = Fn3160(m, N, 8608286, 16, l, l)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	e = n
c:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if F&1 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[162]))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(I)+232))
	j = H + J*12 + 4
j:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c
	return K
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if x&1 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[162]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+232))
	h = z + B*12
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		e = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	D = Fn9367(m, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return D
e:
	r = *(*int32)(unsafe.Add(a, _consts[162]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = *(*int32)(unsafe.Add(a, uint32(s)+232))
	u = *(*int32)(unsafe.Add(a, uint32(r+t*12)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = u + v<<3
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = y + 180
	goto l
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = G + 184
	goto j
}
func Fn9505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, t, g, h, i, u, j, k, l, n, v, w, o, p int32
	var x, y, q, z, r, A, B, c, C, D, s, E int32
	_ = A
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	h = 0
	if d == h {
		o = h
		goto b
	}
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 7 {
		goto e
	}
	j = 9
	k = 1
	l = i
	n = 6
f:
	m.StepsLeft = a - 1
	Fn672(m, j, k, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(b, uint32(p)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	q = *(*int32)(unsafe.Add(b, uint32(p-y)))
	if q == 0 {
		goto g
	}
	c = q + 24
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = base.B2i32(D != 0)
i:
	if s != 0 {
		goto j
	}
c:
	m.StepsLeft = a
	return
e:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	o = w
	goto b
d:
	e = 1
	f = 0
	m.StepsLeft = a - 1
	Fn671(m, f, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = e
		k = f
		l = g
		n = g
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, _consts[159]))
	r = 0
	m.StepsLeft = a - 1
	A = Fn527(m, z, r, 8425037, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	s = 1
	goto i
j:
	m.StepsLeft = a - 1
	Fn9550(m, c, l1, o, 8609480)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, s, f, t, u, g, v, h, w int32
	var x, i, j, k, l, y int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if q == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+12, c+8, c+4, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto e
	}
	l = j
f:
	m.StepsLeft = b - 1
	Fn9581(m, l, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[163]))
	if r == s {
		goto a
	}
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k == 0 {
		goto a
	}
	l = k
	goto f
}
func Fn9664(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, e, f, o, p, g, q, r, s, h, i, t int32
	var d, u int32
	var v int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n-16)))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = h + 4
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+t<<3) <= uint32(d) {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	Fn9662(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = d + 8
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		goto g
	}
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8425164, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[163]))
	if o == p {
		goto a
	}
	goto c
	goto c
}
func Fn9788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, l, n, g, o, h, c, p, q, d, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	if l == n {
		goto e
	}
	goto h
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == o {
		goto g
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, i, e, c)
	goto f
}
func Fn9849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn9850(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn9851(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn9852(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, g, n, o, h, p, e, c, d, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if n == o {
		goto e
	}
	goto g
d:
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, i, e, c)
	goto i
}
func Fn9880(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, h, o, p, q, i, f, d, g, r, e, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != p {
		goto d
	}
	i = l0
e:
	f = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		f = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8582723, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	i = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, e, A, B, C, l, n, D, o, i, E, F, G, H, p int32
	var f, I, q, J, r, s, K, t, j, L, N, O, P, u, g, Q int32
	var R, v, w, S, x, k, T, U, V, W, y, h, X, d int32
	z = m.G0
	c = z - 48
	m.G0 = c
	e = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch A {
	case 0, 2:
		d = e
		goto a
	default:
	case 3:
		goto i
	case 4:
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R != 0 {
		d = e
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v == 10 {
		goto l
	}
	x = l0
	k = v
m:
	switch k {
	case 0:
		y = 8510066
		goto f
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn667(m, k)
	a = m.M
	b = m.StepsLeft
	h = W
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4472(m, 8590153, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	d = e
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
i:
	d = 0
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch B + 1 {
	case 0:
		goto q
	case 1:
	default:
		goto k
	}
	q = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if J != 0 {
		d = q
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r == 10 {
		goto r
	}
	t = l0
	j = r
s:
	switch j {
	case 0:
		u = 8510066
		goto g
	default:
	case 2:
		goto t
	case 3:
		goto u
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	P = Fn667(m, j)
	a = m.M
	b = m.StepsLeft
	g = P
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8590153, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = q
	goto a
q:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != 0 {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto w
	}
	o = l0
	i = l
x:
	switch i {
	case 0:
		p = 8510066
		goto h
	default:
	case 2:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	H = Fn667(m, i)
	a = m.M
	b = m.StepsLeft
	f = H
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8590153, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = e
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	i = D
	goto x
h:
	f = p
	goto e
z:
	p = 8535465
	goto h
y:
	f = 8542427
	goto e
A:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = G + 16
	goto e
c:
	m.StepsLeft = b
	return 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	j = K
	goto s
g:
	g = u
	goto d
u:
	u = 8535465
	goto g
t:
	g = 8542427
	goto d
v:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = O + 16
	goto d
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	k = S
	goto m
f:
	h = y
	goto b
o:
	y = 8535465
	goto f
n:
	h = 8542427
	goto b
p:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = V + 16
	goto b
}
func Fn9961(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, d, n, o, p, q, r, e, s int32
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	m.StepsLeft = b - 1
	Fn3220(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if i != 0 {
		goto d
	}
b:
	m.StepsLeft = b - 1
	k = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[164])) = 778
	o = 12724976
	*(*int32)(unsafe.Add(a, _consts[165])) = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	m.StepsLeft = b - 1
	Fn4538(m, 12716056, c, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4647(m, 12724976)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10002(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, j, f, k, l, n, o, p, g, q, r, s, h, e int32
	var t, u int32
	var v, w int64
	i = m.G0
	b = i - 592
	m.G0 = b
	d = b + 32
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	j = Fn10474(m, v, d)
	a = m.M
	c = m.StepsLeft
	if j < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 11742710
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	f = d
b:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(w, int64(32))
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1900
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = 2
	q = *(*int32)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r<<(uint(g)%32))+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = b + 80
	m.StepsLeft = c - 1
	e = Fn878(m, h, 512, 8617921, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+e))) = uint8(u)
g:
	m.G0 = b + 592
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[83])) = 61
	f = 0
	goto b
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	goto g
d:
	m.StepsLeft = c
	return
e:
	base.MemoryCopy(m, l0, h, e)
	goto f
}
func Fn10039(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, d, e, f, p, g, h, q, i, r, j, s int32
	var t, u, v int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	m.StepsLeft = c - 1
	n = Fn709(m, l, 8437583, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if e == 0 {
		goto c
	}
	g = d - 60
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	j = h
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	u = Fn5541(m, j, s, t)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn4470(m, f, 8576524, f)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	i = Fn5544(m, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn10041(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, n, o, p, q, r, s, f, g, h, e, t, i, d int32
	var u, v, w, x, j, y int32
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(k)
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	o = Fn709(m, n, 8607212, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = s - 72
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto c
	}
d:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8576524, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = e
e:
	m.StepsLeft = a - 1
	d = Fn10029(m, f, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch v - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		i = h
		goto e
	}
	goto d
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10043(m, l1, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	m.StepsLeft = a - 1
	Fn10042(m, d, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, g, l, f, n, h, o, e, c, d, p, i, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn10115(m, l0+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f <= 255 {
		goto e
	}
	h = f - 260
	if uint32(h) <= 151 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[168])))
	e = o
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, i, e, c)
	goto j
}
func Fn10180(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, h, i, j, k, l, d, n, e, o, p, q, r, s int32
	var t int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 35
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(f)
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	j = Fn709(m, h, 8607197, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-10))))
	if n == 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	m.StepsLeft = c - 1
	s = Fn10181(m, d-280, p, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 0
	m.StepsLeft = c - 1
	Fn4470(m, e, 8395380, e)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10184(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, f, d, e, o, h, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8513353, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) <= 101 {
		goto c
	}
	f = 8483349
d:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(p)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[170])))
	f = n
	goto d
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, f, e, n, d, c, o, p, g, q, h, i, r, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = m.T0[l2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4992(m, d, 1, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(q)
	h = c
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	h = p
	i = 6
	goto g
e:
	base.MemoryCopy(m, g, e, d)
	goto f
}
func Fn10283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, c, h, f, i, j, k, d, l int32
	e = 0
	g = m.G0
	c = g - 336
	m.G0 = c
	h = 12725648
	base.MemoryCopy(m, h, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[171])) = 5948
	*(*int32)(unsafe.Add(a, _consts[172])) = 8
	*(*int32)(unsafe.Add(a, _consts[173])) = e
	f = c + 4
	base.MemoryFill(m, f, e, int32(332))
	i = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8469373, 9, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 11733632
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	d = Fn760(m, f, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[175])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+252)) = 5949
		*(*int32)(unsafe.Add(a, uint32(d)+240)) = 12725648
		m.G0 = c + 336
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10286(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, d, f, t, g, h, i int32
	var j int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	p = Fn710(m, l, e, 8608562, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if d == 0 {
		goto e
	}
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	i = base.B2i32(d == g) | base.B2i32(uint32(h) < uint32(g))
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
f:
	if i != 0 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	f = 0
	m.StepsLeft = c - 1
	Fn4470(m, f, 8424944, f)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	j = 2
	goto h
}
func Fn10367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, F, c, f, G, H, Y, Z, k, I, aa, ab, l, J, ac, ad int32
	var K, L, ae, af, N, ag, O, P, d, Q, e, n, R, o, p, q int32
	var g, S, r, s, t, T, u, v, w, h, U, x, y, z, V, A int32
	var B, C, i, W, D, E, j, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _ = ah, aj, al, an, ap
	if l1 == 1 {
		goto h
	}
i:
	F = 20
j:
	c = *(*int32)(unsafe.Add(b, uint32(F+l0)))
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if G == 2 {
		goto k
	}
	k = G
l:
	if k == 3 {
		goto m
	}
	l = k
n:
	if l == 4 {
		goto o
	}
	K = l
p:
	if K != 6 {
		goto c
	}
	L = 6
	m.StepsLeft = a - 1
	ae = Fn4695(m, c+16, L, 8461749, L)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 6 {
		goto c
	}
	N = 6
	m.StepsLeft = a - 1
	ag = Fn4695(m, c+16, N, 8404401, N)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
c:
	m.StepsLeft = a - 1
	O = Fn10572(m, c+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(O&255) {
		goto r
	}
	P = O
s:
	d = P
a:
	Q = 1
	e = *(*int32)(unsafe.Add(b, _consts[176]))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	if base.B2i32(n == 0)|base.B2i32(n != R) != 0 {
		r = n
		s = R
		goto d
	}
	o = e + 1
	p = 8516899
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if g == 0 {
		r = g
		s = q
		goto d
	}
	S = 1
	if g == q {
		o = o + S
		p = p + S
		goto t
	}
	r = g
	s = q
d:
	if r-s == 0 {
		j = Q
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	T = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if base.B2i32(t == 0)|base.B2i32(t != T) != 0 {
		x = t
		y = T
		goto f
	}
	u = e + 1
	v = 8517561
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto f
	}
	U = 1
	if h == w {
		u = u + U
		v = v + U
		goto u
	}
	x = h
	y = w
f:
	if x-y == 0 {
		j = Q
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto g
	}
	A = e + 1
	B = 8529919
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if i == 0 {
		D = i
		E = C
		goto g
	}
	W = 1
	if i == C {
		A = A + W
		B = B + W
		goto v
	}
	D = i
	E = C
g:
	j = base.B2i32(D-E == 0)
e:
	switch d&255 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	m.StepsLeft = a - 1
	ap = Fn1306(m, 8531845, 3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = a
	return
h:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if X != 0 {
		F = 24
		goto j
	}
	goto i
k:
	H = 2
	m.StepsLeft = a - 1
	Y = Fn4695(m, c+16, H, 8495766, H)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = Z
	goto l
m:
	I = 3
	m.StepsLeft = a - 1
	aa = Fn4695(m, c+16, I, 8446402, I)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = ab
	goto n
o:
	J = 4
	m.StepsLeft = a - 1
	ac = Fn4695(m, c+16, J, 8535465, J)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = ad
	goto p
q:
	d = 2
	goto a
r:
	P = 1
	goto s
w:
	if j != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	an = Fn1306(m, 8503291, 2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = a
	return
x:
	if j != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aj = Fn1306(m, 8503291, 2)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.StepsLeft = a
	return
z:
	m.StepsLeft = a - 1
	ah = Fn1306(m, 8628919, 6)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	al = Fn1306(m, 8616554, 6)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn10375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, d, e, h, i, j, f, k, l, s, t, u, n, o int32
	var p, v, g int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch r {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
b:
	n = -1
	if l5 == 8 {
		g = n
		goto c
	}
	o = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + o
	if l5 == o {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	Fn10345(m, 0, p, 8708387, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	g = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	g = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if u != 1718383203 {
		goto b
	}
	goto a
d:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+16)))
	if s == 26220 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l1+16))))
	if t == 29551 {
		goto a
	}
	goto b
f:
	d = l1 + 16
	e = 8577206
	h = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto k
	}
	l = i - j
l:
	if l != 0 {
		goto b
	}
	goto a
k:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto j
	}
	l = 0
	goto l
g:
	p = 2
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn10379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, g, z, h, A, q, B, c, d, j, C, D, e, r, s, f int32
	var k, i, t, u, E, v, w, l, x, n, o, F, p int32
	y = m.G0
	g = y - 16
	m.G0 = g
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn330(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < h {
		c = h
		goto b
	}
	q = -1
	if h == q {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8677872, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = q
c:
	m.G0 = g + 16
	m.StepsLeft = a
	return p
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = -1
	if base.B2i32(c != j)&base.B2i32(c <= 99) != 0 {
		o = j
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+140))
	D = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if uint32(D) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = c
	e = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if c != -1 {
		f = c
		goto e
	}
	if uint32(e) < 1073741825 {
		f = 200
		goto e
	}
	r = 1073741824
	if r < e {
		goto h
	}
	s = e + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(b, uint32(d)+152)) = n
	o = 0
d:
	if base.B2i32(l5 == 8)|base.B2i32(o != -1) != 0 {
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8603614, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = -1
	goto c
g:
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	k = base.I32_div_u_s(e, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	i = 100
	t = base.I32_div_u_s(f, i)
	u = e - k*i
	E = base.I32_div_u_s((f-t*i)*u&65535, i)
	v = t*u + E
	w = v + f*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn10384(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, p, q, z, A, B, C, D, E, h, i, r, j, F int32
	var k, s, l, n, G, t, H, u, e, c, I, v, w, J, x, K int32
	var L, N, O, f, y int32
	o = *(*int32)(unsafe.Add(b, _consts[180]))
	if o == 0 {
		goto f
	}
	y = o
g:
	m.StepsLeft = a
	return y
f:
	d = *(*int32)(unsafe.Add(b, _consts[181]))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 2 <= uint32(g) {
		goto h
	}
	if g == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d+16))))
	if C == 47 {
		goto b
	}
i:
	m.StepsLeft = a - 1
	D = Fn4988(m, d+16, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = D
d:
	*(*int32)(unsafe.Add(b, _consts[180])) = f
	y = f
	goto g
b:
	h = 8629804
	i = 0
	m.StepsLeft = a - 1
	Fn10441(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn10588(m, h, 61)
	b = m.M
	a = m.StepsLeft
	if h == r {
		goto j
	}
	j = r - h
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[182]))))
	if F != 0 {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[183]))
	if k == 0 {
		e = i
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	if s == 0 {
		e = i
		goto a
	}
	l = s
	n = k + 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn10598(m, h, l, j)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	if u != 0 {
		l = u
		n = n + 4
		goto k
	}
	e = i
a:
	c = e
n:
	if c == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if I == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	w = v - 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c+w))))
	if J == 47 {
		goto o
	}
	x = v
p:
	m.StepsLeft = a - 1
	K = Fn4988(m, c, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	f = K
	goto d
h:
	p = d + 16
	q = g - 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(p+q))))
	if z != 47 {
		goto i
	}
	m.StepsLeft = a - 1
	A = Fn4988(m, p, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto d
	}
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	N = Fn4987(m, 8762000)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	f = N
	goto d
j:
	c = 0
	goto n
q:
	e = t + 1
	goto a
l:
	t = l + j
	H = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if H == 61 {
		goto q
	}
	goto m
o:
	x = w
	goto p
}
func Fn10511(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var B, j, k, C int32
	var n, b, o, p, q, h, a, r, c, s, t, u, e, v, w, d float64
	var x, y, z, f, A, g float64
	B = m.G0
	j = B - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1044816030 {
			g = float64(1)
		} else {
			n = float64(1)
			b = base.F64_mul(l0, l0)
			o = base.F64_mul(b, float64(0.5))
			p = base.F64_sub(n, o)
			q = base.F64_mul(b, b)
			g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			C = Fn10509(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 1:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn10569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn10591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, c, o, T, e, z, A, U, g, B, h, C, D, i, E, d int32
	var p, F, q, G, H, I, r, s, J, t, K, j, L, f, k, u int32
	var v, N, V, O, P, Q, w, x, W, y, R, l int32
	var n int64
	S = m.G0
	c = S - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 0 {
		goto f
	}
g:
	e = base.I32_extend8_s(o)
	z = e & 255
	if z != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	U = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	k = U + l0
c:
	l = k
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return l - l0
i:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(c))) = n
	u = l1 + 1
	v = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = c + int32(uint32(v)>>3)&28
	V = *(*int32)(unsafe.Add(b, uint32(N)))
	O = 1
	*(*int32)(unsafe.Add(b, uint32(N))) = int32(int64(V) | int64(O<<(uint(v)%32)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if P != 0 {
		u = u + O
		v = P
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Q == 0 {
		l = l0
		goto d
	}
	w = l0
	x = Q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(x)>>3)&28)))
	if int32(uint32(W)>>(uint(x)%32))&1 != 0 {
		l = w
		goto d
	}
	y = w + 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if R != 0 {
		w = y
		x = R
		goto k
	}
	l = y
	goto d
f:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if T != 0 {
		goto i
	}
	goto g
a:
	k = f
	goto c
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = d
		goto e
	}
	q = d
	G = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ z*16843009
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto e
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto l
	}
	t = r
e:
	K = t - 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		f = j
		goto a
	}
	if L != e&255 {
		K = j
		goto m
	}
	f = j
	goto a
n:
	g = l0 + 1
	if g&3 == 0 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == e&255) != 0 {
		f = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == e&255) != 0 {
		f = h
		goto a
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == e&255) != 0 {
		f = i
		goto a
	}
	d = l0 + 4
	goto b
h:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto r
	}
	if A != e&255 {
		goto n
	}
	k = l0
	goto c
r:
	k = l0
	goto c
o:
	d = g
	goto b
p:
	d = h
	goto b
q:
	d = i
	goto b
}
func Fn10614(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var b, e, f, a int32
	var c, g, d, h int64
	b = -1
	c = l1 & 9223372036854775807
	g = 9223090561878065152
	if c == g {
		goto b
	}
	e = base.B2i32(uint64(g) < uint64(c))
c:
	if e != 0 {
		a = b
		goto a
	}
	d = l2 & 9223372036854775807
	h = 9223090561878065152
	if base.B2i32(uint64(h) < uint64(d))&base.B2i32(d != h) != 0 {
		a = b
		goto a
	}
	if l0|(c|d) == 0 {
		goto d
	}
	if 0 <= l1&l2 {
		goto e
	}
	if l1 == l2 {
		goto f
	}
	f = base.B2i32(l2 < l1)
g:
	if f != 0 {
		a = b
		goto a
	}
	a = base.B2i32(l0|(l1^l2) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	return 0
e:
	if base.B2i32(l1 != l2)&base.B2i32(l1 < l2) != 0 {
		a = b
		goto a
	}
	return base.B2i32(l0|(l1^l2) != 0)
f:
	f = base.B2i32(l0 != 0)
	goto g
}
func Fn10666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, e, t, h, u, v, w, d, i, x, j int32
	var k, l, n, o, y, p, z int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn696(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		j = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = w
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn679(m, i, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn672(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = base.I32_div_u_s(d, l3)
	m.StepsLeft = a - 1
	Fn1005(m, l1, p, (d-p*l3)*l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, e, s, h, t, u, v, d, i, w, j int32
	var k, l, n, o, x, y, z int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn696(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		j = 9
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = v
f:
	if 0 <= d {
		goto g
	}
	i = 1
	m.StepsLeft = a - 1
	Fn679(m, i, 8680064, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
e:
	k = j
	l = e
	n = 1
h:
	o = 0
	m.StepsLeft = a - 1
	Fn672(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	if uint32(l3) <= uint32(d) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1005(m, l1, d*l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = 0
		n = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto f
i:
	m.StepsLeft = a - 1
	Fn1003(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, f, k, g, r, s, t, l, c, n, u, v, w int32
	var x, y, o, z, A, B, C, D, p, q, h, E, F int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = l2 - l1
	e = l1
	d = i
	f = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		l = d
		goto a
	}
	g = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[184]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))))
	if s == t {
		e = e + g
		d = d + g
		f = f - g
		goto b
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
g:
	m.StepsLeft = b
	return l2
a:
	c = l
	goto d
c:
	l = i + j
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(n)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6734(m, n, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, x, l1, 19)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		z = *(*int32)(unsafe.Add(a, uint32(o)+44))
		*(*int32)(unsafe.Add(a, uint32(o)+44)) = z | 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
		m.StepsLeft = b
		return l1
	}
h:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = l1 + (c - D)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	if l4 != 37 {
		goto i
	}
	q = 0
j:
	if 36 < uint32(l4) {
		goto k
	}
	h = l4*40 + 10613120
l:
	if h == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	m.StepsLeft = b
	return p + 1
i:
	q = l4
	goto j
k:
	h = q
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto g
}
