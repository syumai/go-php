package p89

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p83"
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
	F = 8659877
	m.StepsLeft = b - 1
	q = Fn17670(m, F)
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
	E = 8675356
	m.StepsLeft = b - 1
	p = Fn17670(m, E)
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
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	w = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn17682(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto w
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	c = x
a:
	m.StepsLeft = b
	return c
b:
	l = 13435352
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == p {
		goto d
	}
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = s + 16
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	i = (t - g) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn4648(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[1]))
		d = r
		goto e
	}
	m.StepsLeft = b
	return 0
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
	Fn212(m, c)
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
	y = Fn206(m, c)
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
	Fn671(m)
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
func Fn231(m *base.Module, l0 int32, l1 int32) {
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
	Fn212(m, c)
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
	x = Fn206(m, c)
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
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn290(m, t+1)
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
		w = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[4])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = w
		*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[4]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn17682(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(b, _consts[5]))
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
	w = Fn295(m, d, d)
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
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[6])))
	m.StepsLeft = a - 1
	z = Fn291(m, l0, y, 0)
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
	o = Fn293(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[5])) = o
	p = o
	q = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	h = 1
	goto c
k:
	m.StepsLeft = a - 1
	C = Fn295(m, c, d)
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
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[4])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[4]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn304(m *base.Module, l0 int32) int32 {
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
func Fn438(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn690(m, e, k)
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
	o = Fn690(m, g, n)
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
	Fn673(m, u, t, 0, r, s)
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
	z = Fn17657(m, w, x, y)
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
	Fn672(m, j, j)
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
func Fn440(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn690(m, e, q)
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
	t = Fn690(m, g, s)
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
	Fn673(m, z, y, 0, w, x)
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
	E = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[7]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[7]))))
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
	Fn672(m, p, p)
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
func Fn491(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, i, 8596233, c)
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
	Fn492(m, c+8, 1, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn522(m, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4652(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn526(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 8471841
a:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if d&268435456 != 0 {
		goto j
	}
	z = 8748087
k:
	m.StepsLeft = a - 1
	Fn4471(m, 1, z, c)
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
	l = 8557656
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
	i = 8524353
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
	e = 8446757
	goto a
h:
	e = 8703901
	goto a
i:
	e = 8587712
	goto a
j:
	z = 8790433
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn534(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, j, k, l, h, e, f, n, i, o, p, q int32
	g = *(*int32)(unsafe.Add(b, _consts[9]))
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
	h = *(*int32)(unsafe.Add(b, _consts[9]))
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
	*(*int32)(unsafe.Add(b, _consts[9])) = 0
	q = *(*int32)(unsafe.Add(b, _consts[10]))
	*(*int32)(unsafe.Add(b, _consts[11])) = q
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[10]))
	k = *(*int32)(unsafe.Add(b, uint32(j+d)))
	m.StepsLeft = a - 1
	Fn395(m, k)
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
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	i = *(*int32)(unsafe.Add(b, uint32(n+f)))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4936(m, i)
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
	Fn17682(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn625(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[13]))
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
	af = Fn4701(m, e+G, i, F+G, i)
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
	K = 8450948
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[7]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))))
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
	Q = 8449797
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[7]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[7]))))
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
	X = Fn4701(m, e+B, l, A+B, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ab = Fn4701(m, e+D, f, C+D, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn672(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	d = Fn3197(m)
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
	g = 8420639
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
	i = 8514062
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn4478(m, 8580950, c)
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
	Fn4936(m, d)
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
	g = 8426512
	goto d
e:
	h = 8397609
	goto f
g:
	f = l0
	goto h
i:
	i = 8986334
	goto j
k:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn849(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn690(m, i, r)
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
	Fn673(m, u, t, 0, w, v)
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
	d = Fn4984(m, x&-8+24)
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
	L = Fn17568(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn17568(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn851(m, c+1)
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
	Fn672(m, p, p)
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
func Fn857(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn690(m, h, n)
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
	Fn673(m, q, p, 0, s, r)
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
	d = Fn4984(m, t&-8+24)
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
	K = Fn17568(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn17568(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn851(m, c+1)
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
	Fn672(m, k, k)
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
func Fn874(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, c, t, d, h, i, u, j, k, l, v int32
	var n, w, x, y, e, z, A, B, o, C int32
	_ = A
	p = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn4651(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	c = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 775
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == 0 {
		e = c
		goto c
	}
	h = 69
	m.StepsLeft = b - 1
	i = Fn17662(m, d, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, 13455632)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	e = y
c:
	m.StepsLeft = b - 1
	Fn877(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn4542(m, 13434296, l0, 13455632)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[17]))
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
	l = Fn17662(m, d, k)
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
func Fn891(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn901(m, b, e, 0)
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
	u = Fn4993(m, 8986334)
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
	r = Fn17670(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn901(m, n, r, f)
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
func Fn939(m *base.Module, l0 int32) int32 {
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
	q = Fn4994(m, c+j, n)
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
	s = Fn4994(m, c, o)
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
func Fn955(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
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
func Fn958(m *base.Module, l0 int32) {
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
		Fn956(m, i, l0, l0+8, l0+16)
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
			t = Fn952(m, r, c, f+8)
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
		Fn956(m, j, l0, l0+8, l0+16)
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
		Fn956(m, c, l0, l0+8, l0+16)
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
func Fn959(m *base.Module, l0 int32, l1 int64) {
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
	c = Fn953(m, l1, o)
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
	Fn956(m, h, l0, l0+8, l0+16)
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
	Fn984(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn986(m, c)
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
	Fn956(m, g, l0, l0+8, l0+16)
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
func Fn1013(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn697(m, e, c+12, 1)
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
	Fn680(m, i, 8890548, 0)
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
	Fn673(m, k, n, o, o, l)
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
	Fn1010(m, l1, q, d-q*p)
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
	Fn672(m, g, g)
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
func Fn1049(m *base.Module, l0 int32, l1 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var J, c, K, d, L, N, O, P, Q, p, q, r, R, g, j, S int32
	var s, t, u, v, k, w, l, e, f, h, x, T, y, z, A, B int32
	var n, U, i, o, C, V, D, E int32
	var F, G, H, I int64
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = J + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 8546397
	d = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if L == d&255 {
		goto c
	}
	N = 8546398
	O = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if O == d&255 {
		e = N
		f = 4
		goto a
	}
	P = 8546399
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if Q == d&255 {
		e = P
		f = 3
		goto a
	}
	p = 2
	q = 8546400
	r = d & 255
	R = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if base.B2i32(r == R)|1 == 0 {
		goto d
	}
	w = q
	l = p
e:
	if l == 0 {
		goto f
	}
	e = w
	f = l
a:
	h = e
	x = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d&255 == T {
		goto h
	}
	y = 1
	z = x - y
	if z != 0 {
		h = h + y
		x = z
		goto g
	}
f:
	A = 0
i:
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == 46 {
		goto k
	}
	i = c
	o = B
l:
	if o|32 != 109 {
		goto m
	}
	C = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	D = V
	E = C
n:
	if D == 46 {
		goto o
	}
p:
	if l1 == 12 {
		goto q
	}
	F = 0
r:
	G = 12
	if l1 != G {
		goto s
	}
	H = 0
t:
	if d&255|32 == 97 {
		goto u
	}
	I = H
v:
	m.StepsLeft = b
	return I
c:
	e = K
	f = 5
	goto a
d:
	g = q
	j = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	s = S ^ r*16843009
	t = -2139062144
	if (16843008-s|s)&t != t {
		e = g
		f = j
		goto a
	}
	u = 4
	v = g + u
	k = j - u
	if 3 < uint32(k) {
		g = v
		j = k
		goto w
	}
	w = v
	l = k
	goto e
h:
	A = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	c = c + 1
	goto b
k:
	n = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	i = n
	o = U
	goto l
m:
	D = o
	E = i
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	goto p
q:
	F = -12
	goto r
s:
	H = G
	goto t
u:
	I = F
	goto v
}
func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4439(m, l0, l1)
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
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn4475(m, C, 8454715, 0)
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
	Fn975(m, d, F)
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
	Fn975(m, c, J)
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
func Fn1162(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[25]))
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
	n = Fn711(m, j, e, 8500762, b)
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
	g = Fn1109(m, s, t, d, base.B2i32(u != 0))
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
	Fn1138(m, q)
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
func Fn1166(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn690(m, d, i)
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
	Fn673(m, k, n, 0, o, l)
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
	y = Fn1071(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = y
	m.StepsLeft = a - 1
	A = Fn1164(m, c, e+16, w, 1)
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
	Fn672(m, h, h)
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
	Fn4652(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1186(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[26]))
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
	k = Fn711(m, h, f, 8593946, b)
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
	Fn1187(m, n, o, p, q)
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
func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = *(*int32)(unsafe.Add(b, _consts[27]))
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
	E = Fn17569(m, n)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn17569(m, F)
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
	*(*int32)(unsafe.Add(b, _consts[27])) = d
i:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[28])) = y
k:
	m.StepsLeft = a - 1
	Fn395(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = 13342168
	K = *(*int32)(unsafe.Add(b, _consts[29]))
	*(*int32)(unsafe.Add(b, _consts[29])) = K - 1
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
	C = Fn17569(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn17569(m, j)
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
func Fn1381(m *base.Module, l0 int32) int32 {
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
	w = Fn4960(m)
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
	C = Fn4984(m, l)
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
	Fn1383(m, l0)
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
	u = Fn4934(m, 28)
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
	A = Fn4934(m, l)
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
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[30])) = d + i
	e = -1
	o = m.G0
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	p = Fn551(m, l0, c+12, c+i)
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
	r = Fn1437(m, l2, l0)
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
	*(*int32)(unsafe.Add(b, _consts[32])) = f
	*(*int32)(unsafe.Add(b, _consts[33])) = f
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[34])) = f + t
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
	*(*uint8)(unsafe.Add(b, _consts[31])) = uint8(l)
	m.StepsLeft = a - 1
	u = Fn1442(m)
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
	Fn1436(m)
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
func Fn1453(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn17670(m, l1)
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
func Fn1525(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[35]))))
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[36]))))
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
func Fn1609(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn690(m, d, p)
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
	s = Fn690(m, f, r)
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
	Fn673(m, y, x, 0, w, v)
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
	Fn672(m, o, o)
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
func Fn1611(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn690(m, e, p)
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
	s = Fn690(m, g, r)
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
	Fn673(m, y, x, 0, w, v)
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
	Fn672(m, o, o)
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
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn690(m, c, i)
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
	l = Fn690(m, e, k)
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
	Fn673(m, s, r, 0, p, q)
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
	F = Fn1560(m, d+t, D, f+t, E, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn672(m, h, h)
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
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, g, h, u, i, j, e, v, w, k, l, n, x, o, p int32
	var f, y, z, q, r, s, c int32
	m.StepsLeft = b - 1
	d = Fn4708(m, l0, l1)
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
func Fn1898(m *base.Module, l0 int32) int32 {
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
	c = Fn4976(m, 4088)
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
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn1383(m, r)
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
	x = Fn1945(m, k, l0, l3, u, v, d+12, w&1)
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
	Fn1383(m, c)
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
	B = Fn1945(m, k, l0, l3, h, h, d+12, A&1)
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
func Fn1979(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[37]))
	if i != 0 {
		goto f
	}
	c = 13342504
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn4519(m, j)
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
	Fn737(m, l1, d)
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
	Fn671(m)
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
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10621884
	goto c
f:
	c = i
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
	goto j
}
func Fn1986(m *base.Module, l0 int32) {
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
	Fn1984(m, l0+48)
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
	c = Fn4959(m)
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
	n = *(*int32)(unsafe.Add(b, _consts[38]))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	o = *(*int32)(unsafe.Add(b, _consts[39]))
	*(*int32)(unsafe.Add(b, uint32(c)+19)) = o
	f = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn3212(m, p, c, d, e, e)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4652(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4652(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2159(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn17670(m, c+j)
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
	Fn673(m, o, q, 0, r, p)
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
	D = *(*int32)(unsafe.Add(b, _consts[40]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
b:
	g = 1
	m.StepsLeft = a - 1
	Fn672(m, g, g)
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
	i = Fn690(m, e, h)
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
	s = Fn2155(m, c)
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
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, o, p, q, r, s, t, f, g int32
	var u, d, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn719(m, l2, h)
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
	Fn743(m, l2, 8418750, 7)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn742(m, l2, 8418750, 7, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c)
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
	Fn4652(m, l2)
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
	Fn3210(m, f, g, u, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2213(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2284(m *base.Module, l0 int32) int32 {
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
	t = Fn2305(m, e, l0)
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
	w = *(*int32)(unsafe.Add(b, _consts[42]))
	if w == c {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[43]))
	if x == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[44]))
	if y == 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[45]))
	if z == 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[46]))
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
	Fn2255(m, e)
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
	q = Fn2222(m, i, j, h, j)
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
	B = Fn2222(m, e, v, 0, 9631088)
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
func Fn2292(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(j))) = 8420973
	E = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	F = Fn528(m, E, 0, 8736025, j)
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
	v = Fn2272(m, l0+17, n)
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
	x = Fn2270(m, l0+17, n)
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
	A = Fn2240(m, o+12, f, g)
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
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4671(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn2274(m, l0, j, j+s)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	l = 13429192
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
	g = 8420894
d:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn507(m, z, g, 0)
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
	o = Fn2274(m, l0, i, i)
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
	x = Fn2286(m)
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
	f = 13429168
	g = 8427859
	goto d
f:
	f = l
	g = 8735957
	goto d
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, i, d, g, o, p, j, q, r, e, f, s, k, t, l int32
	var h int32
	m.StepsLeft = b - 1
	c = Fn2283(m, l0, l1)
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
	q = Fn4504(m, 8774698, j, d, g-d, 8774616, j)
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
	f = Fn4984(m, e&-8+24)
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
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn2342(m, l0, d)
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
	r = Fn2342(m, l0, 32)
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
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2575(m, l1+4, l2)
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
	o = Fn2613(m, l0+i, l1+i, l2)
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
	Fn2575(m, l1+4, l2)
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
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = a
	m.StepsLeft = c - 1
	f = Fn2564(m, l0, o, p, 826, a)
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
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	if a != j {
		goto f
	}
b:
	m.G0 = a + 4112
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	l = Fn2623(m, l1, l2)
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
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	if uint32(e) < uint32(d) {
		goto g
	}
	h = d
h:
	m.StepsLeft = c - 1
	s = Fn2654(m, e, h-e, l2)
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
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = g
	h = g
	goto h
f:
	m.StepsLeft = c - 1
	u = Fn2330(m, j)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2641(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn2629(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[52]))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto d
	}
	e = 8986334
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto f
	}
	f = 8986334
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto h
	}
	g = 8986334
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	n = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	h = Fn528(m, n, 0, 8501984, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn790(m, p, h, 8472547, 6, c+16)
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
	Fn4652(m, c+16)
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
	Fn5013(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 8918560
	goto e
f:
	f = d
	goto g
h:
	g = 8918408
	goto i
j:
	m.StepsLeft = a - 1
	Fn4652(m, l0)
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
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 8986334
	d = g
d:
	m.StepsLeft = a - 1
	Fn2591(m)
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
	Fn2575(m, k, u)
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
	p = Fn2599(m, l0, 0, c+o, d-o, 20, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 13428768 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2592(m)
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
	j = 8986334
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
	Fn2575(m, k, w)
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
	Fn2641(m, l2, 8622937)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 8986334
	d = g
d:
	m.StepsLeft = a - 1
	Fn2591(m)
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
	Fn2575(m, k, u)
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
	p = Fn2599(m, l0, 0, c+o, d-o, 21, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 13428768 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2592(m)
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
	j = 8986334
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
	Fn2575(m, k, w)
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
	Fn2641(m, l2, 8439308)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2705(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn697(m, d, c+28, j)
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
	Fn673(m, l, e, 0, e, k)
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
	Fn2325(m, l0, l1, 4, c+8)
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
	Fn672(m, h, h)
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
func Fn2745(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn671(m)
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
	Fn4363(m, d, c)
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
func Fn2759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, e int32
	var f int64
	_, _ = l, p
	m.StepsLeft = a - 1
	g = Fn2360(m, 13428768, 8192)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[54])) = 0
	*(*int64)(unsafe.Add(b, _consts[55])) = 0
	*(*int32)(unsafe.Add(b, _consts[56])) = 13428768
	m.StepsLeft = a - 1
	i = Fn2560(m, 13429056)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	base.MemoryCopy(m, int32(13428800), int32(10557168), int32(256))
	k = 255
	*(*uint8)(unsafe.Add(b, _consts[57])) = uint8(k)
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
	l = Fn2562(m, 13429056, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.MemoryFill(m, int32(13429056), int32(0), int32(40))
	m.StepsLeft = a - 1
	Fn2592(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, _consts[55])) = f
	*(*int64)(unsafe.Add(b, _consts[58])) = f
	c = 0
	*(*int32)(unsafe.Add(b, _consts[54])) = c
	m.StepsLeft = a - 1
	p = Fn2362(m, 13428768, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int64)(unsafe.Add(b, _consts[59])) = 0
		*(*int32)(unsafe.Add(b, _consts[60])) = 0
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
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2927(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(b, _consts[61]))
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
	Fn673(m, f, h, 0, i, g)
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
	Fn672(m, l, l)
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
	y = Fn17670(m, d+q)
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
	o = Fn690(m, c, n)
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
func Fn2929(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn673(m, l, o, 0, k, n)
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3134(m, p, 6, 0, 1)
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
	Fn3058(m, p)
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
	Fn672(m, e, e)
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
	u = *(*int32)(unsafe.Add(b, _consts[62]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[63]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8698447, 0)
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
func Fn2966(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[64]))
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
	r = Fn4960(m)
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
	i = Fn4556(m, e, d)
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
	Fn4936(m, c)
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
	g = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = g
	h = 0
	m.StepsLeft = b - 1
	Fn4509(m, g, h, 1144, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[64]))
		e = n
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	p = Fn4934(m, 28)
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
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn4653(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[65])))
	m.StepsLeft = a - 1
	k = Fn3134(m, l0, 6, j|l1&4, 0)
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
	Fn680(m, l2, 8802309, 0)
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
	Fn779(m, c, 0)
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
	n = *(*int32)(unsafe.Add(b, _consts[66]))
	if n != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4653(m, d+8)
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
	Fn779(m, d, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3088(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn673(m, l, o, 0, k, n)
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3142(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3058(m, p)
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
	Fn672(m, e, e)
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
	u = *(*int32)(unsafe.Add(b, _consts[62]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[63]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8698447, 0)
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
func Fn3089(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn673(m, l, o, 0, k, n)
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	C = Fn3144(m, p, q, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3058(m, p)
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
	Fn672(m, e, e)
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
	v = *(*int32)(unsafe.Add(b, _consts[62]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[63]))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8698447, 0)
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
func Fn3096(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn673(m, l, o, 0, k, n)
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn3149(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3058(m, p)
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
	Fn672(m, e, e)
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
	t = *(*int32)(unsafe.Add(b, _consts[62]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[63]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8698447, 0)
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
func Fn3139(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn17415(m, 0, 2, 8737089, d)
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
func Fn3171(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, d, e, l, n, o, p, q, c, r, h, s, t, u int32
	var v, f, i, w, x, y int32
	_ = x
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 8594384
	m.StepsLeft = b - 1
	k = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4506(m, j, g, k)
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
	n = Fn4538(m, e)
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
	h = Fn4538(m, c)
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
	i = 8668858
	m.StepsLeft = b - 1
	w = Fn17670(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn4566(m, f, i, w)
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
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn772(m, c+32, l0, 2, i, c+12, i)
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
	d = Fn4969(m)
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
	Fn3210(m, f, v, w, l2, l3, l4, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn709(m, c+12)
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
func Fn3216(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, g, h, e, i, j, k, f int32
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g == 8 {
		goto e
	}
	if d != 0 {
		f = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto f
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b = k
	goto d
b:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return f
a:
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = h
	goto a
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		f = 0
		goto a
	}
	goto c
	goto c
}
func Fn3241(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i == 0 {
		goto d
	}
	e = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4096 == 0 {
		goto f
	}
	n = 8899908
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
	o = 13432288
i:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A
	if e != 0 {
		goto j
	}
	p = 8664429
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8784267, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[14]))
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
	l = 8899921
s:
	n = l
	goto g
r:
	l = 8398055
	goto s
h:
	o = e + 4
	goto i
j:
	p = 8940995
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn3244(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	d = Fn4771(m, c+16)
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
		j = 8596925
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
	u = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn4773(m, x, c+28, c+24, 0)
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
	Fn4477(m, 8789547, c)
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
	Fn4936(m, d)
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
	j = 8638543
	goto d
g:
	e = 8651226
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = t + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3255(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3253(m, k, l, c+28)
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
	f = 8442394
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if p == 1 {
		goto e
	}
	g = 16384
f:
	m.StepsLeft = b - 1
	Fn4469(m, g, 8784390, c)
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
	Fn4936(m, d)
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
	f = 8652210
	goto d
e:
	g = 8192
	goto f
g:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3260(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3261(m, l1)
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
	Fn4936(m, l1)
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
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if q != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4544(m, l0, l1, 13434128)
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
	Fn4570(m, l0)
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
	Fn17682(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	c = Fn3230(m, (n+(l2<<4-l0))&-16)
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
	r = 13434440
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4678(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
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
	o = Fn4682(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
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
	o = Fn4698(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4699(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4695(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4696(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4697(m, l0+n, c, d)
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
	Fn4651(m, t)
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
	Fn4651(m, y)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 13434128
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 13434128
	goto g
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3566(m, g, q, h, l1, l0)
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
	Fn4651(m, y)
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
	Fn4651(m, D)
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
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3569(m, g, l0+p, d, l1, l0)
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
	Fn4651(m, w)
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
	Fn4651(m, B)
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
func Fn3594(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4357(m, f, 0, l1, l0)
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
	Fn4725(m, d)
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
	Fn3269(m, l0)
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
func Fn3600(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4357(m, f, 0, l1, l0)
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
	Fn4727(m, d)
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
	Fn3269(m, l0)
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
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4651(m, C)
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
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4674(m, d)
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
	Fn4936(m, c)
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
	Fn4651(m, z)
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
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3787(m, h, i, i, l1, l0)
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
	Fn4651(m, e)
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
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3808(m, h, i, i, l1, l0)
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
	Fn4651(m, e)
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
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3764(m, l0, l1)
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
	k = Fn3786(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3766(m, l0, l1)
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
	k = Fn3788(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3865(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3767(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3774(m, l0, l1)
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
	k = Fn3795(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3775(m, l0, l1)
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
	k = Fn3796(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3776(m, l0, l1)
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
	k = Fn3797(m, l0, l1)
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
	Fn4980(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4960(m)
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
	Fn3937(m, l0, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3664(m, l0, l1)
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
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if w != 1 {
		o = l
		goto b
	}
	p = l
g:
	m.StepsLeft = b - 1
	y = Fn3298(m, l0, p)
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
	i = Fn4580(m, 13338388, s)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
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
func Fn4074(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[41]))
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn3298(m, l0, i)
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
	Fn3275(m, d, l0)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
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
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4469(m, 8, 8641076, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3905(m, c, g, 2, l1, l0)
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
	Fn4651(m, y)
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
	Fn3787(m, h, i, 2, l1, l0)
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
func Fn4192(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 13434128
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if G != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+192))
	j = I
	goto m
k:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+180))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+176))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+172))
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	c = s
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(i)+188))
	c = H
	goto a
n:
	m.StepsLeft = b - 1
	d = Fn4960(m)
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
	P = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	N = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = 262
	l = d
	goto o
}
func Fn4218(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4652(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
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
	x = Fn3298(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = e + d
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
	o = *(*int32)(unsafe.Add(a, _consts[73]))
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
	u = Fn3230(m, d)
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
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4714(m, d, f)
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
	s = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3298(m, l0, l)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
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
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4714(m, d, f)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3298(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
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
func Fn4285(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4714(m, d, f)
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
	s = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3298(m, l0, l)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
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
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4714(m, d, f)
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3298(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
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
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	if h != 0 {
		goto a
	}
	b = 13435120
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8450946
d:
	m.StepsLeft = c - 1
	l = Fn4504(m, 8925659, 1, l2+16, k, e, 5)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 13432112
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn4992(m, 1, 92)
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
	e = 8449053
	goto d
f:
	g = 2726
	goto g
}
func Fn4482(m *base.Module, l0 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[13]))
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
	F = Fn4481(m)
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[7]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[7]))))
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
	J = *(*int32)(unsafe.Add(a, _consts[13]))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[7]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[7]))))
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
func Fn4514(m *base.Module, l0 int32) int32 {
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
	b = Fn4996(m, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10621884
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
	Fn4931(m, 1, 8899050, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	Fn4936(m, b)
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
func Fn4588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4634(m *base.Module) {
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
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	if n != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, _consts[78])) = d
		*(*int64)(unsafe.Add(a, _consts[79])) = d
		*(*int64)(unsafe.Add(a, _consts[80])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[81])) = d
		*(*int64)(unsafe.Add(a, _consts[82])) = d
		*(*int64)(unsafe.Add(a, _consts[83])) = d
		*(*int32)(unsafe.Add(a, _consts[84])) = 1
		f = 0
		*(*int32)(unsafe.Add(a, _consts[85])) = f
		*(*int32)(unsafe.Add(a, _consts[86])) = f
		*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(f)
	} else {
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	g = Fn17498(m, p, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = g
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
	*(*int64)(unsafe.Add(a, _consts[89])) = r + s*1000000000
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4778(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4791(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4792(m, l1, c+31)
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
	r = Fn4984(m, i+k+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn602(m, e, r+8)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(r))) = 115964116993
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 267
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn603(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn579(m, c+8)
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
	I = Fn601(m, v)
	b = m.M
	a = m.StepsLeft
	w = I + g
	goto s
o:
	m.StepsLeft = a - 1
	J = Fn601(m, y)
	b = m.M
	a = m.StepsLeft
	z = J + h
	goto p
e:
	R = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = R + 1
	goto f
}
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, v, o, w, x, p, y, z, A, d, e, B, q, f int32
	var g, h, r, s, t, i, u, j, C, k, D, E, F, G, H, I int32
	var J int32
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if n == 0 {
		goto d
	}
	p = n
e:
	m.StepsLeft = b - 1
	y = Fn4542(m, p, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	d = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if d != l0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8678561, 0)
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
	o = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[90]))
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
	k = Fn4783(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 2231
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn4825(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn4899(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn4784(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 13433716
	F = *(*int32)(unsafe.Add(a, _consts[90]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	u = G + H<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	I = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn4930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4784(m, l1+8)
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
	q = Fn4784(m, e)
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
	t = Fn4784(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = t
	goto h
}
func Fn5003(m *base.Module, l0 int32) {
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
func Fn5039(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn17670(m, l1)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[91]))))
	c = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j&255)+uint32(_consts[91]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[91]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[91]))))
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
func Fn5046(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(c, _consts[92]))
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
func Fn5087(m *base.Module, l0 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn5490(m, f, f, f, 14, f)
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
	Fn5490(m, d, d, d, 14, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn5130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[92]))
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
	k = *(*int32)(unsafe.Add(a, _consts[92]))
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
	q = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn5151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, k, C, l, n, am, an, D, ao, E, F, G, H, I, c, e int32
	var o, ap, p, J, q, r, aq, ar, K, as, L, N, O, P, s, Q int32
	var t, u, at, au, R, av, S, T, U, V, g, v, W, w, x, aw int32
	var ax, X, ay, Y, Z, aa, ab, i, az, aA, y, ac, z, A, aB, aC int32
	var ad, aD, ae, af, ag, ah, ai, f, d, aj, B, ak, al, j int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 8765650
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
	J = 8448059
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
	Q = 8434954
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
	W = 8414922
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
	ac = 8663692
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[91]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[91]))))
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[91]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[91]))))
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[91]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[91]))))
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
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[91]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[91]))))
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[91]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[91]))))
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
func Fn5213(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5425(m, k, l1)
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
	Fn6019(m, l0)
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
func Fn5218(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5428(m, k, l1)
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
	Fn6019(m, l0)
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
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn5353(m, l3, l2, c+12)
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
	v = Fn5336(m, l0, u, 513, 2, l2, f, f, f, 8966899, c)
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
	Fn5490(m, d, d, d, 23, d)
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
	Fn5490(m, i, q, r, 23, i)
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
	Fn6019(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5385(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5121(m, j, 2900, l0)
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
	Fn5121(m, l, 2900, l0)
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
	Fn5121(m, h, 2899, l0)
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
	Fn5121(m, k, 2899, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5417(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[92]))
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
	j = Fn5512(m, g, l1, -1)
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
	Fn5405(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = b - 1
	l = Fn5028(m, l1)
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
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn5447(m *base.Module, l0 int32) int32 {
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
	e = Fn5129(m, 50)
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
	Fn5411(m, e, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5131(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5132(m, e)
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
	x = Fn5028(m, w)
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
	u = Fn5028(m, 8986334)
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
	q = Fn5028(m, g)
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
	j = Fn5028(m, 8986334)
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
	o = Fn5028(m, 8986334)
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
	s = Fn5028(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
}
func Fn5451(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[92]))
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
	g = Fn5028(m, 8702540)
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
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[94]))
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
	h = Fn5028(m, 8595984)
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
	q = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn5492(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[94]))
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
	l = *(*int32)(unsafe.Add(a, _consts[94]))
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
	o = *(*int32)(unsafe.Add(a, _consts[94]))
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
	q = *(*int32)(unsafe.Add(a, _consts[94]))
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
	s = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn5571(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 8443367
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
func Fn5599(m *base.Module, l0 int32, l1 int32) {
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
	Fn5564(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, c)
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
func Fn5604(m *base.Module, l0 int32, l1 int32) {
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
	Fn5559(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, c)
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
func Fn5605(m *base.Module, l0 int32, l1 int32) {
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
	Fn5559(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, c)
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
func Fn5631(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[94]))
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
	u = *(*int32)(unsafe.Add(a, _consts[94]))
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
	w = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn5702(m, l0, t, d)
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
	r = Fn5702(m, l0, q, d+1)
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
	Fn5693(m, l0, n, 1099, 8953653, o, 0)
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
	j = Fn5702(m, l0, i, d)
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
func Fn5722(m *base.Module, l0 int32) {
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
	z = Fn5720(m, l0, 1)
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
func Fn5762(m *base.Module, l0 int32) int32 {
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
	s = Fn5761(m, l0)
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
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	s = Fn5837(m, c+12, l3, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	i = Fn5042(m, u, 8945034)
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
	l = Fn5042(m, k, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	m.StepsLeft = a - 1
	n = Fn5042(m, l, 8980603)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	Fn5829(m, l0, 2, l1, j, 0, n, l5, l6, l7, l8)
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
	Fn5838(m, c+12, l0, l2)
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
	B = *(*int32)(unsafe.Add(b, _consts[94]))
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
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	o = Fn5837(m, c+28, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn5028(m, 8943710)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5042(m, q, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5042(m, s, 8980603)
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
	Fn5845(m, l0, k, l1, 2, e, e, e, f, c)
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
	y = *(*int32)(unsafe.Add(a, _consts[94]))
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
	A = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn5879(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn5879(m, l0, C)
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
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	d = *(*int32)(unsafe.Add(a, _consts[92]))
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
	n = Fn5867(m, l+48, 10, c)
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
	Fn5490(m, q, r, s, 16, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn5490(m, g, h, i, 16, 0)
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
func Fn5951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w int32
	var d int64
	e = *(*int32)(unsafe.Add(a, _consts[92]))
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
	o = Fn5867(m, n+48, 10, c)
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
	Fn5490(m, r, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn5490(m, h, i, j, 16, 0)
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
func Fn6084(m *base.Module, l0 int32) int32 {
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
	o = Fn6026(m, l0)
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
	Fn6029(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6068(m, l0)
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
	Fn6029(m, l0)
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
	*(*int32)(unsafe.Add(b, uint32(e))) = 8964311
	d = 0
	m.StepsLeft = a - 1
	Fn6021(m, l0, 1, 68, 3, d, d, d, d, 8514042, e)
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
	Fn6024(m, l0, 23, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = i
	goto b
}
func Fn6135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6129(m, l0)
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
	i = Fn6039(m, l0, l1)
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
	Fn5509(m, e, 0)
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
	r = Fn6132(m, l0, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = r
	goto g
}
func Fn6175(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, j, l, 0, k, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	t = Fn85(m, g, 8418912, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if v != 0 {
		goto g
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[98])) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[99])) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[100])) = c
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
	Fn672(m, e, e)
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
	Fn4652(m, 13436624)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, c, o, p, q, d, r, s int32
	var t, u, v int32
	_ = f
	e = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	f = Fn719(m, l0, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8599170, 5, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8696997, 4, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8575203, 6, l)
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
	p = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	Fn744(m, l0, 8682628, 7, p)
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
	s = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	Fn744(m, l0, 8674671, 4, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn741(m, l0, 8665507, 4, u)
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
	Fn745(m, l0, 8682628, 7, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn745(m, l0, 8674671, 4, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, b, n, u, o, p, q, c, r, s, t, e, g, h, i, v int32
	var j, k, l, w int32
	f = 0
	if l2 == f {
		goto c
	}
	b = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l0 + b
	u = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if u == 0 {
		goto e
	}
	o = b + 1
	if l2 != o {
		b = o
		goto d
	}
	j = 0
	k = l1
	l = l2
a:
	m.StepsLeft = a - 1
	w = Fn17670(m, k)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return w + (j + l)
c:
	j = 0
	k = l1
	l = f
	goto a
e:
	if b == l2-1 {
		goto f
	}
	p = l0 + b
	q = b ^ -1 + l2
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = c + p
	s = l1 + c
	t = int32(*(*uint8)(unsafe.Add(d, uint32(s))))
	if t == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(d, uint32(r))) = uint8(t)
	e = c + 1
	if q != e {
		c = e
		goto g
	}
	g = q
	h = l1 + e
	i = e + p
b:
	v = 0
	*(*uint8)(unsafe.Add(d, uint32(i))) = uint8(v)
	j = g
	k = h
	l = b
	goto a
f:
	g = 0
	h = l1
	i = n
	goto b
h:
	g = c
	h = s
	i = r
	goto b
}
func Fn6273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, c, h, l, n, i, o, g, d, p, q, r, j, s, t int32
	var u, v, e int32
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn17670(m, l0)
	b = m.M
	a = m.StepsLeft
	if uint32(h) <= 1 {
		goto d
	}
	g = int32(uint32(h) >> 1)
	m.StepsLeft = a - 1
	d = Fn11706(m, g, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	if l1 == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	m.StepsLeft = a - 1
	s = Fn6272(m, d, g, c+12, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	e = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8545100)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 121, i, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = f
	goto b
e:
	m.StepsLeft = a - 1
	q = Fn6272(m, d, g, c+12, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	e = d
	goto b
}
func Fn6285(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, c, q, r, l, f, s, t, n, o, p int32
	var u, v, w, x, g int32
	_ = u
	d = 0
	if l0 == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = h - i
	if h <= i {
		goto d
	}
e:
	g = 1
b:
	m.StepsLeft = a
	return g
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if j == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
h:
	k = 1
	c = 0
	m.StepsLeft = a - 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, c, c, c, c, k, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	n = q
i:
	if n <= 0 {
		g = d
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	u = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn6247(m, 12, l0, l0+72)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	l = 1
	f = 0
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l, f, f, f, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = s
	goto i
f:
	if e != 0 {
		goto h
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, g, l, d, n, e, f, o, h, p, q int32
	if l2 < 0 {
		goto c
	}
	c = l2
d:
	if 2147483647 <= uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(n) <= uint32(c) {
		goto f
	}
	if d != 0 {
		h = d
		goto b
	}
	e = 0
g:
	m.StepsLeft = a - 1
	f = Fn11709(m, e, c+1, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	if f != 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a
	return 0
c:
	if l1 != 0 {
		m.StepsLeft = a - 1
		i = Fn17670(m, l1)
		b = m.M
		a = m.StepsLeft
		c = i
		goto d
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8449037)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 223, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l1 != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return 1
f:
	e = d
	goto g
h:
	if c != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(p+c))) = uint8(q)
	goto i
j:
	base.MemoryCopy(m, h, l1, c)
	goto k
}
func Fn6424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, v, w, g, x, y, z, A, h, i, B, d, e, j int32
	var k, l, n, o, p, q, r, C, s, f, D int32
	c = 0
	if l0 != l1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	y = Fn6472(m, l0, x+1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = A
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < h {
		goto e
	}
	s = i
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + f
	m.StepsLeft = b
	return 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	v = Fn6472(m, l0, u+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = g
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = B
	e = i
	j = c
	k = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j | l<<(uint(n)%32)
	o = 4
	p = e + o
	q = int32(uint32(l) >> 31)
	r = k + n
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < C {
		d = d + o
		e = p
		j = q
		k = r
		goto h
	}
	s = p
	f = q
	goto f
}
func Fn6544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, S, F, c, d, h, T, G, U, V, i, j, k, H, I, J int32
	var l, K, n, o, p, q, L, N, r, s, t, e, O, u, v, w int32
	var x, y, P, Q, z, A, B, f, R, C, D, W, X, g int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = E - S
	if F != 0 {
		g = F
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch E {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		g = 0
	}
a:
	m.StepsLeft = b
	return g
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = W - X
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != P) != 0 {
		C = y
		D = P
		goto b
	}
	Q = 1
	z = w + Q
	A = x + Q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f == 0 {
		C = f
		D = B
		goto b
	}
	R = 1
	if f == B {
		z = z + R
		A = A + R
		goto k
	}
	C = f
	D = B
b:
	m.StepsLeft = b
	return C - D
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(q == 0)|base.B2i32(q != L) != 0 {
		u = q
		v = L
		goto c
	}
	N = 1
	r = o + N
	s = p + N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if e == 0 {
		u = e
		v = t
		goto c
	}
	O = 1
	if e == t {
		r = r + O
		s = s + O
		goto n
	}
	u = e
	v = t
c:
	m.StepsLeft = b
	return u - v
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = h - T
	if G != 0 {
		g = G
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = U
	k = V
	H = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == J {
		goto p
	}
	n = I - J
d:
	m.StepsLeft = b
	return n
p:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto o
	}
	n = i
	goto d
l:
	m.StepsLeft = b
	return -1
m:
	m.StepsLeft = b
	return 1
i:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 1
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, l, n, o, p, q, r, s, t int32
	var f, u int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g-c) < uint32(l2) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8745628)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 36, 106, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8745628)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 36, 786691, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if base.B2i32(c+e != l1)|base.B2i32(uint32(k) <= uint32(c)) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn6719(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = q + l2
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = r
	goto e
f:
	m.StepsLeft = a
	return 0
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryCopy(m, o+p, l1, l2)
	goto h
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, i, C, c, s, D, e, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, t, T, U, V, W, X, f, u, Y, v int32
	var j, Z, g, k, h, l, w, n, x, aa, ab, o, p, y, q, ac int32
	var ad, r, ae, af, z, A, ag int32
	d = 0
	if l3 != 0 {
		c = l3
		s = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	i = Fn6399(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		c = i
		s = i
		goto c
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	G = Fn6878(m, e, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		f = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+128))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, e, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	P = Fn6451(m, l1, l1, O, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+128))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l1, e, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = base.B2i32(W != 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6401(m, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8414764)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 165, t, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = d
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(Z+v<<2)))
	if uint32(j) <= uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto f
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	o = x
	p = 15
f:
	if j == g+l {
		goto e
	}
	y = o
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	z = 15
o:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - 1
	goto d
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, k, g, l, n, d, c, o, h, p, q, r, s, t int32
	var i int32
	e = 0
	if l2 != 0 {
		goto b
	}
	f = 1
c:
	if f != 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	d = l3
f:
	m.StepsLeft = a - 1
	c = Fn11707(m, 40, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	m.StepsLeft = a
	return i
b:
	f = base.B2i32(l0 == e) | base.B2i32(l1 == e)
	goto c
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8622696)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	n = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	d = n
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = int32(uint32(d+8) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = p + h
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn6231(m, q, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if !(r <= 0) {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
		i = 1
		goto h
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, y, c, f, d, z, k, A, B, C, g, D, E, F, p, h int32
	var e, G, l, H, I, J, i, q, r, s, n, t, K, u, v, o int32
	var w, L, N, x int32
	j = 0
	if l3 == j {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)))
	c = y
i:
	if l0 != 0 {
		goto j
	}
	if 0 < c {
		goto k
	}
	m.StepsLeft = a
	return 1
h:
	c = -1
	goto i
a:
	m.StepsLeft = a
	return 1
k:
	h = l2
	e = j
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	if G == 0 {
		goto m
	}
	l = 0
	if base.B2i32(l3 == l)|base.B2i32(e < l) != 0 {
		i = l
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l3)))
	if H <= e {
		i = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(b, uint32(I+e<<2)))
	i = J
b:
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = 0
	if base.B2i32(l1 == r)|base.B2i32(q == r) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto c
	}
	n = l1
	t = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn17663(m, q, t)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto o
	}
	u = n + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		n = u
		t = v
		goto n
	}
c:
	o = 0
p:
	w = 0
	if base.B2i32(o == w)|base.B2i32(i == w) != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	L = Fn6690(m, o, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	if L != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
q:
	f = l2
	d = j
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z == 0 {
		goto s
	}
	k = 0
	if base.B2i32(l3 == k)|base.B2i32(d < k) != 0 {
		g = k
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(l3)))
	if A <= d {
		g = 0
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	g = C
f:
	if g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	E = Fn7029(m, l0, D, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
j:
	if 0 < c {
		goto q
	}
	m.StepsLeft = a
	return 1
s:
	m.StepsLeft = a
	return 1
g:
	p = d + 1
	if c != p {
		f = f + 4
		d = p
		goto r
	}
	goto a
e:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 1
d:
	x = e + 1
	if c != x {
		h = h + 4
		e = x
		goto l
	}
	goto a
o:
	o = n
	goto p
}
func Fn7094(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, e, o, f, g, h, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i int32
	m.StepsLeft = a - 1
	c = Fn11707(m, 28, 8986334, 0)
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
	i = 0
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn11718(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	if d == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, _consts[102]))
	if f != 0 {
		goto g
	}
	g = 12977044
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	h = c + 12
	m.StepsLeft = a - 1
	p = Fn6244(m, 11, c, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		i = c
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if r&2 != 0 {
		goto i
	}
b:
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6234(m, w, 3336)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6247(m, 11, c, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn11720(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8706040)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 40, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
g:
	g = f
	goto h
i:
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+28))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, c, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, g, l, n, o, p, q, r, s, t, u, v, w int32
	var x, d, h, e int32
	var i int64
	c = l0 + 28
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n == 1 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11712(m, r, s, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	i = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	if l2 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	w = Fn11706(m, 1, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	h = 0
	if d == h {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	e = 1
b:
	m.StepsLeft = a
	return e
c:
	f = c
	goto d
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8651444)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11712(m, o, p, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	u = Fn6268(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto i
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, aQ, V, aR, x, i, W, X, Y, y, Z, aa, z int32
	var A, ab, ac, B, C, ad, D, E, ae, F, G, af, ag, ah, ai, aj int32
	var ak, al, am, aS, H, an, ao, I, ap, J, K, aq, L, N, ar, O int32
	var P, as, at, Q, au, av, aw, j, ax, k, c, aT, aU, aV, f, ay int32
	var az, R, l, aW, n, aA, o, aB, aC, aX, aD, aY, aE, aF, p, S int32
	var aZ, d, a0, a1, a2, a3, aG, aH, T, q, a4, r, aI, s, aJ, aK int32
	var a5, aL, a6, aM, aN, t, U, aO, g, h, a7, aP int32
	u = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = v - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aQ&4 != 0 {
		goto j
	}
	if v == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(aS+w<<2)))
	an = 0
	ao = 16
	I = int32(uint32(H) >> (uint(ao) % 32))
	if I != 0 {
		goto l
	}
	ap = an
m:
	if I != 0 {
		goto n
	}
	J = H
o:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto p
	}
	aq = 0
q:
	if K != 0 {
		goto r
	}
	L = J
s:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto t
	}
	ar = 0
u:
	if N != 0 {
		goto v
	}
	O = L
w:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto x
	}
	as = 0
y:
	if P != 0 {
		goto z
	}
	at = O
A:
	Q = w<<5 | base.B2i32(H != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
e:
	if l3 == 0 {
		goto f
	}
	if l2 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	av = l3 << 1
	if au != 0 {
		goto C
	}
	aw = av
D:
	j = aw
	ax = av
E:
	k = 0
	if base.B2i32(j < ax)|base.B2i32(Q < j) != 0 {
		aP = k
		goto F
	}
	m.StepsLeft = b - 1
	c = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aU = Fn6426(m, c, 12935240, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		g = k
		h = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto G
	}
	ay = 0
H:
	if ay == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto J
	}
	l = 1
K:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != aW {
		p = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA < n {
		p = l
		goto c
	}
	if aA <= n {
		goto L
	}
M:
	if R != 0 {
		goto N
	}
	aF = -1
O:
	p = aF
c:
	S = p
g:
	if 0 < S {
		goto P
	}
	d = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn6878(m, l4, c, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		g = k
		h = c
		goto b
	}
	m.StepsLeft = b - 1
	a2 = Fn6447(m, l4, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		g = k
		h = c
		goto b
	}
	if d != 0 {
		goto Q
	}
	aG = 0
R:
	if aG == 0 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if T != 0 {
		goto T
	}
	q = 1
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != a4 {
		t = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI < r {
		t = q
		goto d
	}
	if aI <= r {
		goto V
	}
W:
	if T != 0 {
		goto X
	}
	aN = -1
Y:
	t = aN
d:
	U = t
i:
	if 0 <= U {
		goto h
	}
	g = 1
	h = c
b:
	m.StepsLeft = b - 1
	Fn6468(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aP = g
F:
	m.StepsLeft = b
	return aP
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < V {
		goto Z
	}
	al = u
aa:
	if v != 0 {
		goto ab
	}
	am = 0
ac:
	Q = am
	goto e
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	x = aR
	i = w
	W = u
	X = V
	Y = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto ae
	}
	y = -1
af:
	Z = 0
	aa = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(aa) % 32))
	if A != 0 {
		goto ag
	}
	ab = Z
ah:
	ac = 0
	if A != 0 {
		goto ai
	}
	B = z
aj:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto ak
	}
	ad = ac
al:
	if C != 0 {
		goto am
	}
	D = B
an:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto ao
	}
	ae = 0
ap:
	if E != 0 {
		goto aq
	}
	F = D
ar:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto as
	}
	af = 0
at:
	if G != 0 {
		goto au
	}
	ag = F
av:
	if i != 0 {
		goto aw
	}
	ah = ab | base.B2i32(z != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ax:
	ai = (y^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		x = x + 4
		i = i - aj
		W = ai
		X = ak
		Y = y
		goto ad
	}
	al = ai
	goto aa
ae:
	y = Y
	goto af
ag:
	ab = aa
	goto ah
ai:
	B = A
	goto aj
ak:
	ad = 8
	goto al
am:
	D = C
	goto an
ao:
	ae = 4
	goto ap
aq:
	F = E
	goto ar
as:
	af = 2
	goto at
au:
	ag = G
	goto av
aw:
	ah = Z
	goto ax
ab:
	am = al
	goto ac
k:
	Q = 0
	goto e
l:
	ap = ao
	goto m
n:
	J = I
	goto o
p:
	aq = 8
	goto q
r:
	L = K
	goto s
t:
	ar = 4
	goto u
v:
	O = N
	goto w
x:
	as = 2
	goto y
z:
	at = P
	goto A
f:
	aO = 0
	g = aO
	h = aO
	goto b
B:
	j = l2
	ax = l3 << 1
	goto E
C:
	aw = au
	goto D
a:
	m.StepsLeft = b
	return 0
G:
	ay = c
	goto H
I:
	if c != 0 {
		goto ay
	}
	az = base.B2i32(f != 0)
az:
	S = az
	goto g
ay:
	az = -1
	goto az
J:
	l = -1
	goto K
L:
	o = n<<2 - 4
	aB = n + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB - 1
	if aC <= 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aX+o)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(aY+o)))
	if uint32(aE) < uint32(aD) {
		p = l
		goto c
	}
	if uint32(aE) <= uint32(aD) {
		o = o - 4
		aB = aC
		goto aA
	}
	goto M
aB:
	S = 0
	goto g
N:
	aF = 1
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = aZ
	goto h
Q:
	aG = l4
	goto R
S:
	if l4 != 0 {
		goto aC
	}
	aH = base.B2i32(d != 0)
aD:
	U = aH
	goto i
aC:
	aH = -1
	goto aD
T:
	q = -1
	goto U
V:
	s = r<<2 - 4
	aJ = r + 1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = aJ - 1
	if aK <= 0 {
		goto aF
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aL = *(*int32)(unsafe.Add(a, uint32(a5+s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(a6+s)))
	if uint32(aM) < uint32(aL) {
		t = q
		goto d
	}
	if uint32(aM) <= uint32(aL) {
		s = s - 4
		aJ = aK
		goto aE
	}
	goto W
aF:
	U = 0
	goto i
X:
	aN = 1
	goto Y
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, c, h, i, j, k, l, n, o, p, q, d int32
	var r, s, t, u int64
	f = l5
	e = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	r = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	i = Fn8406(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if 255 < uint32(f) {
		d = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(base.B2i32(l3 != 0))
	m.StepsLeft = b - 1
	k = Fn8407(m, l0, g+-48, 32)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn8407(m, l0, g+-50, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn8407(m, l0, l4, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = base.B2i32(p != 0)
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	d = 1
	goto a
}
func Fn7343(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, e, l, n, f, o, g, p, q, r, h, s, t int32
	var u int32
	var v, w, x, i int64
	m.StepsLeft = a - 1
	c = Fn11707(m, 32, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	v = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = x
	i = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = i
	d = base.I32_wrap_i64(i)
	k = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = k + 1
	m.StepsLeft = a - 1
	e = Fn7352(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)+108))
	f = n
e:
	o = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	g = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8542514)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 60, 786691, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7181(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn7434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, q, f, r, g, h, s, i, c, d, t, u, v, w, j int32
	var k, x, y, l, z, n, o, A, B, C int32
	if l1 != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = 0
	j = i
	k = i
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8514266)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524303, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = j
	o = k
h:
	m.StepsLeft = a - 1
	Fn6852(m, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B == 0 {
		goto i
	}
c:
	m.StepsLeft = a
	return 0
d:
	e = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8514266)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn6636(m, 12972536, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	u = Fn6231(m, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		j = d
		k = c
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	if w == 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return c
j:
	n = 0
	o = c
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto l
i:
	m.StepsLeft = a - 1
	Fn6219(m, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, g, o, p, q, h, r, s, i, c, d, t, u, v, e int32
	var f, w, x, y, z, j, A, k, B, C int32
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn6234(m, p, 3474)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = h
	if h == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = s
h:
	if i <= 0 {
		goto b
	}
	c = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(c < d) != 0 {
		e = d
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t <= c {
		e = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+c<<2)))
	e = v
c:
	m.StepsLeft = a - 1
	f = Fn6511(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	y = Fn6231(m, x, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6518(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8497158)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, g, g)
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
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 0
b:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = C | 128
	m.StepsLeft = a
	return 1
g:
	i = -1
	goto h
j:
	m.StepsLeft = a
	return 0
k:
	j = c + 1
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = A
m:
	if k <= j {
		goto b
	}
	c = j
	goto i
l:
	k = -1
	goto m
}
func Fn7623(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, k, d, e, f, q, r, s, g, h, t, u, v, l, w, x int32
	var y, c, i, z, A, B, j, C, D, E, F, G, n, H, I, o int32
	var J int32
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = p
e:
	if 0 < k {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8473072)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 107, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 1
d:
	k = -1
	goto e
f:
	d = -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + 1
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(e < f) != 0 {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q <= e {
		g = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	g = s
b:
	m.StepsLeft = a - 1
	h = Fn8434(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn8195(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = G
m:
	if d+2 < n {
		d = e
		goto i
	}
	goto g
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8473072)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 108, l, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	c = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+1 <= 0 {
		goto h
	}
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(c < i) != 0 {
		j = i
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z <= c {
		j = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+c<<2)))
	j = B
c:
	m.StepsLeft = a - 1
	C = Fn8434(m, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn8185(m, C, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = c - 1
		goto n
	}
	m.StepsLeft = a
	return 0
l:
	n = -1
	goto m
}
func Fn7631(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, W, u, f, v, w, X, g, Y, Z, aa, k, l, d, e, b int32
	var x, n, y, ab, ac, ad, h, o, i, p, ae, z, A, B, af, C int32
	var ag, D, ah, ai, aj, E, F, G, H, I, J, K, L, ak, N, O int32
	var P, Q, al, q, R, am, S, T, U, an, r, ao, ap, s, aq, ar int32
	var as, at, t int32
	var V, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	_ = Y
	j = 0
	W = m.G0
	u = 16
	f = W - u
	m.G0 = f
	v = 8
	w = f + v
	X = m.G0
	g = X - u
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	V = 1000000000
	m.StepsLeft = c - 1
	Y = Fn17498(m, j, V, g+v)
	a = m.M
	c = m.StepsLeft
	au = *(*int64)(unsafe.Add(a, uint32(g)+8))
	av = base.I64_div_u_s(au, V)
	if w != 0 {
		goto g
	}
h:
	m.G0 = g + 16
	if l0 == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aa - 23 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	aE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = c - 1
	as = Fn7061(m, l0, aE, l1)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
c:
	m.G0 = f + 16
	m.StepsLeft = c
	return t
g:
	*(*int64)(unsafe.Add(a, uint32(w))) = av
	goto h
j:
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = c - 1
	aq = Fn7055(m, l0, aD, 0, l1)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = aq
	goto c
i:
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	k = m.G0
	l = k + -64
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = aw
	d = k + -56
	m.StepsLeft = c - 1
	e = Fn17550(m, k+-8, 30233560)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	b = d
l:
	if b == 0 {
		s = j
		goto d
	}
	if l1 != 0 {
		goto m
	}
n:
	m.StepsLeft = c - 1
	ao = Fn7060(m, l0, b, 23)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = ao
d:
	m.G0 = l - -64
	t = s
	goto c
k:
	b = 0
	goto l
m:
	x = 86400
	n = base.I32_div_s(l1, x)
	y = n + 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ab + (n*-86400 + l1 + ac*3600 + ad*60)
	if x <= h {
		goto o
	}
	if 0 <= h {
		o = y
		i = h
		goto e
	}
	o = y - 1
	i = h + 86400
e:
	p = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = 12
	B = base.I32_div_s(z-13, A)
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = B + af
	ag = base.I32_div_s(C*1461+9788700, int32(4))
	D = 367
	ah = base.I32_div_s((z+B*-12)*D-D, A)
	ai = base.I32_div_s(C+6800, int32(100))
	aj = base.I32_div_s(ai*3, int32(-4))
	E = o + ae + ag + ah + aj - 32075
	if E < p {
		r = p
		goto f
	}
	F = E + 68569
	G = 2
	H = 146097
	I = base.I32_div_u_s(F<<(uint(G)%32), H)
	J = F - int32(uint32(I*H+3)>>(uint(G)%32))
	K = 4000
	L = base.I32_div_s(J*K+K, int32(1461001))
	ak = base.I32_div_s(L*1461, int32(-4))
	N = J + ak + 31
	O = N * 80
	P = base.I32_div_s(O, int32(26917))
	Q = I*100 + L + P
	if uint32(Q-14900) < 4294959196 {
		r = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q - 6800
	al = base.I32_div_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	q = 60
	R = base.I32_div_s(i, q)
	am = base.I32_rem_s(R, q)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	S = 1
	T = 2447
	U = base.I32_div_s(O, T)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + P*-12 + S
	*(*int32)(unsafe.Add(a, uint32(b))) = i - R*q
	an = base.I32_div_s(U*T, int32(-80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + N
	r = S
f:
	if r == 0 {
		s = j
		goto d
	}
	goto n
o:
	o = n + 1
	i = h - 86400
	goto e
a:
	m.StepsLeft = c
	return 0
}
func Fn7776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, g, e, o, p, h, i, q, r, s, j, t, f int32
	var d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	if l0 != 0 {
		goto c
	}
d:
	g = 0
e:
	m.StepsLeft = a - 1
	e = Fn6630(m, l0, c+12, l2, 12993512)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = l2 + (p - h)
	if 0 < i {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		g = 1
		goto e
	}
	goto d
b:
	m.StepsLeft = a
	return 0
f:
	d = 0
	goto a
i:
	if g != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6609(m, e, 12993512)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	d = f
	goto a
g:
	m.StepsLeft = a - 1
	q = Fn6630(m, e+200, c+12, i, 12978696)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = s
	goto h
j:
	d = 0
	goto a
}
func Fn8003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, g, o, p, q, r, h, i, s, t, j, k, u, v int32
	var l, e, w, x, y, f int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	g = 1
	if l1 == d {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn8543(m, l1, 8884058)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn8000(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	if q == i {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6619(m, h, 12998672, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if s == 0 {
		e = j
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn7996(m, 911, 16, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	if k == 0 {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	e = l
b:
	m.StepsLeft = a - 1
	Fn6388(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6609(m, h, 12998672)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = base.B2i32(y != 0)
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = v
	goto b
}
func Fn8036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, l, n, e, f, o, p, g, q, r, s, t int32
	var u, h, v, w, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8491359)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 101, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8491359)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	r = Fn8037(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+68))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return y
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(f == 0)|base.B2i32(e == f) != 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8491359)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 106, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, e, n, c, o, p, q, r, f, s, t, u int32
	var v, w, x, g, y, z, h, A, B, C int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8605568)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn8020(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = 0
	m.StepsLeft = a - 1
	s = Fn8041(m, q, c, r, f, f, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	g = 524304
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8605568)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, g, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8017(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn8017(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn8017(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
e:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	w = Fn8032(m, u, c, v, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	g = 123
	goto f
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, x, c, k, h, l, y, n, o, p, e, q, r, i, s, z int32
	var t, u, f, A, B, C, D, v, w, E, F, G, H, j, I, J int32
	var K, g int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if l0 == d {
		g = d
		goto b
	}
	if l2 != 0 {
		goto g
	}
	e = 0
h:
	q = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto c
	}
	i = l1
	s = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8762959, s)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	t = i + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		i = t
		s = u
		goto i
	}
c:
	f = 0
k:
	if e|f == 0 {
		g = q
		goto b
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn6689(m, f, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a - 1
	Fn6466(m, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6468(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto f
	}
	h = l1
	l = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn17663(m, 8415061, l)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto m
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto l
	}
f:
	p = 0
n:
	e = p
	goto h
m:
	p = h
	goto n
j:
	f = i
	goto k
d:
	if e == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn6689(m, e, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C == 0 {
		j = v
		goto e
	}
	w = v
p:
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	F = Fn7274(m, l0, E, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		g = q
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = H
	goto e
a:
	m.StepsLeft = a
	return 0
o:
	w = 0
	goto p
}
func Fn8123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, o, p, q, g, j, r, s, k, l, t, u, c, d int32
	var v, w, n, x, f int32
	e = 1
	switch l0 - e {
	case 0:
		goto e
	default:
		f = e
	case 3:
		goto f
	case 6, 7:
		goto g
	}
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8605364)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, d, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	f = c
	goto b
d:
	c = -2
	d = 147
	goto a
g:
	if l1 == 0 {
		goto d
	}
	k = -1
	l = 786691
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if t == 0 {
		c = k
		d = l
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if u != 0 {
		f = e
		goto b
	}
	c = k
	d = l
	goto a
f:
	if l1 == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 1 {
		goto d
	}
	g = 0
	j = 786691
	r = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if r == g {
		c = g
		d = j
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if s == 0 {
		c = g
		d = j
		goto a
	}
	f = e
	goto b
e:
	if l1 == 0 {
		goto d
	}
	h = -1
	i = 786691
	o = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if o == 0 {
		c = h
		d = i
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if p == 0 {
		c = h
		d = i
		goto a
	}
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, k, l, c, n, o, p, q, r, s, d int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn8123(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if e <= 0 {
		d = e
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	m.StepsLeft = a - 1
	c = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c <= 0 {
		d = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		d = c
	case 5:
		goto i
	}
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	f = l2 + 40
	j = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	k = Fn6537(m, f, 50, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = f
	goto c
g:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if i != 1 {
		goto c
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if h == 2 {
		goto d
	}
	goto c
e:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	r = Fn6532(m, q, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = r
	d = c
	goto a
h:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if p != 1 {
		d = c
		goto a
	}
	goto e
i:
	o = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if o == 2 {
		goto e
	}
	d = c
	goto a
}
func Fn8135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, f, h, i, j, k, l, e, n, o, p, q, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	f = Fn8123(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 2 {
		d = 0
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	}
c:
	m.StepsLeft = b - 1
	e = Fn8122(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.B2i32(l0 != 7)|base.B2i32(e <= 0) != 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	p = Fn6533(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + 40
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	k = Fn6530(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	goto c
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, l, u, v, w, x, y, z, A, B, d, f, C, g int32
	var D, n, o, E, p, q, F, r, G, s, H, h, i, j, k int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	switch l0 - 7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		k = e
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	*(*int32)(unsafe.Add(b, uint32(l2+i))) = h
	k = j
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	m.StepsLeft = a - 1
	x = Fn6708(m, w, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = A
	f = B
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	g = Fn6252(m, C)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	n = Fn6252(m, D)
	b = m.M
	a = m.StepsLeft
	if g != n {
		p = n
		goto h
	}
	o = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if E != 0 {
		d = d + o
		f = f + o
		goto g
	}
	p = g
h:
	if g-p != 0 {
		goto d
	}
	q = 1
	h = q
	i = 20
	j = q
	goto a
e:
	l = 0
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if v&6 == l {
		k = e
		goto c
	}
	h = l
	i = 4
	j = 1
	goto a
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, r, 8411398)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 524550, s, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = r
		i = 20
		j = 0
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, k, s, l, t, u, f, n, c, v, j, w, x, o, g, p int32
	var d, y, z, q, A, B, e, C, D, r, E, F, h, G, H, I int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	m.StepsLeft = a - 1
	k = Fn8205(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != 408 {
		goto g
	}
	m.StepsLeft = a - 1
	w = Fn7205(m, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if o == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if g == 0 {
		goto c
	}
	p = 0
	if g <= p {
		goto h
	}
	d = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[108])))
	if y == g {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[109])))
	if z == g {
		goto k
	}
	q = d + 16
	if q != 656 {
		d = q
		goto i
	}
	e = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	h = e
e:
	if h == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	G = Fn17670(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = G
	m.StepsLeft = a - 1
	H = Fn8122(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.StepsLeft = a
	return H
c:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = F
	goto e
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8668917)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 224, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
g:
	if k != 28 {
		goto m
	}
	m.StepsLeft = a - 1
	l = Fn8204(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)+36))
	f = u
o:
	if f == 0 {
		goto c
	}
	switch f - 1126 {
	case 0:
		n = 12977920
		goto f
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto t
	case 86:
		goto u
	case 87:
		goto v
	case 88:
		goto w
	case 89:
		goto x
	case 90:
		goto y
	case 91:
		goto z
	default:
	}
	switch f - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
t:
	c = 0
a:
	if c == 0 {
		goto D
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	j = v
E:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = j
	h = j
	goto e
n:
	f = 0
	goto o
f:
	c = n
	goto a
C:
	n = 12978284
	goto f
B:
	c = 12978256
	goto a
A:
	c = 12978228
	goto a
z:
	c = 12978200
	goto a
y:
	c = 12978172
	goto a
x:
	c = 12978144
	goto a
w:
	c = 12978116
	goto a
v:
	c = 12978088
	goto a
u:
	c = 12978060
	goto a
s:
	c = 12978032
	goto a
r:
	c = 12978004
	goto a
q:
	c = 12977976
	goto a
p:
	c = 12977948
	goto a
D:
	j = 0
	goto E
h:
	e = 0
	goto d
k:
	B = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[110])))
	e = B
	goto d
j:
	A = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[111])))
	e = A
	goto d
l:
	m.StepsLeft = a
	return 1
}
func Fn8263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d, b, h, e, i, j, f, n, k, o, l, p, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(g, uint32(l0)))
	switch l1 - 3 {
	case 0:
		f = 141
		goto b
	default:
	case 2:
		goto e
	}
	i = 157
	if b <= 256 {
		goto f
	}
	if base.B2i32(uint32(b-1094) < 6)|base.B2i32(uint32(b-672) < 4)|base.B2i32(b == 257) != 0 {
		c = d
		goto a
	}
	f = i
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	g = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8710620)
	g = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, f, l, l)
	g = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = k
a:
	m.StepsLeft = a
	return c
e:
	switch b - 672 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	if b != 64 {
		goto j
	}
	h = 51
k:
	e = h
d:
	if e != -1 {
		c = d
		goto a
	}
	f = 142
	goto b
i:
	e = 53
	goto d
h:
	e = 54
	goto d
g:
	e = 52
	goto d
j:
	h = -1
	goto k
l:
	if base.B2i32(b == 64)|base.B2i32(uint32(b-3) < 2) != 0 {
		c = d
		goto a
	}
	f = i
	goto b
f:
	j = b - 95
	if base.B2i32(22 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&4718593 == 0) != 0 {
		goto l
	}
	c = d
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn8268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, g, o, p, q, h, d, e, r, s, t, f int32
	var i, u, v int64
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8605408)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 920 {
		goto c
	}
	if h != 28 {
		f = -1
		goto b
	}
c:
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466653
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = v
	m.StepsLeft = b - 1
	s = Fn8385(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k&6 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn8321(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, l, n, o, p, q, r, e, s, t, u, v int32
	var w, x, y, z, A, f, B, g, C, c int32
	d = 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	y = Fn8320(m, v, l0+9, w, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, f, 8644398)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 166, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
d:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn7323(m, l0+9, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	o = Fn7293(m, k, l0+9, l, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8644398)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 166, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn7295(m, l0+9, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, o, f, p, g, q, r, s, h, t, i, u, j, v int32
	var k, w, l, x, y, z, A, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if r == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+88))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	z = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, l1, c+12, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, f, 8634625)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 218, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, h, 8634625)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 148, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, k, 8634625)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 144, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn8532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, d, r, s, i, t, u, j, v, w, x, f, e, k int32
	var l, n, o, y, z, p, g int32
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == h {
		g = h
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn8533(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 16 < uint32(d) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 4 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8622000)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 109, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = -1
g:
	if l != d {
		goto c
	}
	n = -1
	o = 0
	m.StepsLeft = a - 1
	y = Fn8507(m, l0, o, o, c, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	p = n
i:
	g = p
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	g = -1
	goto b
a:
	m.StepsLeft = a
	return 0
j:
	w = *(*int32)(unsafe.Add(b, uint32(i)+8))
	x = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(x)))
	if c == 0 {
		goto d
	}
	if f < d {
		goto k
	}
	e = d
l:
	k = 0
	if base.B2i32(e <= k)|base.B2i32(e == k) != 0 {
		goto d
	}
	base.MemoryCopy(m, c, w, e)
d:
	l = f
	goto g
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i != 0 {
		goto j
	}
	goto f
k:
	e = f
	goto l
h:
	p = d
	goto i
}
func Fn8687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, f, k, g, l, n, d, o, h, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if k&61440 != 4096 {
		d = 5
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if g == 0 {
		d = -1
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn6619(m, g, 13009892, c+8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d = 16
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	h = Fn8678(m, o, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < h {
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6388(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	i = 0
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	s = Fn6528(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn7382(m, l0, s, d, u, v, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		i = 1
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11710(m, y, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, d, o, e, p, h, i, q, r, s, t, u int32
	var v, w, x, y, z, g, A, B, C, D, E, f int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	d = 0
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = Fn6975(m, d, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	B = Fn6300(m, l0, 8986308)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn7652(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	k = Fn6300(m, l0, 8986308)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = base.B2i32(0 < k)
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	h = c + 8
	i = c + 4
	if h != 0 {
		goto f
	}
g:
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	s = Fn6296(m, l0, 8986308, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		g = d
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	v = Fn7152(m, l0, 8945554, u, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		g = d
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	y = Fn7152(m, l0, 8945548, x, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = base.B2i32(y != 0)
c:
	m.StepsLeft = a - 1
	Fn6974(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = g
	goto b
f:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(h))) = q
	goto g
h:
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(i))) = r
	goto i
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, g, B, h, i, d, j, C, k, l, n, D, E, F, o int32
	var e, G, s, H, t, f, u, I, J, K, L, v, p, N, w, q int32
	var x, r, y, z int32
	if l2 == -1 {
		goto d
	}
	c = l2
e:
	if l0 != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(b, _consts[112]))
	if g != 0 {
		goto h
	}
	i = 15
i:
	d = i
	j = i<<2 + 13011820
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= 15 {
		goto k
	}
	k = *(*int32)(unsafe.Add(b, _consts[112]))
	l = d - 16
	n = 0
	if base.B2i32(k == n)|base.B2i32(l < n) != 0 {
		o = n
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(k)))
	if D <= l {
		o = 0
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(k)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+l<<2)))
	o = F
a:
	e = o
l:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if G&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	H = Fn17670(m, s)
	b = m.M
	a = m.StepsLeft
	if H != c {
		goto b
	}
	t = 0
	if c == t {
		goto m
	}
	f = t
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = s + f
	I = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	m.StepsLeft = a - 1
	J = Fn6252(m, I)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*int8)(unsafe.Add(b, uint32(l1+f))))
	m.StepsLeft = a - 1
	L = Fn6252(m, K)
	b = m.M
	a = m.StepsLeft
	v = J - L
	if v != 0 {
		q = v
		goto c
	}
	p = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if N == p {
		q = p
		goto c
	}
	w = f + 1
	if uint32(w) < uint32(c) {
		f = w
		goto n
	}
	q = p
c:
	x = q
o:
	if x == 0 {
		z = e
		goto p
	}
b:
	r = 1
	y = d - r
	if uint32(r) < uint32(y+r) {
		d = y
		j = j - 4
		goto j
	}
q:
	z = 0
p:
	m.StepsLeft = a
	return z
d:
	m.StepsLeft = a - 1
	A = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	c = A
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto g
h:
	if g == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	h = B
s:
	if h < -14 {
		goto q
	}
	i = h + 15
	goto i
r:
	h = -1
	goto s
k:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	e = C
	goto l
m:
	x = 0
	goto o
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, t, i, u, n, o, v, p, e, d, w, x, y, z, A int32
	var B, C, D, j, g, k, E, l, F, q, r, G, s, H, I, J int32
	var K, L, N, c int32
	f = l1
	h = 8800028
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	i = Fn6252(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	n = Fn6252(m, u)
	b = m.M
	a = m.StepsLeft
	if i != n {
		p = n
		goto d
	}
	o = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if v != 0 {
		f = f + o
		h = h + o
		goto c
	}
	p = i
d:
	if i-p == 0 {
		goto e
	}
	j = 0
	g = l1
	k = 8813451
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	l = Fn6252(m, E)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	q = Fn6252(m, F)
	b = m.M
	a = m.StepsLeft
	if l != q {
		s = q
		goto g
	}
	r = 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G != 0 {
		g = g + r
		k = k + r
		goto f
	}
	s = l
g:
	if l-s != 0 {
		c = j
		goto a
	}
	m.StepsLeft = a - 1
	H = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 13024912, l3)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = j
		goto a
	}
	m.StepsLeft = a - 1
	J = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 13025112, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = j
		goto a
	}
	m.StepsLeft = a - 1
	L = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 13025312, l3)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = base.B2i32(L != 0)
a:
	m.StepsLeft = a
	return c
e:
	e = 0
	d = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, d+13011920, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	y = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, d+13012140, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	A = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, d+13012360, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = e
		goto a
	}
	if d == 12320 {
		goto i
	}
	m.StepsLeft = a - 1
	C = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, d+13012580, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = e
		goto a
	}
	d = d + 880
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 1
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, G, H, I, J, K, L, q, N, O, c, r, d, s, e int32
	var t, f, P, g, Q, u, R, S, v, T, U, w, V, W, h, i int32
	var j, x, k, l, y, z, X, Y, A, n, B, C, D, Z, aa, E int32
	var ab, ac, ad, ae, af, ag, ah, o int32
	p = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	G = F&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(G)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	ag = Fn8978(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
b:
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	H = Fn8879(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		o = p
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if J != l2 {
		goto h
	}
	if l6 == 0 {
		goto i
	}
j:
	c = int32(uint32(l2) >> 1)
	r = l1 + c
	d = 0
	if c == d {
		goto k
	}
	s = c & 3
	if 4 <= uint32(c) {
		goto l
	}
	j = d
	x = d
m:
	k = l1 + j
	l = r + j
	y = x
	z = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	A = X ^ Y | y
	n = 1
	B = z - n
	if B != 0 {
		k = k + n
		l = l + n
		y = A
		z = B
		goto n
	}
	C = A
o:
	D = C & 255
p:
	if D != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8534867)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 149, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444223)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, q, q)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	m.StepsLeft = a - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		o = p
		goto b
	}
	goto g
i:
	O = *(*int32)(unsafe.Add(b, _consts[113]))
	if O != 0 {
		goto c
	}
	goto j
k:
	D = 0
	goto p
l:
	e = d
	t = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l1 + e
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = r + e
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f+u))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g+u))))
	v = 2
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f+v))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g+v))))
	w = 3
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f+w))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g+w))))
	h = t | (P ^ Q) | (R ^ S) | (T ^ U) | (V ^ W)
	i = e + 4
	if c&-4 != i {
		e = i
		t = h
		goto q
	}
	if s == 0 {
		C = h
		goto o
	}
	j = i
	x = h
	goto m
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, n, o, i, p, j, k, q, l, r, s, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if f == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+628))
	e = 0
	if base.B2i32(g == e)|base.B2i32(uint32(l5) < 16)|(base.B2i32(l4 == e)|base.B2i32(l1 == e)) != 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if h&4 == 0 {
		d = c
		goto a
	}
	if 16777217 <= uint32(l5) {
		goto d
	}
	j = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+640))
	if k != 0 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	r = Fn8968(m, l0+624, j, l4, l1, l5, int32(uint32(h)>>(uint(l)%32))&l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = c
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	d = 1
a:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8533083)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 148, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, f, g, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, n, d, o, p, q, r, s, t int32
	var u, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	g = f&254 | l6
	*(*uint8)(unsafe.Add(b, uint32(l0)+52)) = uint8(g)
	if l3 != 0 {
		goto b
	}
c:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	t = Fn9084(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
f:
	m.StepsLeft = a
	return e
b:
	if uint32(l4-129) <= 4294967167 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l4
	if l4 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 1
	goto c
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444435)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 109, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, l0+53, l3, l4)
	goto i
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k != l2 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = 0
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	goto e
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444435)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, f int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = g&-2 | l6
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(c)
	if l3 != 0 {
		goto b
	}
c:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	v = Fn9114(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
f:
	m.StepsLeft = a
	return f
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 15-h != l4 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
i:
	l = c | 4
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(l)
	goto c
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444444)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 109, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, l0+24, l3, l4)
	goto i
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n != l2 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		f = 0
		goto f
	}
	goto e
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444444)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, h, D, p, i, q, E, r, s, e, j, F, G, H, I int32
	var f, k, J, l, K, t, u, L, v, N, g, n, O, o, P, w int32
	var x, Q, y, z, A, R, S, B, T, d int32
	C = m.G0
	c = C - 16
	m.G0 = c
	h = 1
	if l1 == 0 {
		d = h
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		d = h
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	i = l1
	q = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn17663(m, 8705392, q)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto f
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto e
	}
c:
	e = 0
g:
	if e == 0 {
		d = h
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	F = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if F != 4 {
		d = j
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn6708(m, e, c+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = I
	k = 8825817
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	l = Fn6252(m, J)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	t = Fn6252(m, K)
	b = m.M
	a = m.StepsLeft
	if l != t {
		v = t
		goto j
	}
	u = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if L != 0 {
		f = f + u
		k = k + u
		goto i
	}
	v = l
j:
	if l-v != 0 {
		goto k
	}
	z = 0
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+384)) = z
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	e = i
	goto g
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8481889)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, A, B, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = j
		goto a
	}
b:
	m.StepsLeft = a
	return 0
h:
	A = 103
	goto d
k:
	N = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = N
	n = 8819142
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	o = Fn6252(m, O)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	w = Fn6252(m, P)
	b = m.M
	a = m.StepsLeft
	if o != w {
		y = w
		goto n
	}
	x = 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if Q != 0 {
		g = g + x
		n = n + x
		goto m
	}
	y = o
n:
	if o-y == 0 {
		z = 1
		goto l
	}
	A = 104
	goto d
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var h, ad, ae, g, C, D, af, E, ag, F, ah, bb, bc, bd, be, bf int32
	var ai, e, aj, ak, al, am, an, ao, ap, aq, i, G, H, ar, j, k int32
	var as, I, J, at, K, au, L, av, aw, ax, l, n, o, ay, N, O int32
	var az, P, aA, Q, aB, bg, bh, bi, bj, bk, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, p, R, S, aL, q, r, aM, T, U, aN, V, aO int32
	var W, aP, aQ, aR, aS int32
	var aT, X, aU, Y, s, bl, bm, bn, aV, c, aW, aX, Z, t, u, v int64
	var w, aY, aZ, a0, a1, a2, aa, a3, ab, x, bo, bp, bq, a4, d, a5 int64
	var a6, ac, y, z, A, B, a7, a8, a9, ba int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if h != 0 {
		goto a
	}
	l = l1
	n = l2
b:
	o = n & 15
	if 16 <= uint32(n) {
		goto c
	}
	aS = l
d:
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
		m.StepsLeft = b
		return
	}
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = o
	m.StepsLeft = b
	return
g:
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l2 + h
	m.StepsLeft = b
	return
a:
	ad = l0 + 208
	ae = ad + h
	g = 16 - h
	if uint32(l2) < uint32(g) {
		goto g
	}
	if g != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = 2
	af = int32(uint32(C)>>(uint(D)%32)) + C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(uint32(E)>>(uint(D)%32)) + E
	aT = base.I64_extend_i32_u(ag)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = int32(uint32(F)>>(uint(D)%32)) + F
	X = base.I64_extend_i32_u(ah)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = base.I64_extend_i32_u(E)
	Y = base.I64_extend_i32_u(C)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = base.I64_extend_i32_u(ai)
	e = ad
	aj = 16
	ak = bc
	al = bf
	am = bd
	an = bb
	ao = be
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(e+12))))
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(e+8))))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = al + ap
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	aV = base.I64_extend_i32_u(base.B2i32(uint32(aq) < uint32(ap))) + (bn + base.I64_extend_i32_u(ao))
	c = 32
	aW = bm + base.I64_extend_i32_u(am) + int64(uint64(aV)>>(uint(c)%64))
	aX = bl + base.I64_extend_i32_u(ak) + int64(uint64(aW)>>(uint(c)%64))
	i = base.I32_wrap_i64(int64(uint64(aX)>>(uint(c)%64))) + (1 + an)
	Z = 4294967295
	t = aV & Z
	u = base.I64_extend_i32_u(aq)
	v = aW & Z
	w = aX & Z
	aY = t*X + u*s + v*aT + w*base.I64_extend_i32_u(af)
	aZ = base.I64_extend_i32_u(i*af) + (t*s + u*Y + v*X + w*aT + int64(uint64(aY)>>(uint(c)%64)))
	a0 = base.I64_extend_i32_u(i*ag) + (t*Y + u*aU + v*s + w*X) + int64(uint64(aZ)>>(uint(c)%64))
	a1 = base.I64_extend_i32_u(i*ah) + (t*aU + u*base.I64_extend_i32_u(F) + v*Y + w*s) + int64(uint64(a0)>>(uint(c)%64))
	G = i*ai + base.I32_wrap_i64(int64(uint64(a1)>>(uint(c)%64)))
	H = int32(uint32(G)>>2) + G&-4
	ar = base.I32_wrap_i64(aY)
	j = H + ar
	k = 31
	as = base.I32_wrap_i64(aZ)
	I = int32(uint32(j^H|(H^ar)^j)>>(uint(k)%32)) + as
	J = -1
	at = base.I32_wrap_i64(a0)
	K = int32(uint32((I^J)&as)>>(uint(k)%32)) + at
	au = base.I32_wrap_i64(a1)
	L = int32(uint32((K^J)&at)>>(uint(k)%32)) + au
	av = int32(uint32((L^J)&au)>>(uint(k)%32)) + G&3
	aw = 16
	ax = aj - aw
	if 15 < uint32(ax) {
		e = e + aw
		aj = ax
		ak = L
		al = j
		am = K
		an = av
		ao = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	l = l1 + g
	n = l2 - g
	goto b
j:
	base.MemoryCopy(m, ae, l1, g)
	goto k
c:
	ay = n & -16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = 2
	az = int32(uint32(N)>>(uint(O)%32)) + N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = int32(uint32(P)>>(uint(O)%32)) + P
	a2 = base.I64_extend_i32_u(aA)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aB = int32(uint32(Q)>>(uint(O)%32)) + Q
	aa = base.I64_extend_i32_u(aB)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = base.I64_extend_i32_u(P)
	ab = base.I64_extend_i32_u(N)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = base.I64_extend_i32_u(aC)
	f = l
	aD = ay
	aE = bh
	aF = bk
	aG = bi
	aH = bg
	aI = bj
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(f+12))))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(f+8))))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = aF + aJ
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(f+4))))
	a4 = base.I64_extend_i32_u(base.B2i32(uint32(aK) < uint32(aJ))) + (bq + base.I64_extend_i32_u(aI))
	d = 32
	a5 = bp + base.I64_extend_i32_u(aG) + int64(uint64(a4)>>(uint(d)%64))
	a6 = bo + base.I64_extend_i32_u(aE) + int64(uint64(a5)>>(uint(d)%64))
	p = base.I32_wrap_i64(int64(uint64(a6)>>(uint(d)%64))) + (1 + aH)
	ac = 4294967295
	y = a4 & ac
	z = base.I64_extend_i32_u(aK)
	A = a5 & ac
	B = a6 & ac
	a7 = y*aa + z*x + A*a2 + B*base.I64_extend_i32_u(az)
	a8 = base.I64_extend_i32_u(p*az) + (y*x + z*ab + A*aa + B*a2 + int64(uint64(a7)>>(uint(d)%64)))
	a9 = base.I64_extend_i32_u(p*aA) + (y*ab + z*a3 + A*x + B*aa) + int64(uint64(a8)>>(uint(d)%64))
	ba = base.I64_extend_i32_u(p*aB) + (y*a3 + z*base.I64_extend_i32_u(Q) + A*ab + B*x) + int64(uint64(a9)>>(uint(d)%64))
	R = p*aC + base.I32_wrap_i64(int64(uint64(ba)>>(uint(d)%64)))
	S = int32(uint32(R)>>2) + R&-4
	aL = base.I32_wrap_i64(a7)
	q = S + aL
	r = 31
	aM = base.I32_wrap_i64(a8)
	T = int32(uint32(q^S|(S^aL)^q)>>(uint(r)%32)) + aM
	U = -1
	aN = base.I32_wrap_i64(a9)
	V = int32(uint32((T^U)&aM)>>(uint(r)%32)) + aN
	aO = base.I32_wrap_i64(ba)
	W = int32(uint32((V^U)&aN)>>(uint(r)%32)) + aO
	aP = int32(uint32((W^U)&aO)>>(uint(r)%32)) + R&3
	aQ = 16
	aR = aD - aQ
	if 15 < uint32(aR) {
		f = f + aQ
		aD = aR
		aE = W
		aF = q
		aG = V
		aH = aP
		aI = T
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aS = l + ay
	goto d
h:
	base.MemoryCopy(m, ae, l1, l2)
	goto i
e:
	base.MemoryCopy(m, l0+208, aS, o)
	goto f
}
func Fn9345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, e, o, p, f, q, r, h, s, t int32
	var u int32
	var d, v, w int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	k = j & 252
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = v
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	g = l0 + 128
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n&2 != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	q = Fn9331(m, g, f, f, c, 16, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = q
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = s
	w = *(*int64)(unsafe.Add(a, uint32(l0)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+620)) = w
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	u = t | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(u)
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	e = 0
	m.StepsLeft = b - 1
	o = Fn9329(m, g, e, e, c, 16, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = o
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, d, l, n, o, p, f, g, q, c, r, h int32
	_ = o
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	if e != 0 {
		goto d
	}
	f = l1
	g = l2
e:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+384))
	m.StepsLeft = a - 1
	c = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	if c == 0 {
		h = c
		goto c
	}
	base.MemoryCopy(m, l0+200, f+g-c, c)
	h = c
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+376)) = h
a:
	m.StepsLeft = a
	return 1
d:
	i = l0 + 200
	j = i + e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+368))
	d = k - e
	if uint32(l2) < uint32(d) {
		goto f
	}
	if d != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+384))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+376)) = 0
	f = l1 + d
	g = l2 - d
	goto e
f:
	if l2 != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	h = l + l2
	goto c
i:
	base.MemoryCopy(m, j, l1, l2)
	goto j
g:
	base.MemoryCopy(m, j, l1, d)
	goto h
b:
	m.StepsLeft = a
	return 0
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, g, d, l, h, n, o, i, e, j, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+224))
	c = 128 - f
	if uint32(l2) <= uint32(c) {
		i = l1
		e = l2
		j = f
	} else {
		if f != 0 {
			k = l0 + 96
			if c != 0 {
				base.MemoryCopy(m, f+k, l1, c)
			} else {
			}
			m.StepsLeft = a - 1
			Fn9446(m, l0, k, 128)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+224)) = 0
			g = l1 + c
			d = l2 - c
		} else {
			g = l1
			d = l2
		}
		if uint32(d) < 129 {
			i = g
			e = d
			j = 0
		} else {
			l = d & 127
			if l != 0 {
				h = l
			} else {
				h = 128
			}
			n = d - h
			m.StepsLeft = a - 1
			Fn9446(m, l0, g, n)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(l0)+224))
			i = g + n
			e = h
			j = o
		}
	}
	if e != 0 {
		base.MemoryCopy(m, l0+j+96, i, e)
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+224))
	*(*int32)(unsafe.Add(b, uint32(l0)+224)) = p + e
	m.StepsLeft = a
	return 1
}
func Fn9500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, e, g, f, h, j, k, l, n, o, p int32
	var q int64
	c = l1 + 28
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	i = 128
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(i)
	e = d + 1
	if uint32(e) < 57 {
		f = e
	} else {
		g = 63 - d
		if g != 0 {
			base.MemoryFill(m, c+e, int32(0), g)
		} else {
		}
		m.StepsLeft = b - 1
		Fn9499(m, l1, c, 1)
		a = m.M
		b = m.StepsLeft
		f = 0
	}
	h = 56 - f
	if h != 0 {
		base.MemoryFill(m, c+f, int32(0), h)
	} else {
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+84)) = q
	m.StepsLeft = b - 1
	Fn9499(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	m.StepsLeft = b - 1
	Fn6378(m, c, 64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	m.StepsLeft = b
	return 1
}
func Fn9536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, y, j, z, k, f, l, A, n, o, p, q, B, C, r int32
	var D, s, E, F, t, G, u, g, v, H, w, x, c, I, J, K int32
	var L, h, N, O, P, Q, R, d int32
	e = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = y
g:
	if l1 == 0 {
		d = e
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		d = e
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	f = l1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn17663(m, 8533467, l)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto i
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto h
	}
c:
	p = 0
j:
	if p == 0 {
		goto d
	}
	q = l0 + 8
	m.StepsLeft = a - 1
	B = Fn8845(m, q, l1, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)+16))
	s = D & 983047
m:
	if s == 2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8482469)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 125, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	j = 0
	goto g
b:
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto e
	}
	g = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn17663(m, 8404677, v)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto o
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto n
	}
e:
	c = 0
p:
	if c == 0 {
		d = e
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if I != 5 {
		goto q
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = l0 + 8
	N = *(*int32)(unsafe.Add(b, uint32(h)))
	O = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	P = Fn9531(m, J, K, L, N, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8843(m, h)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = P
	goto b
i:
	p = f
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
l:
	s = 0
	goto m
o:
	c = g
	goto p
q:
	m.StepsLeft = a
	return 0
}
func Fn9602(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8846(m, l0+8)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11710(m, h, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11710(m, j, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn11712(m, l, n, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11712(m, p, q, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn11712(m, s, t, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9670(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6985(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11712(m, h, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11712(m, k, l, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11712(m, o, p, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11712(m, r, s, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	d = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 32
	m.StepsLeft = b - 1
	Fn11710(m, l0, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn9707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, v, j, w, x, y, k, d, l, z, n, o, e, p, A int32
	var B, C, D, E, q, f, r, F, s, t, g, u, G, H, I, J int32
	var K, c int32
	h = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = v
g:
	if l1 == 0 {
		c = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn8845(m, l0+4, l1, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	d = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8404677, l)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	n = d + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		d = n
		l = o
		goto i
	}
c:
	e = 0
k:
	if e != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	f = l1
	r = q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn17663(m, 8442268, r)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto o
	}
	s = f + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		f = s
		r = t
		goto n
	}
d:
	g = 0
p:
	if g != 0 {
		goto q
	}
e:
	c = 1
b:
	m.StepsLeft = a
	return c
f:
	j = 0
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
j:
	e = d
	goto k
l:
	p = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11712(m, A, B, 8986334, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	m.StepsLeft = a - 1
	D = Fn6694(m, e, l0+16, 0, l0+20)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = p
		goto b
	}
	goto m
o:
	g = f
	goto p
q:
	u = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11712(m, G, H, 8986334, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	m.StepsLeft = a - 1
	J = Fn6694(m, g, l0+24, 0, l0+28)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = u
		goto b
	}
	goto e
	goto e
}
func Fn9720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, q, e, f, g, h, r, i, j, s, t, u, v, k, l int32
	var w, n, o, x, y, z, p, A int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j != 0 {
		goto d
	}
	k = i
	l = c
e:
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	e = q
g:
	f = *(*int32)(unsafe.Add(b, _consts[114]))
	if f == 0 {
		goto h
	}
	h = f
i:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, e, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
j:
	m.StepsLeft = a
	return
f:
	e = 0
	goto g
h:
	g = *(*int32)(unsafe.Add(b, _consts[115]))
	if g == 0 {
		goto j
	}
	h = g
	goto i
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8436686)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 182, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = u
	l = v
	goto e
}
func Fn9748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, i, j, n, g, e, o, p, q, r, k, h, f, s, t, u int32
	var v, l, d, w int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == c {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n != 1 {
		m.StepsLeft = b
		return 0
	}
b:
	g = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = g + i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	if o != 0 {
		d = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+21))))
	if p != 0 {
		d = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+22))))
	if q != 0 {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e+23))))
	if r != 0 {
		d = c
		goto a
	}
	k = g + 4
	if k != 64 {
		g = k
		goto c
	}
	h = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = h + i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if s != 0 {
		d = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if t != 0 {
		d = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+86))))
	if u != 0 {
		d = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if v != 0 {
		d = c
		goto a
	}
	l = h + 4
	if l != 64 {
		h = l
		goto d
	}
	d = 1
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
	}
e:
	m.StepsLeft = b
	return d
	goto e
}
func Fn9783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, c, l, y, z, A, n, B, o, f, p, C, q, r, g int32
	var D, E, F, s, h, t, G, u, v, i, j, w, H, I, J, K int32
	var L, N, d, O, e int32
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	m.StepsLeft = a - 1
	y = Fn9726(m, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = k
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A != 0 {
		e = 1
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		goto h
	}
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	f = l1
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn17663(m, 8560189, p)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto k
	}
	q = f + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		f = q
		p = r
		goto j
	}
d:
	g = 0
l:
	if g == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)+24))
	m.StepsLeft = a - 1
	E = Fn6676(m, g, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	d = 0
c:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		e = d
		goto b
	}
	e = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
h:
	B = *(*int32)(unsafe.Add(b, uint32(n)))
	if base.B2i32(B == 1) == 0 {
		e = 0
		goto b
	}
	goto i
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto f
	}
	h = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn17663(m, 8533467, t)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto n
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto m
	}
f:
	i = 0
o:
	if i != 0 {
		goto p
	}
g:
	m.StepsLeft = a - 1
	L = Fn9725(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto c
k:
	g = f
	goto l
n:
	i = h
	goto o
p:
	j = 0
	w = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if w == j {
		d = j
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn8542(m, w)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn6695(m, i, H)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = j
		goto c
	}
	goto g
	goto g
}
func Fn9838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, o, P, p, q, f, r, Q, s, R, S, t, g, u int32
	var T, v, w, h, x, U, y, z, A, B, V, W, C, X, Y, D int32
	var i, E, Z, F, G, j, H, aa, ab, I, ac, ad, J, k, K, ae int32
	var L, N, c, af, ag, O, ah, ai, aj, ak, al, l int32
	d = 0
	if base.B2i32(l1 == d)|0 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto b
	}
	e = l1
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn17663(m, 8466905, o)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto j
	}
	p = e + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		e = p
		o = q
		goto i
	}
b:
	f = 0
k:
	if f == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Q = Fn6465(m, r)
	b = m.M
	a = m.StepsLeft
	s = Q
n:
	m.StepsLeft = a - 1
	R = Fn6676(m, f, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		m.StepsLeft = a
		return 0
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto c
	}
	g = l1
	u = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn17663(m, 8466805, u)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto p
	}
	v = g + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		g = v
		u = w
		goto o
	}
c:
	h = 0
q:
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if y != 0 {
		goto s
	}
	z = -1
t:
	A = z
u:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	V = Fn6465(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn6493(m, V, A)
	b = m.M
	a = m.StepsLeft
	C = W
w:
	m.StepsLeft = a - 1
	X = Fn6676(m, h, C)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
j:
	f = e
	goto k
m:
	s = -1
	goto n
a:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto e
	}
	i = l1
	E = D
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn17663(m, 8633717, E)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto y
	}
	F = i + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		i = F
		E = G
		goto x
	}
e:
	j = 0
z:
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if H == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	aa = Fn6465(m, H)
	b = m.M
	a = m.StepsLeft
	ab = base.I32_div_s(aa+7, int32(8))
	I = ab
B:
	m.StepsLeft = a - 1
	ac = Fn6676(m, j, I)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
p:
	h = g
	goto q
r:
	m.StepsLeft = a - 1
	U = Fn6465(m, x)
	b = m.M
	a = m.StepsLeft
	A = U
	goto u
s:
	z = y
	goto t
v:
	C = -1
	goto w
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto g
	}
	k = l1
	K = J
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn17663(m, 8402159, K)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto D
	}
	L = k + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		k = L
		K = N
		goto C
	}
g:
	c = 0
E:
	if c != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	ai = Fn8117(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		l = d
		goto h
	}
	m.StepsLeft = a - 1
	ak = Fn8118(m, l0, 0, l1, 1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = base.B2i32(ak != 0)
h:
	m.StepsLeft = a
	return l
y:
	j = i
	goto z
A:
	I = -1
	goto B
D:
	c = k
	goto E
F:
	af = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if af != 5 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	O = Fn7240(m, l0, c+8, ag, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = O
	if O == 0 {
		l = d
		goto h
	}
	goto G
H:
	m.StepsLeft = a
	return 0
}
func Fn9901(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn11712(m, c, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn8016(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6468(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn6468(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn6468(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn6468(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn6468(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, s, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11710(m, u, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11710(m, w, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11710(m, y, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11710(m, A, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11710(m, C, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11710(m, E, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, e, h, f, s, i, t, g, j, u, k, l int32
	var v, n, w, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	m.StepsLeft = b - 1
	q = Fn6657(m, l1, 192, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	if q != 0 {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = 1
			h = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + e
			f = l0 + d
			s = *(*int32)(unsafe.Add(a, uint32(f+12)))
			i = *(*int32)(unsafe.Add(a, uint32(f+8)))
			t = *(*int32)(unsafe.Add(a, uint32(f)))
			g = 4
			j = *(*int32)(unsafe.Add(a, uint32(f+g)))
			u = t | j<<6
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
			k = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + e
			l = 2
			v = i<<(uint(g)%32) | int32(uint32(j)>>(uint(l)%32))
			*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(v)
			n = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + e
			w = s<<(uint(l)%32) | int32(uint32(i)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
			if uint32(d) < 1008 {
				d = d + 16
				continue
			}
			break
			break
		}
		o = e
	} else {
		o = 0
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn10006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, d, l, e, n, f, o, p, g, q, r, s int32
	var t int32
	c = 0
	if l0 == c {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if i != 0 {
		goto a
	}
	if l5 != 0 {
		goto d
	}
e:
	if l4 != 32 {
		goto f
	}
	d = 0
g:
	if d != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if l != 0 {
		goto a
	}
	if l5 != 0 {
		goto h
	}
i:
	if l3 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn6268(m, l3, l4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = f
	if f != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	g = p
j:
	m.StepsLeft = b - 1
	Fn11710(m, g, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn11710(m, r, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = (t | l1) & (l2 ^ -1)
	m.StepsLeft = b
	return 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if l6 != k {
		goto a
	}
	goto e
f:
	d = l3
	goto g
h:
	m.StepsLeft = b - 1
	e = Fn6268(m, l5, l6)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e
	if e == 0 {
		g = c
		goto j
	}
	goto i
b:
	m.StepsLeft = b
	return 0
}
func Fn10090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, j, c, x, k, y, z, A, B, l, C, D, E, n, d, f int32
	var F, g, G, o, p, H, q, I, e, h, J, i, K, r, s, L int32
	var t, u, v int32
	if l0 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = w
d:
	m.StepsLeft = a - 1
	c = Fn10066(m, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	v = 0
f:
	m.StepsLeft = a
	return v
c:
	j = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	k = Fn8062(m, l0, 8657194, 8588507)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8063(m, l0, 8743453)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if z != 0 {
		goto g
	}
	l = 0
h:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = B&-9 | l
	m.StepsLeft = a - 1
	C = Fn8063(m, l0, 8743415)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if C != 0 {
		goto i
	}
	n = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = E&-5 | n
	d = k
	f = 8588507
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	g = Fn6252(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn6252(m, G)
	b = m.M
	a = m.StepsLeft
	if g != o {
		q = o
		goto l
	}
	p = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H != 0 {
		d = d + p
		f = f + p
		goto k
	}
	q = g
l:
	if g-q == 0 {
		goto m
	}
	e = k
	h = 8717133
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn6252(m, J)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6252(m, K)
	b = m.M
	a = m.StepsLeft
	if i != r {
		t = r
		goto o
	}
	s = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if L != 0 {
		e = e + s
		h = h + s
		goto n
	}
	t = i
o:
	u = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if i-t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = u & -4
b:
	v = c
	goto f
g:
	l = 8
	goto h
i:
	n = 4
	goto j
m:
	I = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = I | 1
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = u | 2
	goto b
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, d, k, l, n, o, p, f, q, r, s, t, u, g, h int32
	var i, v, w, x, y, z, A, B, c int32
	_ = q
	e = 0
	j = m.G0
	d = j - 80
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == 16384 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn10276(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	m.G0 = d + 80
	m.StepsLeft = a
	return c
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	t = Fn8407(m, s, l4, l5)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		c = e
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if h == g {
		c = e
		goto b
	}
	i = d + 16
	m.StepsLeft = a - 1
	v = Fn8409(m, h, i, d+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn10276(m, l0, l1, l2, l3, i, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if l == 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn7259(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if f != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	c = 1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	q = Fn8546(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, q, d, g, r, s, t, u, v, w, x, y, i, j int32
	var z, k, l, h, n, A, B, C, e int32
	var o, D, E int64
	f = 0
	p = m.G0
	c = p - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 32768 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if i != 0 {
		goto d
	}
	h = f
e:
	if l4 != h {
		goto f
	}
	n = 0
g:
	if n != 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	B = Fn7261(m, l3, l4, l1, l2, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = B
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8654161
	g = c + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	D = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = E
	m.StepsLeft = b - 1
	s = Fn10279(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	m.StepsLeft = b - 1
	v = Fn8407(m, u, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v <= 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn10280(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	j = Fn8546(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 0
	if k < j {
		goto h
	}
	l = k
i:
	h = l
	goto e
h:
	l = j
	goto i
f:
	n = h
	goto g
}
func Fn10339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, g, k, l, h, n, o, p, i, q, r, d, e int32
	f = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	if base.I32_popcnt(l1) != 1 {
		goto e
	}
	switch base.I32_ctz(l1) - 4 {
	case 0, 10:
		goto f
	case 1, 11:
		d = f
		goto b
	case 2, 6, 9:
		g = f
		goto c
	default:
	case 5, 8:
		goto g
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, i, 8452727)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786691, 8756385, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = i
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	e = 1
	goto d
f:
	d = 1
	goto b
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if k&61440 != 4096 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, h, 8452727)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn11704(m, 57, 178, 8756393, c+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = h
	goto d
g:
	g = 1
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, q, r, h, s, t int32
	var u, v, w, x, y, z, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i&32 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 32768 {
		goto d
	}
	m.StepsLeft = a - 1
	y = Fn10352(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8400122)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 239, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn10350(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		d = c
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if g&8 == 0 {
		goto e
	}
	t = g & 223
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn8407(m, f, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn10351(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8646721)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 240, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10586(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, p, g, e, q, h, f, r, s, i, j, k, t, l int32
	var n, u, v, w, x, y, z int32
	d = 0
	m.StepsLeft = b - 1
	c = Fn11707(m, 16, 8986334, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	l = 0
e:
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn11710(m, n, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6985(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn10041(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto f
	}
	h = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto h
	}
	i = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto j
	}
c:
	l = c
	goto e
f:
	m.StepsLeft = b - 1
	e = Fn6265(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		n = d
		goto b
	}
	h = e
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = s
	goto i
j:
	m.StepsLeft = b - 1
	k = Fn8619(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k == 0 {
		n = h
		goto b
	}
	goto c
	goto c
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, d, p, c, q, i, r, s, t, u, v, j, w, e, x int32
	var k, l, n, f, y, z, g int32
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	m.StepsLeft = a - 1
	c = Fn7380(m, d+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(i == 408)|base.B2i32(i == 1172) == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn8205(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 408 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn8200(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	f = n
c:
	m.StepsLeft = a - 1
	Fn8196(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	g = f
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn8196(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8434162)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 142, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
f:
	n = e
	goto g
}
func Fn11217(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, e, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_ = y
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	m.StepsLeft = a
	return 1
d:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	y = Fn6285(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a - 1
	Fn11216(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11710(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if p != 1 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
g:
	d = l0 + 12
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn17682(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn17682(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn17497(m, h)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn17682(m, l)
	b = m.M
	a = m.StepsLeft
	switch k + 1 {
	case 0, 1:
		goto j
	default:
	}
c:
	*(*int32)(unsafe.Add(b, _consts[66])) = 28
j:
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn7357(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11710(m, s, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11710(m, u, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, h, i, j, f, k, l, n, g, o, p, q, r, s, t int32
	var u, v, w, d int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	h = e&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(h)
	if l3 != 0 {
		goto d
	}
	if e&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	v = Fn8863(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	i = Fn8879(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	d = c
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if k != l2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	u = t | 8
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(u)
	goto f
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8444264)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, w, x, y, j, z, A, c, k, l, h, B, g, C, n int32
	var o, p, D, e, E, F, G, H, I, J, q, K, i, L int32
	var r, s, t, N, O, P, u, Q, R, v int64
	_ = E
	f = 0
	m.StepsLeft = b - 1
	d = Fn6715(m, f, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	A = m.G0
	c = A - 32
	m.G0 = c
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = 16
	h = c + l
	B = m.G0
	g = B - l
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	n = Fn17498(m, C, 1, g+8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	r = *(*int64)(unsafe.Add(a, uint32(g)+8))
	s = 1000000000
	t = base.I64_div_u_s(r, s)
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	N = r - t*s
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(N)
	p = o
f:
	m.G0 = g + 16
	if p == 0 {
		goto g
	}
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = 1000000000
	m.StepsLeft = b - 1
	E = Fn17498(m, 0, u, e+8)
	a = m.M
	b = m.StepsLeft
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	R = base.I64_div_u_s(Q, u)
	m.G0 = e + 16
	v = R
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	m.StepsLeft = b - 1
	F = Fn6720(m, d, c, 16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = c + 32
	if F == 0 {
		i = f
		goto b
	}
	if l3 != 0 {
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	i = J
b:
	m.StepsLeft = b - 1
	Fn6716(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return i
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8698870)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11704(m, 36, 524324, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	p = -1
	goto f
g:
	O = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	v = O + P<<32
	goto h
i:
	m.StepsLeft = b - 1
	H = Fn6720(m, d, l3, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		i = f
		goto b
	}
	goto c
	goto c
}
func Fn11457(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, c, e, u int32
	var d, v, w, x, y, z, A, f, B, C, D, E int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+36)))
	h = g | 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+36)) = uint8(h)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6234(m, k, 7338)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6234(m, n, 7339)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11720(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11720(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 0 {
		goto e
	}
b:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11710(m, C, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, l0, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	c = 12
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = u + c
	v = *(*int32)(unsafe.Add(b, uint32(d-12)))
	m.StepsLeft = a - 1
	Fn11710(m, v, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d-8)))
	m.StepsLeft = a - 1
	Fn11710(m, x, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6234(m, z, 7337)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = e + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) < uint32(B) {
		c = c + 20
		e = f
		goto f
	}
	goto b
	goto b
}
func Fn11467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, l, g, n, h, o, i, d, p, j, q, r, s, t, k int32
	var u, v, w, x, y, z, e int32
	f = 0
	m.StepsLeft = a - 1
	c = Fn11707(m, 8, 8986334, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn6265(m, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	j = i
e:
	m.StepsLeft = a - 1
	q = Fn6231(m, j, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 < q {
		e = 1
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8745615)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11710(m, v, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11710(m, x, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	d = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d == 0 {
		goto f
	}
	j = d
	goto e
}
func Fn11518(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, t, u, f, v, g, e, h, i, w, j, k, l, x, y int32
	var z, n, A, o, d, B, p, q, r int32
	c = 0
	if l0 == c {
		goto d
	}
	if l0 == 13439236 {
		goto e
	}
	m.StepsLeft = a - 1
	x = Fn11721(m, 13439404, 7399)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[117]))
	if z == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[118]))
	if uint32(n) <= 255 {
		goto f
	}
	o = 0
g:
	d = o
b:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	if B&1 != 0 {
		goto h
	}
	p = d
i:
	if d != 0 {
		goto j
	}
	q = p
k:
	if l0 == q {
		goto l
	}
	r = 8417431
m:
	m.StepsLeft = a
	return r
d:
	m.StepsLeft = a - 1
	s = Fn11721(m, 13439404, 7399)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = c
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[117]))
	if u == 0 {
		e = c
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[118]))
	if uint32(f) <= 255 {
		goto n
	}
	g = 0
o:
	e = g
c:
	h = 8417496
	i = 8417459
	w = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	if w&1 != 0 {
		goto p
	}
	j = i
q:
	if e != 0 {
		goto r
	}
	k = j
s:
	if e == 13439236 {
		goto t
	}
	l = k
u:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
n:
	v = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[119])))
	g = v
	goto o
p:
	j = h
	goto q
r:
	k = i
	goto s
t:
	l = h
	goto u
e:
	m.StepsLeft = a
	return 8417496
f:
	A = *(*int32)(unsafe.Add(b, uint32(n<<3)+uint32(_consts[119])))
	o = A
	goto g
h:
	p = 13439236
	goto i
j:
	q = d
	goto k
l:
	r = 8417459
	goto m
}
func Fn11532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, f, i, j, w, an, ao, H, I, J, ap, aq, d, ar, K int32
	var x, y, L, k, N, as, at, O, l, P, Q, z, A, R, n, S int32
	var au, T, av, o, U, V, W, aw, ax, p, X, Y, Z, B, C, g int32
	var ay, az, aa, h, ab, aA, aB, e, aC, q, D, E, ac, r, ad, aD int32
	var aE, ae, s, af, ag, F, G, ah, t, ai, aF, aj, aG, u, ak, al int32
	var v, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ int64
	am = m.G0
	c = am - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	B = l1
	C = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	f = l0 + 32
	i = l1
	j = l2
	w = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	an = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	H = 1073741824
	I = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = m.G0
	d = aq - 16
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ar & 7
	if ap != 0 {
		goto h
	}
	z = j
	A = i
	R = H
	n = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto j
	}
k:
	S = f + n
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	av = T ^ au
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	o = 1
	U = (n + o) & 7
	V = R - o
	if V != 0 {
		z = z + o
		A = A + o
		R = V
		n = U
		goto i
	}
	W = U
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	m.G0 = d + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 1073741824
	X = i + p
	Y = j + p
	Z = w - p
	if w < p {
		i = X
		j = Y
		w = Z
		goto g
	}
	B = X
	C = Y
	g = Z
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	x = j
	y = i
	L = H
	k = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
o:
	N = f + k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	O = as ^ at
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	l = 1
	P = (k + l) & 7
	Q = L - l
	if Q != 0 {
		x = x + l
		y = y + l
		L = Q
		k = P
		goto m
	}
	W = P
	goto l
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
	m.StepsLeft = b - 1
	Fn9240(m, d+8, I, 1)
	a = m.M
	b = m.StepsLeft
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aK
	goto o
j:
	aL = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aL
	m.StepsLeft = b - 1
	Fn9240(m, d+8, I, 1)
	a = m.M
	b = m.StepsLeft
	aM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aM
	goto k
e:
	m.StepsLeft = b - 1
	ay = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = l0 + 32
	ab = c + 8
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = m.G0
	e = aB - 16
	m.G0 = e
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	q = aC & 7
	if aA != 0 {
		goto p
	}
	if g == 0 {
		v = q
		goto b
	}
	F = C
	G = B
	ah = g
	t = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto r
	}
s:
	ai = h + t
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	aG = aj ^ aF
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aG)
	u = 1
	ak = (t + u) & 7
	al = ah - u
	if al != 0 {
		F = F + u
		G = G + u
		ah = al
		t = ak
		goto q
	}
	v = ak
b:
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	m.G0 = e + 16
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
p:
	if g == 0 {
		v = q
		goto b
	}
	D = C
	E = B
	ac = g
	r = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto u
	}
v:
	ad = h + r
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ae = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ae)
	s = 1
	af = (r + s) & 7
	ag = ac - s
	if ag != 0 {
		D = D + s
		E = E + s
		ac = ag
		r = af
		goto t
	}
	v = af
	goto b
u:
	aN = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aN
	m.StepsLeft = b - 1
	Fn9240(m, e+8, aa, 1)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	goto v
r:
	aP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aP
	m.StepsLeft = b - 1
	Fn9240(m, e+8, aa, 1)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aQ
	goto s
}
func Fn11533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, g, e, o, p, q, aE, aF, aG, I, aH, r, c, aI, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X int32
	var Y, Z, aa, ab, v, w, x, aJ, aK, aL, i, ac, ad, aM, aN, j int32
	var ae, af, ag, ah, ai, k, aO, aP, aQ, f, y, aj, aR, z, d, aS int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, A, B, aw, l int32
	var C, ax, ay, az, aA, aB, D, E, F, aT, aU, aV, n, G, aC, H int32
	var aW, aX int32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ah = l1
	ai = l2
	k = l3
d:
	if k != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	o = l1
	p = l2
	q = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = g + 12
	aH = m.G0
	r = 16
	c = aH - r
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	S = 8
	T = 24
	U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	s = p
	t = o
	W = 1073741824
	h = aI & 7
	u = 0
	X = U
	Y = V
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	v = u
	w = X
	x = Y
j:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aL)
	i = 1
	ac = (h + i) & 7
	ad = W - i
	if ad != 0 {
		s = s + i
		t = t + i
		W = ad
		h = ac
		u = v
		X = w
		Y = x
		goto h
	}
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = x
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	m.G0 = c + 16
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	j = 1073741824
	ae = o + j
	af = p + j
	ag = q - j
	if q < j {
		o = ae
		p = af
		q = ag
		goto g
	}
	ah = ae
	ai = af
	k = ag
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	Z = 1
	m.StepsLeft = b - 1
	Fn9240(m, c, aG, Z)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	v = u + Z
	w = ab
	x = aa
	goto j
e:
	m.StepsLeft = b - 1
	aO = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	y = 8
	aj = g + y
	aR = m.G0
	z = 16
	d = aR - z
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
	as = 24
	at = an | am<<(uint(y)%32) | al<<(uint(z)%32) | ak<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	au = ar | aq<<(uint(y)%32) | ap<<(uint(z)%32) | ao<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = aS & 7
	if k == 0 {
		H = av
		goto b
	}
	A = ai
	B = ah
	aw = k
	l = av
	C = 0
	ax = at
	ay = au
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	D = C
	E = ax
	F = ay
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aV)
	n = 1
	G = (l + n) & 7
	aC = aw - n
	if aC != 0 {
		A = A + n
		B = B + n
		aw = aC
		l = G
		C = D
		ax = E
		ay = F
		goto l
	}
	if D == 0 {
		H = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	H = G
b:
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	m.G0 = d + 16
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
m:
	az = 1
	m.StepsLeft = b - 1
	Fn9240(m, d, aQ, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	D = C + az
	E = aB
	F = aA
	goto n
}
func Fn11538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, i, e, f, g, d, p, j, k, l, n, o, h, q, r int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(c, uint32(b)+384))
	if i == 0 {
		if 1073741824 <= uint32(l3) {
			e = l1
			f = l2
			g = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 1073741824
				p = *(*int32)(unsafe.Add(c, uint32(l0)+8))
				m.StepsLeft = a - 1
				Fn9245(m, f, e, d, b, b+128, b+256, l0+32, p)
				c = m.M
				a = m.StepsLeft
				j = e + d
				k = f + d
				l = g - d
				if g < d {
					e = j
					f = k
					g = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			h = l
		} else {
			n = l1
			o = l2
			h = l3
		}
		if h != 0 {
			q = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn9245(m, o, n, h, b, b+128, b+256, l0+32, q)
			c = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, b, l0+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn11544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, q, f, d, j, r, k, g, e, h, s, i, t, l int32
	var u, v, w, n int32
	o = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(o)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if q&8192 != 0 {
		f = l3
	} else {
		f = l3 << 3
	}
	if f != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = int32(uint32(d) >> 3)
			r = int32(*(*uint8)(unsafe.Add(b, uint32(l2+j))))
			k = 7
			g = d & k
			e = 1
			h = 128
			s = (0 - int32(uint32(r)>>(uint(g^k)%32))&e) & h
			*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(s)
			i = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn9268(m, c+15, c+14, e, e, i, i+h, i+256, l0+32, t)
			b = m.M
			a = m.StepsLeft
			l = l1 + j
			u = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
			v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
			w = u&(int32(-129)>>(uint(g)%32)) | int32(uint32(v&h)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(w)
			n = d + e
			if f != n {
				d = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn11557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, g, e, v, w, x, aR, aS, aT, O, aU, c, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, y, z, ad, l, ae, af int32
	var A, B, n, ag, ah, C, h, i, D, aV, aW, aX, o, E, ai, aj int32
	var aY, ak, aZ, al, a0, a1, a2, a3, F, a4, a5, p, am, an, ao, ap int32
	var aq, q, a6, a7, a8, f, ar, a9, d, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, G, H, aH, r, aI, aJ, I, J int32
	var s, aK, aL, K, j, k, L, ba, bb, bc, t, N, aM, aN, bd, aO int32
	var be, aP, bf, bg, bh, bi, u, bj, bk int32
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto d
	}
	ap = l1
	aq = l2
	q = l3
e:
	if q != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
d:
	e = l0 + 32
	v = l1
	w = l2
	x = l3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aR = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	O = g + 12
	aU = m.G0
	c = aU - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 0 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 16
	Z = 24
	aa = 8
	ab = Q | (S<<(uint(Y)%32) | T<<(uint(Z)%32) | R<<(uint(aa)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	ac = U | (W<<(uint(Y)%32) | X<<(uint(Z)%32) | V<<(uint(aa)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	y = w
	z = v
	ad = 1073741824
	l = P & 7
	ae = ab
	af = ac
	A = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto k
	}
	h = ae
	i = af
	D = A
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aX)
	o = 1
	E = (l + o) & 7
	ai = ad - o
	if ai != 0 {
		y = y + o
		z = z + o
		ad = ai
		l = E
		ae = h
		af = i
		A = D
		goto j
	}
	if D == 0 {
		F = E
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aY = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aY)
	ak = 16
	aZ = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aZ)
	al = 24
	a0 = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a1)
	a2 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a2)
	a3 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a3)
	F = E
c:
	*(*int32)(unsafe.Add(a, uint32(O))) = F
	m.G0 = c + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	p = 1073741824
	am = v + p
	an = w + p
	ao = x - p
	if x < p {
		v = am
		w = an
		x = ao
		goto h
	}
	ap = am
	aq = an
	q = ao
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	F = -1
	goto c
k:
	m.StepsLeft = b - 1
	Fn11306(m, c, aT)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	ag = 8
	ah = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, ag) | base.I32_rotr(B, ah)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, ag) | base.I32_rotr(C, ah)&n
	h = C
	i = B
	D = A + 1
	goto l
f:
	m.StepsLeft = b - 1
	a6 = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	ar = g + 8
	a9 = m.G0
	d = a9 - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 0 {
		goto m
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aA)
	aB = 16
	aC = 24
	aD = 8
	aE = at | (av<<(uint(aB)%32) | aw<<(uint(aC)%32) | au<<(uint(aD)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	aF = ax | (az<<(uint(aB)%32) | aA<<(uint(aC)%32) | ay<<(uint(aD)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	aG = as & 7
	if q == 0 {
		u = aG
		goto b
	}
	G = aq
	H = ap
	aH = q
	r = aG
	aI = aE
	aJ = aF
	I = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto o
	}
	j = aI
	k = aJ
	L = I
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bc = ba ^ bb
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bc)
	t = 1
	N = (r + t) & 7
	aM = aH - t
	if aM != 0 {
		G = G + t
		H = H + t
		aH = aM
		r = N
		aI = j
		aJ = k
		I = L
		goto n
	}
	if L == 0 {
		u = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aN = 8
	bd = int32(uint32(j) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bd)
	aO = 16
	be = int32(uint32(j) >> (uint(aO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(be)
	aP = 24
	bf = int32(uint32(j) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bh)
	bi = int32(uint32(k) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bi)
	u = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	m.G0 = d + 16
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
m:
	u = -1
	goto b
o:
	m.StepsLeft = b - 1
	Fn11306(m, d, a8)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aK = 8
	aL = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aK) | base.I32_rotr(J, aL)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aK) | base.I32_rotr(K, aL)&s
	j = K
	k = J
	L = I + 1
	goto p
}
func Fn11562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, g, p, q, r, s, t, u, d, i, j, k, l int32
	var n, h, v, w, x, y, z, A int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	l = l1
	n = l2
	h = l3
d:
	if h != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	e = l1
	f = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11330(m, f, e, 1073741824, r, l0+32, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 1073741824
	i = e + d
	j = f + d
	k = g - d
	if g < d {
		e = i
		f = j
		g = k
		goto f
	}
	l = i
	n = j
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	v = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	x = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11330(m, n, l, h, x, l0+32, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8540(m, l0, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, g, e, o, p, q, aC, aD, aE, I, aF, r, c, aG, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, s, t, W, h, u, X int32
	var Y, Z, aa, v, w, x, aH, aI, aJ, i, ab, ac, aK, aL, j, ad int32
	var ae, af, ag, ah, k, aM, aN, aO, f, y, ai, aP, z, d, aQ, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, A, B, av, l, C int32
	var aw, ax, ay, az, D, E, F, aR, aS, aT, n, G, aA, H, aU, aV int32
	aB = m.G0
	g = aB - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ag = l1
	ah = l2
	k = l3
d:
	if k != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	o = l1
	p = l2
	q = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = g + 12
	aF = m.G0
	r = 16
	c = aF - r
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	S = 8
	T = 24
	U = N | L<<(uint(S)%32) | K<<(uint(r)%32) | J<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = R | Q<<(uint(S)%32) | P<<(uint(r)%32) | O<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	s = p
	t = o
	W = 1073741824
	h = aG & 7
	u = 0
	X = U
	Y = V
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	v = u
	w = X
	x = Y
j:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aJ)
	i = 1
	ab = (h + i) & 7
	ac = W - i
	if ac != 0 {
		s = s + i
		t = t + i
		W = ac
		h = ab
		u = v
		X = w
		Y = x
		goto h
	}
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = x
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	m.G0 = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = 1073741824
	ad = o + j
	ae = p + j
	af = q - j
	if q < j {
		o = ad
		p = ae
		q = af
		goto g
	}
	ag = ad
	ah = ae
	k = af
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn11343(m, c, aE+4)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	v = u + 1
	w = aa
	x = Z
	goto j
e:
	m.StepsLeft = b - 1
	aM = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	y = 8
	ai = g + y
	aP = m.G0
	z = 16
	d = aP - z
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	ar = 24
	as = am | al<<(uint(y)%32) | ak<<(uint(z)%32) | aj<<(uint(ar)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	at = aq | ap<<(uint(y)%32) | ao<<(uint(z)%32) | an<<(uint(ar)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = aQ & 7
	if k == 0 {
		H = au
		goto b
	}
	A = ah
	B = ag
	av = k
	l = au
	C = 0
	aw = as
	ax = at
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	D = C
	E = aw
	F = ax
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aT)
	n = 1
	G = (l + n) & 7
	aA = av - n
	if aA != 0 {
		A = A + n
		B = B + n
		av = aA
		l = G
		C = D
		aw = E
		ax = F
		goto l
	}
	if D == 0 {
		H = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	H = G
b:
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	m.G0 = d + 16
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn11343(m, d, aO+4)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	D = C + 1
	E = az
	F = ay
	goto n
}
func Fn11581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, e, u, v, w, aO, aP, aQ, P, aR, x, c, aS, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l int32
	var A, B, n, af, ag, C, h, i, D, aT, aU, aV, o, ah, ai, aj int32
	var aW, ak, aX, al, aY, aZ, a0, a1, a2, a3, p, am, an, ao, ap, aq int32
	var q, a4, a5, a6, f, E, ar, a7, F, d, a8, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, G, H, aE, aF, aG, r, I, J, s int32
	var aH, aI, K, j, k, L, a9, ba, bb, t, N, aJ, aK, bc, aL, bd int32
	var aM, be, bf, bg, bh, O, bi, bj int32
	aN = m.G0
	g = aN - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ap = l1
	aq = l2
	q = l3
d:
	if q != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	u = l1
	v = l2
	w = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = g + 12
	aR = m.G0
	x = 16
	c = aR - x
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 24
	Z = 8
	aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	y = v
	z = u
	ac = 1073741824
	ad = aa
	ae = ab
	l = aS & 7
	A = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	h = ad
	i = ae
	D = A
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	o = 1
	ah = (l + o) & 7
	ai = ac - o
	if ai != 0 {
		y = y + o
		z = z + o
		ac = ai
		ad = h
		ae = i
		l = ah
		A = D
		goto h
	}
	if D == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aW = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aW)
	ak = 16
	aX = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aX)
	al = 24
	aY = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aY)
	aZ = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aZ)
	a0 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a1)
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	m.G0 = c + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = 1073741824
	am = u + p
	an = v + p
	ao = w - p
	if w < p {
		u = am
		v = an
		w = ao
		goto g
	}
	ap = am
	aq = an
	q = ao
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn11285(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
	h = C
	i = B
	D = A + 1
	goto j
e:
	m.StepsLeft = b - 1
	a4 = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	E = 8
	ar = g + E
	a7 = m.G0
	F = 16
	d = a7 - F
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
	aA = 24
	aB = as | (au<<(uint(F)%32) | av<<(uint(aA)%32) | at<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = aw | (ay<<(uint(F)%32) | az<<(uint(aA)%32) | ax<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = a8 & 7
	if q == 0 {
		O = aD
		goto b
	}
	G = aq
	H = ap
	aE = q
	aF = aB
	aG = aC
	r = aD
	I = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto m
	}
	j = aF
	k = aG
	L = I
n:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bb)
	t = 1
	N = (r + t) & 7
	aJ = aE - t
	if aJ != 0 {
		G = G + t
		H = H + t
		aE = aJ
		aF = j
		aG = k
		r = N
		I = L
		goto l
	}
	if L == 0 {
		O = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aK = 8
	bc = int32(uint32(j) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bc)
	aL = 16
	bd = int32(uint32(j) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bd)
	aM = 24
	be = int32(uint32(j) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(be)
	bf = int32(uint32(k) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bh)
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	m.G0 = d + 16
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn11285(m, d, a6)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aH = 8
	aI = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aH) | base.I32_rotr(J, aI)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aH) | base.I32_rotr(K, aI)&s
	j = K
	k = J
	L = I + 1
	goto n
}
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, e, u, v, w, aO, aP, aQ, P, aR, x, c, aS, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, y, z, ac, ad, ae, l int32
	var A, B, n, af, ag, C, h, i, D, aT, aU, aV, o, ah, ai, aj int32
	var aW, ak, aX, al, aY, aZ, a0, a1, a2, a3, p, am, an, ao, ap, aq int32
	var q, a4, a5, a6, f, E, ar, a7, F, d, a8, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, G, H, aE, aF, aG, r, I, J, s int32
	var aH, aI, K, j, k, L, a9, ba, bb, t, N, aJ, aK, bc, aL, bd int32
	var aM, be, bf, bg, bh, O, bi, bj int32
	aN = m.G0
	g = aN - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ap = l1
	aq = l2
	q = l3
d:
	if q != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	u = l1
	v = l2
	w = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = g + 12
	aR = m.G0
	x = 16
	c = aR - x
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	Y = 24
	Z = 8
	aa = Q | (S<<(uint(x)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = U | (W<<(uint(x)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	y = v
	z = u
	ac = 1073741824
	ad = aa
	ae = ab
	l = aS & 7
	A = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	h = ad
	i = ae
	D = A
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+l))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	o = 1
	ah = (l + o) & 7
	ai = ac - o
	if ai != 0 {
		y = y + o
		z = z + o
		ac = ai
		ad = h
		ae = i
		l = ah
		A = D
		goto h
	}
	if D == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(i)
	aj = 8
	aW = int32(uint32(h) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aW)
	ak = 16
	aX = int32(uint32(h) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aX)
	al = 24
	aY = int32(uint32(h) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aY)
	aZ = int32(uint32(i) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aZ)
	a0 = int32(uint32(i) >> (uint(ak) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a0)
	a1 = int32(uint32(i) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a1)
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = ah
	m.G0 = c + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8540(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = 1073741824
	am = u + p
	an = v + p
	ao = w - p
	if w < p {
		u = am
		v = an
		w = ao
		goto g
	}
	ap = am
	aq = an
	q = ao
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn11264(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(B&n, af) | base.I32_rotr(B, ag)&n
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(C&n, af) | base.I32_rotr(C, ag)&n
	h = C
	i = B
	D = A + 1
	goto j
e:
	m.StepsLeft = b - 1
	a4 = Fn8539(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	E = 8
	ar = g + E
	a7 = m.G0
	F = 16
	d = a7 - F
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(az)
	aA = 24
	aB = as | (au<<(uint(F)%32) | av<<(uint(aA)%32) | at<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	aC = aw | (ay<<(uint(F)%32) | az<<(uint(aA)%32) | ax<<(uint(E)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = a8 & 7
	if q == 0 {
		O = aD
		goto b
	}
	G = aq
	H = ap
	aE = q
	aF = aB
	aG = aC
	r = aD
	I = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto m
	}
	j = aF
	k = aG
	L = I
n:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+r))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bb)
	t = 1
	N = (r + t) & 7
	aJ = aE - t
	if aJ != 0 {
		G = G + t
		H = H + t
		aE = aJ
		aF = j
		aG = k
		r = N
		I = L
		goto l
	}
	if L == 0 {
		O = N
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(k)
	aK = 8
	bc = int32(uint32(j) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bc)
	aL = 16
	bd = int32(uint32(j) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bd)
	aM = 24
	be = int32(uint32(j) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(be)
	bf = int32(uint32(k) >> (uint(aK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bf)
	bg = int32(uint32(k) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bg)
	bh = int32(uint32(k) >> (uint(aM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bh)
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	m.G0 = d + 16
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8540(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn11264(m, d, a6)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 16711935
	aH = 8
	aI = 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(J&s, aH) | base.I32_rotr(J, aI)&s
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(K&s, aH) | base.I32_rotr(K, aI)&s
	j = K
	k = J
	L = I + 1
	goto n
}
func Fn11606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, aC, e, aD, S, T, f, n, o, p, U, v, V, w int32
	var W, x, y, z, X, g, aE, l, A, aF, aG, Y, aH, aI, B, aJ int32
	var Z, aK, aa, ab, ac, q, ad, ae, af, ag, r, i, ah, ai, aj, ak int32
	var C, h, aL, D, aM, aN, aO, aP, E, F, G, H, aQ, al, am, an int32
	var s, ao, ap, aq, ar, t, j, as, at, au, av, I, d, aR, J, aS int32
	var aT, aU, aV, K, L, N, k, aW, aX, O, aY, aZ, a0, aw, a1, ax int32
	var a2, ay, az, a3, a4, a5, aA, a6, P, a7, aB, u int32
	_ = a3
	Q = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		u = Q
		goto c
	}
	if l1 != 0 {
		goto g
	}
	if l2 == 0 {
		u = Q
		goto c
	}
h:
	m.StepsLeft = b - 1
	P = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if P < 0 {
		u = 0
		goto c
	}
	aB = l0 + 32
	if P != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aB
k:
	u = 1
c:
	m.StepsLeft = b
	return u
g:
	m.StepsLeft = b - 1
	R = Fn8541(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < R {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401456)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 130, aA, aA)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	e = R << 3
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a3 = Fn8892(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
n:
	if l2 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	goto k
m:
	S = 0
	if base.B2i32(l1 == S)|base.B2i32(c == S) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto o
	}
	if e == 192 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(T&f, n) | base.I32_rotr(T, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ad = 8
	ae = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ac&q, ad) | base.I32_rotr(ac, ae)&q
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = base.I32_rotr(af&q, ad) | base.I32_rotr(af, ae)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	if e == 192 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	ao = 8
	ap = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(an&s, ao) | base.I32_rotr(an, ap)&s
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ar = base.I32_rotr(aq&s, ao) | base.I32_rotr(aq, ap)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	if e != 256 {
		goto b
	}
	t = -192
	j = ar
	as = v
	at = w
	au = p
	av = x
	I = 10818448
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[124]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[121]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[122]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[123]))))
	K = aR ^ (aS ^ (aT<<24 ^ au ^ aU<<16 ^ aV<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = as ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ at
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ av
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[124]))))
	aX = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[121]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[122]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[123]))))
	aw = aW ^ (aX ^ aY<<24 ^ aZ<<16 ^ a0<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = aw
	a1 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	ax = a1 ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+244))) = ax
	a2 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ay = a2 ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ay
	az = j ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+252))) = az
	t = t + 32
	j = az
	as = L
	at = N
	au = K
	av = k
	I = I + 4
	goto s
d:
	goto n
b:
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
f:
	goto b
q:
	y = 10818448
	z = -160
	X = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[121]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[122]))))
	Y = 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[123]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[124]))))
	B = aE ^ (aF<<24 ^ X ^ aG<<(uint(Y)%32) ^ aH<<8 ^ aI)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(g+164)))
	Z = aJ ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = Z
	aK = *(*int32)(unsafe.Add(a, uint32(g+168)))
	aa = aK ^ Z
	*(*int32)(unsafe.Add(a, uint32(g+184))) = aa
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ aa
	ab = z + Y
	if ab != 0 {
		y = y + 4
		z = ab
		X = B
		goto t
	}
	goto f
r:
	r = -168
	i = ag
	ah = v
	ai = w
	aj = p
	ak = x
	C = 10818448
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[124]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[121]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[122]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[123]))))
	E = aL ^ (aM ^ (aN<<24 ^ aj ^ aO<<16 ^ aP<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ah ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ai
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if r == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+184)))
	al = aQ ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = al
	am = i ^ al
	*(*int32)(unsafe.Add(a, uint32(h+212))) = am
	r = r + 24
	i = am
	ah = F
	ai = G
	aj = E
	ak = H
	C = C + 4
	goto u
i:
	base.MemoryCopy(m, aB, l2, P)
	goto j
}
func Fn11613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, g, k, r, s, t, e, l, n, o, h, i, f, p int32
	var q, u, v, w int32
	if 1073741824 <= uint32(l3) {
		goto b
	}
	h = l1
	i = l2
	f = l3
c:
	if f != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
b:
	j = l0 + 32
	c = l1
	d = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn8896(m, d, c, 1073741824, k, j, 4435)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	e = 1073741824
	l = c + e
	n = d + e
	o = g - e
	if g < e {
		c = l
		d = n
		g = o
		goto f
	}
	h = l
	i = n
	f = o
	goto c
g:
	m.StepsLeft = a - 1
	Fn8895(m, d, c, 1073741824, k, j, 4435)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
d:
	p = l0 + 32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn8896(m, i, h, f, q, p, 4435)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = a - 1
	Fn8895(m, i, h, f, q, p, 4435)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, g, p, q, r, s, t, u, d, i, j, k, l int32
	var n, h, v, w, x, y, z, A int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	l = l1
	n = l2
	h = l3
d:
	if h != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	e = l1
	f = l2
	g = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn8898(m, f, e, 1073741824, r, l0+32, c+12, 4435)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8540(m, l0, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 1073741824
	i = e + d
	j = f + d
	k = g - d
	if g < d {
		e = i
		f = j
		g = k
		goto f
	}
	l = i
	n = j
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	v = Fn8539(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	x = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn8898(m, n, l, h, x, l0+32, c+8, 4435)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8540(m, l0, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11684(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, l, n, o, p, d, q, r, s, h, t, e, u, v int32
	var w, f, x, y, z, i, A, c int32
	_, _ = r, y
	g = 0
	m.StepsLeft = a - 1
	j = Fn11721(m, 13439580, 7571)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[125]))
	if l == 0 {
		c = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[126]))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == 1 {
		goto d
	}
e:
	e = 1
	u = *(*int32)(unsafe.Add(b, _consts[126]))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v == e) == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[127]))
	if w != 0 {
		goto f
	}
c:
	c = e
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, _consts[128]))
	if p != 0 {
		goto g
	}
h:
	goto e
g:
	d = 13180816
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	r = Fn6207(m, q, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = d + 8
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t != 0 {
		d = h
		goto i
	}
	goto h
f:
	f = 13181168
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	y = Fn6207(m, x, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f + 8
	A = *(*int32)(unsafe.Add(b, uint32(i)))
	if A != 0 {
		f = i
		goto j
	}
	goto c
	goto c
}
func Fn11698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, f, n, o, p, q, g, r, s, t, u, h int32
	var v, i, w, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn11721(m, 13439580, 7571)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = 0
	if base.B2i32(k == f)|base.B2i32(l0 < f) != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	if n == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 1 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 & 8388607
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	h = Fn6209(m, u, c+8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h == 0 {
		d = e
		goto a
	}
	i = h
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = w
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	g = Fn6209(m, q, c+8)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		i = g
		goto e
	}
	goto c
	goto c
}
func Fn11824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, t, n, k, o, l, p, q, r, d, s, u, g, e, v int32
	var w, x, y, h, i, j, z, A, B int32
	c = 0
	if l1 != 0 {
		goto d
	}
	d = c
e:
	if l2 == 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn6265(m, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto c
	}
	h = 0
	i = d
	j = c
b:
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	f = Fn6265(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		h = c
		i = c
		j = c
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if n != 0 {
		goto g
	}
h:
	d = f
	goto e
a:
	m.StepsLeft = a
	return
g:
	k = f
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_extend8_s(o)
	if uint32(l-65) < 26 {
		goto j
	}
	p = l
k:
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(p)
	q = k + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if r != 0 {
		k = q
		o = r
		goto i
	}
	goto h
j:
	p = l ^ 32
	goto k
c:
	m.StepsLeft = a - 1
	e = Fn11706(m, 8, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	x = Fn6231(m, w, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	h = e
	i = d
	j = g
	goto b
l:
	h = 0
	i = d
	j = g
	goto b
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(b, _consts[130]))
	if i < q {
		goto g
	}
	j = i
h:
	f = i
	k = 10886048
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
	C = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[131])))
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
func Fn12108(m *base.Module, l0 int32, l1 int32) {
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
	g = 11018197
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
	q = Fn17670(m, e)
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
	i = 11011136
	goto f
b:
	f = d - l0
	goto c
d:
	g = 11015680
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
func Fn12187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, f, h, d, i, j, e, k, l, n, o int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = l1
	if base.B2i32(l2 == 0)|base.B2i32(l1 == -4) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	i = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn17681(m, i+j+3)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = e
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8945034
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	n = Fn17639(m, e, k+l+3, 8502192, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if h != -4 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = 0
	goto c
f:
	m.StepsLeft = a - 1
	Fn17682(m, f)
	b = m.M
	a = m.StepsLeft
	goto g
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = -4
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn12220(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	if e != 15 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4959(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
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
	d = Fn4959(m)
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
func Fn12282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn12293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
				Fn12283(m, c, d)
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
		Fn12283(m, c, d)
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
func Fn12294(m *base.Module, l0 int32, l1 int32) {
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
	Fn12262(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	g = Fn12259(m, c+1, p, p)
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
func Fn12397(m *base.Module, l0 int32) {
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
	Fn5396(m, f)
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
func Fn12402(m *base.Module, l0 int32, l1 int32) {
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
	Fn4563(m, t, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12403(m, l0, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5401(m, k)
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
func Fn12403(m *base.Module, l0 int32, l1 int32) {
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
	Fn12402(m, l0, b)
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
	Fn4475(m, f, 8896700, f)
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
func Fn12503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 8986334
g:
	m.StepsLeft = a - 1
	q = Fn4506(m, A, d, l4)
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
	D = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn4506(m, l1, c, D)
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
	J = Fn17663(m, l2, c)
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
	G = Fn17663(m, h, d)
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
func Fn12507(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5297(m, l0, h)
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
	k = Fn5266(m, l0, 2, 8934764)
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
	x = Fn5266(m, l0, 1, 8936864)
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
	q = Fn5266(m, l0, 1, 8925500)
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
	t = Fn12505(m, l0, s, 1)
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
	v = Fn5266(m, l0, 1, 8847464)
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
	o = Fn12505(m, l0, g, 1)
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
func Fn12527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, c, h, i, o, p, e, q, r, d, s, j int32
	f = 0
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l3+l2-1))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	l = *(*int32)(unsafe.Add(b, _consts[135]))
	n = base.I32_rem_u_s(k*(g*g)+l3, l)
	c = n<<4 + 11031552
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
	c = p<<4 + 11031536
	goto b
e:
	if e != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	d = Fn12517(m, l0, r, l2, l3)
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
	o = Fn17657(m, h, l2, l3)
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
func Fn12743(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn12741(m, l0, l1)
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
	Fn12764(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = b - 1
	w = Fn12749(m, l0, l1)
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
	n = Fn12775(m, l0, l1, l)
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
func Fn12787(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8138
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn2361(m, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn2348(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn2348(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8256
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
func Fn12832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn2350(m, p)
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
	h = Fn2350(m, s)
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
	n = Fn12817(m, l0, l2)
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
func Fn12844(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8269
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
	c = Fn2350(m, s)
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
func Fn12856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn12855(m, l1, 8277, c+12)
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
	h = Fn2327(m, p+1)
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
	r = Fn12855(m, l1, 8278, c+4)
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
	t = Fn2330(m, i)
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
	z = Fn12850(m, y, 11196112, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn2330(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = z
	goto e
}
func Fn12877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn12912(m, l0)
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
	g = Fn12878(m, l0, d)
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
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 8320
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	w = Fn12878(m, l0, e)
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
func Fn13026(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8763214, c+16)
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
	e = Fn5475(m, r, s, 0)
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
	i = 11203224
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	m.StepsLeft = b - 1
	Fn12408(m, 8, v)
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
	Fn4475(m, 0, 8788935, c)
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
	Fn12992(m, e, x, y)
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
func Fn13082(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 13448976
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = p
h:
	m.StepsLeft = b - 1
	q = Fn13079(m, l1, l2, j)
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
	e = Fn13068(m, g, c, l1, l2)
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
	y = Fn13069(m, w, c, e, 0, x)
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
	Fn13075(m, e)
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
	n = *(*int32)(unsafe.Add(a, _consts[137]))
	j = n
	goto h
f:
	i = 13449024
	goto g
a:
	m.StepsLeft = b
	return
i:
	g = 0
	goto d
j:
	m.StepsLeft = b - 1
	Fn13506(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	C = Fn13073(m, B, e, c, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13120(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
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
	d = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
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
func Fn13234(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn710(m, n, 8514062, c+16)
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
	v = Fn17891(m, u, g, g)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn5425(m, t, y)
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
	Fn13446(m, k, l1, e)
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
	Fn4475(m, 0, 8788935, c)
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
	j = 11203224
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	m.StepsLeft = b - 1
	Fn12408(m, 5, w)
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
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13306(m *base.Module, l0 int32, l1 int32) {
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
	Fn4648(m, l1)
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
	Fn4648(m, l1)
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
func Fn13342(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn697(m, d, c+12, j)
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
	Fn673(m, l, n, o, o, k)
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
	Fn672(m, h, h)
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
	Fn680(m, 1, 8756079, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13350(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8853302
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8541681, c)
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
	h = Fn2588(m, 10553648, p, g)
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
	f = Fn13514(m)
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
	Fn12408(m, 11, 1)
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
	Fn680(m, 1, 8627230, 0)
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
	u = Fn5028(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = u
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	i = Fn13486(m, l1, w, f, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 11201244
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn12398(m)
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
func Fn13376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13448(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn13436(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 11203224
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
	i = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	g = 0
	m.StepsLeft = b - 1
	Fn4509(m, i, g, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4576(m, v, w, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn13481(m, e, c+28)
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
	Fn4475(m, f, 8448290, c)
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
	Fn12463(m, r, s, 0, l3)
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
	Fn4479(m, 8756079, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn13521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4652(m, l0)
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
	Fn13516(m, l0, l1)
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
	j = Fn13517(m, l0, c)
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
func Fn13576(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, o, c, i, j, k, d, f, p, g, l, e, n int32
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = l4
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
func Fn13595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, r, i, j, f, k, l, g, s, n, o, h, p, q, b, c int32
	if base.B2i32(l1 != l3)|base.B2i32(l2 != l4) == 0 {
		m.StepsLeft = a - 1
		Fn13585(m, l0, l1, l2, l5)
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
					Fn13585(m, l0, c, b, l5)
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
func Fn13643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn13645(m, l0, 8757510)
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
	q = Fn17681(m, k)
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
func Fn13691(m *base.Module, l0 int32, l1 int32) {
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
	Fn13647(m, l0, 8604033)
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
	Fn13682(m, l0, 1950960965, b+9, 7)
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
func Fn13708(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, f, i, j, k int32
	m.StepsLeft = b - 1
	d = Fn4996(m, 36)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8807
	*(*int32)(unsafe.Add(a, uint32(d))) = 8808
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8809
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8810
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8811
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8812
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8813
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn4996(m, 24)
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
	Fn4936(m, d)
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
	f = Fn4996(m, l0)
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
	Fn4936(m, c)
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
func Fn13796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn13869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn13629(m, c+4, l1)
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
	o = Fn13629(m, c+8, l1)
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
	q = Fn13629(m, c+12, l1)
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
	s = Fn13629(m, c, l1)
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
func Fn13912(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[141]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	O = *(*int32)(unsafe.Add(b, uint32(N)+uint32(_consts[139])))
	if O != 0 {
		goto m
	}
	D = 2
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = D
	m.StepsLeft = a
	return
l:
	P = *(*int32)(unsafe.Add(b, _consts[141]))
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
func Fn13914(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[141]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn672(m, u, u)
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
	O = Fn13617(m, N)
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
	Q = *(*int32)(unsafe.Add(b, _consts[141]))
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
func Fn14050(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn14051(m, l0, i)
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
			Fn14051(m, l0, l1+c)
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
func Fn14145(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4506(m, l1, 8743739, 4)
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
	Fn17415(m, i, 8192, 8890999, i)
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
func Fn14174(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
func Fn14187(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14255(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = Fn5017(m, l0, j, 0)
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
	x = Fn5017(m, l0, f, 0)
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
func Fn14312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14553(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn14566(m, l0, b, e, 0)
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
	u = Fn4993(m, 8986334)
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
	r = Fn17670(m, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn14566(m, l0, n, r, f)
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
func Fn14557(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, q, c, e, r, n, s, t, f, o, u, g, d, v, h, i int32
	var w, j, k, p, x int32
	l = 0
	q = *(*int32)(unsafe.Add(b, _consts[142]))
	if q == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[143]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4987(m, c, 4, 0)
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
	s = *(*int32)(unsafe.Add(b, _consts[142]))
	base.MemoryCopy(m, e, s, n)
	j = c
	k = e
c:
	p = *(*int32)(unsafe.Add(b, _consts[144]))
	if p != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(b, _consts[145])) = j
	*(*int32)(unsafe.Add(b, _consts[144])) = k
	m.StepsLeft = a
	return
b:
	t = *(*int32)(unsafe.Add(b, _consts[146]))
	f = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	o = Fn4987(m, f, 4, 0)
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
	h = 13328848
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
	Fn4936(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, v, c, d, f, o, h, p, q, w, x, r, s, t, i int32
	var u, g, e, j, y, k, z int32
	l = l3 & 255
	m.StepsLeft = a - 1
	n = Fn4984(m, l2+2)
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
func Fn14584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14836(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	Fn4475(m, f, 8736447, f)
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
	q = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	r = Fn528(m, q, 0, 8900015, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14857(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn14789(m, c-120, 1)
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
	Fn671(m)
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
	Fn4475(m, g, 8736447, g)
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
func Fn14862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn100(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[41]))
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
	s = *(*int32)(unsafe.Add(a, _consts[41]))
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
	v = *(*int32)(unsafe.Add(a, _consts[41]))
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
	A = *(*int32)(unsafe.Add(a, _consts[41]))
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
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if n != 0 {
		goto a
	}
	goto c
e:
	f = -1
	goto f
}
func Fn14868(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[149]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	i = Fn710(m, g, 8937255, a)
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
	n = Fn14862(m, l, 9561, a+24)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn709(m, d)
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
	Fn709(m, d)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14874(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn14754(m, l0-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4365(m, l0)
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
	Fn4936(m, d)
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
	Fn4936(m, c)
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
	Fn17682(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn17682(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn14985(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, j, 8897319, c)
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
	p = Fn14975(m, d-4168, g, g)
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
	v = Fn1561(m, r+h, s+h, t, u, l1)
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
	Fn17897(m, 8913401)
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
	Fn4475(m, f, 8716521, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15045(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	ah = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn3210(m, ak, d, P, i, i, i, i, i)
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
	Fn4635(m, d)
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
	Fn4374(m, d)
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
func Fn15046(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	ah = *(*int32)(unsafe.Add(b, _consts[41]))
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
	Fn3210(m, ak, d, P, i, i, i, i, i)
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
	Fn4635(m, d)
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
	Fn4374(m, d)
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
func Fn15100(m *base.Module, l0 int32) {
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
	Fn4365(m, l0)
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
	Fn4936(m, z)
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
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn15068(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4652(m, e)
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
	Fn4652(m, c+8)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn15248(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, f, l, n, o, p, g, q, c, d, r, h, s int32
	i = m.G0
	e = i - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if l == 0 {
		goto d
	}
	g = f - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn17670(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(s)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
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
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
f:
	base.MemoryCopy(m, h, g, c)
	goto g
}
func Fn15276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, n, i, f, o, p, g, q, r, c, j, e, s, t, u int32
	var k, v, d int32
	if l1 == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn4674(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		c = g
		j = g
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	h = 0
	m.StepsLeft = a - 1
	Fn4475(m, h, 8448259, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	e = Fn15271(m, l0, j, l2, 0, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if t&64 != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = e
	goto a
f:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 0
	j = r
	goto c
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f < 0 {
		d = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if o <= f {
		d = l3
		goto a
	}
	m.StepsLeft = a - 1
	Fn15238(m, i, l3, f, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return l3
}
func Fn15298(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, l, c, t, u, v, w, x, y, z, n, A, B int32
	var C, D, E, F, G, H, f, o, g, h, i, e, p, j, k, I int32
	_ = A
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn15297(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8889517
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	p = 1
	if e == i {
		g = g + p
		h = h + p
		goto i
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn528(m, z, n, 8562550, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	H = G & 239
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn15286(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, l, c, t, u, v, w, x, y, z, n, A, B int32
	var C, D, E, F, G, H, f, o, g, h, i, e, p, j, k, I int32
	_ = A
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn15297(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto c
	}
	g = c + 33
	h = 8889517
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	p = 1
	if e == i {
		g = g + p
		h = h + p
		goto i
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	n = 0
	m.StepsLeft = b - 1
	A = Fn528(m, z, n, 8562550, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	H = G & 239
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn15286(m, c, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 13453036
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = p - l
	q = 13453072
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = r - 1
	goto h
}
func Fn15352(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, k, l, n, o, p, q, f, g, r, h, s, i, t int32
	var u, v, w, x, d int32
	e = 0
	j = m.G0
	b = j - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	if k == e {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[157]))
	if o == 0 {
		goto f
	}
g:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	g = b + 8
	m.StepsLeft = c - 1
	Fn15336(m, g, l0, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(i)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == i {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if u&4 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	v = Fn15350(m, g)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return d
d:
	m.StepsLeft = c - 1
	l = Fn15332(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto c
	}
	goto e
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	p = Fn15332(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		d = e
		goto c
	}
	goto g
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = x
	goto c
}
func Fn15380(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, k, l, n, g, o, h, e, p, i, q, r, s, j, t int32
	var u, v, d, w, x, y int32
	_ = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if d == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w&144 != 0 {
		goto d
	}
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(y)
a:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b
	return f
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	n = l + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(n)
	g = *(*int32)(unsafe.Add(a, _consts[158]))
	if g != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if h == 0 {
		goto g
	}
	i = h
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	r = Fn15388(m, i, q, -1, 1, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
i:
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	if j != 0 {
		goto j
	}
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	v = u - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(v)
	goto a
e:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	e = Fn15398(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = e
	if e == 0 {
		goto i
	}
	i = e
	goto h
j:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto k
d:
	m.StepsLeft = b - 1
	Fn15389(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, n, i, o, c, d, p, q, r, s, t, u, j, v, w int32
	var x, y, z, A, e, k, l, f int32
	g = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	c = *(*int32)(unsafe.Add(a, uint32(i)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(q) < uint32(r) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn15410(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	e = t
d:
	if e != 0 {
		f = e
		goto a
	}
e:
	k = 16711935
	*(*int32)(unsafe.Add(a, uint32(o+l1<<2+36))) = base.I32_rotr(g, int32(24))&k | base.I32_rotr(g&k, int32(8))
	l = 0
	if l1 != 7 {
		f = l
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(g)
	f = l
a:
	m.StepsLeft = b
	return f
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if j != 0 {
		f = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+156))
	w = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if uint32(w) < uint32(v) {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn15412(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	x = Fn15411(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	e = x
	goto d
}
func Fn15449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, g, h, o, p, i, q, r, s, t, u, j, d, v int32
	var w, x, k, y, z, e, A, f int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&18 == 0 {
		e = c
		goto a
	}
	if c&1024 == 0 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = l + n
	if g <= 0 {
		goto f
	}
	h = g
g:
	m.StepsLeft = b - 1
	o = Fn15385(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o != 0 {
		f = 7
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	j = u & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	d = j
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v != 0 {
		goto j
	}
e:
	m.StepsLeft = b - 1
	k = Fn15450(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if k != 0 {
		f = k
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = z
a:
	A = e & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(A)
	f = 0
d:
	m.StepsLeft = b
	return f
f:
	if c&16 == 0 {
		d = c
		goto b
	}
	h = 1
	goto g
c:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, q+r, int32(0), i)
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == x {
		e = d
		goto a
	}
	goto e
	goto e
}
func Fn15553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[152]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 13453036
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = p - l
	q = 13453072
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = r - 1
	goto h
}
func Fn15631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, l, e, n, o, p, f, g, q, r int32
	h = m.G0
	c = h - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, l2, c+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(l) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if base.B2i32(uint32(e) <= uint32(l2))|base.B2i32(uint32(l2+d) <= uint32(e)) == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+p-4)))
	g = 16711935
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15629(m, o, base.I32_rotr(f&g, int32(8))|base.I32_rotr(f, int32(24))&g, 3, q, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75748
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	m.StepsLeft = b - 1
	Fn15322(m, 11, 8774127, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 11
	goto a
}
func Fn15675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, d, p, g, h, q, i, r, j, s, k, c, t, u int32
	var v, w, l, x, y, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if f == 0 {
		goto a
	}
	d = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 != 0 {
		goto f
	}
	g = f
g:
	m.StepsLeft = a - 1
	h = Fn15429(m, g, l1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h != 0 {
		n = h
		goto h
	}
a:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+11)))
	if r == 0 {
		goto c
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(j)
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if k == j {
		goto c
	}
	c = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if t&16 == 0 {
		goto d
	}
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(u)
	v = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if v != l1 {
		goto d
	}
	w = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(w)
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		c = l
		goto i
	}
c:
	m.StepsLeft = a - 1
	x = Fn15700(m, e, l1, 0, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = x
h:
	m.StepsLeft = a
	return n
j:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i != 0 {
		d = i
		goto e
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if p != l1 {
		goto j
	}
	g = d
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn15721(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _ = q, s
	m.StepsLeft = b - 1
	Fn15400(m, l0)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(e) <= uint32(l0) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(f) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(h) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	if l != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 13453036
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = r - o
	s = 13453072
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = t - 1
	goto f
}
func Fn15747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, h, s, c, t, u, i, d, j, v, w, k int32
	var l, x, n, y, o, z, A, B, C, e int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(g)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	c = h + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	i = 1
	d = (t<<8|u-i)&65535 + i
	j = r - d
	if j != 0 {
		goto d
	}
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	k = v + w<<1
	if k != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(x)
	m.StepsLeft = b - 1
	n = Fn15630(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn15708(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn15628(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
b:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, f+d, d+h, j)
	goto e
f:
	if q == 1 {
		goto h
	}
	l = 0
i:
	base.MemoryCopy(m, f+l, c, k)
	goto g
h:
	l = 100
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn15784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	_, _ = p, r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(d) <= uint32(l0) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(e) <= uint32(l0) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 13453036
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = q - n
	r = 13453072
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = s - 1
	goto f
}
func Fn15858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, c, s, l, j, t, f, g, h, n, o, u, p, q int32
	var r, v, i int32
	d = 0
	if l1 == d {
		i = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		i = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	c = Fn15347(m, l0, base.I64_extend_i32_u(e)+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		i = d
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(l)
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*int8)(unsafe.Add(b, uint32(j)+uint32(_consts[160]))))
	if t < l {
		goto e
	}
f:
	i = c
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, k, e)
	goto d
e:
	if j == 91 {
		goto g
	}
	f = j
h:
	g = 1
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g+c))))
	if f == n {
		goto j
	}
	p = n
	q = g
k:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(p)
	r = 1
	g = q + r
	h = h + r
	goto i
g:
	f = 93
	goto h
l:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(v)
	goto f
j:
	o = g + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
	if f != u {
		goto l
	}
	p = f
	q = o
	goto k
}
func Fn15929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, i, j, k, l, g, n, o, p, c, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f << 1
	d = f<<5 | 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(k) {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	if uint32(d) <= uint32(l) {
		goto c
	}
a:
	m.StepsLeft = b - 1
	g = Fn15348(m, l0, l1, base.I64_extend_i32_u(d))
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn15505(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l2 != 0 {
		goto g
	}
e:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	e = c + h<<4
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l2
	m.StepsLeft = b
	return c
c:
	c = l1
	goto d
f:
	if 129 <= uint32(d) {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn15328(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn16037(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, k, l, n, i, o, c, e, p, j, q, r, s, f int32
	_, _ = l, q
	g = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	h = base.I32_wrap_i64(l1)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= d {
		goto a
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = o + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 73
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = s + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967381
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	l = Fn15499(m, l0, 73, h, 1, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
c:
	j = 1
	m.StepsLeft = b - 1
	q = Fn15499(m, l0, 85, j, j, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = b
	return
}
func Fn16105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, h, q, e, i, r, j, k, s, t, f, u, g, v int32
	var w int32
	var l, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p - 168 {
	case 0, 2:
		goto d
	default:
	}
a:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = d + 24
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == r {
		goto f
	}
	j = i - 1
	if j != 0 {
		e = e + 48
		i = j
		goto e
	}
b:
	k = 2
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		g = k
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = t
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == s {
		goto a
	}
	o = n - 1
	if base.B2i32(o == 0) == 0 {
		f = f + 4
		n = o
		goto g
	}
	g = k
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	w = v | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	goto a
f:
	g = 1
	goto c
}
func Fn16216(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	_, _ = p, r
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(d) <= uint32(l0) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(e) <= uint32(l0) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 13453036
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = q - n
	r = 13453072
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = s - 1
	goto f
}
func Fn16243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, n, o, i, p, q, r, j, d, e, k, l, s, t int32
	var u, v, g, w int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == h {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if n != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c
	e = o
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = t
f:
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16242(m, l0, l1-1, l2+4, e, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	if f&16 != 0 {
		goto g
	}
	if f&1 != 0 {
		d = c
		e = h
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn15446(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto b
	}
	d = j
	e = q
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		d = c
		e = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c
	e = p + i
	goto a
c:
	m.StepsLeft = b
	return
e:
	if k&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn15340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	g = u
	goto f
}
func Fn16262(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, o, p, c, q, d, r, s, t, u int32
	var g, v int64
	var h, i, j, k, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = p
d:
	if c == 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if g <= 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if q != 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = base.F64_convert_i64_s(v)
f:
	e = base.F64_div(k, base.F64_convert_i64_u(g))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if r&144 != 0 {
		goto g
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(t)
b:
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(d))) = e
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	n = Fn15468(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto d
	}
h:
	m.StepsLeft = b
	return
e:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(i)&9223372036854775807) < 9218868437227405312 {
		goto i
	}
	j = h
j:
	k = j
	goto f
i:
	j = base.F64_add(h, i)
	goto j
g:
	m.StepsLeft = b - 1
	Fn15389(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn16435(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn16433(m, b)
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
	n = Fn3165(m, N, 8763226, 16, l, l)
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
	H = *(*int32)(unsafe.Add(a, _consts[161]))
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
	z = *(*int32)(unsafe.Add(a, _consts[161]))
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
	D = Fn16437(m, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return D
e:
	r = *(*int32)(unsafe.Add(a, _consts[161]))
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
func Fn16662(m *base.Module, l0 int32, l1 int32) {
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
	Fn16651(m, l, l1)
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
	Fn671(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4475(m, f, 8454132, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[162]))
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
func Fn16858(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4475(m, g, 8454132, g)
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
	n = *(*int32)(unsafe.Add(a, _consts[162]))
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
func Fn16906(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
	Fn671(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[41]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	m.StepsLeft = b - 1
	Fn4475(m, h, 8454132, h)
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
	o = *(*int32)(unsafe.Add(a, _consts[162]))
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
func Fn16972(m *base.Module, l0 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[41]))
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
		y = 8596925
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
	W = Fn668(m, k)
	a = m.M
	b = m.StepsLeft
	h = W
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4477(m, 8734453, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[41]))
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
		u = 8596925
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
	P = Fn668(m, j)
	a = m.M
	b = m.StepsLeft
	g = P
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn17415(m, 0, 8192, 8734453, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = q
	goto a
q:
	C = *(*int32)(unsafe.Add(a, _consts[41]))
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
		p = 8596925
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
	H = Fn668(m, i)
	a = m.M
	b = m.StepsLeft
	f = H
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn17415(m, 0, 8192, 8734453, c+16)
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
	p = 8638543
	goto h
y:
	f = 8651226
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
	u = 8638543
	goto g
t:
	g = 8651226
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
	y = 8638543
	goto f
n:
	h = 8651226
	goto b
p:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = V + 16
	goto b
}
func Fn17031(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, d, n, o, p, q, r, e, s int32
	m.StepsLeft = b - 1
	c = Fn4960(m)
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
	Fn3225(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if i != 0 {
		goto d
	}
b:
	m.StepsLeft = b - 1
	k = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[163])) = 778
	o = 13454592
	*(*int32)(unsafe.Add(a, _consts[164])) = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	m.StepsLeft = b - 1
	Fn4543(m, 13434296, c, o)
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
	Fn4936(m, c)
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
	Fn4652(m, 13454592)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17072(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn17548(m, v, d)
	a = m.M
	c = m.StepsLeft
	if j < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 12191126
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
	q = *(*int32)(unsafe.Add(a, uint32(p<<(uint(g)%32))+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r<<(uint(g)%32))+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = b + 80
	m.StepsLeft = c - 1
	e = Fn883(m, h, 512, 8782224, b)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = 61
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
func Fn17109(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn710(m, l, 8471891, b)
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
	u = Fn5547(m, j, s, t)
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
	Fn4475(m, f, 8716327, f)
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
	i = Fn5550(m, q)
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
func Fn17111(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn710(m, n, 8762133, c)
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
	q = Fn4510(m)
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
	Fn4475(m, e, 8716327, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = e
e:
	m.StepsLeft = a - 1
	d = Fn17099(m, f, i)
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
	Fn17113(m, l1, j)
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
	Fn17112(m, d, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17188(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn17185(m, l0+16)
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
	Fn671(m)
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
	c = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
	n = *(*int32)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[167])))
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
func Fn17250(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn710(m, h, 8762118, b)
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
	s = Fn17251(m, d-280, p, q, r)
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
	Fn4475(m, e, 8399359, e)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17254(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, j, 8602785, c)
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
	f = 8553154
d:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn17670(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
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
func Fn17303(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4998(m, d, 1, 24)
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
	r = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn671(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	h = p
	i = 6
	goto g
e:
	base.MemoryCopy(m, g, e, d)
	goto f
}
func Fn17437(m *base.Module, l0 int32, l1 int32) {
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
	ae = Fn4701(m, c+16, L, 8515007, L)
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
	ag = Fn4701(m, c+16, N, 8420276, N)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
c:
	m.StepsLeft = a - 1
	O = Fn17647(m, c+16)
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
	e = *(*int32)(unsafe.Add(b, _consts[171]))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[172])))
	if base.B2i32(n == 0)|base.B2i32(n != R) != 0 {
		r = n
		s = R
		goto d
	}
	o = e + 1
	p = 8608362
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
	T = int32(*(*uint8)(unsafe.Add(b, _consts[173])))
	if base.B2i32(t == 0)|base.B2i32(t != T) != 0 {
		x = t
		y = T
		goto f
	}
	u = e + 1
	v = 8609058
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
	V = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto g
	}
	A = e + 1
	B = 8629704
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
	ap = Fn1311(m, 8632582, 3)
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
	Y = Fn4701(m, c+16, H, 8574873, H)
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
	aa = Fn4701(m, c+16, I, 8488266, I)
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
	ac = Fn4701(m, c+16, J, 8638543, J)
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
	an = Fn1311(m, 8585510, 2)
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
	aj = Fn1311(m, 8585510, 2)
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
	ah = Fn1311(m, 8796444, 6)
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
	al = Fn1311(m, 8780337, 6)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn17445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn17415(m, 0, p, 8926152, c)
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
	e = 8717105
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
func Fn17449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn331(m, l1, z)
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
	Fn4469(m, 2, 8886483, 0)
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
	d = *(*int32)(unsafe.Add(b, _consts[175]))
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
	Fn4469(m, 2, 8754747, g)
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
func Fn17454(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, p, q, z, A, B, C, D, E, h, i, r, j, F int32
	var k, s, l, n, G, t, H, u, e, c, I, v, w, J, x, K int32
	var L, N, O, f, y int32
	o = *(*int32)(unsafe.Add(b, _consts[176]))
	if o == 0 {
		goto f
	}
	y = o
g:
	m.StepsLeft = a
	return y
f:
	d = *(*int32)(unsafe.Add(b, _consts[177]))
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
	D = Fn4994(m, d+16, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = D
d:
	*(*int32)(unsafe.Add(b, _consts[176])) = f
	y = f
	goto g
b:
	h = 8797534
	i = 0
	m.StepsLeft = a - 1
	Fn17513(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn17662(m, h, 61)
	b = m.M
	a = m.StepsLeft
	if h == r {
		goto j
	}
	j = r - h
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[178]))))
	if F != 0 {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[179]))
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
	G = Fn17672(m, h, l, j)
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
	v = Fn17670(m, c)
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
	K = Fn4994(m, c, x)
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
	A = Fn4994(m, p, q)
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
	N = Fn4993(m, 8986334)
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
func Fn17665(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn17670(m, l0)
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
func Fn17689(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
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
func Fn17725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn697(m, e, c+12, 1)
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
	Fn680(m, i, 8890548, 0)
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
	Fn673(m, k, n, o, o, l)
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
	Fn1010(m, l1, p, (d-p*l3)*l2)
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
	Fn672(m, g, g)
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
func Fn17726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	t = Fn697(m, e, c+12, 1)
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
	Fn680(m, i, 8890548, 0)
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
	Fn673(m, k, n, o, o, l)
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
	Fn1010(m, l1, d*l2, 0)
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
	Fn672(m, g, g)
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
	Fn1008(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, j, e, k, v, l, n, f, w, x, y, o, g, p, z int32
	var q, r, h, A, B, i, s, C, D, E, t, F, G, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	e = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn17663(m, 8657796, k)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto h
	}
	l = e + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		e = l
		k = n
		goto g
	}
c:
	f = 0
i:
	if f != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y != 32768 {
		goto l
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn17663(m, 8654161, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto n
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto m
	}
d:
	h = 0
o:
	if h == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	m.StepsLeft = a - 1
	Fn11710(m, A, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+344)) = 0
	i = l0 + 344
	s = l0 + 348
	m.StepsLeft = a - 1
	C = Fn6694(m, h, i, 0, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)))
	if E != 0 {
		c = 1
		goto a
	}
	t = 0
	F = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn11710(m, F, 8986334, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	c = t
a:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
h:
	f = e
	goto i
j:
	m.StepsLeft = a - 1
	w = Fn6679(m, f, l0+l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	goto k
b:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 1
n:
	h = g
	goto o
p:
	m.StepsLeft = a
	return 1
}
func Fn17782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[180]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[180]))))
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
	Fn12594(m, n, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, x, l1, 19)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		z = *(*int32)(unsafe.Add(a, uint32(o)+44))
		*(*int32)(unsafe.Add(a, uint32(o)+44)) = z | 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8155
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
	h = l4*40 + 11030048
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
