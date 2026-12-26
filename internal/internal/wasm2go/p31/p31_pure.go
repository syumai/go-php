package p31

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p30"
	"unsafe"
)

func Fn48(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, g int64
	var d, h, f int32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	c = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(c) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) <= uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(f&127)<<(uint(c)%64) | g
	if f < 0 {
		c = c + 7
		goto b
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, g, h, q, r, d, s, e, t, u, l, v, w int32
	var x, y, z, c, A, B, n, C, D, E, o, F, G, H, p, I int32
	var J int32
	var K, L int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i == 0 {
		goto f
	}
	j = 0
	k = i
	g = j
	h = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h < k {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 == 0 {
		goto i
	}
	if c == l2 {
		goto j
	}
	if c == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J | -2147483648
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)+180))
	d = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if d == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l0 + 32 + (s+-32)&-16
	m.StepsLeft = b - 1
	Fn3217(m, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	l = l1 + (u+-32)&-16
	K = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 10 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3630(m, x+24, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	k = z
	g = g + 4
	h = h + 1
	goto g
a:
	m.StepsLeft = b
	return
i:
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var W, t, d, u, l, v, w, x, n, o, X, y, p, z, e, q int32
	var A, B, Y, f, g, Z, h, aa, C, D, c, E, F, G, H, I int32
	var i, r, J, K, L, N, ab, j, s, ac, k int32
	var O, P, Q, ad, ae, R, S, T, U, af, ag, V int64
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if W < t {
		k = 0
		goto a
	}
	d = t + -1
	u = d << 2
	l = 20
	v = u + l
	w = l0 + v
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	n = l1 + l
	o = n + u
	X = *(*int32)(unsafe.Add(b, uint32(o)))
	y = X + 1
	p = base.I32_div_u_s(x, y)
	z = l0 + l
	if uint32(x) < uint32(y) {
		h = d
		goto b
	}
	O = 0
	e = z
	q = n
	P = O
	Q = O
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int64(*(*uint32)(unsafe.Add(b, uint32(e))))
	ae = int64(*(*uint32)(unsafe.Add(b, uint32(q))))
	R = ae*base.I64_extend_i32_u(p) + Q
	S = ad - (P + R&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(e))) = uint32(S)
	A = 4
	T = 32
	B = q + A
	if uint32(B) <= uint32(o) {
		e = e + A
		q = B
		P = int64(uint64(S)>>(uint(T)%64)) & 1
		Q = int64(uint64(R) >> (uint(T) % 64))
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(w)))
	if Y != 0 {
		h = d
		goto b
	}
	f = d
	g = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < 25 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0+g+-4)))
	if Z != 0 {
		goto c
	}
	f = f + -1
	g = g + -4
	goto g
a:
	m.StepsLeft = a
	return k
b:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	D = aa - C
	if D != 0 {
		H = D
		goto d
	}
	c = C<<2 + 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	F = *(*int32)(unsafe.Add(b, uint32(l1+c)))
	if E == F {
		goto i
	}
	if uint32(E) < uint32(F) {
		goto j
	}
	G = 1
k:
	I = G
l:
	if I < 0 {
		k = p
		goto a
	}
	i = z
	r = n
	U = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int64(*(*uint32)(unsafe.Add(b, uint32(i))))
	ag = int64(*(*uint32)(unsafe.Add(b, uint32(r))))
	V = af - (U + ag)
	*(*uint32)(unsafe.Add(b, uint32(i))) = uint32(V)
	J = 4
	K = r + J
	if uint32(K) <= uint32(o) {
		i = i + J
		r = K
		U = int64(uint64(V)>>32) & 1
		goto m
	}
	L = p + 1
	N = h<<2 + 20
	ab = *(*int32)(unsafe.Add(b, uint32(l0+N)))
	if ab != 0 {
		k = L
		goto a
	}
	j = N
	s = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j < 25 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0+j+-4)))
	if ac != 0 {
		goto e
	}
	j = j + -4
	s = s + -1
	goto n
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	h = f
	goto b
d:
	I = H
	goto l
o:
	H = 0
	goto d
i:
	if 24 < c+4 {
		c = c + -4
		goto h
	}
	goto o
j:
	G = -1
	goto k
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = s
	k = L
	goto a
}
func Fn223(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, f, j, u, k, v, g, l, w, n, x, d, o, y, p int32
	var z, q, h, i, A, e, r, B, s, C, D, E, F int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if j&64 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	k = u + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = k
	if k != 0 {
		goto d
	}
	if j&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if l&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	n = w + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = n
	if n != 0 {
		goto e
	}
	if l&128 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	p = y + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	q = t & 1
	h = c + 40
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(i) < uint32(A) {
		goto k
	}
	if q == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	e = *(*int32)(unsafe.Add(b, uint32(h+-8)))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	s = B + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = s
	if s != 0 {
		goto c
	}
	if r&128 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
c:
	if q == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn5097(m, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	h = h + 24
	i = i + 1
	goto j
m:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn5095(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn296(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, g, l, w, x, y, z, n, d, A, i, o, j, B, k int32
	var C, p, D, q, r, s, E, F, G, e, H, I, t, J, K, L int32
	var N, f, O, P, u, Q int32
	var h int64
	_ = L
	v = m.G0
	c = v - 1056
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	w = Fn2944(m, g, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn2932(m, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	n = 1024
	base.MemoryFill(m, c, int32(0), n)
	m.StepsLeft = b - 1
	d = Fn2930(m, g, c, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d < 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if i == 0 {
		k = d
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = o + d
	B = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if uint32(j) < uint32(B) {
		q = j
		r = i
		s = o
		goto f
	}
	k = j
e:
	m.StepsLeft = b - 1
	Fn5447(m, c+1024, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = k
	r = p
	s = D
f:
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, r+s+16, c, d)
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	m.StepsLeft = b - 1
	F = Fn297(m, l1, c+1024, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if e == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	t = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if K == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn297(m, l1, c+1024, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if f == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	u = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	if d == 1024 {
		goto d
	}
	goto c
	goto c
}
func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, k, ab, E, F, o, p, G, ac, ad, H, ae, af, ag, i, I int32
	var q, J, K, r, f, ah, g, L, s, t, N, d, c, j, O, e int32
	var ai, aj, ak, al, am, an, ao, ap, h, aq, P, u, ar, Q, v, as int32
	var R, w, at, S, x, au, T, y, av, U, V, aw, z, W, ax, X int32
	var Y, l, ay, A, az, aA, B, aB, C, n, Z, aC, aD, aE, aF int32
	var D int64
	aa = m.G0
	k = aa - 16
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if E != 0 {
		goto m
	}
	H = 0
n:
	if H != 0 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	af = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = af
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = g
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	L = l1 + 40
	s = 8437376
	t = 11
	N = 0
	d = 5381
	c = N
	j = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = t + j
	if uint32(O) < 8 {
		goto r
	}
	e = 33
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	d = (((((((d*e+ai)*e+aj)*e+ak)*e+al)*e+am)*e+an)*e+ao)*e + ap
	c = c + 8
	j = j + -8
	goto q
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 16
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8486084, k)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = E + 1
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F + -1
	G = 0
	if p == G {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+o)))
	if ad != ab {
		F = p
		o = o + 4
		goto s
	}
t:
	H = base.B2i32(p != G)
	goto n
p:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(I-q) < 24 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 24
	g = q
	goto e
a:
	m.StepsLeft = b
	return 0
u:
	J = I - i
	K = 40
	if uint32(K) < uint32(J) {
		goto v
	}
	r = K
w:
	m.StepsLeft = b - 1
	f = Fn5415(m, r)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + r
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 40
	g = f + 16
	goto e
v:
	r = J
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	n = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if n == 59 {
		goto b
	}
	if n == 0 {
		goto b
	}
	if n == 51 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z)+252))
	if aC != n {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aD != l1 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = 51
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return 0
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aB
	goto f
y:
	if B != 0 {
		goto x
	}
	C = 0
	goto f
r:
	h = s - j
	switch O {
	default:
		z = d
	case 1:
		goto z
	case 2:
		T = d
		y = h
		goto g
	case 3:
		goto A
	case 4:
		R = d
		w = h
		goto h
	case 5:
		goto B
	case 6:
		P = d
		u = h
		goto i
	case 7:
		goto C
	}
D:
	W = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+12))
	X = W + (ax|z)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != -1 {
		goto F
	}
	B = 0
G:
	goto y
j:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	z = U*33 + aw
	goto D
g:
	av = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = T*33 + av
	V = y + 1
	goto j
k:
	au = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	T = S*33 + au
	y = x + 1
	goto g
h:
	at = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	S = R*33 + at
	x = w + 1
	goto k
l:
	as = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	R = Q*33 + as
	w = v + 1
	goto h
i:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	Q = P*33 + ar
	v = u + 1
	goto l
C:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	P = d*33 + aq
	u = s - j + 1
	goto i
z:
	U = d
	V = h
	goto j
A:
	S = d
	x = h
	goto k
B:
	Q = d
	v = h
	goto l
F:
	l = W + Y
	ay = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ay != z|-2147483648 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if az != t {
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn7207(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		B = l
		goto G
	}
d:
	X = l + 12
	goto E
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, v, l, n, w, x, y, z, A, B, h, f, e, o int32
	var i, p, q, j, d, C, r, g, k, D, E, F, s, G int32
	t = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(v+l1<<2)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = w
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(x != -1)
	y = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if y != n {
		k = t
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if z&128 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A | 1024
c:
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	h = B << 2
	f = (h + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(o-i) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
e:
	if h == 0 {
		k = g
		goto b
	}
	base.MemoryFill(m, g, int32(0), h)
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	D = Fn5225(m, l0+40, l, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + s
	*(*int32)(unsafe.Add(a, uint32(c))) = F + s
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8562984, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto g
	}
	j = q
h:
	m.StepsLeft = b - 1
	d = Fn5415(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r + f
	g = r
	goto e
g:
	j = p
	goto h
a:
	m.StepsLeft = b
	return
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, c, q, u, v, w, x, r, y, z, d, A, g, B int32
	var h, C, i, D, E, s, j, F, G, H, k, I, l, J, n, K int32
	var L, o, t, N, O int32
	e = l2 + 12
	f = 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) <= uint32(f+-1) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if q == 256 {
		goto g
	}
	if q != 64 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn465(m, l0, l1, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	e = e + 4
	f = f + 1
	goto e
f:
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto h
	}
	i = 1
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
	j = i
j:
	F = 123
	*(*uint8)(unsafe.Add(a, uint32(s+j+15))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	m.StepsLeft = b - 1
	Fn451(m, l0, c, 0, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto k
	}
	n = 1
l:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n
	t = L
m:
	N = 125
	*(*uint8)(unsafe.Add(a, uint32(t+o+15))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = o
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x != 64 {
		goto a
	}
	if f == p {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if y != 64 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if d == 91 {
		goto a
	}
	if d == 95 {
		goto a
	}
	if 126 < uint32(d) {
		goto a
	}
	if uint32((d+-48)&255) < 10 {
		goto a
	}
	if uint32((d&223+-65)&255) < 26 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn451(m, l0, c, 0, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(C) {
		s = g
		j = h
		goto j
	}
	i = h
	goto i
k:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(J) {
		o = l
		t = k
		goto m
	}
	n = l
	goto l
}
func Fn478(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, f, g, o, h, i, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, j, E, F, G, e, H, I, J, K, L int32
	var N, O, k, P, l, Q, R, S, d int32
	_, _, _, _, _ = q, v, C, F, K
	n = m.G0
	c = n - 16
	m.G0 = c
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn501(m, c, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = g + -392
	switch h {
	case 0, 1:
		d = f
		goto b
	case 2, 3, 4, 6:
		goto d
	case 5:
		goto e
	case 7:
		goto f
	default:
	}
	if g == 0 {
		goto g
	}
d:
	e = 0
	H = *(*int32)(unsafe.Add(b, _consts[17]))
	I = *(*int32)(unsafe.Add(b, _consts[18]))
	J = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, H, I)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if uint32(h) < 6 {
		d = e
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if N&255 != 6 {
		d = e
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if O&255 == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	P = *(*int32)(unsafe.Add(b, uint32(k)))
	l = P + -1
	*(*int32)(unsafe.Add(b, uint32(k))) = l
	if l != 0 {
		d = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5416(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	f = d
	goto c
g:
	m.StepsLeft = a - 1
	Fn3383(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	s = *(*int32)(unsafe.Add(b, _consts[17]))
	t = *(*int32)(unsafe.Add(b, _consts[18]))
	u = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, s, t)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn501(m, c, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 397 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, _consts[17]))
	A = *(*int32)(unsafe.Add(b, _consts[18]))
	B = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	j = 1
	E = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8581385, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = j
	goto b
e:
	if f != 0 {
		d = 1
		goto b
	}
	i = 1
	p = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 8570557, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn500(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, g, n, o, p, q, r, s, t, h, u, i, j, d int32
	var k, v, e, w, x, y, z, A, B, C, D, E, F int32
	_, _, _ = v, w, y
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
c:
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	d = o
	k = p
d:
	*(*int32)(unsafe.Add(a, _consts[26])) = d + k
	v = 12
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	w = 20
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = d + (x - e)
	y = 24
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = d + (z - e)
	A = 16
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = d + (B - e)
	m.G0 = c + A
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	D = Fn517(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474103, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+12, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[24])) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[25])) = j
	d = i
	k = j
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn532(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, h, V, J, W, X, o, aL, Y, c, aM, Z, aN, aa, ab, aO int32
	var K, aP, L, N, ac, ad, i, d, ae, af, aQ, p, ag, ah, ai, A int32
	var q, aj, ak, r, al, am, B, s, an, ao, t, ap, O, C, u, aq int32
	var ar, v, as, at, au, f, e, g, j, aR, D, E, P, Q, av, aw int32
	var ax, ay, R, w, x, y, k, l, n, F, G, az, aA, aB, aC, aD int32
	var aE, H, I, aS, aF, aT, aU, aG, aH, aV, aW, aI, S, aJ, T, U int32
	var aX, aY, z int32
	_ = aT
	aK = m.G0
	h = aK - 16
	m.G0 = h
	V = l1 >> 31
	J = l1 ^ V - V + 1
	if base.F64_ne(l0, float64(0)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(W)
	if l1 != 0 {
		goto j
	}
	X = 2
k:
	m.StepsLeft = b - 1
	o = Fn7236(m, X)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		z = W
		goto c
	}
	aL = 48
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aL)
	Y = o + 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	if l1 != 0 {
		aI = Y
		S = o
		aJ = J
		goto f
	}
	z = o
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return z
f:
	T = aI ^ -1 + (aJ + S)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U + 1
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aX)
	T = T + -1
	goto l
i:
	m.StepsLeft = b - 1
	c = Fn161(m, l0, l4|2, l1, l2, l3, h+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z != 9999 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = c + -4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(ab) % 32)
	m.StepsLeft = b - 1
	Fn150(m, aa)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
	if c != aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
p:
	if aN == 73 {
		goto q
	}
	K = 8527406
r:
	m.StepsLeft = b - 1
	aP = Fn7221(m, K)
	a = m.M
	b = m.StepsLeft
	L = aP + 1
	m.StepsLeft = b - 1
	N = Fn7235(m, L)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto g
	}
	if L == 0 {
		goto g
	}
	base.MemoryCopy(m, N, K, L)
g:
	z = N
	goto c
j:
	X = J
	goto k
n:
	m.StepsLeft = b
	return 0
o:
	ac = 0
	if l4 != 0 {
		goto s
	}
	ad = ac
t:
	i = ad + J
	m.StepsLeft = b - 1
	d = Fn7236(m, i+1)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto u
	}
	ae = c + -4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(af) % 32)
	m.StepsLeft = b - 1
	Fn150(m, ae)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if c != aQ {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
v:
	z = ac
	goto c
q:
	K = 8530353
	goto r
u:
	if i != 0 {
		goto w
	}
	aF = c
x:
	m.StepsLeft = b - 1
	aT = Fn7221(m, aF)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d + (aU - c)
	aG = c + -4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(aH) % 32)
	m.StepsLeft = b - 1
	Fn150(m, aG)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
	if c != aV {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
y:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = aW
	S = d
	aJ = i
	goto f
s:
	ad = Z
	goto t
w:
	p = i + -1
	if (c^d)&3 == 0 {
		goto z
	}
	w = d
	x = c
	y = p
d:
	if y == 0 {
		H = w
		I = x
		goto e
	}
	k = w
	l = x
	n = y
b:
	F = k
	G = l
	az = n
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aA)
	if aA == 0 {
		H = F
		I = G
		goto e
	}
	aB = 1
	aC = F + aB
	aD = G + aB
	aE = az + -1
	if aE != 0 {
		F = aC
		G = aD
		az = aE
		goto A
	}
	H = aC
	I = aD
e:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	aF = I
	goto x
z:
	ag = 0
	if c&3 == ag {
		goto h
	}
	if p == 0 {
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	if ah != 0 {
		goto B
	}
	k = d
	l = c
	n = p
	goto b
a:
	if j == 0 {
		H = f
		I = e
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aR == 0 {
		w = f
		x = e
		y = g
		goto d
	}
	if uint32(g) < 4 {
		w = f
		x = e
		y = g
		goto d
	}
	D = f
	E = e
	P = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	av = -2139062144
	if (16843008-Q|Q)&av != av {
		k = D
		l = E
		n = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	aw = 4
	ax = D + aw
	ay = E + aw
	R = P + -4
	if 3 < uint32(R) {
		D = ax
		E = ay
		P = R
		goto C
	}
	w = ax
	x = ay
	y = R
	goto d
h:
	f = d
	e = c
	g = p
	j = base.B2i32(p != ag)
	goto a
B:
	ai = 1
	A = d + ai
	q = i + -2
	aj = 0
	ak = base.B2i32(q != aj)
	r = c + ai
	if r&3 == aj {
		f = A
		e = r
		g = q
		j = ak
		goto a
	}
	if q == 0 {
		f = A
		e = r
		g = q
		j = ak
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		k = A
		l = r
		n = q
		goto b
	}
	am = 2
	B = d + am
	s = i + -3
	an = 0
	ao = base.B2i32(s != an)
	t = c + am
	if t&3 == an {
		f = B
		e = t
		g = s
		j = ao
		goto a
	}
	if s == 0 {
		f = B
		e = t
		g = s
		j = ao
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ap)
	if ap == 0 {
		k = B
		l = t
		n = s
		goto b
	}
	O = 3
	C = d + O
	u = i + -4
	aq = 0
	ar = base.B2i32(u != aq)
	v = c + O
	if v&O == aq {
		f = C
		e = v
		g = u
		j = ar
		goto a
	}
	if u == 0 {
		f = C
		e = v
		g = u
		j = ar
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(as)
	if as == 0 {
		k = C
		l = v
		n = u
		goto b
	}
	at = 4
	au = i + -5
	f = d + at
	e = c + at
	g = au
	j = base.B2i32(au != 0)
	goto a
m:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aY)
	z = S
	goto c
}
func Fn602(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, i, t, A, B, u, d, e, c, f, j, C, D, k, g, v int64
	var h, E, w, x, l int64
	var n, y, o, z, p, q, F, r int32
	s = 1
	m.StepsLeft = a - 1
	i = Fn595(m, l0, s, s)
	b = m.M
	a = m.StepsLeft
	if 4 < i {
		t = i + -7
	} else {
		t = i
	}
	*(*int64)(unsafe.Add(b, uint32(l3))) = l0
	if l0&3 == 0 {
		A = base.I64_rem_s(l0, int64(100))
		if A == 0 {
			B = base.I64_rem_s(l0, int64(400))
			n = base.B2i32(B == 0)
		} else {
			n = 1
		}
	} else {
		n = 0
	}
	u = 1
	d = l0 + u
	e = l1*7 + l2 - t + -7 + u
	y = n
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e < 1 {
			h = d + -2
			*(*int64)(unsafe.Add(b, uint32(l3))) = h
			if h&3 == 0 {
				E = base.I64_rem_s(h, int64(100))
				if E == 0 {
					w = base.I64_rem_s(h, int64(400))
					F = base.B2i32(w == 0)
					if w == 0 {
						x = 366
					} else {
						x = 365
					}
					l = x
					r = F
				} else {
					l = 366
					r = 1
				}
			} else {
				l = 365
				r = 0
			}
			d = d + -1
			e = l + e
			y = r
			continue
		}
		break
		break
	}
	c = d
	f = e
	o = y
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if o&1 != 0 {
			j = 366
		} else {
			j = 365
		}
		if f <= j {
			break
		}
		*(*int64)(unsafe.Add(b, uint32(l3))) = c
		if c&3 == 0 {
			C = base.I64_rem_s(c, int64(100))
			if C == 0 {
				D = base.I64_rem_s(c, int64(400))
				q = base.B2i32(D == 0)
			} else {
				q = 1
			}
		} else {
			q = 0
		}
		c = c + 1
		f = f - j
		o = q
		continue
		break
	}
	if o&1 != 0 {
		z = 8643552
	} else {
		z = 8643616
	}
	k = 1
	g = f
	p = z + 4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		*(*int64)(unsafe.Add(b, uint32(l4))) = k
		v = int64(*(*int32)(unsafe.Add(b, uint32(p))))
		if g <= v {
			break
		}
		k = k + 1
		g = g - v
		p = p + 4
		continue
		break
	}
	*(*int64)(unsafe.Add(b, uint32(l5))) = g
	m.StepsLeft = a
	return
}
func Fn621(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var o, F, G, e, f int64
	var c, H, I, J, d, g, K, p, L, q, N, O, P, r, h, s int32
	var i, j, t, u, v, w, x, k, y, z, A, Q, B, C, D, l int32
	var n, R, E int32
	o = 0
	if l1&3 == o {
		goto c
	}
	c = 0
a:
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch H + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		f = o
	}
b:
	m.StepsLeft = a
	return f
c:
	F = base.I64_rem_s(l1, int64(100))
	if F != 0 {
		c = 1
		goto a
	}
	G = base.I64_rem_s(l1, int64(400))
	c = base.B2i32(G == 0)
	goto a
d:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = (base.I64_extend_i32_u(c&base.B2i32(59 < E)) + base.I64_extend_i32_s(E+-1)) * 86400
	goto b
f:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(d < 3)))
	K = base.I32_div_s(g, int32(400))
	p = base.I32_rem_s(g, int32(100))
	L = base.I32_div_s(g, int32(-100))
	q = 1
	N = base.I32_rem_s(d+9, int32(12))
	O = base.I32_div_s(base.I32_extend16_s(N*26+24), int32(10))
	P = base.I32_div_s(base.I32_extend8_s(p), int32(4))
	r = 7
	h = base.I32_rem_s(K+p+L<<(uint(q)%32)+base.I32_extend16_s(O+q)+base.I32_extend8_s(P), r)
	if h < 0 {
		goto g
	}
	s = h
h:
	i = J - s
	if i < 0 {
		goto i
	}
	j = i
j:
	t = c*48 + 8643808
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = 1
	if v < u {
		goto k
	}
	w = v
l:
	x = w
	k = j * 86400
	y = j
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = x + -1
	if z == 0 {
		goto n
	}
	A = y + 7
	Q = *(*int32)(unsafe.Add(b, uint32(t+d<<2+-4)))
	if A < Q {
		x = z
		k = k + 604800
		y = A
		goto m
	}
n:
	B = d + -1
	C = 0
	if C < B {
		goto o
	}
	D = C
p:
	l = D
	e = base.I64_extend_i32_s(k)
	n = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)))
	l = l + -1
	e = e + base.I64_extend_i32_s(R*86400)
	n = n + 4
	goto q
e:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return base.I64_extend_i32_s(I * 86400)
g:
	s = h + r
	goto h
i:
	j = i + 7
	goto j
k:
	w = u
	goto l
o:
	D = B
	goto p
}
func Fn632(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, f, v, w, g, x, d, h, y, z, i, A, B, j int32
	var C, D, k, E, l, F, n, G, H, o, I, p, J, K int32
	var L, N, O, P, Q, R, e, q, S, T, r, s int64
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn628(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	e = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = q
	S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = S
	if e == 0 {
		r = q
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn5415(m, base.I32_wrap_i64(e)<<3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	g = Fn5415(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = d << 3
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	base.MemoryCopy(m, f, y, h)
d:
	if d == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	base.MemoryCopy(m, g, z, d)
e:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	r = T
c:
	m.StepsLeft = b - 1
	i = Fn5415(m, base.I32_wrap_i64(r)*20)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = B * 20
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	base.MemoryCopy(m, i, C, j)
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	k = Fn5415(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, k, F, l)
g:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn5415(m, base.I32_wrap_i64(s)<<4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = H << 4
	if o == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	base.MemoryCopy(m, n, I, o)
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if p == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	J = Fn5425(m, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = J
h:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var c, u, v, w, x, f, o, N, j, y, O, p, z, A, B, C int32
	var D, g, q, P, k, E, Q, r, F, l, h, G, H, I, J, i int32
	var s, R, n, K, S, t, L, b, d int32
	c = -1
	switch l1 + c {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		l = 127
		h = 9097088
		goto c
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8, 9, 10:
		goto o
	case 11, 12:
		goto p
	default:
		d = c
	}
b:
	m.StepsLeft = a
	return d
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = b
	d = 0
	goto b
o:
	if 93 < uint32(l0+-32) {
		d = c
		goto b
	}
	b = l0
	goto a
p:
	if l0 == 92 {
		d = c
		goto b
	}
	if 4294967202 <= uint32(l0+-126) {
		b = l0
		goto a
	}
	d = c
	goto b
c:
	if uint32(l0) < 128 {
		b = l0
		goto a
	}
	G = 0
	if 65535 < uint32(l0) {
		t = G
		goto d
	}
	H = h
	I = h + l<<2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I + -4
	i = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(J) < uint32(i) {
		t = G
		goto d
	}
	s = 2
	R = base.I32_div_s((J-i)>>(uint(s)%32), s)
	n = i + R<<(uint(s)%32)
	K = int32(*(*uint16)(unsafe.Add(e, uint32(n))))
	if l0 < K {
		H = i
		I = n
		goto q
	}
	if uint32(l0) <= uint32(K) {
		goto g
	}
	i = n + 4
	goto r
l:
	l = 128
	h = 9098112
	goto c
n:
	l = 128
	h = 9097600
	goto c
m:
	if l0 == 127 {
		d = c
		goto b
	}
	l = 128
	h = 9096576
	goto c
i:
	if uint32(l0) < 128 {
		b = l0
		goto a
	}
	if uint32(l0+-160) < 96 {
		b = l0
		goto a
	}
	A = 0
	if 65535 < uint32(l0) {
		r = A
		goto e
	}
	B = 9096464
	C = 9096572
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = C + -4
	g = B
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(D) < uint32(g) {
		r = A
		goto e
	}
	q = 2
	P = base.I32_div_s((D-g)>>(uint(q)%32), q)
	k = g + P<<(uint(q)%32)
	E = int32(*(*uint16)(unsafe.Add(e, uint32(k))))
	if l0 < E {
		B = g
		C = k
		goto s
	}
	if uint32(l0) <= uint32(E) {
		goto u
	}
	g = k + 4
	goto t
j:
	if uint32(l0) < 164 {
		b = l0
		goto a
	}
	if uint32(l0+-191) < 65 {
		b = l0
		goto a
	}
	u = 0
	if 65535 < uint32(l0) {
		p = u
		goto f
	}
	v = 9096352
	w = 9096460
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w + -4
	f = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(f) {
		p = u
		goto f
	}
	o = 2
	N = base.I32_div_s((x-f)>>(uint(o)%32), o)
	j = f + N<<(uint(o)%32)
	y = int32(*(*uint16)(unsafe.Add(e, uint32(j))))
	if l0 < y {
		v = f
		w = j
		goto v
	}
	if uint32(l0) <= uint32(y) {
		goto x
	}
	f = j + 4
	goto w
k:
	if uint32(l0) < 161 {
		b = l0
		goto a
	}
	if l0 == 173 {
		b = l0
		goto a
	}
	if l0 != 8470 {
		goto y
	}
	b = 240
	goto a
h:
	if uint32(l0) <= 255 {
		b = l0
		goto a
	}
	d = c
	goto b
y:
	if l0 == 167 {
		b = 253
		goto a
	}
	if 94 < uint32(l0+-1025) {
		d = c
		goto b
	}
	if l0 == 1037 {
		d = c
		goto b
	}
	if l0 == 1104 {
		d = c
		goto b
	}
	if l0 == 1117 {
		d = c
		goto b
	}
	b = l0 + -864
	goto a
z:
	if z != 0 {
		b = z
		goto a
	}
	d = c
	goto b
f:
	z = p & 255
	goto z
x:
	O = int32(*(*uint8)(unsafe.Add(e, uint32(j)+2)))
	p = O
	goto f
A:
	if F != 0 {
		b = F
		goto a
	}
	d = c
	goto b
e:
	F = r & 255
	goto A
u:
	Q = int32(*(*uint8)(unsafe.Add(e, uint32(k)+2)))
	r = Q
	goto e
B:
	if L != 0 {
		b = L
		goto a
	}
	d = c
	goto b
d:
	L = t & 255
	goto B
g:
	S = int32(*(*uint8)(unsafe.Add(e, uint32(n)+2)))
	t = S
	goto d
	goto g
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, g, I, J, K, k, r, s, l, d, t, u, L, c, N, v int32
	var O, w, P, Q, R, S, T, h, U, i, V, x, j, W, n, e int32
	var y, z, A, B, o, C, D, E, p, F, G, X, f, q, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _, _, _ = J, P, R, Z, ab, ae, ag, ai
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(b, _consts[31]))
	if I != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	J = Fn2725(m, 8534696, 4)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	k = 0
	if k < l0 {
		goto g
	}
	r = k
h:
	s = l0 + -1
	l = l2
	d = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, _consts[31]))
	if r == d {
		goto j
	}
	if t != 0 {
		goto k
	}
	if d != 0 {
		goto l
	}
	u = 8495937
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = u
	m.StepsLeft = a - 1
	Fn750(m, 8549827, g)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, _consts[31]))
	w = N
o:
	if w != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	P = Fn2725(m, 8534797, 15)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	ad = *(*int32)(unsafe.Add(b, _consts[31]))
	if ad != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ae = Fn2725(m, 8535146, 6)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	l = l + 4
	d = d + 1
	goto i
a:
	m.StepsLeft = a
	return
g:
	r = l0
	goto h
j:
	if t != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	ai = Fn2725(m, 8573431, 6)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
r:
	m.G0 = g + 16
	m.StepsLeft = a
	return
l:
	u = l1
	goto m
s:
	if c&3 == 0 {
		e = c
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T != 0 {
		goto t
	}
	q = c - c
u:
	if v != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn766(m, c, q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
n:
	v = *(*int32)(unsafe.Add(b, _consts[31]))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O != 0 {
		goto s
	}
	w = v
	goto o
p:
	m.StepsLeft = a - 1
	R = Fn2725(m, 8570557, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
c:
	q = f - c
	goto u
b:
	y = e + -5
	z = e + -4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 4
	B = y + A
	o = z + A
	C = *(*int32)(unsafe.Add(b, uint32(o)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = o
		goto w
	}
	E = B
	p = o
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 1
	G = E + F
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		E = G
		p = p + F
		goto x
	}
	f = G
	goto c
t:
	h = c + 1
	if h&3 == 0 {
		e = h
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		f = i
		goto c
	}
	x = 3
	j = c + x
	if j&x == 0 {
		e = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
	goto b
v:
	m.StepsLeft = a - 1
	Z = Fn2725(m, c, q)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s <= d {
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn2725(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
q:
	if s != d {
		goto e
	}
	m.StepsLeft = a - 1
	ag = Fn2725(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, H, I, t, J, K, L, u, l, n, o, h, N, e, O int32
	var P, d, Q, R, S, T, i, U, j, V, k, W, p, f, v, w int32
	var x, y, q, z, A, B, r, C, D, X, g, E, Y, Z, s, F int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _ = O, Y, ab, ad
	G = m.G0
	c = G - 192
	m.G0 = c
	if l1 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if H == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	I = *(*int32)(unsafe.Add(b, _consts[31]))
	if I != 0 {
		goto i
	}
	t = 8549776
j:
	m.StepsLeft = a - 1
	Fn750(m, t, c+48)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if K&4 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = L * 24
	n = u
	o = u + 20
	h = 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if N == 0 {
		s = h
		goto f
	}
	e = *(*int32)(unsafe.Add(b, uint32(o)))
	if e == 0 {
		s = h
		goto f
	}
	if h != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	O = Fn2725(m, 8570457, 2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	d = e + 16
	Q = *(*int32)(unsafe.Add(b, _consts[31]))
	if Q != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn766(m, d, R)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	s = 0
f:
	F = 24
	l = l + -24
	n = n + F
	o = o + F
	h = s
	goto k
d:
	m.G0 = c + 192
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8507547
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn754(m, 2, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a - 1
	ad = Fn536(m, c+64, 128, 8433774, c+32)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8505883
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 64
	m.StepsLeft = a - 1
	Fn754(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
i:
	t = 8570067
	goto j
a:
	m.StepsLeft = a
	return
e:
	aa = *(*int32)(unsafe.Add(b, _consts[31]))
	if aa != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn2725(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
m:
	if d&3 == 0 {
		f = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if T != 0 {
		goto o
	}
	E = d - d
p:
	m.StepsLeft = a - 1
	Y = Fn2725(m, d, E)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
c:
	E = g - d
	goto p
b:
	v = f + -5
	w = f + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	q = w + x
	z = *(*int32)(unsafe.Add(b, uint32(q)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = q
		goto q
	}
	B = y
	r = q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	X = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if X != 0 {
		B = D
		r = r + C
		goto r
	}
	g = D
	goto c
o:
	i = e + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		g = i
		goto c
	}
	j = e + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		g = j
		goto c
	}
	k = e + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if W == 0 {
		g = k
		goto c
	}
	p = e + 20
	if p&3 != 0 {
		g = p
		goto c
	}
	f = p
	goto b
}
func Fn769(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, i, s, t, u, P, v, o, w, Q, R, S, x, y, z, A int32
	var T, U, j, d, V, W, X, Y, c, Z, aa, k, ab, l, ac, B int32
	var n, ad, p, e, C, D, E, F, q, G, H, I, r, J, K, ae int32
	var g, f, h, af, L, N, ag int32
	O = m.G0
	i = O - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < 2 {
		goto g
	}
	t = 1
	u = 0
	m.StepsLeft = b - 1
	Fn3420(m, u, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	x = t
	y = u
	z = v
	A = v
h:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, A, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	c = Fn3540(m, j+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Y)
	goto d
e:
	if j != 0 {
		goto i
	}
	goto f
k:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	j = U
	goto e
g:
	if s == 0 {
		goto f
	}
	o = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto k
	}
	if w == 1 {
		j = 0
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn3453(m, o, i+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = S
	goto e
a:
	m.StepsLeft = b
	return
l:
	x = 9
	y = 1
	z = o
	A = 5
	goto h
j:
	if c&3 == 0 {
		e = c
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa != 0 {
		goto m
	}
	f = c - c
n:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	L = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	N = h + 16
	if f == L {
		goto o
	}
	base.MemoryCopy(m, N, c, f)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(ag)
	goto d
c:
	f = g - c
	goto n
b:
	C = e + -5
	D = e + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	q = D + E
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = q
		goto p
	}
	I = F
	r = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae != 0 {
		I = K
		r = r + J
		goto q
	}
	g = K
	goto c
m:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 0 {
		g = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac == 0 {
		g = l
		goto c
	}
	B = 3
	n = c + B
	if n&B == 0 {
		e = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ad == 0 {
		g = n
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
	goto b
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, x, y, z, n, A, o, i, e, p, j, k, l, f, q int32
	var g, h int32
	var r, s, t, u, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, v, w, ag, ah int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if x != 3 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 3 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e == 0 {
		g = i
		h = e
		goto d
	}
	if e != i&255 {
		g = i
		h = e
		goto d
	}
	p = 1
	j = n + p
	k = o + p
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		g = l
		h = f
		goto d
	}
	q = 1
	if f == l&255 {
		j = j + q
		k = k + q
		goto g
	}
	g = l
	h = f
d:
	if h-g&255 != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	if s < r {
		goto a
	}
	if r != s {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if u < t {
		goto a
	}
	if t != u {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+16))
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if C < B {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if D != E {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if G < F {
		goto a
	}
h:
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if H != I {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if J != K {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if N < L {
		goto a
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if O != P {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if Q != R {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if S != T {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if V < U {
		goto a
	}
e:
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if W != X {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if Y != Z {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aa != ab {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ac != ad {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c)+48))
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if af < ae {
		goto a
	}
b:
	m.StepsLeft = d
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 1
	goto b
c:
	v = *(*int64)(unsafe.Add(a, uint32(c)+176))
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if w < v {
		goto a
	}
	if v != w {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if ag <= ah {
		goto b
	}
	goto a
	goto a
}
func Fn905(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, q, r, z, R, s, t, u, S, A, B, T, U, C, D, v int32
	var w, d, E, V, c, W, e, X, F, G, x, y, H, I, Y, Z int32
	var J, f, K, g, L, aa, N, ab, O, P, ac, h, i, j, k, l int32
	var ad, n, o, p, ae, af, ag int32
	_ = af
	Q = m.G0
	q = Q - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(r) < 3 {
		goto f
	}
	z = 0
	m.StepsLeft = a - 1
	Fn3420(m, z, 2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	h = s
	i = 1
	j = z
	k = s
	l = s
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, l, h, k, j)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	m.G0 = q + 16
	m.StepsLeft = a
	return
b:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	af = Fn897(m, ae+-8, o, p, 0, n, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
e:
	n = d
	o = v
	p = w
	goto b
f:
	if r != 0 {
		goto h
	}
	t = 0
	n = t
	o = t
	p = t
	goto b
a:
	m.StepsLeft = a
	return
h:
	u = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto i
	}
	C = u
j:
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	v = D + 16
	w = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if r == 2 {
		goto k
	}
	n = 0
	o = v
	p = w
	goto b
i:
	A = q + 12
	B = 1
	m.StepsLeft = a - 1
	T = Fn3453(m, u, A, B)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		C = A
		goto j
	}
	h = 0
	i = 9
	j = u
	k = 4
	l = B
	goto d
k:
	d = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E != 8 {
		N = E
		goto l
	}
	V = 0
	c = *(*int32)(unsafe.Add(b, _consts[34]))
	if c == V {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(W)+16))
	if e == c {
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if X&1 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if F != 0 {
		goto n
	}
	L = 0
o:
	if L != 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	N = aa
l:
	if N&255 == 1 {
		n = 0
		o = v
		p = w
		goto b
	}
	ab = 0
	O = 2
	P = *(*int32)(unsafe.Add(b, _consts[34]))
	if P != 0 {
		goto p
	}
	h = ab
	i = 9
	j = d
	k = 19
	l = O
	goto d
c:
	L = g
	goto o
m:
	J = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(f == c)
	if f == c {
		g = K
		goto c
	}
	if f != 0 {
		J = f
		goto q
	}
	g = K
	goto c
n:
	G = F + 1
	x = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = G + -1
	H = 0
	I = base.B2i32(y != H)
	if y == H {
		g = I
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+284))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+x)))
	if Z != c {
		G = y
		x = x + 4
		goto r
	}
	g = I
	goto c
p:
	ac = *(*int32)(unsafe.Add(b, uint32(P)+4))
	h = ac + 16
	i = 4
	j = d
	k = 0
	l = O
	goto d
}
func Fn906(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, q, r, z, R, s, t, u, S, A, B, T, U, C, D, v int32
	var w, d, E, V, c, W, e, X, F, G, x, y, H, I, Y, Z int32
	var J, f, K, g, L, aa, N, ab, O, P, ac, h, i, j, k, l int32
	var ad, n, o, p, ae, af, ag int32
	_ = af
	Q = m.G0
	q = Q - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(r) < 3 {
		goto f
	}
	z = 0
	m.StepsLeft = a - 1
	Fn3420(m, z, 2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	h = s
	i = 1
	j = z
	k = s
	l = s
d:
	m.StepsLeft = a - 1
	Fn3421(m, i, l, h, k, j)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	m.G0 = q + 16
	m.StepsLeft = a
	return
b:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	af = Fn897(m, ae+-8, o, p, 0, n, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
e:
	n = d
	o = v
	p = w
	goto b
f:
	if r != 0 {
		goto h
	}
	t = 0
	n = t
	o = t
	p = t
	goto b
a:
	m.StepsLeft = a
	return
h:
	u = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S != 6 {
		goto i
	}
	C = u
j:
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	v = D + 16
	w = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if r == 2 {
		goto k
	}
	n = 0
	o = v
	p = w
	goto b
i:
	A = q + 12
	B = 1
	m.StepsLeft = a - 1
	T = Fn3453(m, u, A, B)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		C = A
		goto j
	}
	h = 0
	i = 9
	j = u
	k = 4
	l = B
	goto d
k:
	d = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E != 8 {
		N = E
		goto l
	}
	V = 0
	c = *(*int32)(unsafe.Add(b, _consts[34]))
	if c == V {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(W)+16))
	if e == c {
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if X&1 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+268))
	if F != 0 {
		goto n
	}
	L = 0
o:
	if L != 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	N = aa
l:
	if N&255 == 1 {
		n = 0
		o = v
		p = w
		goto b
	}
	ab = 0
	O = 2
	P = *(*int32)(unsafe.Add(b, _consts[34]))
	if P != 0 {
		goto p
	}
	h = ab
	i = 9
	j = d
	k = 19
	l = O
	goto d
c:
	L = g
	goto o
m:
	J = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(f == c)
	if f == c {
		g = K
		goto c
	}
	if f != 0 {
		J = f
		goto q
	}
	g = K
	goto c
n:
	G = F + 1
	x = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = G + -1
	H = 0
	I = base.B2i32(y != H)
	if y == H {
		g = I
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+284))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+x)))
	if Z != c {
		G = y
		x = x + 4
		goto r
	}
	g = I
	goto c
p:
	ac = *(*int32)(unsafe.Add(b, uint32(P)+4))
	h = ac + 16
	i = 4
	j = d
	k = 0
	l = O
	goto d
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, j, u, e, v, g, w, x, y, k, z, l, A, i, n int32
	var o, p, f, B, q, h, C, D, E, r, F, s, G, H, c int32
	_, _ = x, D
	t = m.G0
	d = t - 32
	m.G0 = d
	j = -2147483640
	if uint32(j) < uint32(l2+j) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2147483640
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 16
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	x = Fn3405(m, w, g, 8513270, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k&64 != 0 {
		c = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		c = g
		goto a
	}
	if k&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	c = g
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	i = 1
	n = int32(uint32(l1)>>(uint(i)%32)) & i
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(n)
	o = (l1 ^ -1) & i
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(o)
	p = n + l2 + o
	if p < 2147483640 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2147483640
	q = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + q
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	D = Fn3405(m, C, h, 8559208, d+q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		c = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		c = h
		goto a
	}
	if r&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	c = h
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = g
	goto a
e:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	c = i
	goto a
f:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = h
	goto a
}
func Fn1005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, aD, aE, i, aF, aG, aH, aI, aJ, O, aK, aL, d int32
	var P, aM, r, aN, s, aO, Q, t, aP, z, j, R, S, T, U, A int32
	var V, W, X, B, Y, Z, aQ, n, u, aa, f, C, o, g, ab, h int32
	var aR, aS, aT, aU, aV, aW, aX, aY, k, aZ, ac, D, a0, ad, E, a1 int32
	var ae, F, a2, af, G, a3, ag, H, a4, ah, ai, a5, I, aj, a6, ak int32
	var al, v, a7, J, a8, a9, p, ba, bb, e, bc, w, bd, x, be, am int32
	var y, bf, K, l, an, ao, ap, aq, L, ar, as, at, N, au, av, bg int32
	var q, aw, bh, bi, ax, bj, bk, ay, bl, bm, az, bn int32
	var bo float32
	_ = bl
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	aD = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	i = 9164224
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	aH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn3478(m, c+16, 8400760, 3, base.B2i32(aH != 0))
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bo = *(*float32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn3476(m, c+16, 8407282, 6, base.I32_trunc_sat_f32_s(bo))
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if O == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3481(m, c+16, 8499255, 11, O)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&3 == 0 {
		j = d
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM != 0 {
		goto s
	}
	u = d - d
t:
	aa = 0
	f = 5381
	C = aa
	o = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + C
	ab = u + o
	if uint32(ab) < 8 {
		goto v
	}
	h = 33
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	f = (((((((f*h+aR)*h+aS)*h+aT)*h+aU)*h+aV)*h+aW)*h+aX)*h + aY
	C = C + 8
	o = o + -8
	goto u
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn3477(m, c+16, 8499255, 11)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
g:
	m.StepsLeft = b - 1
	bl = Fn5240(m, ay, c+16)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	az = i + 16
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if bn != 0 {
		i = az
		goto p
	}
	goto o
w:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
	goto g
c:
	u = n - d
	goto t
b:
	R = j + -5
	S = j + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	A = S + T
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = A
		goto x
	}
	X = U
	B = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aQ != 0 {
		X = Z
		B = B + Y
		goto y
	}
	n = Z
	goto c
s:
	r = d + 1
	if r&3 == 0 {
		j = r
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aN == 0 {
		n = r
		goto c
	}
	s = d + 2
	if s&3 == 0 {
		j = s
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aO == 0 {
		n = s
		goto c
	}
	Q = 3
	t = d + Q
	if t&Q == 0 {
		j = t
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == 0 {
		n = t
		goto c
	}
	z = d + 4
	if z&3 != 0 {
		n = z
		goto c
	}
	j = z
	goto b
z:
	if p != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ba = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e&3 == 0 {
		l = e
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bc != 0 {
		goto A
	}
	aw = e - e
B:
	m.StepsLeft = b - 1
	Fn3484(m, l1, e, aw, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bi
	goto g
v:
	k = d - o
	switch ab {
	default:
		I = f
	case 1:
		goto C
	case 2:
		ag = f
		H = k
		goto h
	case 3:
		goto D
	case 4:
		ae = f
		F = k
		goto i
	case 5:
		goto E
	case 6:
		ac = f
		D = k
		goto j
	case 7:
		goto F
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ak = aj + (a6|I)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != -1 {
		goto I
	}
	p = 0
J:
	goto z
k:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	I = ah*33 + a5
	goto G
h:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ah = ag*33 + a4
	ai = H + 1
	goto k
l:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ag = af*33 + a3
	H = G + 1
	goto h
i:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	af = ae*33 + a2
	G = F + 1
	goto l
m:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ae = ad*33 + a1
	F = E + 1
	goto i
j:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ad = ac*33 + a0
	E = D + 1
	goto m
F:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ac = f*33 + aZ
	D = d - o + 1
	goto j
C:
	ah = f
	ai = k
	goto k
D:
	af = f
	G = k
	goto l
E:
	ad = f
	E = k
	goto m
I:
	v = aj + al
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a7 != I|-2147483648 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if a8 != u {
		goto f
	}
	m.StepsLeft = b - 1
	a9 = Fn7207(m, J+16, d, u)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		p = v
		goto J
	}
f:
	ak = v + 12
	goto H
e:
	aw = q - e
	goto B
d:
	an = l + -5
	ao = l + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 4
	aq = an + ap
	L = ao + ap
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = L
		goto K
	}
	at = aq
	N = L
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bg != 0 {
		at = av
		N = N + au
		goto L
	}
	q = av
	goto e
A:
	w = e + 1
	if w&3 == 0 {
		l = w
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		q = w
		goto e
	}
	x = e + 2
	if x&3 == 0 {
		l = x
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if be == 0 {
		q = x
		goto e
	}
	am = 3
	y = e + am
	if y&am == 0 {
		l = y
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bf == 0 {
		q = y
		goto e
	}
	K = e + 4
	if K&3 != 0 {
		q = K
		goto e
	}
	l = K
	goto d
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, c, l, d, n, C, o, e, D, p, q, E, F, r, s int32
	var t, G, H, u, v, w, I, J, f, K, L, x, N, O, y, z int32
	var A, g, h, i, j, P, Q, R, S int32
	_ = R
	k = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = -4
	if uint32(n) < uint32(d+n) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	g = o
	h = l
	i = k
	j = o
c:
	m.StepsLeft = b - 1
	Fn3421(m, h, i, 0, g, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 16
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	R = Fn2794(m, Q^1, c+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
g:
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	r = e
j:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d == s {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H + -2 {
	case 0:
		goto k
	case 1:
		u = s
		goto d
	default:
	}
	v = 2
	w = l0 + 64
	m.StepsLeft = b - 1
	I = Fn3443(m, w, c+27, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	g = 2
	h = 9
	i = v
	j = w
	goto c
a:
	m.StepsLeft = b
	return
f:
	g = y
	h = 9
	i = z
	j = A
	goto c
i:
	p = c + 28
	q = 1
	m.StepsLeft = b - 1
	E = Fn3453(m, e, p, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		r = p
		goto j
	}
	y = 4
	z = q
	A = e
	goto f
e:
	if d != 3 {
		goto b
	}
	f = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K != 4 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(u)
	goto e
k:
	u = 0
	goto d
l:
	x = 3
	m.StepsLeft = b - 1
	N = Fn3446(m, f, c+16, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	y = 0
	z = x
	A = f
	goto f
}
func Fn1038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, J, K, j, L, N, t, u, O, v, c, o, g, P, Q, R int32
	var S, d, w, T, U, V, W, k, X, l, Y, x, n, Z, p, e int32
	var y, z, A, B, q, C, D, E, r, F, G, aa, h, f, i, ab int32
	var H, I, ac, ad, ae, af, ag, ah int32
	_, _, _ = Q, T, ad
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(s) {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if J != 0 {
		goto g
	}
	v = s
	c = 8581403
	o = 0
h:
	switch v + -1 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
d:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ah == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	if t != 0 {
		goto k
	}
	u = 0
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = O
	c = u
	o = N
	goto h
f:
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
k:
	u = t + 16
	goto l
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == 0 {
		goto m
	}
	if w == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn3549(m, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if P == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Q = Fn3545(m, g, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	Fn5096(m, g+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	goto e
m:
	if w == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ad = Fn3547(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn5096(m, d+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 0 {
		goto q
	}
	f = c - c
r:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	H = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	if f == H {
		goto s
	}
	base.MemoryCopy(m, I, c, f)
s:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(I+f))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	goto d
c:
	f = h - c
	goto r
b:
	y = e + -5
	z = e + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	q = z + A
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = q
		goto t
	}
	E = B
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aa != 0 {
		E = G
		r = r + F
		goto u
	}
	h = G
	goto c
q:
	k = c + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		h = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		h = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		e = n
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		h = n
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	e = p
	goto b
p:
	m.StepsLeft = b - 1
	Fn5096(m, d+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn1240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, c, o, B, f, p, C, D, d, q, e, E, F, G, H int32
	var I, r, s, t, u, v, J, K, g, w, x, y, h, i, j, k int32
	var l, L, N, z, O, P int32
	_ = O
	n = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if o&-2 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	h = 1
	i = f
	j = f
	k = n
	l = f
c:
	m.StepsLeft = b - 1
	Fn3421(m, h, i, k, j, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn3458(m, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 2 {
		goto g
	}
	z = l0 + 80
h:
	m.StepsLeft = b - 1
	O = Fn1241(m, c+8, d, z, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
d:
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 10 {
		d = p
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	d = D + 8
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 7 {
		s = q
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(E) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + -1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 7 {
		goto b
	}
	s = r
j:
	if s == 8 {
		goto b
	}
	h = 9
	i = 1
	j = 6
	k = 0
	l = d
	goto c
a:
	m.StepsLeft = b
	return
b:
	t = l0 + 64
	u = 0
	v = c + 56
	m.StepsLeft = b - 1
	J = Fn3457(m, t, u, c+8, v, u, c+4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto k
	}
	w = 12
l:
	x = 2
	if g != 0 {
		goto m
	}
	y = 9
n:
	h = y
	i = x
	j = w
	k = g
	l = t
	goto c
k:
	w = 0
	goto l
m:
	y = x
	goto n
g:
	z = 0
	goto h
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, c, o, B, f, p, C, D, d, q, e, E, F, G, H int32
	var I, r, s, t, u, v, J, K, g, w, x, y, h, i, j, k int32
	var l, L, N, z, O, P int32
	_ = O
	n = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if o&-2 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	h = 1
	i = f
	j = f
	k = n
	l = f
c:
	m.StepsLeft = b - 1
	Fn3421(m, h, i, k, j, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn3458(m, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 2 {
		goto g
	}
	z = l0 + 80
h:
	m.StepsLeft = b - 1
	O = Fn1241(m, c+8, d, z, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
d:
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 10 {
		d = p
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	d = D + 8
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 7 {
		s = q
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(E) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + -1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 7 {
		goto b
	}
	s = r
j:
	if s == 8 {
		goto b
	}
	h = 9
	i = 1
	j = 6
	k = 0
	l = d
	goto c
a:
	m.StepsLeft = b
	return
b:
	t = l0 + 64
	u = 0
	v = c + 56
	m.StepsLeft = b - 1
	J = Fn3457(m, t, u, c+8, v, u, c+4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto k
	}
	w = 12
l:
	x = 2
	if g != 0 {
		goto m
	}
	y = 9
n:
	h = y
	i = x
	j = w
	k = g
	l = t
	goto c
k:
	w = 0
	goto l
m:
	y = x
	goto n
g:
	z = 0
	goto h
}
func Fn1260(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, A, k, n, B, C, c, o, p, q, D, e, E, F, G int32
	var H, I, J, K, r, s, g, h, i, j, L, d, t, u, v, N int32
	var w, O, P, Q, R, S, x, T, y, U, V, W, z int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	g = l
	h = k
	i = k
	j = k
b:
	m.StepsLeft = b - 1
	Fn3421(m, g, j, 0, h, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	d = l0 + 73
	t = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + -1
	if u == 0 {
		goto g
	}
	v = d + -9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Q = Fn5240(m, P, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = d + 16
		t = u
		goto f
	}
	z = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+z))))
	if S == z {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+-9)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T + -1
i:
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8507751, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 10 {
		c = n
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	c = C + 8
j:
	o = 1
	p = 6
	q = 9
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		g = q
		h = p
		i = c
		j = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(E) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + -1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 7 {
		g = q
		h = p
		i = c
		j = o
		goto b
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 == 0 {
		goto e
	}
	r = 1
	if f == r {
		goto k
	}
	s = f
l:
	g = 11
	h = 0
	i = c
	j = s
	goto b
a:
	m.StepsLeft = b
	return
k:
	s = r
	goto l
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b
	return
}
func Fn1354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, s, h, t, i, d, u, v, H, j, I, J, w, e, k int32
	var x, y, K, l, z, n, A, o, f, B, C, L, p, N, O, D int32
	var g, q, E, F, P, r, Q, R int32
	G = m.G0
	c = G - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < h {
			J = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(J)
			w = c + 31
			e = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w + -1
				x = 10
				y = base.I32_div_u_s(e, x)
				K = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(K)
				if 9 < uint32(e) {
					w = k
					e = y
					continue
				}
				break
				break
			}
			l = k
		} else {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			i = c + 30
			d = t - h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				H = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(H)
				j = i + -1
				if 9 < uint32(d) {
					i = j
					d = v
					continue
				}
				break
				break
			}
			I = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(I)
			l = j
		}
	} else {
		l = s + 16
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < n {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(O)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D + -1
				E = 10
				F = base.I32_div_u_s(g, E)
				P = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(P)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		} else {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				L = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(L)
				p = o + -1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(N)
			r = p
		}
	} else {
		r = z + 16
	}
	Q = *(*int32)(unsafe.Add(b, _consts[41]))
	if Q != 0 {
	} else {
		*(*int32)(unsafe.Add(b, _consts[41])) = 28034768
	}
	m.StepsLeft = a - 1
	R = Fn7213(m, l, r)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return R
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aO, aP, c, ay, aQ, d, b0, J, aR, aS, K, b1, L, aT, aU, N int32
	var b2, O, aV, aW, aX, P, b3, aY, q, e, f, b4, ai, az, b5, aZ int32
	var a0, a1, aA, aB, aj, y, z, ak, a2, b6, a3, r, a4, n, a5, b7 int32
	var Q, a6, a7, R, b8, S, a8, a9, T, b9, U, ba, bb, bc, V, ca int32
	var bd, s, g, h, cb, al, aC, cc, be, bf, bg, aD, aE, am, A, B int32
	var an, bh, cd, bi, bj, C, bk, bl, aF, aG, bm, bn, bo, ce, bp, cf int32
	var t, o, p, aH, bq, ao, br, cg, ch, ci, cj, ap, u, bs, ck, W int32
	var bt, bu, X, cl, Y, bv, bw, Z, cm, aa, bx, by, ab, cn, bz, v int32
	var i, j, co, aq, aI, cp, bA, bB, bC, aJ, aK, ar, D, E, as, bD int32
	var cq, bE, bF, F, at, w, bG, cr, ac, bH, bI, ad, cs, ae, bJ, bK int32
	var af, ct, ag, bL, bM, ah, cu, bN, x, k, l, cv, au, aL, cw, bO int32
	var bP, bQ, aM, aN, av, G, H, aw, bR, cx, bS, bT, I, bU, bV, bW int32
	var bX, ax, bY, bZ int32
	if l3 == 0 {
		ax = l0
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto w
	}
	ax = 0
i:
	m.StepsLeft = a
	return ax
w:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO)+uint32(_consts[42]))))
	c = base.I32_extend8_s(aP)
	ay = 0
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aO)+uint32(_consts[43]))))
	d = base.I32_extend8_s(aQ)
	if l0&3 == ay {
		goto n
	}
	if l2 == 0 {
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b0 != d&255 {
		goto x
	}
	y = l0
	z = l2
e:
	ak = y
	a2 = z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if b6 != d&255 {
		goto z
	}
	r = ak
A:
	if aQ == aP {
		C = ay
		goto B
	}
	if r != 0 {
		goto C
	}
	a4 = l2
D:
	if l3 == 1 {
		goto E
	}
	n = l2
F:
	a5 = 0
	if l0&3 == a5 {
		goto o
	}
	if n == 0 {
		goto o
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b7 != c&255 {
		goto G
	}
	A = l0
	B = n
f:
	an = A
	bh = B
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cd != c&255 {
		goto I
	}
	bj = an
J:
	C = bj
B:
	if uint32(r) < uint32(C) {
		goto K
	}
	bk = C
L:
	if r != 0 {
		goto M
	}
	bl = C
N:
	if C != 0 {
		goto O
	}
	aF = r
P:
	if l3 == 1 {
		bX = aF
		goto p
	}
	aG = l0 + l2 - l3
	bm = l3 + -1
	bn = l1 + bm
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(bo)+uint32(_consts[43]))))
	bp = 255
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(bo)+uint32(_consts[42]))))
	t = aF
	o = C
	p = r
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 0
	if t == aH {
		ax = aH
		goto i
	}
	if uint32(aG) < uint32(t) {
		ax = aH
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(t+bm))))
	if ce&bp == bq {
		goto R
	}
	if cf&bp != bq {
		goto S
	}
R:
	ao = 1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = l1 + ao
	if uint32(bn) <= uint32(br) {
		bX = t
		goto p
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(cg)+uint32(_consts[43]))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(t+ao))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ci)+uint32(_consts[43]))))
	if ch == cj {
		ao = ao + 1
		goto T
	}
S:
	if p != t {
		F = p
		goto U
	}
	ap = p + 1
	u = aG - p
	bs = 0
	if ap&3 == bs {
		goto q
	}
	if u == 0 {
		goto q
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if ck != d&255 {
		goto V
	}
	D = ap
	E = u
g:
	as = D
	bD = E
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cq != d&255 {
		goto X
	}
	bF = as
Y:
	F = bF
U:
	if o != t {
		I = o
		goto Z
	}
	at = o + 1
	w = aG - o
	bG = 0
	if at&3 == bG {
		goto r
	}
	if w == 0 {
		goto r
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if cr != c&255 {
		goto aa
	}
	G = at
	H = w
h:
	aw = G
	bR = H
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if cx != c&255 {
		goto ac
	}
	bT = aw
ad:
	I = bT
Z:
	if uint32(F) < uint32(I) {
		goto ae
	}
	bU = I
af:
	if F != 0 {
		goto ag
	}
	bV = I
ah:
	if I != 0 {
		goto ai
	}
	bW = F
aj:
	t = bW
	o = I
	p = F
	goto Q
j:
	r = 0
	goto A
a:
	if q == 0 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if b4 == d&255 {
		aB = e
		aj = f
		goto s
	}
	if uint32(f) < 4 {
		aB = e
		aj = f
		goto s
	}
	ai = e
	az = f
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(ai)))
	aZ = b5 ^ d&255*16843009
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 != a0 {
		y = ai
		z = az
		goto e
	}
	a1 = ai + 4
	aA = az + -4
	if 3 < uint32(aA) {
		ai = a1
		az = aA
		goto ak
	}
	aB = a1
	aj = aA
s:
	if aj == 0 {
		goto j
	}
	y = aB
	z = aj
	goto e
n:
	q = base.B2i32(l2 != ay)
	e = l0
	f = l2
	goto a
x:
	J = l2 + -1
	aR = 0
	aS = base.B2i32(J != aR)
	K = l0 + 1
	if K&3 == aR {
		q = aS
		e = K
		f = J
		goto a
	}
	if J == 0 {
		q = aS
		e = K
		f = J
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if b1 == d&255 {
		y = K
		z = J
		goto e
	}
	L = l2 + -2
	aT = 0
	aU = base.B2i32(L != aT)
	N = l0 + 2
	if N&3 == aT {
		q = aU
		e = N
		f = L
		goto a
	}
	if L == 0 {
		q = aU
		e = N
		f = L
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if b2 == d&255 {
		y = N
		z = L
		goto e
	}
	O = l2 + -3
	aV = 0
	aW = base.B2i32(O != aV)
	aX = 3
	P = l0 + aX
	if P&aX == aV {
		q = aW
		e = P
		f = O
		goto a
	}
	if O == 0 {
		q = aW
		e = P
		f = O
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b3 == d&255 {
		y = P
		z = O
		goto e
	}
	aY = l2 + -4
	q = base.B2i32(aY != 0)
	e = l0 + 4
	f = aY
	goto a
z:
	a3 = a2 + -1
	if a3 != 0 {
		ak = ak + 1
		a2 = a3
		goto y
	}
	goto j
C:
	a4 = r - l0
	goto D
E:
	n = a4
	goto F
k:
	bj = 0
	goto J
b:
	if s == 0 {
		goto k
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cb == c&255 {
		aE = g
		am = h
		goto t
	}
	if uint32(h) < 4 {
		aE = g
		am = h
		goto t
	}
	al = g
	aC = h
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = *(*int32)(unsafe.Add(b, uint32(al)))
	be = cc ^ c&255*16843009
	bf = -2139062144
	if (16843008-be|be)&bf != bf {
		A = al
		B = aC
		goto f
	}
	bg = al + 4
	aD = aC + -4
	if 3 < uint32(aD) {
		al = bg
		aC = aD
		goto al
	}
	aE = bg
	am = aD
t:
	if am == 0 {
		goto k
	}
	A = aE
	B = am
	goto f
o:
	s = base.B2i32(n != a5)
	g = l0
	h = n
	goto b
G:
	Q = n + -1
	a6 = 0
	a7 = base.B2i32(Q != a6)
	R = l0 + 1
	if R&3 == a6 {
		s = a7
		g = R
		h = Q
		goto b
	}
	if Q == 0 {
		s = a7
		g = R
		h = Q
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if b8 == c&255 {
		A = R
		B = Q
		goto f
	}
	S = n + -2
	a8 = 0
	a9 = base.B2i32(S != a8)
	T = l0 + 2
	if T&3 == a8 {
		s = a9
		g = T
		h = S
		goto b
	}
	if S == 0 {
		s = a9
		g = T
		h = S
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if b9 == c&255 {
		A = T
		B = S
		goto f
	}
	U = n + -3
	ba = 0
	bb = base.B2i32(U != ba)
	bc = 3
	V = l0 + bc
	if V&bc == ba {
		s = bb
		g = V
		h = U
		goto b
	}
	if U == 0 {
		s = bb
		g = V
		h = U
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if ca == c&255 {
		A = V
		B = U
		goto f
	}
	bd = n + -4
	s = base.B2i32(bd != 0)
	g = l0 + 4
	h = bd
	goto b
I:
	bi = bh + -1
	if bi != 0 {
		an = an + 1
		bh = bi
		goto H
	}
	goto k
K:
	bk = r
	goto L
M:
	bl = bk
	goto N
O:
	aF = bl
	goto P
p:
	m.StepsLeft = a
	return bX
l:
	bF = 0
	goto Y
c:
	if v == 0 {
		goto l
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if co == d&255 {
		aK = i
		ar = j
		goto u
	}
	if uint32(j) < 4 {
		aK = i
		ar = j
		goto u
	}
	aq = i
	aI = j
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cp = *(*int32)(unsafe.Add(b, uint32(aq)))
	bA = cp ^ d&255*16843009
	bB = -2139062144
	if (16843008-bA|bA)&bB != bB {
		D = aq
		E = aI
		goto g
	}
	bC = aq + 4
	aJ = aI + -4
	if 3 < uint32(aJ) {
		aq = bC
		aI = aJ
		goto am
	}
	aK = bC
	ar = aJ
u:
	if ar == 0 {
		goto l
	}
	D = aK
	E = ar
	goto g
q:
	v = base.B2i32(u != bs)
	i = ap
	j = u
	goto c
V:
	W = u + -1
	bt = 0
	bu = base.B2i32(W != bt)
	X = p + 2
	if X&3 == bt {
		v = bu
		i = X
		j = W
		goto c
	}
	if W == 0 {
		v = bu
		i = X
		j = W
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cl == d&255 {
		D = X
		E = W
		goto g
	}
	Y = u + -2
	bv = 0
	bw = base.B2i32(Y != bv)
	bY = 3
	Z = p + bY
	if Z&bY == bv {
		v = bw
		i = Z
		j = Y
		goto c
	}
	if Y == 0 {
		v = bw
		i = Z
		j = Y
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cm == d&255 {
		D = Z
		E = Y
		goto g
	}
	aa = u + -3
	bx = 0
	by = base.B2i32(aa != bx)
	ab = p + 4
	if ab&3 == bx {
		v = by
		i = ab
		j = aa
		goto c
	}
	if aa == 0 {
		v = by
		i = ab
		j = aa
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cn == d&255 {
		D = ab
		E = aa
		goto g
	}
	bz = u + -4
	v = base.B2i32(bz != 0)
	i = p + 5
	j = bz
	goto c
X:
	bE = bD + -1
	if bE != 0 {
		as = as + 1
		bD = bE
		goto W
	}
	goto l
m:
	bT = 0
	goto ad
d:
	if x == 0 {
		goto m
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if cv == c&255 {
		aN = k
		av = l
		goto v
	}
	if uint32(l) < 4 {
		aN = k
		av = l
		goto v
	}
	au = k
	aL = l
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = *(*int32)(unsafe.Add(b, uint32(au)))
	bO = cw ^ c&255*16843009
	bP = -2139062144
	if (16843008-bO|bO)&bP != bP {
		G = au
		H = aL
		goto h
	}
	bQ = au + 4
	aM = aL + -4
	if 3 < uint32(aM) {
		au = bQ
		aL = aM
		goto an
	}
	aN = bQ
	av = aM
v:
	if av == 0 {
		goto m
	}
	G = aN
	H = av
	goto h
r:
	x = base.B2i32(w != bG)
	k = at
	l = w
	goto d
aa:
	ac = w + -1
	bH = 0
	bI = base.B2i32(ac != bH)
	ad = o + 2
	if ad&3 == bH {
		x = bI
		k = ad
		l = ac
		goto d
	}
	if ac == 0 {
		x = bI
		k = ad
		l = ac
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cs == c&255 {
		G = ad
		H = ac
		goto h
	}
	ae = w + -2
	bJ = 0
	bK = base.B2i32(ae != bJ)
	bZ = 3
	af = o + bZ
	if af&bZ == bJ {
		x = bK
		k = af
		l = ae
		goto d
	}
	if ae == 0 {
		x = bK
		k = af
		l = ae
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if ct == c&255 {
		G = af
		H = ae
		goto h
	}
	ag = w + -3
	bL = 0
	bM = base.B2i32(ag != bL)
	ah = o + 4
	if ah&3 == bL {
		x = bM
		k = ah
		l = ag
		goto d
	}
	if ag == 0 {
		x = bM
		k = ah
		l = ag
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if cu == c&255 {
		G = ah
		H = ag
		goto h
	}
	bN = w + -4
	x = base.B2i32(bN != 0)
	k = o + 5
	l = bN
	goto d
ac:
	bS = bR + -1
	if bS != 0 {
		aw = aw + 1
		bR = bS
		goto ab
	}
	goto m
ae:
	bU = F
	goto af
ag:
	bV = bU
	goto ah
ai:
	bW = bV
	goto aj
}
func Fn1462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, c, o, z, p, d, A, B, q, C, D, e, E, F, r int32
	var G, H, f, I, J, s, g, t, K, L, h, i, j, u, v, w int32
	var x, N, O, k, l, P, Q, R int32
	n = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 == 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	u = 1
	v = n
	w = p
	x = p
f:
	m.StepsLeft = b - 1
	Fn3421(m, u, v, 0, w, x)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1463(m, l1, P, Q, k, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 0
	l = O
	goto b
e:
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
j:
	e = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
l:
	if o != 2 {
		goto m
	}
	k = 1
	l = 0
	goto b
a:
	m.StepsLeft = b
	return
c:
	u = 9
	v = h
	w = i
	x = j
	goto f
i:
	q = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, d, c+12, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	h = q
	i = 4
	j = d
	goto c
k:
	r = 2
	m.StepsLeft = b - 1
	G = Fn3446(m, e, c+4, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	h = r
	i = 0
	j = e
	goto c
m:
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I + -1 {
	case 0:
		s = 1
		g = 0
		goto d
	default:
	case 3:
		goto n
	}
	t = 3
	m.StepsLeft = b - 1
	K = Fn3446(m, f, c+8, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	h = t
	i = 1
	j = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	k = s
	l = g
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 0
	g = J
	goto d
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, d, r, e, s, t, u, h, v, i, j, k, w, x, y int32
	var f, z, A, B, C, D, E, F, l, g, G, H, I, n, o, J int32
	var K, L, N, p, O int32
	q = m.G0
	b = q - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 6 {
		i = l1
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if e&65280 == 0 {
		h = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = u
e:
	if h&255 != 6 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = b + 16
	j = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = i
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 4 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch E + -1 {
	case 0:
		l = 1
		g = 0
		goto b
	default:
	case 3:
		goto j
	}
	m.StepsLeft = c - 1
	G = Fn3447(m, l3, b+4, 3)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 0
	o = I
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn1463(m, l0, J, K, n, o)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	if f != b+16 {
		goto m
	}
	p = f
n:
	m.StepsLeft = c - 1
	Fn5095(m, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	m.G0 = b + 32
	m.StepsLeft = c
	return
f:
	k = b + 16
	m.StepsLeft = c - 1
	w = Fn3454(m, k, b+12, 1)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = k
		goto g
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+16)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		p = b + 16
		goto n
	}
a:
	m.StepsLeft = c
	return
h:
	m.StepsLeft = c - 1
	B = Fn3447(m, l2, b+8, 2)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 0, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = c - 1
	Fn3429(m, 3, 1, l3)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	n = l
	o = g
	goto l
j:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = 0
	g = F
	goto b
}
func Fn1471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, j, y, k, z, g, h, A, l, n, B, C, o, p, q int32
	var r, D, E, c, d, F, s, t, G, H, e, I, u, v, J, i int32
	var K, w int32
	x = m.G0
	f = x - 16
	m.G0 = f
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == j {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	o = g
	p = g
	q = j
	r = g
e:
	m.StepsLeft = b - 1
	Fn3421(m, q, o, 0, p, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = E
	goto c
d:
	h = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	c = l
	goto c
a:
	m.StepsLeft = b
	return
h:
	n = 1
	m.StepsLeft = b - 1
	B = Fn3453(m, h, f+12, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	o = n
	p = 4
	q = 9
	r = h
	goto e
f:
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[43]))))
	if t != s {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
j:
	i = c
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if K&64 != 0 {
		goto l
	}
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
i:
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d == u {
		goto n
	}
	base.MemoryCopy(m, v, c+16, d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(J)
	i = e
	goto k
l:
	w = 6
	goto m
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, v, c, f, w, l, x, y, z, n, A, g, o, B, h, i int32
	var C, D, E, F, G, H, j, p, I, J, K, L, N, q, r, s int32
	var O, P, Q, d, t, R, u, S, T, U, e int32
	_, _ = B, P
	k = 0
	v = m.G0
	c = v - 112
	m.G0 = c
	base.MemoryFill(m, c+28, k, int32(44))
	f = -1
	if l0 == k {
		e = f
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if w == 0 {
		e = f
		goto c
	}
	l = 8446267
	x = int32(*(*int8)(unsafe.Add(b, _consts[44])))
	m.StepsLeft = a - 1
	y = Fn7206(m, 8515888, x, 4)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto e
	}
	z = 0
	*(*int32)(unsafe.Add(b, _consts[45])) = 28
	i = z
f:
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn5342(m, 32, 8474291, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn317(m, c+72, i, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn5420(m, 44)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	p = 423
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn5199(m, j, 0, p, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = 70368744177664
	if l2 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	J = Fn5420(m, 131072)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = J
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = q
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	r = 0
	s = c + 28
	m.StepsLeft = a - 1
	Fn5199(m, s, 8, r, l2)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn669(m, c+72, l2, 1, 425, c+16)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	u = R + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn5251(m, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn326(m, c+72)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = r
	goto c
e:
	n = 0
	m.StepsLeft = a - 1
	A = Fn7161(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn7009(m, l0, A)
	b = m.M
	a = m.StepsLeft
	if g < n {
		h = n
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn7144(m, g, l)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		h = o
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn6946(m, g)
	b = m.M
	a = m.StepsLeft
	h = 0
d:
	i = h
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	G = Fn5393(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
	p = 424
	goto i
j:
	m.StepsLeft = a - 1
	L = Fn5405(m, 131072)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = L
	goto k
l:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, e, Q, x, l, R, S, y, c, z, n, A, o, B, h, C int32
	var T, U, V, p, D, W, X, q, r, Y, E, s, F, i, j, Z int32
	var G, aa, ab, H, t, I, u, v, f, ac, ad, g, J, ae, af, ag int32
	var ah, d, K, L, N, O, ai, aj, ak, k, al, am, w, an int32
	_, _ = W, al
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = Q & -8
	l = x + 24
	if uint32(l) < 32769 {
		goto f
	}
	m.StepsLeft = b - 1
	R = Fn5415(m, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
g:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	A = 16
	o = c + A
	B = l1 + A
	h = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B + h
	if uint32(B+n) <= uint32(C) {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(o+h))) = uint8(U)
	h = h + 1
	goto h
f:
	y = e - (x+39)&-16
	m.G0 = y
	c = y
	goto g
a:
	m.StepsLeft = b
	return 0
j:
	p = l0 + 12
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != 0 {
		q = D
		goto k
	}
	m.StepsLeft = b - 1
	W = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = X
k:
	r = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r+(Y|q)<<2)))
	if E == -1 {
		goto c
	}
	s = r + E
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F == c {
		u = s
		goto d
	}
	i = s
	j = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != q {
		goto b
	}
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != aa {
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn7207(m, j+16, c+16, G)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		u = i
		goto d
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H == -1 {
		goto c
	}
	t = r + H
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if I != c {
		i = t
		j = I
		goto l
	}
	u = t
d:
	v = u
m:
	if v == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ac&64 != 0 {
		w = f
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
	w = f
e:
	if uint32(l) < 32769 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return w
i:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o+n))) = uint8(V)
	goto j
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = g&-8 + 24
	if l2 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ae = Fn5420(m, J)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	K = 150
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	N = d + 16
	if g == L {
		goto r
	}
	base.MemoryCopy(m, N, o, g)
r:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N+g))) = uint8(O)
	if l2 == O {
		k = d
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = aj
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = b - 1
	al = Fn5228(m, p, k, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = k
	goto e
c:
	v = 0
	goto m
p:
	m.StepsLeft = b - 1
	ag = Fn5415(m, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
	K = 22
	goto q
}
func Fn1619(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, f, w, g, x, e, h, i, y, j, k, l, n, z, A int32
	var B, o, C, p, d, D, E, F, G, H, I, J, q, K, L, r int32
	var N, s, O, P, Q, R, t, S, T, U, u, V, W, X int32
	_ = I
	v = m.G0
	c = v - 16
	m.G0 = c
	f = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == f {
		goto d
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	j = e
	k = e
	l = f
	n = e
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, j, 0, k, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	o = Fn4847(m, A, 8493056, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn715(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	F = Fn4845(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	I = Fn3473(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn3556(m, K, q, 8407604, 6, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn3561(m, O, s, 8516785, 4, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn3558(m, S, t, 8460325, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn3558(m, V, u, 8469272, 10, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	h = l0 + 48
	i = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == i {
		goto f
	}
	j = 1
	k = 14
	l = i
	n = h
	goto e
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var R, S, bN, l, aK, aL, cp, o, bO, bP, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, bQ, aM, T, U, V, W, X, Y, Z, aa, p, bR, ab int32
	var q, aN, d, aO, e, aP, r, aQ, aR, aS, ac, aT, aU, aV, s, aW int32
	var t, aX, cz, cA, bS, u, aY, cB, cC, bT, aZ, bU, bV, cD, a0, n int32
	var c, bW, ad, a1, bX, cE, v, bY, bZ, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, b0, a2, ae, af, ag, ah, ai, aj, ak, al, w, b1, am, x int32
	var a3, f, a4, g, a5, y, a6, a7, a8, an, a9, ba, bb, z, bc, A int32
	var bd, cO, cP, b2, B, be, cQ, cR, b3, bf, b4, b5, bg, cS, C, b6 int32
	var b7, cT, cU, cV, cW, cX, cY, cZ, c0, c1, b8, bh, ao, ap, aq, ar int32
	var as, at, au, av, D, b9, aw, E, bi, h, bj, i, bk, F, bl, bm int32
	var bn, ax, bo, bp, bq, G, br, H, bs, c2, c3, ca, I, bt, c4, c5 int32
	var cb, bu, cc, cd, ce, bv, cf, ay, bw, cg, bx, c6, J, ch, ci, c7 int32
	var c8, c9, da, db, dc, dd, de, df, cj, by, az, aA, aB, aC, aD, aE int32
	var aF, aG, K, ck, aH, L, bz, j, bA, k, bB, N, bC, bD, bE, aI int32
	var bF, bG, bH, O, bI, P, bJ, dg, dh, cl, Q, bK, di, dj, cm, bL int32
	var cn, co, aJ, bM int32
	R = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if R == 0 {
		n = l0
		c = l1
		goto c
	}
	S = l2 + 44
	bN = 128 - R
	if uint32(bN) < uint32(l1) {
		goto g
	}
	l = l1
h:
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, S+R, l0, l)
i:
	aK = l + R
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aK
	if uint32(aK) < 65 {
		goto a
	}
	aL = aK & -64
	cp = m.G0
	o = cp - 256
	m.G0 = o
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bP = bO + aL
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bP
	if uint32(bO) <= uint32(bP) {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cq + 1
j:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = S
	aM = int32(uint32(aL) >> 2)
	T = cr
	U = cs
	V = ct
	W = cu
	X = cv
	Y = cw
	Z = cx
	aa = cy
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 0 {
		goto l
	}
	p = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ + p
	if p != 64 {
		goto n
	}
	ab = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 192 {
		goto p
	}
	aN = 0
	aO = W
	aP = aa
	aQ = U
	aS = T
	aT = V
	aV = X
	aW = Y
	aX = Z
	q = aN
	d = aO
	e = aP
	r = aQ
	aR = aS
	ac = aT
	aU = aV
	s = aW
	t = aX
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	cA = *(*int32)(unsafe.Add(a, uint32(o+q)))
	bS = (ac^r)&d ^ r + aR + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7))) + cz + cA
	aN = q + 4
	aO = bS + aU
	aP = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (t&s ^ e&(t^s)) + bS
	aQ = ac
	aS = r
	aT = d
	aV = s
	aW = t
	aX = e
	q = aN
	d = aO
	e = aP
	r = aQ
	aR = aS
	ac = aT
	aU = aV
	s = aW
	t = aX
	goto q
c:
	if uint32(c) < 64 {
		ce = n
		bv = c
		goto d
	}
	if n&3 == 0 {
		goto s
	}
	bW = l2 + 44
	ad = n
	a1 = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) < 65 {
		goto u
	}
	bX = 64
	base.MemoryCopy(m, bW, ad, bX)
	cE = m.G0
	v = cE - 256
	m.G0 = v
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bZ = bY + bX
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bZ
	if uint32(bY) <= uint32(bZ) {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cF + 1
v:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = bW
	a2 = 16
	ae = cG
	af = cH
	ag = cI
	ah = cJ
	ai = cK
	aj = cL
	ak = cM
	al = cN
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 0 {
		goto x
	}
	w = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + w
	if w != 64 {
		goto z
	}
	am = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 192 {
		goto B
	}
	a3 = 0
	a4 = ah
	a5 = al
	a6 = af
	a8 = ae
	a9 = ag
	bb = ai
	bc = aj
	bd = ak
	x = a3
	f = a4
	g = a5
	y = a6
	a7 = a8
	an = a9
	ba = bb
	z = bc
	A = bd
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 256 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	cP = *(*int32)(unsafe.Add(a, uint32(v+x)))
	b2 = (an^y)&f ^ y + a7 + (base.I32_rotl(f, int32(26)) ^ base.I32_rotl(f, int32(21)) ^ base.I32_rotl(f, int32(7))) + cO + cP
	a3 = x + 4
	a4 = b2 + ba
	a5 = base.I32_rotl(g, int32(30)) ^ base.I32_rotl(g, int32(19)) ^ base.I32_rotl(g, int32(10)) + (A&z ^ g&(A^z)) + b2
	a6 = an
	a8 = y
	a9 = f
	bb = z
	bc = A
	bd = g
	x = a3
	f = a4
	g = a5
	y = a6
	a7 = a8
	an = a9
	ba = bb
	z = bc
	A = bd
	goto C
g:
	l = bN
	goto h
a:
	n = l0 + l
	c = l1 - l
	goto c
E:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	a0 = cD & 63
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a0
	if a0 == 0 {
		goto a
	}
	base.MemoryCopy(m, S, S+aL, a0)
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	m.G0 = o + 256
	goto E
n:
	bU = *(*int32)(unsafe.Add(a, uint32(bR)))
	bV = 16711935
	*(*int32)(unsafe.Add(a, uint32(o+p))) = base.I32_rotr(bU&bV, int32(8)) | base.I32_rotr(bU, int32(24))&bV
	p = p + 4
	goto m
p:
	u = o + ab
	aY = *(*int32)(unsafe.Add(a, uint32(u+56)))
	cB = *(*int32)(unsafe.Add(a, uint32(u+36)))
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(u+bT)))
	*(*int32)(unsafe.Add(a, uint32(u+64))) = base.I32_rotl(aY, int32(15)) ^ base.I32_rotl(aY, int32(13)) ^ int32(uint32(aY)>>10) + cB + cC + (base.I32_rotl(aZ, int32(25)) ^ base.I32_rotl(aZ, int32(14)) ^ int32(uint32(aZ)>>3))
	ab = ab + bT
	goto o
r:
	bQ = bR
	aM = aM + -16
	T = aR + T
	U = r + U
	V = ac + V
	W = d + W
	X = aU + X
	Y = s + Y
	Z = t + Z
	aa = e + aa
	goto k
e:
	m.StepsLeft = b
	return
f:
	bw = l2 + 44
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ay == 0 {
		goto F
	}
	base.MemoryCopy(m, bw+cg, cf, ay)
F:
	bx = cg + ay
	if uint32(bx) < 64 {
		bM = bx
		goto b
	}
	c6 = m.G0
	J = c6 - 256
	m.G0 = J
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ci = ch + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ci
	if uint32(ch) <= uint32(ci) {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c7 + 1
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	da = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = bw
	by = 16
	az = c8
	aA = c9
	aB = da
	aC = db
	aD = dc
	aE = dd
	aF = de
	aG = df
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 0 {
		goto I
	}
	K = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = cj + K
	if K != 64 {
		goto K
	}
	aH = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 192 {
		goto M
	}
	bz = 0
	bA = aC
	bB = aG
	bC = aA
	bE = az
	bF = aB
	bH = aD
	bI = aE
	bJ = aF
	L = bz
	j = bA
	k = bB
	N = bC
	bD = bE
	aI = bF
	bG = bH
	O = bI
	P = bJ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 256 {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	dh = *(*int32)(unsafe.Add(a, uint32(J+L)))
	cl = (aI^N)&j ^ N + bD + (base.I32_rotl(j, int32(26)) ^ base.I32_rotl(j, int32(21)) ^ base.I32_rotl(j, int32(7))) + dg + dh
	bz = L + 4
	bA = cl + bG
	bB = base.I32_rotl(k, int32(30)) ^ base.I32_rotl(k, int32(19)) ^ base.I32_rotl(k, int32(10)) + (P&O ^ k&(P^O)) + cl
	bC = aI
	bE = N
	bF = j
	bH = O
	bI = P
	bJ = k
	L = bz
	j = bA
	k = bB
	N = bC
	bD = bE
	aI = bF
	bG = bH
	O = bI
	P = bJ
	goto N
u:
	cf = ad
	ay = c - (c+-1)&-64
	goto f
d:
	if bv != 0 {
		cf = ce
		ay = bv
		goto f
	}
	goto e
s:
	bg = c & -64
	cS = m.G0
	C = cS - 256
	m.G0 = C
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b7 = b6 + bg
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = b7
	if uint32(b6) <= uint32(b7) {
		goto P
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cT + 1
P:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = n
	bh = int32(uint32(bg) >> 2)
	ao = cU
	ap = cV
	aq = cW
	ar = cX
	as = cY
	at = cZ
	au = c0
	av = c1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 0 {
		goto R
	}
	D = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = b8 + D
	if D != 64 {
		goto T
	}
	aw = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != 192 {
		goto V
	}
	bi = 0
	bj = ar
	bk = av
	bl = ap
	bn = ao
	bo = aq
	bq = as
	br = at
	bs = au
	E = bi
	h = bj
	i = bk
	F = bl
	bm = bn
	ax = bo
	bp = bq
	G = br
	H = bs
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 256 {
		goto X
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C+E)))
	ca = (ax^F)&h ^ F + bm + (base.I32_rotl(h, int32(26)) ^ base.I32_rotl(h, int32(21)) ^ base.I32_rotl(h, int32(7))) + c2 + c3
	bi = E + 4
	bj = ca + bp
	bk = base.I32_rotl(i, int32(30)) ^ base.I32_rotl(i, int32(19)) ^ base.I32_rotl(i, int32(10)) + (H&G ^ i&(H^G)) + ca
	bl = ax
	bn = F
	bo = h
	bq = G
	br = H
	bs = i
	E = bi
	h = bj
	i = bk
	F = bl
	bm = bn
	ax = bo
	bp = bq
	G = br
	H = bs
	goto W
Y:
	ad = ad + 64
	a1 = a1 + -64
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = v + 256
	goto Y
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b5 = 16711935
	*(*int32)(unsafe.Add(a, uint32(v+w))) = base.I32_rotr(b4&b5, int32(8)) | base.I32_rotr(b4, int32(24))&b5
	w = w + 4
	goto y
B:
	B = v + am
	be = *(*int32)(unsafe.Add(a, uint32(B+56)))
	cQ = *(*int32)(unsafe.Add(a, uint32(B+36)))
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = 4
	bf = *(*int32)(unsafe.Add(a, uint32(B+b3)))
	*(*int32)(unsafe.Add(a, uint32(B+64))) = base.I32_rotl(be, int32(15)) ^ base.I32_rotl(be, int32(13)) ^ int32(uint32(be)>>10) + cQ + cR + (base.I32_rotl(bf, int32(25)) ^ base.I32_rotl(bf, int32(14)) ^ int32(uint32(bf)>>3))
	am = am + b3
	goto A
D:
	b0 = b1
	a2 = a2 + -16
	ae = a7 + ae
	af = y + af
	ag = an + ag
	ah = f + ah
	ai = ba + ai
	aj = z + aj
	ak = A + ak
	al = g + al
	goto w
Z:
	ce = n + bg
	bv = c & 63
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	m.G0 = C + 256
	goto Z
T:
	cc = *(*int32)(unsafe.Add(a, uint32(b9)))
	cd = 16711935
	*(*int32)(unsafe.Add(a, uint32(C+D))) = base.I32_rotr(cc&cd, int32(8)) | base.I32_rotr(cc, int32(24))&cd
	D = D + 4
	goto S
V:
	I = C + aw
	bt = *(*int32)(unsafe.Add(a, uint32(I+56)))
	c4 = *(*int32)(unsafe.Add(a, uint32(I+36)))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	cb = 4
	bu = *(*int32)(unsafe.Add(a, uint32(I+cb)))
	*(*int32)(unsafe.Add(a, uint32(I+64))) = base.I32_rotl(bt, int32(15)) ^ base.I32_rotl(bt, int32(13)) ^ int32(uint32(bt)>>10) + c4 + c5 + (base.I32_rotl(bu, int32(25)) ^ base.I32_rotl(bu, int32(14)) ^ int32(uint32(bu)>>3))
	aw = aw + cb
	goto U
X:
	b8 = b9
	bh = bh + -16
	ao = bm + ao
	ap = F + ap
	aq = ax + aq
	ar = h + ar
	as = bp + as
	at = G + at
	au = H + au
	av = i + av
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bM
	goto e
aa:
	aJ = bx + -64
	if aJ == 0 {
		bM = aJ
		goto b
	}
	base.MemoryCopy(m, bw, l2+108, aJ)
	bM = aJ
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	m.G0 = J + 256
	goto aa
K:
	cn = *(*int32)(unsafe.Add(a, uint32(ck)))
	co = 16711935
	*(*int32)(unsafe.Add(a, uint32(J+K))) = base.I32_rotr(cn&co, int32(8)) | base.I32_rotr(cn, int32(24))&co
	K = K + 4
	goto J
M:
	Q = J + aH
	bK = *(*int32)(unsafe.Add(a, uint32(Q+56)))
	di = *(*int32)(unsafe.Add(a, uint32(Q+36)))
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	cm = 4
	bL = *(*int32)(unsafe.Add(a, uint32(Q+cm)))
	*(*int32)(unsafe.Add(a, uint32(Q+64))) = base.I32_rotl(bK, int32(15)) ^ base.I32_rotl(bK, int32(13)) ^ int32(uint32(bK)>>10) + di + dj + (base.I32_rotl(bL, int32(25)) ^ base.I32_rotl(bL, int32(14)) ^ int32(uint32(bL)>>3))
	aH = aH + cm
	goto L
O:
	cj = ck
	by = by + -16
	az = bD + az
	aA = N + aA
	aB = aI + aB
	aC = j + aC
	aD = bG + aD
	aE = O + aE
	aF = P + aF
	aG = k + aG
	goto H
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aN, aO, bQ, bR, cP, cQ, cR, cS, cT, cU, cV, cW, cX, V, W, X int64
	var Y, Z, aa, ab, ac, h, aP, i, aQ, aR, aS, s, aT, ad, aU, aV int64
	var aW, t, aX, u, aY, cY, cZ, bS, aZ, c0, c1, a0, c, bT, bU, bV int64
	var bW, bX, bY, bZ, c2, b0, b1, b2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, ae, af, ag, ah, ai, aj, ak, al, j, a1, k, a2, a3, a4, v int64
	var a5, am, a6, a7, a8, w, a9, x, ba, dc, dd, b3, bb, de, df, bc int64
	var d, b4, b5, b6, b7, b8, b9, ca, cb, cc, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, an, ao, ap, aq, ar, as, at, au, l, bd, n, be, bf int64
	var bg, y, bh, av, bi, bj, bk, z, bl, A, bm, dp, dq, cd, bn, dr int64
	var ds, bo, e, ce, cf, cg, ch, ci, cj, ck, cl, cm, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, aw, ax, ay, az, aA, aB, aC, aD, o, bp, p int64
	var bq, br, bs, B, bt, aE, bu, bv, bw, C, bx, D, by, dC, dD, cn int64
	var bz, dE, dF, bA, f, co, cp, cq, cr, cs, ct, cu int64
	var aF, bB, cv, q, cw, dG, E, cx, bC, F, cy, aG, G, bD, H, cz int32
	var cA, r, g, cB, aH, bE, cC, dH, I, cD, bF, J, cE, aI, K, bG int32
	var L, cF, bH, dI, N, cG, bI, O, cH, aJ, P, bJ, Q, cI, cJ, bK int32
	var cK, aK, bL, cL, bM, dJ, R, cM, bN, S, cN, aL, T, bO, U, cO int32
	var aM, bP int32
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	if aN == 0 {
		r = l0
		g = l1
		goto c
	}
	aF = l2 + 88
	bB = base.I32_wrap_i64(aN)
	cv = 256 - bB
	if uint32(cv) < uint32(l1) {
		goto g
	}
	q = l1
h:
	if q == 0 {
		goto i
	}
	base.MemoryCopy(m, aF+bB, l0, q)
i:
	aO = aN + base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = aO
	if uint64(aO) < 129 {
		goto a
	}
	cw = base.I32_wrap_i64(aO) & -128
	dG = m.G0
	E = dG - 640
	m.G0 = E
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	bR = bQ + base.I64_extend_i32_u(cw)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = bR
	if uint64(bQ) <= uint64(bR) {
		goto j
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = cP + 1
j:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cx = aF
	bC = int32(uint32(cw) >> 3)
	V = cQ
	W = cR
	X = cS
	Y = cT
	Z = cU
	aa = cV
	ab = cW
	ac = cX
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 0 {
		goto l
	}
	F = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = cx + F
	if F != 128 {
		goto n
	}
	aG = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 512 {
		goto p
	}
	bD = 0
	aP = Y
	aQ = ac
	aS = V
	aT = W
	aU = X
	aW = Z
	aX = aa
	aY = ab
	G = bD
	h = aP
	i = aQ
	aR = aS
	s = aT
	ad = aU
	aV = aW
	t = aX
	u = aY
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 640 {
		goto r
	}
	cY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	cZ = *(*int64)(unsafe.Add(a, uint32(E+G)))
	bS = (ad^s)&h ^ s + aR + (base.I64_rotl(h, int64(50)) ^ base.I64_rotl(h, int64(46)) ^ base.I64_rotl(h, int64(23))) + cY + cZ
	bD = G + 8
	aP = bS + aV
	aQ = base.I64_rotl(i, int64(36)) ^ base.I64_rotl(i, int64(30)) ^ base.I64_rotl(i, int64(25)) + (u&t ^ i&(u^t)) + bS
	aS = s
	aT = ad
	aU = h
	aW = t
	aX = u
	aY = i
	G = bD
	h = aP
	i = aQ
	aR = aS
	s = aT
	ad = aU
	aV = aW
	t = aX
	u = aY
	goto q
c:
	if uint32(g) < 128 {
		cJ = r
		bK = g
		goto d
	}
	if r&7 == 0 {
		goto s
	}
	cB = l2 + 88
	aH = r
	bE = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) < 129 {
		goto u
	}
	cC = 128
	base.MemoryCopy(m, cB, aH, cC)
	dH = m.G0
	I = dH - 640
	m.G0 = I
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	b2 = b1 + base.I64_extend_i32_u(cC)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = b2
	if uint64(b1) <= uint64(b2) {
		goto v
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c3 + 1
v:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = cB
	bF = 16
	ae = c4
	af = c5
	ag = c6
	ah = c7
	ai = c8
	aj = c9
	ak = da
	al = db
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 0 {
		goto x
	}
	J = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + J
	if J != 128 {
		goto z
	}
	aI = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 512 {
		goto B
	}
	bG = 0
	a1 = ah
	a2 = al
	a4 = ae
	a5 = af
	a6 = ag
	a8 = ai
	a9 = aj
	ba = ak
	K = bG
	j = a1
	k = a2
	a3 = a4
	v = a5
	am = a6
	a7 = a8
	w = a9
	x = ba
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 640 {
		goto D
	}
	dc = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	dd = *(*int64)(unsafe.Add(a, uint32(I+K)))
	b3 = (am^v)&j ^ v + a3 + (base.I64_rotl(j, int64(50)) ^ base.I64_rotl(j, int64(46)) ^ base.I64_rotl(j, int64(23))) + dc + dd
	bG = K + 8
	a1 = b3 + a7
	a2 = base.I64_rotl(k, int64(36)) ^ base.I64_rotl(k, int64(30)) ^ base.I64_rotl(k, int64(25)) + (x&w ^ k&(x^w)) + b3
	a4 = v
	a5 = am
	a6 = j
	a8 = w
	a9 = x
	ba = k
	K = bG
	j = a1
	k = a2
	a3 = a4
	v = a5
	am = a6
	a7 = a8
	w = a9
	x = ba
	goto C
g:
	q = cv
	goto h
a:
	r = l0 + q
	g = l1 - q
	goto c
E:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	b0 = c2 & 127
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = b0
	cA = base.I32_wrap_i64(b0)
	if cA == 0 {
		goto a
	}
	base.MemoryCopy(m, aF, aF+(q+bB)&-128, cA)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	m.G0 = E + 640
	goto E
n:
	c = *(*int64)(unsafe.Add(a, uint32(cy)))
	bT = 56
	bU = 65280
	bV = 40
	bW = 16711680
	bX = 24
	bY = 4278190080
	bZ = 8
	*(*int64)(unsafe.Add(a, uint32(E+F))) = c<<(uint(bT)%64) | c&bU<<(uint(bV)%64) | (c&bW<<(uint(bX)%64) | c&bY<<(uint(bZ)%64)) | (int64(uint64(c)>>(uint(bZ)%64))&bY | int64(uint64(c)>>(uint(bX)%64))&bW | (int64(uint64(c)>>(uint(bV)%64))&bU | int64(uint64(c)>>(uint(bT)%64))))
	F = F + 8
	goto m
p:
	H = E + aG
	aZ = *(*int64)(unsafe.Add(a, uint32(H+112)))
	c0 = *(*int64)(unsafe.Add(a, uint32(H+72)))
	c1 = *(*int64)(unsafe.Add(a, uint32(H)))
	cz = 8
	a0 = *(*int64)(unsafe.Add(a, uint32(H+cz)))
	*(*int64)(unsafe.Add(a, uint32(H+128))) = base.I64_rotl(aZ, int64(45)) ^ base.I64_rotl(aZ, int64(3)) ^ int64(uint64(aZ)>>6) + c0 + c1 + (base.I64_rotl(a0, int64(63)) ^ base.I64_rotl(a0, int64(56)) ^ int64(uint64(a0)>>7))
	aG = aG + cz
	goto o
r:
	cx = cy
	bC = bC + -16
	V = aR + V
	W = s + W
	X = ad + X
	Y = h + Y
	Z = aV + Z
	aa = t + aa
	ab = u + ab
	ac = i + ac
	goto k
e:
	m.StepsLeft = b
	return
f:
	bL = l2 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if aK == 0 {
		goto F
	}
	base.MemoryCopy(m, bL+cL, cK, aK)
F:
	bM = aK + cL
	if uint32(bM) < 128 {
		bP = bM
		goto b
	}
	dJ = m.G0
	R = dJ - 640
	m.G0 = R
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cm = cl + base.I64_extend_i32_u(int32(128))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cm
	if uint64(cl) <= uint64(cm) {
		goto G
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = dt + 1
G:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	cM = bL
	bN = 16
	aw = du
	ax = dv
	ay = dw
	az = dx
	aA = dy
	aB = dz
	aC = dA
	aD = dB
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 0 {
		goto I
	}
	S = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM + S
	if S != 128 {
		goto K
	}
	aL = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 512 {
		goto M
	}
	bO = 0
	bp = az
	bq = aD
	bs = aw
	bt = ax
	bu = ay
	bw = aA
	bx = aB
	by = aC
	T = bO
	o = bp
	p = bq
	br = bs
	B = bt
	aE = bu
	bv = bw
	C = bx
	D = by
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 640 {
		goto O
	}
	dC = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	dD = *(*int64)(unsafe.Add(a, uint32(R+T)))
	cn = (aE^B)&o ^ B + br + (base.I64_rotl(o, int64(50)) ^ base.I64_rotl(o, int64(46)) ^ base.I64_rotl(o, int64(23))) + dC + dD
	bO = T + 8
	bp = cn + bv
	bq = base.I64_rotl(p, int64(36)) ^ base.I64_rotl(p, int64(30)) ^ base.I64_rotl(p, int64(25)) + (D&C ^ p&(D^C)) + cn
	bs = B
	bt = aE
	bu = o
	bw = C
	bx = D
	by = p
	T = bO
	o = bp
	p = bq
	br = bs
	B = bt
	aE = bu
	bv = bw
	C = bx
	D = by
	goto N
u:
	cK = aH
	aK = g - (g+-1)&-128
	goto f
d:
	if bK != 0 {
		cK = cJ
		aK = bK
		goto f
	}
	goto e
s:
	bH = g & -128
	dI = m.G0
	N = dI - 640
	m.G0 = N
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cc = cb + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cc
	if uint64(cb) <= uint64(cc) {
		goto P
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = dg + 1
P:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = r
	bI = int32(uint32(bH) >> 3)
	an = dh
	ao = di
	ap = dj
	aq = dk
	ar = dl
	as = dm
	at = dn
	au = do
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 0 {
		goto R
	}
	O = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = cG + O
	if O != 128 {
		goto T
	}
	aJ = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 512 {
		goto V
	}
	bJ = 0
	bd = aq
	be = au
	bg = an
	bh = ao
	bi = ap
	bk = ar
	bl = as
	bm = at
	P = bJ
	l = bd
	n = be
	bf = bg
	y = bh
	av = bi
	bj = bk
	z = bl
	A = bm
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 640 {
		goto X
	}
	dp = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	dq = *(*int64)(unsafe.Add(a, uint32(N+P)))
	cd = (av^y)&l ^ y + bf + (base.I64_rotl(l, int64(50)) ^ base.I64_rotl(l, int64(46)) ^ base.I64_rotl(l, int64(23))) + dp + dq
	bJ = P + 8
	bd = cd + bj
	be = base.I64_rotl(n, int64(36)) ^ base.I64_rotl(n, int64(30)) ^ base.I64_rotl(n, int64(25)) + (A&z ^ n&(A^z)) + cd
	bg = y
	bh = av
	bi = l
	bk = z
	bl = A
	bm = n
	P = bJ
	l = bd
	n = be
	bf = bg
	y = bh
	av = bi
	bj = bk
	z = bl
	A = bm
	goto W
Y:
	aH = aH + 128
	bE = bE + -128
	goto t
x:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = I + 640
	goto Y
z:
	d = *(*int64)(unsafe.Add(a, uint32(cE)))
	b4 = 56
	b5 = 65280
	b6 = 40
	b7 = 16711680
	b8 = 24
	b9 = 4278190080
	ca = 8
	*(*int64)(unsafe.Add(a, uint32(I+J))) = d<<(uint(b4)%64) | d&b5<<(uint(b6)%64) | (d&b7<<(uint(b8)%64) | d&b9<<(uint(ca)%64)) | (int64(uint64(d)>>(uint(ca)%64))&b9 | int64(uint64(d)>>(uint(b8)%64))&b7 | (int64(uint64(d)>>(uint(b6)%64))&b5 | int64(uint64(d)>>(uint(b4)%64))))
	J = J + 8
	goto y
B:
	L = I + aI
	bb = *(*int64)(unsafe.Add(a, uint32(L+112)))
	de = *(*int64)(unsafe.Add(a, uint32(L+72)))
	df = *(*int64)(unsafe.Add(a, uint32(L)))
	cF = 8
	bc = *(*int64)(unsafe.Add(a, uint32(L+cF)))
	*(*int64)(unsafe.Add(a, uint32(L+128))) = base.I64_rotl(bb, int64(45)) ^ base.I64_rotl(bb, int64(3)) ^ int64(uint64(bb)>>6) + de + df + (base.I64_rotl(bc, int64(63)) ^ base.I64_rotl(bc, int64(56)) ^ int64(uint64(bc)>>7))
	aI = aI + cF
	goto A
D:
	cD = cE
	bF = bF + -16
	ae = a3 + ae
	af = v + af
	ag = am + ag
	ah = j + ah
	ai = a7 + ai
	aj = w + aj
	ak = x + ak
	al = k + al
	goto w
Z:
	cJ = r + bH
	bK = g & 127
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	m.G0 = N + 640
	goto Z
T:
	e = *(*int64)(unsafe.Add(a, uint32(cH)))
	ce = 56
	cf = 65280
	cg = 40
	ch = 16711680
	ci = 24
	cj = 4278190080
	ck = 8
	*(*int64)(unsafe.Add(a, uint32(N+O))) = e<<(uint(ce)%64) | e&cf<<(uint(cg)%64) | (e&ch<<(uint(ci)%64) | e&cj<<(uint(ck)%64)) | (int64(uint64(e)>>(uint(ck)%64))&cj | int64(uint64(e)>>(uint(ci)%64))&ch | (int64(uint64(e)>>(uint(cg)%64))&cf | int64(uint64(e)>>(uint(ce)%64))))
	O = O + 8
	goto S
V:
	Q = N + aJ
	bn = *(*int64)(unsafe.Add(a, uint32(Q+112)))
	dr = *(*int64)(unsafe.Add(a, uint32(Q+72)))
	ds = *(*int64)(unsafe.Add(a, uint32(Q)))
	cI = 8
	bo = *(*int64)(unsafe.Add(a, uint32(Q+cI)))
	*(*int64)(unsafe.Add(a, uint32(Q+128))) = base.I64_rotl(bn, int64(45)) ^ base.I64_rotl(bn, int64(3)) ^ int64(uint64(bn)>>6) + dr + ds + (base.I64_rotl(bo, int64(63)) ^ base.I64_rotl(bo, int64(56)) ^ int64(uint64(bo)>>7))
	aJ = aJ + cI
	goto U
X:
	cG = cH
	bI = bI + -16
	an = bf + an
	ao = y + ao
	ap = av + ap
	aq = l + aq
	ar = bj + ar
	as = z + as
	at = A + at
	au = n + au
	goto Q
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = base.I64_extend_i32_u(bP)
	goto e
aa:
	aM = bM + -128
	if aM == 0 {
		bP = aM
		goto b
	}
	base.MemoryCopy(m, bL, l2+216, aM)
	bP = aM
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	m.G0 = R + 640
	goto aa
K:
	f = *(*int64)(unsafe.Add(a, uint32(cN)))
	co = 56
	cp = 65280
	cq = 40
	cr = 16711680
	cs = 24
	ct = 4278190080
	cu = 8
	*(*int64)(unsafe.Add(a, uint32(R+S))) = f<<(uint(co)%64) | f&cp<<(uint(cq)%64) | (f&cr<<(uint(cs)%64) | f&ct<<(uint(cu)%64)) | (int64(uint64(f)>>(uint(cu)%64))&ct | int64(uint64(f)>>(uint(cs)%64))&cr | (int64(uint64(f)>>(uint(cq)%64))&cp | int64(uint64(f)>>(uint(co)%64))))
	S = S + 8
	goto J
M:
	U = R + aL
	bz = *(*int64)(unsafe.Add(a, uint32(U+112)))
	dE = *(*int64)(unsafe.Add(a, uint32(U+72)))
	dF = *(*int64)(unsafe.Add(a, uint32(U)))
	cO = 8
	bA = *(*int64)(unsafe.Add(a, uint32(U+cO)))
	*(*int64)(unsafe.Add(a, uint32(U+128))) = base.I64_rotl(bz, int64(45)) ^ base.I64_rotl(bz, int64(3)) ^ int64(uint64(bz)>>6) + dE + dF + (base.I64_rotl(bA, int64(63)) ^ base.I64_rotl(bA, int64(56)) ^ int64(uint64(bA)>>7))
	aL = aL + cO
	goto L
O:
	cM = cN
	bN = bN + -16
	aw = br + aw
	ax = B + ax
	ay = aE + ay
	az = o + az
	aA = bv + aA
	aB = C + aB
	aC = D + aC
	aD = p + aD
	goto H
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, s, t, u, V, v, l, w, x, n, W, X, Y, Z, aa int32
	var ab, y, z, A, B, C, D, E, F, ac, o, G, ad, ae, af, d int32
	var ag, i, ah, j, ai, k, aj, p, e, H, I, J, K, q, L, N int32
	var O, r, P, Q, ak, g, f, h, al, R, S, am, T int32
	U = m.G0
	c = U - 4112
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < 2 {
		goto g
	}
	t = 1
	u = 0
	m.StepsLeft = b - 1
	Fn3420(m, u, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	C = t
	D = v
	E = v
	F = u
h:
	m.StepsLeft = b - 1
	Fn3421(m, C, F, 0, D, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	G = Fn1725(m, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn2968(m, G, c+15)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto i
	}
	T = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto e
g:
	l = 0
	if s == l {
		o = l
		goto d
	}
	w = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto k
	}
	if x != 1 {
		goto f
	}
	o = l
	goto d
a:
	m.StepsLeft = b
	return
f:
	y = 1
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	if z != 0 {
		goto l
	}
	A = 9
m:
	if z != 0 {
		goto n
	}
	B = 15
o:
	C = A
	D = B
	E = w
	F = y
	goto h
k:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	if W == X {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	if Y != Z {
		goto q
	}
p:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = aa
	goto d
q:
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
l:
	A = y
	goto m
n:
	B = 0
	goto o
i:
	d = c + 15
	if d&3 == 0 {
		e = d
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag != 0 {
		goto r
	}
	f = d - d
s:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	R = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = h + 16
	if f == R {
		goto t
	}
	base.MemoryCopy(m, S, c+15, f)
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(S+f))) = uint8(am)
	T = 262
	goto j
c:
	f = g - d
	goto s
b:
	H = e + -5
	I = e + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	q = I + J
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = q
		goto u
	}
	O = K
	r = q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak != 0 {
		O = Q
		r = r + P
		goto v
	}
	g = Q
	goto c
r:
	i = c + 16
	if i&3 == 0 {
		e = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		g = i
		goto c
	}
	j = c + 17
	if j&3 == 0 {
		e = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		g = j
		goto c
	}
	k = c + 18
	if k&3 == 0 {
		e = k
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		g = k
		goto c
	}
	p = c + 19
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
	goto b
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, h, e, s, i, t, K, f, u, v, L, c, w, N, O int32
	var x, P, Q, y, R, g, z, o, A, S, p, T, B, C, j, U int32
	var D, E, V, W, X, F, G, k, Y, Z, aa, q, r, l, ab, ac int32
	var ad, ae, d int32
	var af, H, ag, I, ah int64
	n = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == n {
		d = n
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == -1 {
		d = n
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if af == -1 {
		goto e
	}
	i = e + 8
f:
	t = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	u = 0
	m.StepsLeft = b - 1
	v = Fn6980(m, t, f+8, 1, u, f+4)
	a = m.M
	b = m.StepsLeft
	if v == u {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = v
	c = -1
i:
	m.G0 = f + 16
	if 0 < c {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	if w != 6 {
		j = w
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N == 1 {
		goto k
	}
	d = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
e:
	i = 0
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	t = ae
	goto g
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if F == 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
		d = c
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if Y&1 == 0 {
		d = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z + c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if q == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		d = c
		goto a
	}
	l = 0
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	Fn2929(m, q, 7, l, l, l, ab, ac, l)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	d = c
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = L
	goto i
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if U&1 != 0 {
		d = c
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	E = Fn1803(m, j, D, D)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8433900, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = c
	goto a
k:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(O)
	x = 6
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = 2
	y = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	z = -1
	if i == y {
		o = z
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	if 2147482 < uint64(H) {
		o = z
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	I = 1000
	ah = base.I64_div_s(ag, I)
	o = base.I32_wrap_i64(ah + H*I)
d:
	m.StepsLeft = b - 1
	A = Fn6925(m, g+8, 1, o)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*int16)(unsafe.Add(a, uint32(g)+14)))
	m.G0 = g + 16
	if 0 < A {
		goto n
	}
	p = A
o:
	if p != 0 {
		goto p
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(T)
	j = x
	goto c
q:
	j = C
	goto c
p:
	if 0 < p {
		goto l
	}
	B = 27
	C = *(*int32)(unsafe.Add(a, _consts[45]))
	if C == B {
		x = B
		goto m
	}
	goto q
n:
	p = S
	goto o
b:
	m.StepsLeft = b
	return 0
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, o, p, g, q, r, s, t, u, d, v, h int32
	var e, w, x, y, z, i, A, B, C, D, E, F, G, H, I, J int32
	var f, K int32
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l2) {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn1883(m, l0, k, c, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	m.StepsLeft = a
	return l2
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn1887(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = a
	return f
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	F = Fn1883(m, l0, E, c, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	m.StepsLeft = a - 1
	I = Fn1885(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
	goto c
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn1883(m, l0, s, c, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	d = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v))) = d
	h = c + 1
	m.StepsLeft = a - 1
	e = Fn1882(m, l0, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn1883(m, l0, h, e, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn1887(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch p + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto j
	default:
		goto g
	case 4:
		goto k
	case 14:
		goto h
	}
a:
	m.StepsLeft = a
	return 0
j:
	c = c + 1
	goto d
k:
	m.StepsLeft = a - 1
	g = Fn1880(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto d
	}
	goto e
i:
	m.StepsLeft = a - 1
	i = Fn1884(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		f = d
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn1885(m, l0, i, l2, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, d, i, f, e, o, g, p, q, y, r, h, z, s int32
	var A, B, t, C, D, j, u, v, w, x, E, F, k, G, H, I int32
	_, _, _ = C, E, H
	l = -4
	c = (l2 + 3) & l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l1 + l
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) < uint32(e) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = i - e
	if o+g != l1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = g + c
	if uint32(p) <= uint32(q) {
		goto f
	}
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g + -4
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return l1
c:
	if uint32(e) <= uint32(c) {
		goto h
	}
	if c != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	C = Fn1987(m, t, t+4, e, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	if g != 4 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	r = (c + y + 7) & -4
	m.StepsLeft = b - 1
	h = Fn1959(m, o, r)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	s = 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + s
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return h + s
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = (e - i + p) & -4
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	k = Fn1993(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, k, l1, e)
e:
	m.StepsLeft = b - 1
	H = Fn1996(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
i:
	j = (e - c) & -4
	if uint32(j) < 5 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = l1 + j
	v = j + -4
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = 4
	m.StepsLeft = b - 1
	E = Fn1987(m, w, w+x, v, u+x)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, x, y, d, o, p, Y, g, q, z, A, B, C, Z, r, s int32
	var aa, ab, D, E, h, e, i, ac, c, k, l, ad, F, G, H, n int32
	var I, t, u, ae, v, J, K, L, af, N, w, O, P, Q, R, S int32
	var ag, T, U, V, W, ah, X, ai, f int32
	b = l3
	if 127 < uint32(b) {
		goto g
	}
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + x
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b)
	f = x
a:
	m.StepsLeft = j
	return base.I32_extend8_s(f)
g:
	if b == 58853 {
		f = 255
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65510 < uint32(b) {
		g = 65535
		goto b
	}
	if 40891 < uint32(b) {
		goto h
	}
	if 942 <= uint32(b+-164) {
		goto i
	}
	o = -328
	p = 11015600
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(p+b<<1+o))))
	g = Y
b:
	q = g & 65535
	if q == 65535 {
		goto j
	}
	if uint32(l2) < uint32(d+2) {
		goto e
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + z
	A = 65535
	B = 190
	C = base.I32_div_u_s(q&A, B)
	Z = C + -127
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + z
	s = q - C*B
	if 62 < uint32(s&A) {
		goto k
	}
	aa = s | 64
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	f = 2
	goto a
e:
	f = 254
	goto a
j:
	D = 4
	if uint32(l2) < uint32(d+D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	if b == 59335 {
		v = 7457
		goto l
	}
	E = 0
	h = 207
	e = E
	i = E
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(i) < uint32(h) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[55])))
	F = e
	G = ac
n:
	t = G
	u = F
f:
	ae = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[56])))
	v = ae + b - t
l:
	J = 12600
	K = base.I32_div_u_s(v, J)
	L = -127
	af = K + L
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + w
	O = v - K*J
	P = 65535
	Q = 1260
	R = base.I32_div_u_s(O&P, Q)
	S = 48
	ag = R | S
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ag)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + w
	U = O - R*Q
	V = 10
	W = base.I32_div_u_s(U&P, V)
	ah = W + L
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ah)
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + w
	ai = U - W*V | S
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ai)
	f = D
	goto a
h:
	if uint32(b) < 57344 {
		g = 65535
		goto b
	}
	if b == 65510 {
		g = 65535
		goto b
	}
	o = -114688
	p = 11083792
	goto d
i:
	if uint32(b) <= 7742 {
		g = 65535
		goto b
	}
	o = -15486
	p = 11017488
	goto d
k:
	ab = s + 65
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
	f = 2
	goto a
o:
	t = I
	u = n
	goto f
p:
	H = 0
	n = c + -1
	if n == H {
		h = H
		e = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[55])))
	if uint32(b) < uint32(I) {
		h = n
		e = c
		goto c
	}
	goto o
m:
	c = int32(uint32(h-i)>>1) + i
	k = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[55])))
	if uint32(b) <= uint32(k) {
		goto q
	}
	l = c + 1
	if uint32(h) <= uint32(l) {
		e = c
		i = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[55])))
	if uint32(ad) <= uint32(b) {
		e = c
		i = l
		goto c
	}
	t = k
	u = c
	goto f
q:
	if uint32(b) < uint32(k) {
		goto p
	}
	F = c
	G = k
	goto n
}
func Fn2443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, q, P, r, Q, k, l, R, s, S, T, U, d, V, e int32
	var W, h, X, i, Y, j, Z, n, f, t, u, v, w, o, x, y int32
	var z, p, A, B, aa, g, C, D, E, F, G, ab, H, ac, ad, ae int32
	var af, ag, I, J, K, L, N, ah, ai, aj, ak int32
	_ = ag
	O = m.G0
	c = O - 4208
	m.G0 = c
	q = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == q {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	D = k
	E = k
	F = q
	G = k
g:
	m.StepsLeft = b - 1
	Fn3421(m, F, D, 0, E, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
e:
	H = 16
	m.StepsLeft = b - 1
	ac = Fn2809(m, d+H, c+H)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	d = s
j:
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if W != 0 {
		goto k
	}
	C = e - e
l:
	if V == C {
		goto e
	}
m:
	D = 1
	E = 16
	F = 9
	G = l
	goto g
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	S = Fn3453(m, l, c+16, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = U
	goto j
c:
	C = g - e
	goto l
b:
	t = f + -5
	u = f + -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto n
	}
	z = w
	p = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa != 0 {
		z = B
		p = p + A
		goto o
	}
	g = B
	goto c
k:
	h = d + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X == 0 {
		g = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y == 0 {
		g = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		g = j
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
h:
	m.StepsLeft = b - 1
	ae = Fn2813(m, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 52
	ag = 0
	I = *(*int32)(unsafe.Add(a, _consts[45]))
	J = *(*int32)(unsafe.Add(a, _consts[41]))
	if J != 0 {
		L = J
		goto p
	}
	K = 28034768
	*(*int32)(unsafe.Add(a, _consts[41])) = K
	L = K
p:
	if 76 < uint32(I) {
		goto q
	}
	N = I
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[57]))))
	ai = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	aj = Fn7088(m, ah+10414028, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	N = 0
	goto r
}
func Fn2444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, q, P, r, Q, k, l, R, s, S, T, U, d, V, e int32
	var W, h, X, i, Y, j, Z, n, f, t, u, v, w, o, x, y int32
	var z, p, A, B, aa, g, C, D, E, F, G, ab, H, ac, ad, ae int32
	var af, ag, I, J, K, L, N, ah, ai, aj, ak int32
	_ = ag
	O = m.G0
	c = O - 4208
	m.G0 = c
	q = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == q {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	D = k
	E = k
	F = q
	G = k
g:
	m.StepsLeft = b - 1
	Fn3421(m, F, D, 0, E, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
e:
	H = 16
	m.StepsLeft = b - 1
	ac = Fn2809(m, d+H, c+H)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	d = s
j:
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if W != 0 {
		goto k
	}
	C = e - e
l:
	if V == C {
		goto e
	}
m:
	D = 1
	E = 16
	F = 9
	G = l
	goto g
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	S = Fn3453(m, l, c+16, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = U
	goto j
c:
	C = g - e
	goto l
b:
	t = f + -5
	u = f + -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto n
	}
	z = w
	p = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa != 0 {
		z = B
		p = p + A
		goto o
	}
	g = B
	goto c
k:
	h = d + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X == 0 {
		g = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y == 0 {
		g = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		g = j
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
h:
	m.StepsLeft = b - 1
	ae = Fn2813(m, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 52
	ag = 0
	I = *(*int32)(unsafe.Add(a, _consts[45]))
	J = *(*int32)(unsafe.Add(a, _consts[41]))
	if J != 0 {
		L = J
		goto p
	}
	K = 28034768
	*(*int32)(unsafe.Add(a, _consts[41])) = K
	L = K
p:
	if 76 < uint32(I) {
		goto q
	}
	N = I
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[57]))))
	ai = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	aj = Fn7088(m, ah+10414028, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	N = 0
	goto r
}
func Fn2545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, i, o, j, B, k, p, C, l, D, E, F, G, H, q, r int32
	var s, t, I, d, J, u, v, K, L, w, n, N, x, e, f, g int32
	var h, O, y, P, z, c, Q, R, S, T, U, V int32
	_ = S
	A = m.G0
	i = A - 16
	m.G0 = i
	o = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) < uint32(j) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	e = k
	f = o
	g = k
	h = k
b:
	m.StepsLeft = b - 1
	Fn3421(m, f, h, 0, e, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if n != 0 {
		goto h
	}
	z = 0
i:
	m.StepsLeft = b - 1
	c = Fn2536(m, y+16, P, z, n, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn2934(m, I, c+16, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
f:
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 9 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	G = *(*int32)(unsafe.Add(a, _consts[54]))
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	if r != 0 {
		goto k
	}
	s = 9
l:
	if r != 0 {
		goto m
	}
	t = 14
n:
	e = t
	f = s
	g = p
	h = q
	goto b
a:
	m.StepsLeft = b
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = l0 + 64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		w = d
		goto e
	}
	u = i + 12
	v = 2
	m.StepsLeft = b - 1
	K = Fn3453(m, d, u, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		w = u
		goto e
	}
	e = 4
	f = 9
	g = d
	h = v
	goto b
k:
	s = q
	goto l
m:
	t = 0
	goto n
e:
	n = j + -2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if N&8 == 0 {
		goto g
	}
	if n != 0 {
		goto o
	}
	x = 2
p:
	e = 0
	f = 11
	g = d
	h = x
	goto b
o:
	x = j
	goto p
h:
	z = l0 + 80
	goto i
}
func Fn2564(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, t, X, u, Y, n, o, Z, v, aa, ab, ac, d, ad, f int32
	var ae, j, af, k, ag, l, ah, p, g, w, x, y, z, q, A, B int32
	var C, r, D, E, ai, h, F, G, H, I, J, aj, K, ak, al, L int32
	var am, s, N, O, an, ao, e, ap, P, Q, R, S, T, aq, ar, as int32
	var at, au, i, av, U, V, aw int32
	_ = ap
	W = m.G0
	c = W - 4112
	m.G0 = c
	t = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == t {
		goto f
	}
	u = 1
	m.StepsLeft = b - 1
	Fn3420(m, u, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	G = n
	H = n
	I = t
	J = n
g:
	m.StepsLeft = b - 1
	Fn3421(m, I, G, 0, H, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = c + 4112
	m.StepsLeft = b
	return
e:
	K = d + 16
	m.StepsLeft = b - 1
	ak = Fn2813(m, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	o = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	d = v
j:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d + 16
	if f&3 == 0 {
		g = f
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae != 0 {
		goto k
	}
	F = f - f
l:
	if ad == F {
		goto e
	}
m:
	G = 1
	H = 16
	I = 9
	J = o
	goto g
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	aa = Fn3453(m, o, c+16, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = ac
	goto j
c:
	F = h - f
	goto l
b:
	w = g + -5
	x = g + -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	q = x + y
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = q
		goto n
	}
	C = z
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai != 0 {
		C = E
		r = r + D
		goto o
	}
	h = E
	goto c
k:
	j = d + 17
	if j&3 == 0 {
		g = j
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af == 0 {
		h = j
		goto c
	}
	k = d + 18
	if k&3 == 0 {
		g = k
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag == 0 {
		h = k
		goto c
	}
	l = d + 19
	if l&3 == 0 {
		g = l
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 0 {
		h = l
		goto c
	}
	p = d + 20
	if p&3 != 0 {
		h = p
		goto c
	}
	g = p
	goto b
h:
	L = 16
	am = m.G0
	s = am - L
	m.G0 = s
	m.StepsLeft = b - 1
	N = Fn7001(m, K, s+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	O = -1
	if N != O {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	e = O
q:
	m.G0 = s + 16
	if e != -1 {
		goto r
	}
	ap = 0
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	if Q != 0 {
		S = Q
		goto s
	}
	R = 28034768
	*(*int32)(unsafe.Add(a, _consts[41])) = R
	S = R
s:
	if 76 < uint32(P) {
		goto t
	}
	T = P
u:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[57]))))
	ar = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	as = Fn7088(m, aq+10414028, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
r:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16+e))) = uint8(au)
	m.StepsLeft = b - 1
	i = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	U = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	V = i + 16
	if e == U {
		goto v
	}
	base.MemoryCopy(m, V, c+16, e)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(V+e))) = uint8(aw)
	goto d
p:
	an = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ao = Fn6986(m, N, an, c+L, 4095)
	a = m.M
	b = m.StepsLeft
	e = ao
	goto q
t:
	T = 0
	goto u
}
func Fn2565(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, ae, d, x, af, y, ag, z, p, ah, A, ai, aj, ak, e, al int32
	var B, f, am, j, an, k, ao, l, ap, q, g, C, D, E, F, r int32
	var G, H, I, s, J, K, aq, h, L, N, O, P, Q, ar, i, R int32
	var c, as, t, u, S, T, at, n, U, au, o, V, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, v, W, X, aE, aF, Y, aG, Z, aa, ab, ac int32
	var ad, aH, aI, aJ, aK, aL, aM int32
	var aN int64
	_ = aG
	w = 0
	ae = m.G0
	d = ae - 160
	m.G0 = d
	base.MemoryFill(m, d+8, w, int32(144))
	x = 1
	af = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if af == x {
		goto h
	}
	y = 1
	m.StepsLeft = a - 1
	Fn3420(m, y, y)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	N = z
	O = w
	P = x
	Q = z
i:
	m.StepsLeft = a - 1
	Fn3421(m, P, O, 0, N, Q)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	m.G0 = d + 160
	m.StepsLeft = a
	return
f:
	R = e + 16
	m.StepsLeft = a - 1
	c = Fn5426(m, R, i)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	aA = Fn2813(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
h:
	p = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ah != 6 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = A
	e = A
m:
	if e != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(b, 12))
	i = al
	goto f
a:
	m.StepsLeft = a
	return
g:
	N = 16
	O = 1
	P = 9
	Q = p
	goto i
l:
	m.StepsLeft = a - 1
	ai = Fn3453(m, p, d+156, 1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+156))
	e = ak
	goto m
n:
	B = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	if f&3 == 0 {
		g = f
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if am != 0 {
		goto o
	}
	L = f - f
p:
	if B == L {
		i = B
		goto f
	}
	goto g
c:
	L = h - f
	goto p
b:
	C = g + -5
	D = g + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	r = D + E
	G = *(*int32)(unsafe.Add(b, uint32(r)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = r
		goto q
	}
	I = F
	s = r
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aq != 0 {
		I = K
		s = s + J
		goto r
	}
	h = K
	goto c
o:
	j = e + 17
	if j&3 == 0 {
		g = j
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if an == 0 {
		h = j
		goto c
	}
	k = e + 18
	if k&3 == 0 {
		g = k
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ao == 0 {
		h = k
		goto c
	}
	l = e + 19
	if l&3 == 0 {
		g = l
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ap == 0 {
		h = l
		goto c
	}
	q = e + 20
	if q&3 != 0 {
		h = q
		goto c
	}
	g = q
	goto b
j:
	t = c + i
	u = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = t + -1 + u
	if uint32(S) < uint32(c) {
		goto t
	}
	T = u + -1
	at = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if at == 47 {
		u = T
		goto s
	}
	n = T
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = t + n
	if uint32(U) < uint32(c) {
		goto v
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if au != 47 {
		goto w
	}
	o = n
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = t + o
	if uint32(V) < uint32(c) {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if av != 47 {
		goto z
	}
	o = o + -1
	goto x
t:
	az = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(az)
	goto d
z:
	ay = 0
	*(*uint8)(unsafe.Add(b, uint32(i+o+c+1))) = uint8(ay)
	goto d
y:
	ax = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ax)
	goto d
v:
	aw = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aw)
	goto d
w:
	n = n + -1
	goto u
k:
	aD = m.G0
	v = aD - 16
	m.G0 = v
	m.StepsLeft = a - 1
	W = Fn7001(m, R, v+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	X = -1
	if W != X {
		goto A
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 44
	Y = X
B:
	m.G0 = v + 16
	if Y != -1 {
		goto C
	}
	aG = 0
	Z = *(*int32)(unsafe.Add(b, _consts[45]))
	aa = *(*int32)(unsafe.Add(b, _consts[41]))
	if aa != 0 {
		ac = aa
		goto D
	}
	ab = 28034768
	*(*int32)(unsafe.Add(b, _consts[41])) = ab
	ac = ab
D:
	if 76 < uint32(Z) {
		goto E
	}
	ad = Z
F:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(ad<<1)+uint32(_consts[57]))))
	aI = *(*int32)(unsafe.Add(b, uint32(ac)+20))
	m.StepsLeft = a - 1
	aJ = Fn7088(m, aH+10414028, aI)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = aJ
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, d)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	goto e
C:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	aN = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(aN)
	goto e
A:
	aE = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	aF = Fn6992(m, W, aE, d+8, 1)
	b = m.M
	a = m.StepsLeft
	Y = aF
	goto B
E:
	ad = 0
	goto F
}
func Fn2592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, q, D, E, k, F, l, G, H, r, n, c, g, s, I int32
	var J, K, t, h, u, v, w, L, i, N, O, x, P, Q, R, o int32
	var S, j, T, U, V, W, X, d, Y, e, y, Z, p, aa, z, ab int32
	var A, B, ac int32
	C = m.G0
	f = C - 16
	m.G0 = f
	q = l1 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	k = Fn5201(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	r = 0
	n = G
	c = H
	g = r
	s = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if I&4 == 0 {
		goto f
	}
	t = g
	h = s
	u = g + 1
	v = c + 16
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 0 {
		goto a
	}
	if w != 10 {
		i = c
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L + 8
h:
	N = *(*int32)(unsafe.Add(a, _consts[53]))
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	x = Fn4849(m, i, 8462775, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn562(m, x, 536870915, f+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == -1 {
		goto a
	}
	if 1023 < o {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q+S<<2) <= uint32(j) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T != o {
		j = j + 4
		goto i
	}
	if h != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn5242(m, k, t, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = U
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z != 10 {
		goto c
	}
	if y != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if z&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ab
	B = p
l:
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
a:
	n = n + -1
	c = v
	g = u
	s = h
	goto d
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = K
	h = J
	u = g
	v = c + 24
	goto g
j:
	m.StepsLeft = b - 1
	W = Fn5226(m, k, h, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = W
	goto k
c:
	A = y
	B = e
	goto l
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, as, j, s, t, e, c, n, R, g, at, au, av, aw, ax, ay int32
	var az, aA, k, aB, S, u, aC, T, v, aD, U, w, aE, V, x, aF int32
	var W, y, aG, X, Y, aH, z, Z, aI, aa, ab, p, aJ, A, aK, aL int32
	var B, ac, aM, C, h, aN, aO, aP, aQ, ad, aR, ae, D, aS, E, aT int32
	var af, aU, aV, aW, F, G, ag, f, d, o, ah, i, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, l, a5, ai, H, a6, aj, I, a7, ak, J, a8, al int32
	var K, a9, am, L, ba, an, ao, bb, N, ap, bc, aq, ar, q, bd, O int32
	var be, bf, r, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, P int32
	Q = 0
	as = m.G0
	j = as - 16
	m.G0 = j
	s = 8454426
	t = 12
	e = 5381
	c = Q
	n = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = t + n
	if uint32(R) < 8 {
		goto t
	}
	g = 33
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	e = (((((((e*g+at)*g+au)*g+av)*g+aw)*g+ax)*g+ay)*g+az)*g + aA
	c = c + 8
	n = n + -8
	goto s
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return P
c:
	P = -1
	goto b
u:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8435015, j)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn5416(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
f:
	F = 8418981
	G = 7
	ag = 0
	f = 5381
	d = ag
	o = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = G + o
	if uint32(ah) < 8 {
		goto w
	}
	i = 33
	aX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	f = (((((((f*i+aX)*i+aY)*i+aZ)*i+a0)*i+a1)*i+a2)*i+a3)*i + a4
	d = d + 8
	o = o + -8
	goto v
x:
	if B == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2972(m, ac)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
y:
	C = 0
	m.StepsLeft = b - 1
	h = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn3537(m, B, C, C, C, h, j+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ != 11253396 {
		goto z
	}
	m.StepsLeft = b - 1
	ad = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, ad, ae, int32(152))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
z:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aT + 1
B:
	m.StepsLeft = b - 1
	af = Fn2974(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(af))) = 845
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = h
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 846
	goto f
t:
	k = s - n
	switch R {
	default:
		z = e
	case 1:
		goto C
	case 2:
		W = e
		y = k
		goto g
	case 3:
		goto D
	case 4:
		U = e
		w = k
		goto h
	case 5:
		goto E
	case 6:
		S = e
		u = k
		goto i
	case 7:
		goto F
	}
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = Z + (aI|z)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto I
	}
	B = 0
J:
	goto x
j:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	z = X*33 + aH
	goto G
g:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	X = W*33 + aG
	Y = y + 1
	goto j
k:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	W = V*33 + aF
	y = x + 1
	goto g
h:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	V = U*33 + aE
	x = w + 1
	goto k
l:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	U = T*33 + aD
	w = v + 1
	goto h
i:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	T = S*33 + aC
	v = u + 1
	goto l
F:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	S = e*33 + aB
	u = s - n + 1
	goto i
C:
	X = e
	Y = k
	goto j
D:
	V = e
	x = k
	goto k
E:
	T = e
	v = k
	goto l
I:
	p = Z + ab
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aJ != z|-2147483648 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aK != t {
		goto d
	}
	m.StepsLeft = b - 1
	aL = Fn7207(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		B = p
		goto J
	}
d:
	aa = p + 12
	goto H
a:
	m.StepsLeft = b
	return 0
K:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bg != 7 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bi = Fn2596(m, l0, bh)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = bi
	goto b
M:
	if r != 0 {
		goto K
	}
	P = 0
	goto b
w:
	l = F - o
	switch ah {
	default:
		N = f
	case 1:
		goto N
	case 2:
		am = f
		L = l
		goto m
	case 3:
		goto O
	case 4:
		ak = f
		J = l
		goto n
	case 5:
		goto P
	case 6:
		ai = f
		H = l
		goto o
	case 7:
		goto Q
	}
R:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = ap + (bc|N)<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != -1 {
		goto T
	}
	r = 0
U:
	goto M
p:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	N = an*33 + bb
	goto R
m:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	an = am*33 + ba
	ao = L + 1
	goto p
q:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	am = al*33 + a9
	L = K + 1
	goto m
n:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	al = ak*33 + a8
	K = J + 1
	goto q
r:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ak = aj*33 + a7
	J = I + 1
	goto n
o:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aj = ai*33 + a6
	I = H + 1
	goto r
Q:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	ai = f*33 + a5
	H = F - o + 1
	goto o
N:
	an = f
	ao = l
	goto p
O:
	al = f
	K = l
	goto q
P:
	aj = f
	I = l
	goto r
T:
	q = ap + ar
	bd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bd != N|-2147483648 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if O == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if be != G {
		goto e
	}
	m.StepsLeft = b - 1
	bf = Fn7207(m, O+16, F, G)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		r = q
		goto U
	}
e:
	aq = q + 12
	goto S
L:
	m.StepsLeft = b - 1
	Fn5353(m, 8441426, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, l, i, n, o, p, q, r, s, t, u, e, v, w, f int32
	var g, x, y, z, A, d, B, C, j, D, E, F, G, H, I, J int32
	var K, L, k, N, O, P, Q, R, S, T, U int32
	_, _, _, _, _, _, _, _ = r, t, E, G, I, K, Q, S
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	i = l + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto b
	}
	if h&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
b:
	*(*int32)(unsafe.Add(b, _consts[75])) = 0
f:
	m.StepsLeft = a - 1
	Fn5251(m, 11247348)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[76]))
	if p != -1 {
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	if q != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn7096(m, 6, 8533991)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn7096(m, 0, 8551391)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn7096(m, 0, 8533991)
	b = m.M
	a = m.StepsLeft
h:
	m.StepsLeft = a - 1
	u = Fn7073(m)
	b = m.M
	a = m.StepsLeft
	if uint32(u) < 2 {
		goto i
	}
	m.StepsLeft = a - 1
	e = Fn7091(m, 14)
	b = m.M
	a = m.StepsLeft
	v = 1
	*(*uint16)(unsafe.Add(b, _consts[78])) = uint16(v)
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	w = Fn7221(m, e)
	b = m.M
	a = m.StepsLeft
	f = 10170656
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn7221(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn5150(m, e, w, g, x)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		f = f + 4
		goto j
	}
k:
	A = 1
	*(*uint8)(unsafe.Add(b, _consts[79])) = uint8(A)
d:
	d = *(*int32)(unsafe.Add(b, _consts[80]))
	if d == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	j = C + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(b, _consts[80])) = 0
c:
	m.StepsLeft = a - 1
	E = Fn2442(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn1056(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn2702(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn2916(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[81]))
	if k == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn134(m, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn5416(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 0
l:
	m.StepsLeft = a - 1
	Q = Fn1618(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn1578(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, 11247760)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[82])) = -1
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	z = 0
	*(*uint8)(unsafe.Add(b, _consts[78])) = uint8(z)
	goto k
}
func Fn2668(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, v, c, n, o, p, w, q, x, f, y, z, r, A, B, C int32
	var D, E, s, t, F, G, g, h, i, j, H, I, J, K, e, k int32
	var d, L, N, O, P, Q, u, R, S, T, U, V, W, X, Y, Z int32
	_, _, _ = J, W, Y
	l = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+7)) = uint8(l)
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto f
	}
	p = 1
	m.StepsLeft = a - 1
	Fn3420(m, p, 2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 0
	g = p
	h = l
	i = q
	j = q
c:
	m.StepsLeft = a - 1
	Fn3421(m, g, h, 0, i, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[83])) = 1
	e = c + 8
	k = 17
	d = 0
	m.StepsLeft = a - 1
	L = Fn184(m, 8404242, k, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = L
	m.StepsLeft = a - 1
	N = Fn184(m, 8405736, k, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = N
	m.StepsLeft = a - 1
	O = Fn184(m, 8463579, 14, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e))) = O
	m.StepsLeft = a - 1
	P = Fn184(m, 8496088, k, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = P
	m.StepsLeft = a - 1
	Q = Fn184(m, 8471801, 16, d, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = Q
	m.StepsLeft = a - 1
	u = Fn5357(m, 8492559)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn499(m, S, c+8, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = x
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if V != 1 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn2740(m, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn2738(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	J = Fn2741(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if I != 1 {
		goto b
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(b, _consts[83]))
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 6 {
		goto i
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = z
j:
	if n == 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch C + -2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	s = 2
	t = l0 + 64
	m.StepsLeft = a - 1
	F = Fn3443(m, t, c+7, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	g = 9
	h = s
	i = 2
	j = t
	goto c
a:
	m.StepsLeft = a
	return
i:
	r = 1
	m.StepsLeft = a - 1
	A = Fn3453(m, f, c+28, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto j
	}
	g = 9
	h = r
	i = 4
	j = f
	goto c
k:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+7)) = uint8(E)
	goto b
l:
	D = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+7)) = uint8(D)
	goto e
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto d
}
func Fn2679(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, d, h, i, w, j, x, y, z, k, l, A, B, n, o int32
	var p, q, C, r, f, c, D, E, F, G, s, t, H, I, J, K int32
	var u, L, e int32
	var N, O int64
	_ = H
	g = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) < 2 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	n = i
	o = j
	p = g
	q = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, n, p, 0, o, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e & 255
	goto g
c:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	m.StepsLeft = b - 1
	c = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(E)
	N = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	F = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if G != 0 {
		goto h
	}
	s = 8556007
i:
	t = 1
	m.StepsLeft = b - 1
	H = Fn180(m, c, s, t, t, 16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		e = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	u = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = f
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(r)
	goto c
j:
	r = 0
	goto d
e:
	if h != 0 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	e = x
	goto b
a:
	m.StepsLeft = b
	return
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y + -1 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		r = 1
		goto d
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	A = Fn3443(m, l, d+15, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	n = 9
	o = 3
	p = k
	q = l
	goto f
l:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	e = z
	goto b
h:
	s = 8554663
	goto i
}
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, f, s, t, g, u, v, e, h, w, x, y int32
	var i, j, z, A, B, C, D, E, F, G, H, k, I, J, K, l int32
	var L int32
	var d, n int64
	_, _, _, _ = t, x, G, I
	o = m.G0
	b = o - 48
	m.G0 = b
	m.StepsLeft = c - 1
	p = Fn2727(m, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	if r == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[89]))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if f < 2 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn100(m, 11248408, 0, 1390, b+12)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn2721(m)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if C&2 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	if k&1 == 0 {
		l = k
		goto h
	}
	m.StepsLeft = c - 1
	I = Fn2804(m)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	l = K
h:
	*(*int32)(unsafe.Add(a, _consts[90])) = l | 8
c:
	m.StepsLeft = c - 1
	Fn2730(m, b+12)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	goto b
g:
	t = 11248408
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1 <= g {
		goto i
	}
	e = 0
j:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if w&32 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn2729(m, h, b+12)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	i = b + 16
	n = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = n
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	goto b
i:
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	e = u + v*(g+-1)
	goto j
}
func Fn2781(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, as, n, c, at, o, au, p, av, N, q, aw, v, h, O, P int32
	var Q, R, w, S, T, U, x, V, W, ax, k, y, e, ay, r, i int32
	var s, t, z, X, Y, A, Z, aa, ab, ac, az, ad, d, B, l, f int32
	var ae, g, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, af, C, aJ, ag int32
	var D, aK, ah, E, aL, ai, F, aM, aj, G, aN, ak, al, aO, H, am int32
	var aP, an, ao, u, aQ, I, aR, aS, J, ap, aT, aq, aU, aV, aW, aX int32
	var K, aY, ar, aZ int32
	_ = az
	L = 0
	as = m.G0
	n = as - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, _consts[94]))
	if c&3 == L {
		h = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto n
	}
	y = c - c
o:
	m.StepsLeft = b - 1
	e = Fn5426(m, c, y)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	r = L
	i = y
	s = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + r
	if uint32(e+i) <= uint32(t) {
		goto q
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = z + -32
	if 27 < uint32(X) {
		goto f
	}
	Y = 0
	if int32(1)<<(uint(X)%32)&134221825 == Y {
		goto f
	}
	aa = r
	ab = z
	ac = Y
r:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ac)
	r = r + 1
	i = aa
	s = ab
	goto p
c:
	y = k - c
	goto o
a:
	O = h + -5
	P = h + -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	w = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = w
		goto s
	}
	U = R
	x = w
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ax != 0 {
		U = W
		x = x + V
		goto t
	}
	k = W
	goto c
n:
	o = c + 1
	if o&3 == 0 {
		h = o
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		k = o
		goto c
	}
	p = c + 2
	if p&3 == 0 {
		h = p
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		k = p
		goto c
	}
	N = 3
	q = c + N
	if q&N == 0 {
		h = q
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		k = q
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		k = v
		goto c
	}
	h = v
	goto a
b:
	m.StepsLeft = b
	return
q:
	az = 11249048
	ad = 0
	d = 5381
	B = ad
	l = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + B
	ae = i + l
	if uint32(ae) < 8 {
		goto v
	}
	g = 33
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	d = (((((((d*g+aA)*g+aB)*g+aC)*g+aD)*g+aE)*g+aF)*g+aG)*g + aH
	B = B + 8
	l = l + -8
	goto u
f:
	A = base.I32_extend8_s(z)
	if uint32(A+-65) < 26 {
		goto w
	}
	Z = A
x:
	aa = i
	ab = s
	ac = Z
	goto r
w:
	Z = A | 32
	goto x
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return
g:
	if s&255 == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(s)
y:
	*(*int32)(unsafe.Add(a, _consts[95])) = e
	if K == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
z:
	ar = *(*int32)(unsafe.Add(a, _consts[96]))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto d
A:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = aq
	aU = *(*int32)(unsafe.Add(a, _consts[96]))
	if aU != 0 {
		K = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	aV = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, 2, 8564250, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto d
B:
	if J == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[97])) = ap
	aT = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	K = aT
	goto g
v:
	j = e - l
	switch ae {
	default:
		H = d
	case 1:
		goto C
	case 2:
		aj = d
		G = j
		goto h
	case 3:
		goto D
	case 4:
		ah = d
		E = j
		goto i
	case 5:
		goto E
	case 6:
		af = d
		C = j
		goto j
	case 7:
		goto F
	}
G:
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	aP = *(*int32)(unsafe.Add(a, _consts[100]))
	an = am + (aP|H)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != -1 {
		goto I
	}
	J = 0
J:
	goto B
k:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	H = ak*33 + aO
	goto G
h:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ak = aj*33 + aN
	al = G + 1
	goto k
l:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aj = ai*33 + aM
	G = F + 1
	goto h
i:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ai = ah*33 + aL
	F = E + 1
	goto l
m:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ah = ag*33 + aK
	E = D + 1
	goto i
j:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ag = af*33 + aJ
	D = C + 1
	goto m
F:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	af = d*33 + aI
	C = e - l + 1
	goto j
C:
	ak = d
	al = j
	goto k
D:
	ai = d
	F = j
	goto l
E:
	ag = d
	D = j
	goto m
I:
	u = am + ao
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aQ != H|-2147483648 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aR != i {
		goto e
	}
	m.StepsLeft = b - 1
	aS = Fn7207(m, I+16, e, i)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		J = u
		goto J
	}
e:
	an = u + 12
	goto H
}
func Fn2880(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, c, n, A, o, p, B, d, C, D, E, F, G, q, r int32
	var s, t, e, H, I, J, u, K, L, f, N, v, w, O, P, Q int32
	var g, R, S, T, x, y, h, i, j, k, U int32
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 == 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	h = 1
	i = o
	j = l
	k = o
b:
	m.StepsLeft = b - 1
	Fn3421(m, h, j, 0, i, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	p = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 9 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if C == D {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if E == F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	if r != 0 {
		goto i
	}
	s = 9
j:
	if r != 0 {
		goto k
	}
	t = 14
l:
	h = s
	i = t
	j = q
	k = p
	goto b
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 64
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 4 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
n:
	if n != 2 {
		goto o
	}
	g = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn2944(m, H, R, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto g
i:
	s = q
	goto j
k:
	t = 0
	goto l
e:
	h = 9
	i = 0
	j = x
	k = y
	goto b
m:
	u = 2
	m.StepsLeft = b - 1
	K = Fn3446(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		x = u
		y = e
		goto e
	}
	goto n
o:
	f = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
		g = v
		goto d
	}
	w = 3
	m.StepsLeft = b - 1
	O = Fn3446(m, f, c+8, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		x = w
		y = f
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = Q
	goto d
}
func Fn2890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, A, d, l, B, e, C, D, E, F, G, n, o int32
	var p, q, f, r, H, s, t, I, J, g, h, i, j, K, L, u int32
	var N, v, O, P, w, Q, R, S, T, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 2 {
		goto f
	}
	k = 2
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	g = d
	h = d
	i = 1
	j = d
c:
	m.StepsLeft = b - 1
	Fn3421(m, i, g, 0, h, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if -1 < u {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = L
	goto d
f:
	l = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 9 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if E == F {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o != 0 {
		goto j
	}
	p = 9
k:
	if o != 0 {
		goto l
	}
	q = 14
m:
	g = n
	h = q
	i = p
	j = l
	goto c
a:
	m.StepsLeft = b
	return
e:
	f = l0 + 64
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = s
	goto d
j:
	p = n
	goto k
l:
	q = 0
	goto m
n:
	t = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto h
	}
	g = t
	h = 0
	i = 9
	j = f
	goto c
g:
	v = 0
	m.StepsLeft = b - 1
	O = Fn2933(m, r, 10, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto o
	}
	w = 0
	m.StepsLeft = b - 1
	Fn6840(m, w, 2, 8568220, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn2946(m, r, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
	x = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
p:
	x = 2
	goto q
}
func Fn2897(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, n, A, d, o, B, e, C, D, E, F, G, p, q int32
	var r, s, f, H, I, t, u, J, K, g, h, i, j, L, N, k int32
	var O, l, P, Q, v, R, w, S, T, U, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 2 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	g = d
	h = d
	i = 1
	j = d
c:
	m.StepsLeft = b - 1
	Fn3421(m, i, g, 0, h, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if 0 < k {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = N
	goto d
g:
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 9 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if E == F {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if q != 0 {
		goto k
	}
	r = 9
l:
	if q != 0 {
		goto m
	}
	s = 14
n:
	g = p
	h = s
	i = r
	j = o
	goto c
a:
	m.StepsLeft = b
	return
e:
	f = l0 + 64
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 4 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	k = t
	goto d
k:
	r = p
	goto l
m:
	s = 0
	goto n
o:
	u = 2
	m.StepsLeft = b - 1
	J = Fn3446(m, f, c+12, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	g = u
	h = 0
	i = 9
	j = f
	goto c
h:
	m.StepsLeft = b - 1
	l = Fn2931(m, H, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto q
	}
	x = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
q:
	x = 6
	goto r
}
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, c, R, S, T, U, V, W, n, z, X, Y, k, o, A int32
	var d, p, i, e, B, f, Z, aa, ab, ac, ad, ae, af, ag, g, ah int32
	var C, q, ai, D, r, aj, E, s, ak, F, t, al, G, u, am, H int32
	var I, an, v, J, ao, K, L, l, ap, w, aq, ar, x, as, j, N int32
	var O, at, au, av, aw, ax, h, ay, az, aA, aB, P, aC int32
	var aD, aE, aF int64
	_ = R
	y = 0
	Q = m.G0
	c = Q - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	m.StepsLeft = b - 1
	R = Fn5311(m, c+36, y, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l1&8 != 0 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if n != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	z = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = z
	m.StepsLeft = b - 1
	Fn5199(m, z, 8, 1419, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	j = c + 8
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1420
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if at&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	au = Fn5420(m, 28)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = au
o:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ay
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	az = Fn5232(m, O, c+44, 4, c+48)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	P = aB
p:
	m.StepsLeft = b - 1
	Fn132(m, P, c+36)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
l:
	k = c + 44
	o = 4
	A = 0
	d = 5381
	p = A
	i = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + p
	B = o + i
	if uint32(B) < 8 {
		goto r
	}
	f = 33
	Z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	d = (((((((d*f+Z)*f+aa)*f+ab)*f+ac)*f+ad)*f+ae)*f+af)*f + ag
	p = p + 8
	i = i + -8
	goto q
s:
	if x == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	P = as
	goto p
r:
	g = k - i
	switch B {
	default:
		v = d
	case 1:
		goto t
	case 2:
		G = d
		u = g
		goto c
	case 3:
		goto u
	case 4:
		E = d
		s = g
		goto d
	case 5:
		goto v
	case 6:
		C = d
		q = g
		goto e
	case 7:
		goto w
	}
x:
	J = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = J + (ao|v)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != -1 {
		goto z
	}
	x = 0
A:
	goto s
f:
	an = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	v = H*33 + an
	goto x
c:
	am = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	H = G*33 + am
	I = u + 1
	goto f
g:
	al = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	G = F*33 + al
	u = t + 1
	goto c
d:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	F = E*33 + ak
	t = s + 1
	goto g
h:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	E = D*33 + aj
	s = r + 1
	goto d
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	D = C*33 + ai
	r = q + 1
	goto h
w:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	C = d*33 + ah
	q = k - i + 1
	goto e
t:
	H = d
	I = g
	goto f
u:
	F = d
	t = g
	goto g
v:
	D = d
	r = g
	goto h
z:
	l = J + L
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap != v|-2147483648 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aq != o {
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, w+16, k, o)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = l
		goto A
	}
b:
	K = l + 12
	goto y
n:
	m.StepsLeft = b - 1
	aw = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = aw
	goto o
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, x, r, y, s, h, f, j, g, k, z, U, V, A, l, W int32
	var n, o, p, i, X, Y, d, B, e, C, D, E, Z, aa, F, G int32
	var H, t, u, c, I, ab, ac, J, K, L, ad, ae, N, O, P, af int32
	var ag, ah, ai, aj, Q, q, v, w, R, S int32
	_ = aa
	if l1 == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
i:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	x = 0
	r = l2
	y = T
	s = x
	h = x
	f = l1
	j = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = r + -1
	k = y
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if z == k {
		goto l
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	V = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	l = V - A
	W = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	n = W + A
	o = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if o&4 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	p = Fn7206(m, n, 13, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn7206(m, n, 10, l)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto d
	}
	if i == p+1 {
		goto d
	}
	if i == 0 {
		goto n
	}
	if uint32(i) < uint32(p) {
		goto e
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = o&-13 | 8
	d = p
a:
	B = U + k
	if d != 0 {
		goto o
	}
	e = z - k
p:
	C = base.B2i32(d != 0)
	if l1 != 0 {
		goto q
	}
	D = s + e + 1
	m.StepsLeft = a - 1
	E = Fn5417(m, f, D)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	H = D
	t = E
	u = E + h
	c = e
	I = C
r:
	if c == 0 {
		goto s
	}
	base.MemoryCopy(m, u, B, c)
s:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = ab + c
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	J = ac + c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = J
	K = c + h
	L = u + c
	if I == 0 {
		r = r - c
		y = J
		s = H
		h = K
		f = t
		j = L
		goto j
	}
	q = K
	v = t
	w = L
f:
	if q == 0 {
		goto c
	}
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(R)
	if l3 == R {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = q
t:
	S = v
u:
	m.StepsLeft = a
	return S
c:
	m.StepsLeft = a
	return 0
g:
	q = h
	v = f
	w = j
	goto f
l:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ad&8 != 0 {
		q = h
		v = f
		w = j
		goto f
	}
	if l1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	P = ae
w:
	m.StepsLeft = a - 1
	af = Fn2928(m, l0, P)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != -1 {
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if ah&2 == 0 {
		goto h
	}
	if l1 != 0 {
		S = 0
		goto u
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
m:
	if o&8 == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	X = Fn7206(m, n, 13, l)
	b = m.M
	a = m.StepsLeft
	d = X
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = o & -5
	d = i
	goto a
d:
	if i != 0 {
		goto e
	}
	d = 0
	goto a
x:
	m.StepsLeft = a - 1
	Y = Fn7206(m, n, 10, l)
	b = m.M
	a = m.StepsLeft
	d = Y
	goto a
o:
	e = d - B + 1
	goto p
q:
	aa = base.B2i32(uint32(e) < uint32(g))
	if uint32(e) < uint32(g) {
		goto y
	}
	F = g
z:
	if uint32(e) < uint32(g) {
		goto A
	}
	G = 1
B:
	H = s
	t = f
	u = j
	c = F
	I = G
	goto r
b:
	m.StepsLeft = a
	return 0
y:
	F = e
	goto z
A:
	G = C
	goto B
v:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if uint32(g) < uint32(N) {
		goto C
	}
	O = N
D:
	P = O
	goto w
C:
	O = g
	goto D
h:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if aj != Q {
		k = Q
		goto k
	}
	goto g
	goto g
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, C, n, S, o, e, d, t, f, T, U, u, V, W, v int32
	var p, g, X, q, Y, r, Z, s, aa, w, h, D, E, F, G, x int32
	var H, I, J, y, K, L, ab, k, i, l, ac, N, O, ad, P, Q int32
	var z, ae, af, ag, ah, ai, A, B, aj, ak, al, j int32
	_, _ = ae, ag
	R = m.G0
	c = R - 4112
	m.G0 = c
	C = -1
	if l1 == 0 {
		j = C
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn2965(m, l0, 8, l3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		j = C
		goto b
	}
	o = 0
	e = o
	d = o
	t = o
	f = o
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn2968(m, n, c+15)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto f
	}
	if d != e {
		v = e
		p = f
		goto g
	}
	if e != 0 {
		goto h
	}
	u = 10
i:
	m.StepsLeft = a - 1
	V = Fn5421(m, f, u, 4, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = u
	p = V
g:
	g = c + 15
	if g&3 == 0 {
		h = g
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if X != 0 {
		goto j
	}
	i = g - g
k:
	m.StepsLeft = a - 1
	l = Fn5415(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = i
	N = 0
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = N
	*(*int64)(unsafe.Add(b, uint32(l))) = 94489280513
	O = l + 16
	if i == N {
		goto l
	}
	base.MemoryCopy(m, O, c+15, i)
l:
	ad = 0
	*(*uint8)(unsafe.Add(b, uint32(O+i))) = uint8(ad)
	*(*int32)(unsafe.Add(b, uint32(p+t))) = l
	P = d + 1
	if uint32(v) < 10 {
		goto m
	}
	if P != 0 {
		e = v
		d = P
		t = t + 4
		f = p
		goto e
	}
m:
	Q = d + 0
	z = p
n:
	m.StepsLeft = a - 1
	ae = Fn2924(m, n, 3)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = z
	B = Q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(b, uint32(A)))
	m.StepsLeft = a - 1
	Fn5416(m, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = A + 4
	B = B + -1
	goto o
b:
	m.G0 = c + 4112
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	ag = Fn2924(m, n, 3)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if l4 == 0 {
		j = d
		goto b
	}
	if d == 0 {
		j = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn7200(m, f, d, 4, l4)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = d
	goto b
h:
	if e < 0 {
		Q = e
		z = f
		goto n
	}
	u = e << 1
	goto i
d:
	i = k - g
	goto k
c:
	D = h + -5
	E = h + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	x = E + F
	H = *(*int32)(unsafe.Add(b, uint32(x)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = x
		goto q
	}
	J = G
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ab != 0 {
		J = L
		y = y + K
		goto r
	}
	k = L
	goto d
j:
	q = c + 16
	if q&3 == 0 {
		h = q
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Y == 0 {
		k = q
		goto d
	}
	r = c + 17
	if r&3 == 0 {
		h = r
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Z == 0 {
		k = r
		goto d
	}
	s = c + 18
	if s&3 == 0 {
		h = s
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aa == 0 {
		k = s
		goto d
	}
	w = c + 19
	if w&3 != 0 {
		k = w
		goto d
	}
	h = w
	goto c
p:
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = -1
	goto b
}
func Fn2991(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, d, aj, s, ak, G, t, al, H, u, am, an, I, J, ao int32
	var ap, aq, K, l, e, L, v, N, ar, w, O, P, f, as, x, g int32
	var at, Q, y, n, c, z, A, R, S, o, au, p, T, U, av, aw int32
	var V, W, X, Y, Z, ax, ay, az, aA, q, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, h, B, aa, aT int32
	var aU, aV, aW, ab, r, i, ac, C, ad, aX, D, ae, af, j, aY, E int32
	var k, aZ, ag, F, a0 int32
	_, _, _, _ = as, av, ay, aY
	ah = 0
	ai = m.G0
	d = ai - 32
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, _consts[102]))
	s = base.B2i32(aj != ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(s)
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	if ak == 1425 {
		t = s
		goto f
	}
	G = s | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(G)
	t = G
f:
	al = *(*int32)(unsafe.Add(a, _consts[104]))
	if al == 1426 {
		u = t
		goto g
	}
	H = t | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(H)
	u = H
g:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[105]))
	if an == am {
		J = u
		goto h
	}
	I = u | 8
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(I)
	J = I
h:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[106]))
	if ap == ao {
		goto i
	}
	aq = J | 16
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aq)
i:
	K = 11249272
	l = d + 15
	e = 1
	L = 0
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	N = (v + e) & 536870911
	*(*int32)(unsafe.Add(a, _consts[107])) = N
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ar + base.B2i32(uint32(N) < uint32(v)) + L
	w = v & 63
	if w == L {
		x = l
		g = e
		goto a
	}
	O = 11249296
	P = O + w
	f = 64 - w
	if uint32(f) <= uint32(e) {
		goto j
	}
	base.MemoryCopy(m, P, l, e)
k:
	n = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(n)
	if base.I32_extend16_s(n) < 256 {
		goto m
	}
	c = d + 16
	z = 11249272
	A = 11249296
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	S = 63
	o = R & S
	au = 128
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[109]))) = uint8(au)
	p = o ^ S
	if uint32(p) <= 7 {
		goto n
	}
	V = R
	W = p
	X = o + 1
o:
	Y = W + -8
	if Y == 0 {
		goto p
	}
	base.MemoryFill(m, A+X, int32(0), Y)
p:
	Z = V << 3
	*(*int32)(unsafe.Add(a, _consts[110])) = Z
	*(*int32)(unsafe.Add(a, _consts[107])) = Z
	ax = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[111])) = ax
	m.StepsLeft = b - 1
	ay = Fn2987(m, z, A, 64)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[112]))
	q = 8
	aB = int32(uint32(aA) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	aG = int32(uint32(aF) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, _consts[118]))
	aL = int32(uint32(aK) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, _consts[121]))
	aQ = int32(uint32(aP) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aS)
	m.StepsLeft = b - 1
	Fn7205(m, z, 152)
	a = m.M
	b = m.StepsLeft
	h = -32
	B = d + 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa&15)+uint32(_consts[124]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>4))+uint32(_consts[124]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = uint8(aU)
	h = h + 2
	B = B + 1
	goto q
b:
	goto k
a:
	if 64 <= uint32(g) {
		goto s
	}
	Q = x
	y = g
t:
	if y == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(11249296), Q, y)
	goto b
j:
	if f == 0 {
		goto u
	}
	base.MemoryCopy(m, P, l, f)
u:
	m.StepsLeft = b - 1
	as = Fn2987(m, K, O, 64)
	a = m.M
	b = m.StepsLeft
	x = l + f
	g = e - f
	goto a
s:
	m.StepsLeft = b - 1
	at = Fn2987(m, K, x, g&-64)
	a = m.M
	b = m.StepsLeft
	Q = at
	y = g & 63
	goto t
m:
	aW = *(*int32)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[127])))
	if aW == 0 {
		goto c
	}
	ab = 11249272
	r = d + 16
	i = 2
	ac = 0
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	ad = (C + i) & 536870911
	*(*int32)(unsafe.Add(a, _consts[107])) = ad
	aX = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aX + base.B2i32(uint32(ad) < uint32(C)) + ac
	D = C & 63
	if D == ac {
		E = r
		k = i
		goto d
	}
	ae = 11249296
	af = ae + D
	j = 64 - D
	if uint32(j) <= uint32(i) {
		goto v
	}
	base.MemoryCopy(m, af, r, i)
c:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	n = a0 + 1
	goto l
n:
	T = 0
	if p == T {
		goto w
	}
	base.MemoryFill(m, o+11249297, int32(0), p)
w:
	U = 64
	m.StepsLeft = b - 1
	av = Fn2987(m, z, A, U)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	V = aw
	W = U
	X = T
	goto o
r:
	aV = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(aV)
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	goto c
d:
	if 64 <= uint32(k) {
		goto x
	}
	ag = E
	F = k
y:
	if F == 0 {
		goto e
	}
	base.MemoryCopy(m, int32(11249296), ag, F)
	goto e
v:
	if j == 0 {
		goto z
	}
	base.MemoryCopy(m, af, r, j)
z:
	m.StepsLeft = b - 1
	aY = Fn2987(m, ab, ae, 64)
	a = m.M
	b = m.StepsLeft
	E = r + j
	k = i - j
	goto d
x:
	m.StepsLeft = b - 1
	aZ = Fn2987(m, ab, E, k&-64)
	a = m.M
	b = m.StepsLeft
	ag = aZ
	F = k & 63
	goto y
}
func Fn3012(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, l, h, z, A, f, n, c, B, i, j, o, p, q, C int32
	var r, s, g, k, D, E, F, G, H, d, I, t, J, u, K, v int32
	var L, w, x, N int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		goto c
	}
	if e&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	l = y + e
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	f = h
	n = h + z<<4
g:
	c = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == n {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 10 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j == 0 {
		goto d
	}
	o = i + 24
	if j&1 == 0 {
		goto j
	}
	p = j & -2
	q = p + 8
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	r = q
	s = q + C<<2
k:
	g = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(g) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D != l0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if (c-f)>>4 != E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3639(m, o, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if H == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	t = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	c = c + 16
	goto h
c:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = e
	n = e + A<<4
	goto g
i:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto c
j:
	r = o
	s = i + 28
	goto k
e:
	g = g + 4
	goto l
b:
	m.StepsLeft = b
	return
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != 26 {
		w = d
		x = u
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if K&2 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = v
	x = L
n:
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, l, h, v, f, w, c, i, x, y, n, z, o, p, A int32
	var B, C, D, q, E, F, G, g, H, j, I, J, d, k, K, L int32
	var r, N, s, t, O, P, Q int32
	if l2 == 0 {
		goto g
	}
	e = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(u) <= uint32(e) {
		goto c
	}
	l = e << 2
	h = *(*int32)(unsafe.Add(b, uint32(l1+l)))
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+60))
	f = l2 + l
	w = *(*int32)(unsafe.Add(b, uint32(h)+56))
	c = w
	i = v * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(c+20)))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	z = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = int32(uint32(z) >> 6)
	p = 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	B = o&p | A
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(B)
	if (l4^o)&p != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn3101(m, y, n, l0, C, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	c = c + 24
	i = i + -24
	goto i
c:
	m.StepsLeft = a
	return
g:
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(H) <= uint32(g) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1+g<<2)))
	if j == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(j)+60))
	J = *(*int32)(unsafe.Add(b, uint32(j)+56))
	d = J
	k = I * 24
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(b, uint32(d+20)))
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	N = *(*int32)(unsafe.Add(b, uint32(r)+4))
	s = int32(uint32(N) >> 6)
	t = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	P = s&t | O
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(P)
	if (l4^s)&t != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3101(m, L, r, l0, 0, l3)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
f:
	d = d + 24
	k = k + -24
	goto l
a:
	e = e + 1
	goto h
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	if q == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5251(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn5411(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(b, uint32(f))) = 0
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	g = g + 1
	goto k
}
func Fn3099(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, k, x, l, y, n, o, e, z, A, g, h, B int32
	var C, D, f, i, E, c, F, j, p, G, H, I, q, J, r, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, t, ah, ai, aj, ak, al, am int32
	_, _, _ = G, ah, al
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(l0) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = w + l0<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if x != 0 {
		g = k
		goto d
	}
c:
	g = 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = C
	i = D
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aa = Fn3070(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 2 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn3069(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (y|l0)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	e = l + o
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if z != l0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		g = e
		goto d
	}
m:
	n = e + 12
	goto l
g:
	m.StepsLeft = b - 1
	Fn3087(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn5250(m, d, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	f = f + (B<<1&8 ^ 24)
	i = i + -1
	goto f
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 1
	m.StepsLeft = b - 1
	ah = Fn3080(m, ae, af, ag, t, t)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn3085(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 2 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn3086(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = c + 156
	J = *(*int32)(unsafe.Add(a, uint32(c)+308))
	r = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	s = Fn3102(m, q, J, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+308))
	O = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn3103(m, q, N, r, O, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p&524288 == 0 {
		goto b
	}
	G = 344
	H = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn3099(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[131])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn3114(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, w, x, y, l, i, j, z, A, k, B, h, n, o int32
	var C, p, e, D, q, E, d, r, F, s, f, G, H, I, J, K int32
	var L, N, O, t, P, Q, u, R, S, T int32
	var U int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	c = Fn5201(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5206(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	i = l
	j = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if z <= j {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+180))
	k = *(*int32)(unsafe.Add(a, uint32(A+i)))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	h = l0 + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n == 10 {
		goto f
	}
	if n != 0 {
		e = h
		goto d
	}
c:
	i = i + 4
	j = j + 1
	goto e
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 1
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r * 24
	f = F + s
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I & -17
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		O = Fn5286(m, d+16, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = (t | Q) << 2
	R = *(*int32)(unsafe.Add(a, uint32(P+u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = s
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 1 {
		goto j
	}
	p = h
k:
	e = p
	goto d
j:
	p = o + 8
	goto k
}
func Fn3236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, u, v, w, x, i, y, z, A, j, e, B, k, C, D int32
	var E, F, G, g, H, l, I, J, K, f, n, L, d, N, o, O int32
	var p, P, q, Q, r, s, R, t, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto d
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if u&16 == h {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn3640(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3641(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i&134217728 == 0 {
		j = i
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = A
f:
	if j&2097152 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	k = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if F != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if G&8 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(g)+56))
	l = 4
	I = *(*int32)(unsafe.Add(a, uint32(g)+44))
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = c + H<<(uint(l)%32) + I<<(uint(l)%32) + 48
	n = J - K
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if L == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	o = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	t = n + 1
	if t != 0 {
		f = f + 16
		n = t
		goto j
	}
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3237(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p != 26 {
		r = d
		s = p
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if P&2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	s = Q
m:
	if s&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, q, F, f, G, c, H, I, J, r, K, d, s, t, u, k int32
	var L, N, O, g, h, P, l, Q, v, R, S, T, w, U, e, x int32
	var y, z, n, V, W, X, i, Y, o, A, B, C, Z, p, D, aa int32
	var j, ab int32
	var ac int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 1 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J == 0 {
		g = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r != 0 {
		k = r
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != 0 {
		d = s
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if t == 0 {
		goto j
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u
j:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	k = d
h:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if h == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if P&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if v&65280 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
b:
	m.StepsLeft = b - 1
	Fn3245(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if T == 0 {
		i = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if w != 0 {
		n = w
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = U
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y == 0 {
		goto m
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
m:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	n = e
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if V != 0 {
		i = n
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Y == 0 {
		goto c
	}
	o = i + 56
	A = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if A&65280 == 0 {
		j = o
		goto f
	}
	if A&255 != 10 {
		p = o
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if Z == 0 {
		j = C
		goto f
	}
	p = C
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	j = p
f:
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3258(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, l, n, d, o, p, e, f, q, r, s, t int32
	var g, u, v int32
	h = 0
	i = m.G0
	c = i - 336
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, c+8, h, int32(328))
	k = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8438746, 9, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10148304
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	d = Fn3526(m, c+8, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn3528(m, d, 1, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 1525
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 1526
	f = 11249840
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = f
	base.MemoryCopy(m, f, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[135])) = 1527
	*(*int32)(unsafe.Add(a, _consts[136])) = 1528
	*(*int32)(unsafe.Add(a, _consts[137])) = 1529
	*(*int32)(unsafe.Add(a, _consts[138])) = 1530
	*(*int32)(unsafe.Add(a, _consts[139])) = e
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	base.MemoryFill(m, c+8, e, int32(328))
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 8451749, 24, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	m.StepsLeft = b - 1
	u = Fn3526(m, c+8, q, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, _consts[141])) = u
		m.G0 = c + 336
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn3309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, e, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T int32
	var f, U, V, g, W, X, Y, Z, aa, ab, ac, ad int64
	_, _ = k, w
	h = m.G0
	c = h - 64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return
b:
	d = c + 8
	k = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	s = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	v = Fn6932(m, 10413948, e)
	a = m.M
	b = m.StepsLeft
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	V = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	if v != 0 {
		goto d
	}
	g = U*1000000000 + V
e:
	w = 0
	W = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g - W
	X = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Z
	m.G0 = e + 16
	m.StepsLeft = b - 1
	x = Fn5201(m, 16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8473350, 7, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8502116, 9, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8464069, 4, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8418775, 4, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8502433, 9, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8498634, 9, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8476420, 11, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8413209, 5, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8485982, 16, base.F64_div(base.F64_convert_i64_u(aa), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8485948, 14, base.F64_div(base.F64_convert_i64_u(ab), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8485932, 15, base.F64_div(base.F64_convert_i64_u(ac), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn3479(m, l1, 8485999, 9, base.F64_div(base.F64_convert_i64_u(ad), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	g = f
	goto e
}
func Fn3315(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, n, Q, g, h, R, S, o, T, U, i, V, W, p int32
	var X, Y, j, Z, q, r, aa, ab, ac, d, ad, s, t, u, e, v int32
	var w, f, k, x, y, l, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, ae int32
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P == 3 {
		goto e
	}
	n = 3
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	J = 1
	K = g
	L = g
	N = g
f:
	m.StepsLeft = b - 1
	Fn3421(m, J, L, 0, K, N)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
h:
	i = l0 + 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 6 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
j:
	j = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z != 4 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	d = q
l:
	if -1 < d {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	J = 9
	K = G
	L = H
	N = I
	goto f
d:
	G = 4
	H = E
	I = F
	goto c
g:
	o = 1
	m.StepsLeft = b - 1
	T = Fn3453(m, h, c+12, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		E = o
		F = h
		goto d
	}
	goto h
i:
	p = 2
	m.StepsLeft = b - 1
	X = Fn3453(m, i, c+8, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		E = p
		F = i
		goto d
	}
	goto j
k:
	r = 3
	m.StepsLeft = b - 1
	aa = Fn3446(m, j, c+4, r)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		G = 0
		H = r
		I = j
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ac
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 16
	u = s + t
	e = *(*int32)(unsafe.Add(a, uint32(s)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = v + t
	f = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if u != w {
		goto n
	}
	D = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
n:
	if uint32(e) < uint32(f) {
		goto p
	}
	k = f
q:
	if uint32(d) < uint32(k) {
		goto r
	}
	x = k
s:
	m.StepsLeft = b - 1
	y = Fn7207(m, u, w, x)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		C = y
		goto t
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	l = f
v:
	if uint32(e) < uint32(l) {
		goto w
	}
	z = 1
x:
	if uint32(d) < uint32(e) {
		goto y
	}
	A = e
z:
	if A == l {
		goto A
	}
	B = z
B:
	C = B
t:
	D = C
	goto o
p:
	k = e
	goto q
r:
	x = d
	goto s
u:
	l = d
	goto v
w:
	z = -1
	goto x
y:
	A = d
	goto z
A:
	B = 0
	goto B
}
func Fn3317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, r, U, g, h, V, W, s, X, Y, i, Z, aa, t int32
	var ab, ac, j, ad, u, v, ae, af, ag, d, ah, w, x, y, e, z int32
	var A, f, k, B, l, n, o, ai, aj, C, D, E, p, F, G, H int32
	var q, I, J, K, L, N, O, P, Q, R, ak int32
	S = m.G0
	c = S - 16
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == 3 {
		goto f
	}
	r = 3
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 0
	O = 1
	P = g
	Q = g
	R = g
g:
	m.StepsLeft = b - 1
	Fn3421(m, O, Q, 0, P, R)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	h = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
i:
	i = l0 + 64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z != 6 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
k:
	j = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad != 4 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	d = u
m:
	if -1 < d {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	O = 9
	P = K
	Q = L
	R = N
	goto g
d:
	K = 4
	L = I
	N = J
	goto c
h:
	s = 1
	m.StepsLeft = b - 1
	X = Fn3453(m, h, c+12, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		I = s
		J = h
		goto d
	}
	goto i
j:
	t = 2
	m.StepsLeft = b - 1
	ab = Fn3453(m, i, c+8, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		I = t
		J = i
		goto d
	}
	goto k
l:
	v = 3
	m.StepsLeft = b - 1
	ae = Fn3446(m, j, c+4, v)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		K = 0
		L = v
		N = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ag
	goto m
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 16
	y = w + x
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = z + x
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if y != A {
		goto o
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
o:
	if uint32(e) < uint32(f) {
		goto p
	}
	k = f
q:
	if uint32(d) < uint32(k) {
		goto r
	}
	B = k
s:
	l = y
	n = A
	o = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[43]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[43]))))
	if D == E {
		l = l + C
		n = n + C
		o = o + -1
		goto t
	}
	q = D - E
	goto e
p:
	k = e
	goto q
r:
	B = d
	goto s
u:
	if uint32(d) < uint32(f) {
		goto v
	}
	p = f
w:
	if uint32(e) < uint32(p) {
		goto x
	}
	F = 1
y:
	if uint32(d) < uint32(e) {
		goto z
	}
	G = e
A:
	if G == p {
		goto B
	}
	H = F
C:
	q = H
	goto e
v:
	p = d
	goto w
x:
	F = -1
	goto y
z:
	G = d
	goto A
B:
	H = 0
	goto C
}
func Fn3333(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, x, K, y, L, k, f, z, A, B, N, O, C, P, l int32
	var n, o, p, Q, R, S, q, T, U, D, r, s, t, V, d, W int32
	var X, g, u, Y, h, E, F, G, Z, v, i, e, H, aa, w, ab int32
	var j, ac, ad, I, ae, af, ag int32
	_ = af
	J = m.G0
	c = J - 16
	m.G0 = c
	x = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == x {
		goto h
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, y)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	l = x
	n = k
	o = k
	p = k
e:
	m.StepsLeft = b - 1
	Fn3421(m, l, o, 0, n, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	T = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	D = 11252760
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if r != 0 {
		goto k
	}
	d = 0
g:
	W = *(*int32)(unsafe.Add(a, uint32(q)+60))
	X = *(*int32)(unsafe.Add(a, uint32(q)+56))
	g = X
	u = W * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if Y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E&1 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == d {
		goto c
	}
	if E&4 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if G == 0 {
		v = F
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+12))
	v = Z
m:
	i = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto o
	}
	e = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = base.B2i32(e != 0)
	if e == v {
		w = H
		goto d
	}
	if e == 0 {
		w = H
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e = aa
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	q = S
	goto f
h:
	f = l0 + 48
	z = 9
	A = 30
	B = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch N + -6 {
	case 0:
		goto r
	default:
		l = z
		n = A
		o = B
		p = f
		goto e
	case 2:
		goto q
	}
a:
	m.StepsLeft = b
	return
r:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	C = Fn4823(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if C != 0 {
		q = C
		goto f
	}
	l = z
	n = A
	o = B
	p = f
	goto e
k:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if V != 1 {
		d = t
		goto g
	}
	if t != 0 {
		d = t
		goto g
	}
s:
	D = r + 32
	goto j
b:
	g = g + 24
	u = u + -24
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		I = 6
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	I = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	af = Fn5241(m, ae, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	if w == 0 {
		goto b
	}
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = ab
	goto n
d:
	goto u
o:
	if i != d {
		goto v
	}
	w = 1
	goto d
}
func Fn3360(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, v, w, x, y, h, z int32
	var A, e, f, B, d, C, D, E, i, F, j, G, k, H, g, I int32
	var J, K, L, N, O, P, Q, R, S int32
	_, _, _ = I, L, R
	l = m.G0
	c = l - 48
	m.G0 = c
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	p = Fn3462(m, o, 8515538, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8555196, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	t = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	m.StepsLeft = b - 1
	v = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	x = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = A
	f = z * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if d == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch E + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	e = e + 24
	f = f + -24
	goto g
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn5234(m, K, 8466028, 8, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+136))
	m.StepsLeft = b - 1
	R = Fn5228(m, O, Q, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	I = Fn3492(m, g, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	g = k
	goto c
j:
	j = c + 16
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		g = j
		goto c
	}
	k = j
	goto e
i:
	i = c + 32
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 == 0 {
		k = i
		goto e
	}
	g = i
	goto c
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, l, C, h, D, n, E, F, G, H, i, j, o, I int32
	var e, J, k, p, K, L, q, N, f, r, s, d, O, t, u, v int32
	var w, P, x, Q, y, R, z, S, A, T, U int32
	var V int64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C == 1 {
		j = l
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 1 {
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 != 204 {
		i = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[156]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	i = H
d:
	j = i
e:
	o = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	e = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	if k != 0 {
		goto f
	}
	f = 0
g:
	r = l1 + -1
	if uint32(r) < uint32(o) {
		goto h
	}
	s = o
i:
	V = *(*int64)(unsafe.Add(a, uint32(I+s<<4)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	m.StepsLeft = b - 1
	d = Fn4904(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	t = 8581403
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	if d != 0 {
		goto l
	}
	u = l0
m:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if f != 0 {
		goto n
	}
	v = 8581403
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto p
	}
	w = 8581403
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503592, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
c:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	A = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(U == 0)
a:
	m.StepsLeft = b
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K == 1 {
		q = p
		goto t
	}
	m.StepsLeft = b - 1
	L = Fn4802(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
t:
	m.StepsLeft = b - 1
	N = Fn4808(m, q, l1)
	a = m.M
	b = m.StepsLeft
	f = N
	goto g
h:
	s = r
	goto i
j:
	t = 8563825
	goto k
l:
	u = d + 16
	goto m
n:
	v = f
	goto o
p:
	w = 8564965
	goto q
r:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
s:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, e, t, i, j, u, k, g, l, v, w, x, y int32
	var h, z, A, B, C, D, E, F, G, H, I, J, f, K, L, n int32
	var N, o, O, p, P, q, Q int32
	var R, S int64
	_, _ = C, I
	r = m.G0
	c = r - 64
	m.G0 = c
	R = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	m.StepsLeft = b - 1
	d = Fn4904(m, c+48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	m.StepsLeft = b - 1
	e = Fn4904(m, c+40)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i != 10 {
		k = l2
		g = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	g = u
e:
	l = g & 255
	if l != 0 {
		goto f
	}
	h = 8464064
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	C = Fn4906(m, B, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	I = Fn4906(m, H, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c+f))) = G + f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e + f
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + f
	m.StepsLeft = b - 1
	Fn5353(m, 8432746, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	o = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	if p&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	if l == 8 {
		v = *(*int32)(unsafe.Add(a, uint32(k)))
		w = *(*int32)(unsafe.Add(a, uint32(v)+16))
		x = *(*int32)(unsafe.Add(a, uint32(w)+4))
		h = x + 16
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn3416(m, g&255)
	a = m.M
	b = m.StepsLeft
	h = y
	goto d
g:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, d, t, e, u, h, i, v, j, k, l, w, x, y, z int32
	var n, g, A, B, C, D, E, F, G, H, I, J, K, f, L, N int32
	var o, O, p, P, q, Q, r, R int32
	var S, T int64
	_, _ = D, J
	s = m.G0
	c = s - 64
	m.G0 = c
	S = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	m.StepsLeft = b - 1
	d = Fn4904(m, c+48)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	m.StepsLeft = b - 1
	e = Fn4904(m, c+40)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h != 10 {
		j = l2
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = v
f:
	l = k & 255
	switch l {
	case 0:
		n = 8464064
		goto e
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 8:
		goto i
	}
	m.StepsLeft = b - 1
	z = Fn3416(m, l)
	a = m.M
	b = m.StepsLeft
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	D = Fn4906(m, C, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	J = Fn4906(m, I, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c+f))) = H + f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e + f
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + f
	m.StepsLeft = b - 1
	Fn5353(m, 8455140, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	if o&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	if q&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = n
	goto c
h:
	n = 8477836
	goto e
g:
	g = 8481809
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = y + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, z, k, l, n, A, o, B, C, D, E, f, c int32
	var g, F, p, G, q, H, I, J, h, K, r, L, s, N, O, P int32
	var Q, t, R, u, v, S, w, T, x, y, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 10 {
		k = e
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
g:
	n = l & 255
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if n == B {
		goto h
	}
	f = d
	c = 0
b:
	g = l0 + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
h:
	if !(4 <= uint32(n)) {
		f = d
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn5164(m, k, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = E
		c = C
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t == 18 {
		goto j
	}
	if t == 34 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	u = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = u
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	U = Fn3659(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
f:
	m.StepsLeft = b
	return x
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	u = 3
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if S != 1 {
		x = v
		goto f
	}
	y = v
	goto e
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if T == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn3752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, z, A, d, f, g, l, n, B, o, p, C, q, D int32
	var E, F, c, h, i, G, r, H, s, I, J, K, L, t, N, u int32
	var v, O, w, P, x, y, Q, R int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 0 {
		goto g
	}
	if k != 10 {
		d = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = z + 8
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 10 {
		o = l
		p = g
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = B
	p = n + 8
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	q = o & 255
	if C == q {
		goto i
	}
	c = 0
	h = f
c:
	i = l0 + h
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
g:
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	if !(4 <= uint32(q)) {
		c = 1
		h = f
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn5164(m, d, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = D
	h = F
	goto c
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t == 18 {
		goto k
	}
	if t == 34 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	u = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = u
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	Q = Fn3659(m, l0, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return Q
f:
	m.StepsLeft = b
	return x
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	u = 3
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		x = v
		goto f
	}
	y = v
	goto e
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if P == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn3758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, z, k, l, n, A, o, B, C, D, E, f, c int32
	var g, F, p, G, q, H, I, J, h, K, r, L, s, N, O, P int32
	var Q, t, R, u, v, S, w, T, x, y, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 10 {
		k = e
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
g:
	n = l & 255
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if n == B {
		goto h
	}
	f = d
	c = 1
b:
	g = l0 + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
h:
	if !(4 <= uint32(n)) {
		f = d
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn5164(m, k, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = E
		c = C ^ 1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t == 18 {
		goto j
	}
	if t == 34 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	u = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = u
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	U = Fn3659(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
f:
	m.StepsLeft = b
	return x
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	u = 3
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if S != 1 {
		x = v
		goto f
	}
	y = v
	goto e
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if T == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn3762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, z, A, d, f, g, l, n, B, o, p, C, q, D int32
	var E, F, c, h, i, G, r, H, s, I, J, K, L, t, N, u int32
	var v, O, w, P, x, y, Q, R int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 0 {
		goto g
	}
	if k != 10 {
		d = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = z + 8
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 10 {
		o = l
		p = g
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = B
	p = n + 8
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	q = o & 255
	if C == q {
		goto i
	}
	c = 1
	h = f
c:
	i = l0 + h
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
g:
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	if !(4 <= uint32(q)) {
		c = 0
		h = f
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn5164(m, d, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = D ^ 1
	h = F
	goto c
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t == 18 {
		goto k
	}
	if t == 34 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	u = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = u
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	Q = Fn3659(m, l0, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return Q
f:
	m.StepsLeft = b
	return x
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	u = 3
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		x = v
		goto f
	}
	y = v
	goto e
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if P == 1 {
		y = w
		goto e
	}
	x = w
	goto f
}
func Fn3766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, p, i, j, k, q, r, s, t, u, l, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	Q = Fn3765(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto l
	}
	g = 1
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z + -4 {
	case 0:
		goto o
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(C)
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != B {
		goto d
	}
	goto c
m:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(E)
	o = X
	goto e
n:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto p
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto q
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == I {
		goto r
	}
	g = 0
	goto f
q:
	m.StepsLeft = b - 1
	J = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
r:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto t
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto s
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
t:
	l = r - s
	goto h
b:
	m.StepsLeft = b
	return 0
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, p, i, j, k, q, r, s, t, u, l, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3765(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto m
	}
	g = 1
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = X
	o = base.F64_convert_i32_s(E)
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
n:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(G)
	o = aa
	goto e
o:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = Y
	o = Z
	goto e
m:
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < I {
		goto q
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == K {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, p, i, j, k, q, r, s, t, u, l, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3765(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto m
	}
	g = 1
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = X
	o = base.F64_convert_i32_s(E)
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
n:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(G)
	o = aa
	goto e
o:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = Y
	o = Z
	goto e
m:
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < I {
		goto q
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == K {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, p, i, j, k, q, r, s, t, u, l, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, n, o float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto l
	}
	g = 1
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto o
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	n = V
	o = base.F64_convert_i32_s(D)
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != C {
		goto d
	}
	goto c
m:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(F)
	o = Y
	goto e
n:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	n = W
	o = X
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < H {
		goto p
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto q
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == J {
		goto r
	}
	g = 0
	goto f
q:
	m.StepsLeft = b - 1
	K = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
r:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto t
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto s
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
t:
	l = r - s
	goto h
b:
	m.StepsLeft = b
	return 0
}
func Fn3776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Y
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
n:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ab
	goto e
o:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Z
	o = aa
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Y
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
n:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ab
	goto e
o:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Z
	o = aa
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, p, i, j, k, q, r, s, t, u, l, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	Q = Fn3782(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto l
	}
	g = 1
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z + -4 {
	case 0:
		goto o
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = base.F64_convert_i32_s(C)
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == B {
		goto d
	}
	goto c
m:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(E)
	o = X
	goto e
n:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	n = V
	o = W
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < G {
		goto p
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto q
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == I {
		goto r
	}
	g = 0
	goto f
q:
	m.StepsLeft = b - 1
	J = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
r:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto t
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto s
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
t:
	l = r - s
	goto h
b:
	m.StepsLeft = b
	return 0
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, p, i, j, k, q, r, s, t, u, l, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3782(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto m
	}
	g = 1
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = X
	o = base.F64_convert_i32_s(E)
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
n:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(G)
	o = aa
	goto e
o:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = Y
	o = Z
	goto e
m:
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < I {
		goto q
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == K {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, p, i, j, k, q, r, s, t, u, l, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, n, o float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3782(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != f {
		goto m
	}
	g = 1
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = X
	o = base.F64_convert_i32_s(E)
	goto e
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
n:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i32_s(G)
	o = aa
	goto e
o:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	n = Y
	o = Z
	goto e
m:
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < I {
		goto q
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == K {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	L = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, p, i, j, k, q, r, s, t, u, l, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, n, o float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto l
	}
	g = 1
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A + -4 {
	case 0:
		goto o
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	n = V
	o = base.F64_convert_i32_s(D)
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == C {
		goto d
	}
	goto c
m:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(F)
	o = Y
	goto e
n:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	n = W
	o = X
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < H {
		goto p
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto q
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == J {
		goto r
	}
	g = 0
	goto f
q:
	m.StepsLeft = b - 1
	K = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
r:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto t
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto s
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
t:
	l = r - s
	goto h
b:
	m.StepsLeft = b
	return 0
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Y
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
n:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ab
	goto e
o:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Z
	o = aa
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, p, i, j, k, q, r, s, t, u, l, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, n, o float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto m
	}
	g = 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto p
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Y
	o = base.F64_convert_i32_s(F)
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
n:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = ab
	goto e
o:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Z
	o = aa
	goto e
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto r
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == L {
		goto s
	}
	g = 0
	goto f
r:
	m.StepsLeft = b - 1
	N = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
s:
	p = 16
	i = 0
	if h == i {
		l = i
		goto h
	}
	j = e + p
	k = f + p
	q = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto u
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto t
	}
	l = i
h:
	g = base.B2i32(l == 0)
	goto f
u:
	l = r - s
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, t, u, c, v, d, w, x, j, y, z, A, B, C, p int32
	var D, e, E, F, g, f, k, G, q, H, I, r, J, K, L, h int32
	var N, O, i, l, P, s, Q, R int32
	_ = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if t != 0 {
		c = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = 11252440
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		h = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 10 {
		e = d
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if y == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn3636(m, d, c, 8, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R + 28
b:
	m.StepsLeft = b
	return 0
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N != 10 {
		i = c
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	i = O + 8
g:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if s&65280 == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	goto a
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 10 {
		g = c
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	g = F + 8
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if q&65280 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	r = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
f:
	p = j + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if D == 0 {
		h = p
		goto c
	}
	e = p
	goto d
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, B, C, e, l, n, o, p, D, E, g, q, F, h, G int32
	var H, I, c, r, J, K, s, L, N, d, O, P, Q, t, R, S int32
	var u, v, w, T, i, x, U, f, V, y, z, A, W int32
	var X int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 0 {
		e = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 11252440
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		g = o
		q = p
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	g = 11252440
	q = E
f:
	if q&255 != 6 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	r = F
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J != 10 {
		s = e
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	s = K + 8
i:
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = b - 1
	d = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, r, s, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u&65280 == 0 {
		f = d
		goto d
	}
	if u&255 != 10 {
		i = d
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = v + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if T == 0 {
		f = w
		goto d
	}
	i = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	f = i
d:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+y))) = X
	z = y
	A = V
k:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = A
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W + 56
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		c = h
		r = h
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = I
	A = 0
	goto k
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, o, p, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, e, h, G, f, H, I, J int32
	var K, i, L, N, O int32
	_ = C
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	d = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+v)+8)) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[159])))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, d, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = l5 + F
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
d:
	if d != c+16 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = K + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, f, x, y, j, z, k, A, l, B, e, C, g, D int32
	var E, h, n, F, c, G, o, H, p, I, q, J, r, s, K, L int32
	var i, N, t, O, u, P, Q, R int32
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if z == 12 {
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8409196, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = 11252440
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + E
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return R + 28
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn3949(m, l, f, d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = l
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 26 {
		r = c
		s = p
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if I&2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	s = J
i:
	if s&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, g, w, x, e, y, h, z, A, B, C, D, f, E int32
	var i, F, G, j, l, H, c, I, n, J, o, K, p, L, q, r int32
	var N, O, k, P, s, Q, t, R, S, T int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 12 {
		e = g
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn3948(m, h, e, d+12, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = B
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if l&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Q + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return T + 28
c:
	m.StepsLeft = b - 1
	Fn3949(m, h, e, d+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = h
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != 26 {
		q = c
		r = o
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = L
i:
	if r&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, j, r, s, t, u, k, f, e, v, w, x, y, z, A int32
	var B, C, D, l, E, F, d, g, G, n, H, h, I, J, K, L int32
	var N, i, O, P, Q, R, o, S, T, U, V, W, p int32
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r != 1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch s {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	l = Fn3625(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = F
	g = l
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if G&28 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	if n != 0 {
		h = n
		goto j
	}
	m.StepsLeft = b - 1
	H = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	h = H
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != h {
		goto k
	}
	i = 1
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = W
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = u + j
	f = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if v != 0 {
		d = e
		g = f
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if w&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	A = Fn4906(m, z, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(t&15+-1) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if R&33554431 != 0 {
		goto m
	}
	o = 0
n:
	m.StepsLeft = b - 1
	Fn4003(m, g, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = T + 28
	goto l
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&8 == 0 {
		i = 0
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	N = Fn3122(m, L, h)
	a = m.M
	b = m.StepsLeft
	i = N
	goto h
m:
	o = d
	goto n
}
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, j, r, s, t, u, k, f, e, v, w, x, y, z, A int32
	var B, C, D, l, E, F, d, g, G, n, H, h, I, J, K, L int32
	var N, i, O, P, Q, R, o, S, T, U, V, W, p int32
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r != 1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch s {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	l = Fn3625(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = F
	g = l
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if G&28 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	if n != 0 {
		h = n
		goto j
	}
	m.StepsLeft = b - 1
	H = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	h = H
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != h {
		goto k
	}
	i = 1
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = W
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = u + j
	f = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if v != 0 {
		d = e
		g = f
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if w&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	A = Fn4906(m, z, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(t&15+-1) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if R&33554431 != 0 {
		goto m
	}
	o = 0
n:
	m.StepsLeft = b - 1
	Fn4005(m, g, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = T + 28
	goto l
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&8 == 0 {
		i = 0
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	N = Fn3122(m, L, h)
	a = m.M
	b = m.StepsLeft
	i = N
	goto h
m:
	o = d
	goto n
}
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, p, c, q, d, r, s, t, i, e, u, j, k, v, w int32
	var g, x, l, y, z, A, B, C, D, n, E, F, G, H int32
	var o float64
	_, _ = A, C
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h == 4 {
		goto e
	}
	if h != 10 {
		c = l0
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p != 0 {
		goto g
	}
	c = f + 8
f:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + q
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4787(m, l1, c, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	if l1 == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if F&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn4786(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if E == 4 {
		goto b
	}
	goto c
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if l&65280 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if z&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn5175(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn4785(m, f, l3+v, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = l3 + t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if u&1 != 0 {
		goto k
	}
	j = e + 1
	if e <= j {
		n = j
		goto d
	}
	o = float64(2.147483648e+09)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto c
a:
	m.StepsLeft = b
	return
k:
	k = e + -1
	if k < e {
		n = k
		goto d
	}
	o = float64(-2.147483649e+09)
	goto l
j:
	m.StepsLeft = b - 1
	C = Fn5177(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(h) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if r == 1 {
		o = i
		goto d
	}
	f = i
e:
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
a:
	e = l1 + 28
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		p = g
		goto r
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	p = R
r:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
q:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
	goto d
}
func Fn4009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, i, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(d) {
		goto g
	}
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if q != 0 {
		goto d
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if r == 1 {
		l = i
		goto e
	}
	f = i
f:
	m.StepsLeft = b
	return f
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
e:
	m.StepsLeft = b - 1
	J = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -3 {
	case 0:
		goto a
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
	default:
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
q:
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if I != 1 {
		f = e
		goto f
	}
	l = e
	goto e
c:
	m.StepsLeft = b
	return 0
a:
	e = l1 + 28
	goto q
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto i
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
k:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		n = g
		goto r
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
r:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 3 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if r == 1 {
		o = i
		goto d
	}
	f = i
e:
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
	goto e
g:
	if !(3 < uint32(h)) {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	e = l1 + 28
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		p = g
		goto r
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	p = R
r:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
q:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
	goto d
}
func Fn4012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, i, p, q, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d != 3 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if p == 1 {
		l = i
		goto d
	}
	f = i
e:
	m.StepsLeft = b
	return f
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
d:
	m.StepsLeft = b - 1
	J = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
	goto e
g:
	if 3 < uint32(d) {
		goto h
	}
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	if r != 0 {
		goto f
	}
i:
	m.StepsLeft = b
	return l1 + 28
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -3 {
	case 0:
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
	}
b:
	e = l1 + 28
r:
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	if H != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
	goto d
c:
	m.StepsLeft = b
	return 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
	goto r
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto j
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
l:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		n = g
		goto s
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, p, i, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(h) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if q == 1 {
		l = i
		goto d
	}
	e = i
e:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	e = L
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = G
o:
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	if I == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 3
	d = l1 + 28
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		n = f
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	n = O
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
p:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K != 1 {
		e = d
		goto e
	}
	l = d
	goto d
}
func Fn4016(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, i, p, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 3 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if p == 1 {
		l = i
		goto d
	}
	e = i
e:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	e = L
	goto e
f:
	if !(3 < uint32(h)) {
		q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	d = l1 + 28
o:
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	if I == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = H
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		n = f
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	n = O
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
p:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K != 1 {
		e = d
		goto e
	}
	l = d
	goto d
}
func Fn4076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, w, x, k, y, d, l, n, z, A int32
	var e, B, C, o, D, i, E, p, F, q, G, H, f, I, J, r int32
	var K, L, s, N int32
	var O, P, Q int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(w)>>(uint(x<<1+6)%32))&3 == 0 {
		goto c
	}
	if h&255 != 12 {
		d = g
		l = h
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = y
d:
	if l&255 != 10 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&255 != 10 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		O = *(*int64)(unsafe.Add(a, uint32(d)))
		C = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		o = e
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	Q = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	goto a
}
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, e, x, n, h, o, y, p, z, A, B, c, q, d, C int32
	var D, E, f, i, F, G, r, s, H, j, t, I, g, J, u, K int32
	var L, v, k int32
	var N, O int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = x + -1
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(n) < uint32(o) {
		p = n
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if y&64 == 0 {
		goto a
	}
	p = o
d:
	z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+p<<4)+11)))
	if A&6 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto e
	}
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
f:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	v = d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = l1
b:
	m.StepsLeft = b
	return k + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	v = L
	goto h
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = G
		goto b
	}
g:
	m.StepsLeft = b
	return 0
i:
	if i&65280 == 0 {
		g = f
		goto c
	}
	if i&255 != 10 {
		j = f
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if H == 0 {
		g = s
		goto c
	}
	j = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	g = j
c:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	k = l1
	goto b
}
func Fn4407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, w, x, h, y, z, A, B, C, i, j, D int32
	var E, f, F, k, G, H, I, J, K, L, l, N, O, P, n, o int32
	var Q, p, q, r, R, S, T, U, s, e, V, W, X, g int32
	t = m.G0
	c = t - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u != 6 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	g = l1 + 28
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z < 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504084, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if D != j {
		E = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = E
		goto c
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = X + 28
	goto c
d:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P != 0 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 10 {
		p = d
		q = n
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = Q
j:
	r = q & 255
	switch r {
	case 0:
		s = 8464064
		goto f
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	U = Fn3416(m, r)
	a = m.M
	b = m.StepsLeft
	e = U
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5353(m, 8458756, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto e
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if k&65280 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
n:
	m.StepsLeft = b - 1
	H = Fn3452(m, c+8, c+28, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
f:
	e = s
	goto b
l:
	s = 8477836
	goto f
k:
	e = 8481809
	goto b
m:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = T + 16
	goto b
}
func Fn4460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, f, k, l, t, u, e, n, o, v, p, g, w, x int32
	var y, z, h, A, B, d, i, C, D, j, E, F, G, H, I, J int32
	var K, L, q, N, O int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		e = l
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 11252440
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n + -8 {
	case 0:
		p = f
		goto e
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3875(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
a:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	j = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F != 15 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 1
d:
	if d == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	q = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = x
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if v != 8 {
		goto c
	}
	p = o + 8
	goto e
i:
	m.StepsLeft = b - 1
	Fn4452(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, j, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, n, o, I, J, i, K, L, N, c, O, f int32
	var P, p, q, j, k, r, s, Q, R, t, g, u, h, v, S, d int32
	var T, l, U, w, V, x, W, X, Y, Z, y, aa, z, A, ab, B int32
	var ac, C, D, ad, ae int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch F + -8 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
j:
	d = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if U == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	if Y == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	e = S + 8
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if n != 0 {
		c = n
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	i = Fn4822(m, I, J, 128)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if i == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = i
	c = i
l:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if f != c {
		goto m
	}
	d = 1
	goto c
b:
	m.StepsLeft = b
	return 0
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if p != 0 {
		goto o
	}
	v = 0
p:
	d = v
	goto c
a:
	v = h
	goto p
n:
	t = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto a
	}
	if g != 0 {
		t = g
		goto q
	}
	h = u
	goto a
o:
	q = p + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + -1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+j)))
	if R != c {
		q = k
		j = j + 4
		goto r
	}
	h = s
	goto a
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y == 18 {
		goto s
	}
	if y == 34 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto u
	}
	z = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = z
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	ad = Fn3659(m, l0, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b
	return ad
f:
	m.StepsLeft = b
	return C
t:
	if d != 0 {
		goto w
	}
	m.StepsLeft = b
	return l1 + 56
s:
	if d == 0 {
		goto x
	}
	m.StepsLeft = b
	return l1 + 56
u:
	z = 3
	goto v
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if ab != 1 {
		C = A
		goto f
	}
	D = A
	goto e
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if ac == 1 {
		D = B
		goto e
	}
	C = B
	goto f
}
func Fn4466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, c, H, I, i, J, n, K, o, L, N, O, P int32
	var f, Q, p, q, j, k, r, s, R, S, t, g, u, h, v, T int32
	var d, U, l, V, w, W, x, X, Y, Z, aa, y, ab, z, A, ac int32
	var B, ad, C, D, ae, af int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch F + -8 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	d = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	if Z == 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aa
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y == 18 {
		goto m
	}
	if y == 34 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto o
	}
	z = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = z
	m.StepsLeft = b
	return l1 + 28
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	e = T + 8
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn4831(m, 0, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto l
q:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if f != c {
		goto r
	}
	d = 1
	goto c
a:
	m.StepsLeft = b
	return 0
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 == 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if p != 0 {
		goto t
	}
	v = 0
u:
	d = v
	goto c
b:
	v = h
	goto u
s:
	t = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto v
	}
	h = u
	goto b
t:
	q = p + 1
	j = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + -1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+284))
	S = *(*int32)(unsafe.Add(a, uint32(R+j)))
	if S != c {
		q = k
		j = j + 4
		goto w
	}
	h = s
	goto b
f:
	m.StepsLeft = b - 1
	ae = Fn3659(m, l0, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return ae
g:
	m.StepsLeft = b
	return C
n:
	if d != 0 {
		goto x
	}
	m.StepsLeft = b
	return l1 + 56
m:
	if d == 0 {
		goto y
	}
	m.StepsLeft = b
	return l1 + 56
o:
	z = 3
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if ac != 1 {
		C = A
		goto g
	}
	D = A
	goto f
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if ad == 1 {
		D = B
		goto f
	}
	C = B
	goto g
}
func Fn4483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, e, w, h, x, i, j, y, k, l, z, A, B, C, D int32
	var E, F, G, f, c, g, H, n, I, o, J, K, L, N, p, O int32
	var q, r, P, s, Q, t, u, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch w + -8 {
	case 0:
		i = e
		goto b
	default:
	case 2:
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = d
	c = G & 1
c:
	g = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = d
	c = F & 1
	goto c
b:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = k & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, y, l, z+k&-2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = E
	c = C ^ l
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if x != 8 {
		goto i
	}
	i = h + 8
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto j
	}
	if p == 34 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	q = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = q
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	R = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
f:
	m.StepsLeft = b
	return t
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	q = 3
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if P != 1 {
		t = r
		goto f
	}
	u = r
	goto e
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if Q == 1 {
		u = s
		goto e
	}
	t = s
	goto f
}
func Fn4487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, f, x, c, h, i, y, j, z, A, B, C, D int32
	var E, k, F, d, G, g, H, l, I, n, J, K, L, N, o, O int32
	var p, q, P, r, Q, s, t, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 6 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = w
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, h, j, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = base.B2i32(j == B)
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
f:
	m.StepsLeft = b - 1
	f = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto h
	}
	c = f
	h = f
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o == 18 {
		goto j
	}
	if o == 34 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
	p = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	R = Fn3659(m, l0, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
e:
	m.StepsLeft = b
	return s
k:
	if d == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if d != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	p = 2
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if P != 1 {
		s = q
		goto e
	}
	t = q
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if Q == 1 {
		t = r
		goto d
	}
	s = r
	goto e
}
func Fn4497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, q, r, j, k, f, s, t, u, v, w, x, y, z, A int32
	var B, C, D, d, E, F, G, g, H, I, h, l, J, n, K, L int32
	var N, o int32
	var i, O, p float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q + -3 {
	case 0:
		goto b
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
		goto l
	default:
	}
m:
	d = 0
a:
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if E == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
b:
	d = 1
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(D != 0)
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d = base.B2i32(B != 0)
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = y
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d = base.B2i32(u != 0)
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	f = 0
	if k == f {
		d = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if s == 48 {
		d = f
		goto a
	}
	goto b
g:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(i, i) != 0 {
		p = i
		goto o
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	p = O
o:
	if base.F64_ne(p, float64(0)) != 0 {
		goto b
	}
	goto m
c:
	m.StepsLeft = b
	return 0
n:
	if d == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + I
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if l&65280 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
q:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K != 1 {
		o = n
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn3659(m, l0, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.StepsLeft = b
	return L
d:
	m.StepsLeft = b
	return o
p:
	o = l1 + 28
	goto d
}
func Fn4509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, f, q, r, A, B, C, D, g, h, E, s, t int32
	var F, G, H, I, i, j, J, u, K, L, v, N, k, O, l, P int32
	var d, n, Q, o, w, x, p int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if e == 2 {
		goto f
	}
	q = 8514605
g:
	if e == 1 {
		goto h
	}
	r = q
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8484639, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	switch e + -1 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + D
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if E&64 == 0 {
		d = h
		n = g
		goto a
	}
	o = g
d:
	w = 6
	x = o
l:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	p = l1 + 28
	goto c
f:
	q = 8403775
	goto g
h:
	r = 8475868
	goto i
b:
	m.StepsLeft = b
	return 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	w = 262
	x = n
	goto l
k:
	u = l0 + 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 8 {
		v = u
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	v = L + 16
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + N
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		o = k
		goto d
	}
	d = l
	n = k
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 0
	m.StepsLeft = b - 1
	Fn5351(m, t, 8403653, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = H
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J&64 != 0 {
		o = i
		goto d
	}
	d = j
	n = i
	goto a
}
func Fn4514(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, v, w, x, y, d, j, z, k, e, l, A int32
	var n, f, B, g, h, C, i, D, E, o, p, F, G, H, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	s = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = c
	return s
e:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 == 0 {
		o = i
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	o = E
g:
	if o&255 != 4 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p <= F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto c
	}
	f = l
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto i
}
func Fn4566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, f, k, l, C, D, E, F, n, o, p, q, G, r, c, d int32
	var s, H, I, J, t, K, g, L, N, O, P, Q, h, R, S, i int32
	var T, U, u, v, w, V, j, x, W, e, X, y, z, A, Y int32
	var Z int64
	B = m.G0
	f = B - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = k & -4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
a:
	p = f + 12
	m.StepsLeft = b - 1
	q = Fn3625(m, p, l, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	r = p
	c = q
j:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = k & 3
	if s == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if H&33554431 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3626(m, 0, c, d, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&28 == 0 {
		i = c
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	if t != 0 {
		g = t
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	g = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L != g {
		goto l
	}
	h = 1
f:
	if h != 0 {
		i = c
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R == 8 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
i:
	i = 11252440
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T))) = i
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = U
	A = 12
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return Y + 28
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		e = c
		goto g
	}
	if u&255 != 10 {
		j = c
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if V == 0 {
		e = w
		goto g
	}
	j = w
o:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	e = j
g:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+y))) = Z
	z = y
	A = X
	goto n
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = F + l
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	r = n + 8
	c = o
	goto j
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(E&15+-1) {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if N&8 == 0 {
		h = 0
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	Q = Fn3122(m, P, g)
	a = m.M
	b = m.StepsLeft
	h = Q
	goto f
}
func Fn4570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, C, k, D, E, F, G, l, n, o, p, H, q, c, d int32
	var I, r, J, h, K, L, N, O, P, i, s, t, Q, u, v, w int32
	var R, j, x, S, e, T, y, f, U, V, z, A, W int32
	var X int64
	B = m.G0
	g = B - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = C & -4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if D != 1 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch E {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
a:
	o = g + 12
	m.StepsLeft = b - 1
	p = Fn3625(m, o, k, 5, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if p != 0 {
		q = o
		c = p
		goto e
	}
	f = 11252440
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = f
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = V
	A = 12
j:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = A
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return W + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if I&28 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[160]))
	if r != 0 {
		h = r
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	h = J
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K != h {
		goto l
	}
	i = 1
g:
	if i != 0 {
		goto f
	}
	s = 11252440
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 0 {
		f = s
		goto b
	}
	if t == 8 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	f = s
	goto b
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = G + k
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if n == 0 {
		goto a
	}
	q = l + 8
	c = n
	goto e
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(F&15+-1) {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return 0
f:
	f = c
	goto b
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if L&8 == 0 {
		i = 0
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	P = Fn3122(m, O, h)
	a = m.M
	b = m.StepsLeft
	i = P
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		e = c
		goto h
	}
	if u&255 != 10 {
		j = c
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if R == 0 {
		e = w
		goto h
	}
	j = w
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	e = j
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+y))) = X
	z = y
	A = T
	goto j
}
func Fn4584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, k, w, d, l, n, x, y, e, z int32
	var A, o, B, i, C, p, D, q, E, F, f, G, H, r, I, J int32
	var s, K int32
	var L, N, O int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if -1 < v {
		goto c
	}
	if h&255 != 12 {
		d = g
		l = h
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = w
d:
	if l&255 != 10 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&255 != 10 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		L = *(*int64)(unsafe.Add(a, uint32(d)))
		A = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		o = e
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	O = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto a
}
func Fn4594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, e, S, T, U, f, V, t, W, X, Y, Z, u, aa, v int32
	var w, j, k, x, ab, ac, y, ad, z, ae, d, A, af, ag, l, n int32
	var ah, B, o, C, g, h, ai, D, aj, ak, E, p, F, q, r, al int32
	var G, am, s, an, ao, ap, aq, ar, H, as, at, I, J, au, K, L int32
	var N, av, aw, ax, ay, O, i, P, az, aA, Q, aB, aC int32
	_ = af
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch S + -7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		K = e
		L = I
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = au
l:
	N = L & 255
	switch N {
	case 0:
		O = 8464064
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn3416(m, N)
	a = m.M
	b = m.StepsLeft
	i = ay
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if at != 0 {
		goto p
	}
	P = 8402768
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn5353(m, 8457059, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + aA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aC + 28
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, c+28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	if Y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	goto b
f:
	Z = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[161]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if v != 0 {
		goto r
	}
	y = 0
s:
	if y == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = ad + 40
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(ae)+300))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != 0 {
		l = A
		goto t
	}
	m.StepsLeft = b - 1
	af = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = ag
t:
	n = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(n+(ah|l)<<2)))
	if B == -1 {
		goto g
	}
	o = n + B
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C == d {
		q = o
		goto h
	}
	g = o
	h = C
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ai != l {
		goto d
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != aj {
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn7207(m, h+16, d+16, D)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		q = g
		goto h
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto g
	}
	p = n + E
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F != d {
		g = p
		h = F
		goto u
	}
	q = p
h:
	r = q
v:
	if r == 0 {
		G = Z
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	G = al
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4818(m, G, f, am, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao != 4 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ap
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	w = v + 1
	j = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w + -1
	x = 0
	if k == x {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+j)))
	if ac != aa {
		w = k
		j = j + 4
		goto z
	}
A:
	y = base.B2i32(k != x)
	goto s
g:
	r = 0
	goto v
x:
	m.StepsLeft = b - 1
	aq = Fn5109(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = aq
	goto y
e:
	i = O
	goto c
n:
	O = 8477836
	goto e
m:
	i = 8481809
	goto c
o:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	i = ax + 16
	goto c
p:
	P = 8475133
	goto q
}
func Fn4612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, g, x, c, y, h, i, z, j, A, k, B, C, D, d, E int32
	var e, F, l, G, n, H, I, J, f, K, o, L, p, N, O, P int32
	var Q, q, R, r, s, S, t, T, u, v, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -7 {
	case 0:
		k = c
		goto b
	default:
		j = c
	case 3:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn4608(m, j, g, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if P == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
b:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	C = Fn4607(m, B, g, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto i
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if z == 7 {
		k = i
		goto b
	}
	j = i
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 18 {
		goto k
	}
	if q == 34 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	r = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = r
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	U = Fn3659(m, l0, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
f:
	m.StepsLeft = b
	return u
l:
	if d != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if d == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	r = 3
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if S != 1 {
		u = s
		goto f
	}
	v = s
	goto e
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if T == 1 {
		v = t
		goto e
	}
	u = t
	goto f
}
func Fn4648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, i, j, s, k, t, u, v, w, x, y, z, n, A, o int32
	var B, C, D, e, E, F, f, G, H, g, p, q, I, J, h, d int32
	var K, L, N, O, P, l int32
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&65280 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
f:
	if k&255 != 11 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = Fn4814(m, c, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = D
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2147483392
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	f = Fn242(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = H + 56
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto i
	}
	h = l0 + g
b:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
j:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	m.StepsLeft = b - 1
	N = Fn216(m, d, 8504483, 10)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | 4
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P + 56
	goto e
i:
	if p == 1 {
		h = g
		goto b
	}
	q = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if I != 0 {
		h = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 11252440
	goto b
}
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, c, p, q, i, g, r, s, j, t, u, v, w, x, y int32
	var z, k, A, B, C, D, E, F, G, e int32
	var f, l, h, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch p {
	case 0:
		goto g
	case 1, 2, 3:
		goto c
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	default:
	case 10:
		goto k
	}
	m.StepsLeft = a - 1
	Fn3618(m, c, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
k:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	c = F + 8
	goto f
c:
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8505325, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn5109(m, c, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
g:
	m.StepsLeft = a - 1
	Fn3619(m, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	k = 0
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8505325, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		e = k
		goto b
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto l
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) == 0 {
		goto m
	}
l:
	l = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), l)), f)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	n = h
o:
	e = base.I32_trunc_sat_f64_u(n)
	goto b
j:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+11)) = uint8(i)
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	if 57 < r {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
	m.StepsLeft = a - 1
	t = Fn5102(m, g+16, s, d+12, j, 1, j, d+11)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 4 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	if v != 1 {
		goto e
	}
	if l1 == 5 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 16
	m.StepsLeft = a - 1
	Fn5342(m, 2, 8565367, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = y
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	e = q
	goto b
d:
	m.StepsLeft = a - 1
	Fn3618(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
m:
	e = base.I32_trunc_sat_f64_s(f)
	goto b
n:
	n = base.F64_add(base.F64_ceil(h), l)
	goto o
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, q, r, i, s, t, d, u, v, w, x, g, y, j, h int32
	var z, k, A, B, C, D, l, e int32
	var n, o, E, F, p float64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if c != 5 {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(n, n) == 0 {
		m.StepsLeft = b
		return 0
	}
g:
	f = 0
	switch l1 + -4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	if l1 != 18 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn5140(m, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto l
	}
	i = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
c:
	e = 1
b:
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto c
e:
	m.StepsLeft = b - 1
	C = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
n:
	m.StepsLeft = b - 1
	Fn5119(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	switch c + -5 {
	case 0, 2:
		e = f
		goto b
	case 1:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	w = Fn5123(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y&64 != 0 {
		goto p
	}
	j = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto c
i:
	if c != 5 {
		goto r
	}
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = E
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	goto c
h:
	if c != 5 {
		goto t
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		e = f
		goto b
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		e = f
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
l:
	i = 3
	goto m
t:
	if c != 4 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = s
	goto d
r:
	m.StepsLeft = b - 1
	F = Fn5122(m, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	p = F
	goto s
o:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		g = d
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	g = d
	goto f
p:
	j = 6
	goto q
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, k, l, an, K, L, ao, ap, aq, ar, N, as, at int32
	var y, z, au, O, A, P, t, u, av, Q, aw, ax, R, B, S, C int32
	var D, ay, T, az, h, aA, aB, aC, g, e, U, aD, n, V, W, o int32
	var aE, p, X, Y, q, aF, r, Z, aa, s, aG, ab, f, c, d, aH int32
	var v, E, aI, ac, ad, ae, F, G, w, i, j, x, af, aJ, ag, H int32
	var aK, ah, I, J, aL, aM, aN, aO, aP, aQ, aR, aS, ai int32
	_ = as
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak != 92 {
		goto n
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = am + -1
	m.StepsLeft = b - 1
	l = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	L = l + 16
	if k == K {
		goto o
	}
	base.MemoryCopy(m, L, l0+17, k)
o:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(L+k))) = uint8(ao)
	m.StepsLeft = b
	return l
n:
	switch l1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if l4 == 0 {
		goto f
	}
	if l3 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N != 0 {
		y = N
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn5285(m, l0)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = at
s:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z+(au|y)<<2)))
	if O == -1 {
		goto h
	}
	A = z + O
	P = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if P == l0 {
		C = A
		goto i
	}
	t = A
	u = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if av != y {
		goto g
	}
	if u == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q != aw {
		goto g
	}
	m.StepsLeft = b - 1
	ax = Fn7207(m, u+16, l0+16, Q)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		C = t
		goto i
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if R == -1 {
		goto h
	}
	B = z + R
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if S != l0 {
		t = B
		u = S
		goto t
	}
	C = B
i:
	D = C
u:
	if D == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	h = ay
v:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aB&64 != 0 {
		ai = h
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return l0
j:
	m.StepsLeft = b
	return ai
d:
	m.StepsLeft = b - 1
	aR = Fn4951(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ai = aR
	goto j
q:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	goto d
p:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aq&64 != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar + 1
	goto k
f:
	g = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	if g&3 == U {
		goto l
	}
	if e == 0 {
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aD != 92 {
		goto w
	}
	i = g
	j = e
c:
	x = i
	af = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ != 92 {
		goto y
	}
	H = x
z:
	if H == 0 {
		goto d
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
	ah = *(*int32)(unsafe.Add(a, _consts[162]))
	if ah == 0 {
		goto d
	}
	I = H - g
	m.StepsLeft = b - 1
	J = Fn5195(m, ah, g, I)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aO = Fn4998(m, J+16, aM, g+I+1, aN+(I^-1))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	m.StepsLeft = b
	return aO
r:
	m.StepsLeft = b - 1
	T = Fn5197(m, l4, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if T == 0 {
		goto f
	}
	h = T
	goto v
h:
	D = 0
	goto u
e:
	H = 0
	goto z
a:
	if f == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == 92 {
		G = c
		w = d
		goto m
	}
	if uint32(d) < 4 {
		G = c
		w = d
		goto m
	}
	v = c
	E = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = aI ^ 1549556828
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		i = v
		j = E
		goto c
	}
	ae = v + 4
	F = E + -4
	if 3 < uint32(F) {
		v = ae
		E = F
		goto A
	}
	G = ae
	w = F
m:
	if w == 0 {
		goto e
	}
	i = G
	j = w
	goto c
l:
	f = base.B2i32(e != U)
	c = g
	d = e
	goto a
w:
	n = e + -1
	V = 0
	W = base.B2i32(n != V)
	o = l0 + 17
	if o&3 == V {
		f = W
		c = o
		d = n
		goto a
	}
	if n == 0 {
		f = W
		c = o
		d = n
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 92 {
		i = o
		j = n
		goto c
	}
	p = e + -2
	X = 0
	Y = base.B2i32(p != X)
	q = l0 + 18
	if q&3 == X {
		f = Y
		c = q
		d = p
		goto a
	}
	if p == 0 {
		f = Y
		c = q
		d = p
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aF == 92 {
		i = q
		j = p
		goto c
	}
	r = e + -3
	Z = 0
	aa = base.B2i32(r != Z)
	s = l0 + 19
	if s&3 == Z {
		f = aa
		c = s
		d = r
		goto a
	}
	if r == 0 {
		f = aa
		c = s
		d = r
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG == 92 {
		i = s
		j = r
		goto c
	}
	ab = e + -4
	f = base.B2i32(ab != 0)
	c = l0 + 20
	d = ab
	goto a
y:
	ag = af + -1
	if ag != 0 {
		x = x + 1
		af = ag
		goto x
	}
	goto e
	goto e
}
func Fn5026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, v, w, x, y, i, z, j, A, B, C int32
	var D, E, d, F, G, e, H, I, J, k, K, l, L, n, o, f int32
	var N, O, g, h, P, Q, p, R int32
	var S, T, U, V, W, X, Y, Z, aa int64
	_, _, _ = u, w, F
	q = m.G0
	c = q - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	if r != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	m.StepsLeft = b - 1
	Fn4960(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
d:
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if A&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
l:
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	F = Fn5242(m, j, l1, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	e = *(*int32)(unsafe.Add(a, _consts[164]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) <= uint32(l1) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = J + l1<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 0 {
		g = k
		goto f
	}
e:
	g = 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P != 1 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Q == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	goto b
a:
	m.StepsLeft = b
	return
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	goto c
i:
	m.StepsLeft = b - 1
	w = Fn4976(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	u = Fn4918(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	D = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = l + (L|l1)<<2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto e
	}
	f = l + o
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if N != l1 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if O == 0 {
		g = f
		goto f
	}
o:
	n = f + 12
	goto n
}
func Fn5093(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, h, x, e, f, y, i, j, k, c, z, A, B, C int32
	var D, E, F, G, l, H, n, I, o, p, g, J, K, L, N, O int32
	var q, P, r, Q, s, t, u, R int32
	_ = v
	d = *(*int32)(unsafe.Add(a, _consts[165]))
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(w)
	h = *(*int32)(unsafe.Add(a, _consts[167]))
	x = *(*int32)(unsafe.Add(a, _consts[168]))
	e = h
	f = h << 2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == e {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[169]))
	i = y + f
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = 3
	if j&k != k {
		goto b
	}
	c = j & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if z&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + -1
	G = *(*int32)(unsafe.Add(a, _consts[165]))
	if G == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 26 {
		o = l
		p = c
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if H&2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = I
	p = n
h:
	if o&-1008 == 0 {
		u = p
		goto d
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn5072(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
i:
	L = *(*int32)(unsafe.Add(a, _consts[165]))
	if L != d {
		goto j
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + -1
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == 26 {
		goto k
	}
	s = q
	t = d
l:
	if s&-1008 != 0 {
		goto a
	}
	u = t
	goto d
g:
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(g)
	m.StepsLeft = b - 1
	Fn3278(m, d, g, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if K&4 == 0 {
		goto e
	}
	goto i
b:
	e = e + 1
	f = f + 4
	goto f
c:
	m.StepsLeft = b
	return
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if P&2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = Q
	t = r
	goto l
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, c, o, p, d, g, q, r, s, t, u, h, v int32
	var w, x, y, z, i, A, B, C, D, E, F, G, H, I, J, K int32
	var j, L, N, O, f int32
	var P, Q int64
	_ = N
	k = m.G0
	e = k - 32
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		c = l1
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = n + 8
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if o != 10 {
		d = l2
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = p + 8
g:
	g = 0
	m.StepsLeft = b - 1
	q = Fn5134(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 8 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	h = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&254 != 4 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&254 != 4 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
k:
	if l0 != c {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	N = Fn5134(m, l0, e+16, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 0
	goto b
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 8 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	i = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn5128(m, 8558152, c, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	if l0 == c {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = j
	goto b
h:
	m.StepsLeft = b - 1
	E = Fn5127(m, c, e+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto d
	}
	goto i
j:
	m.StepsLeft = b - 1
	I = Fn5127(m, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto k
	}
	goto d
	goto d
}
func Fn5225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, o, K, f, L, p, q, g, r, s, h, d, N, i int32
	var O, j, k, l, t, u, v, w, x, n, y, z, A, P, Q, R int32
	var S, T, U, V, B, C, W, D, E, c, F, X, G, Y, Z, e int32
	var aa int64
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		J = Fn5286(m, l1+16, I)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&12 == 0 {
		goto g
	}
	if o&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if T&64 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V & -17
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + C
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = B * 24
	c = D + E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = D + (F|X)<<2
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	e = c
b:
	m.StepsLeft = b
	return e
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q) < uint32(R) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
h:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f+(L|p)<<2)))
	if q == -1 {
		goto c
	}
	g = 0
	r = f + q
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if s == l1 {
		e = g
		goto b
	}
	h = r
	d = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != p {
		goto d
	}
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != O {
		goto d
	}
	j = 0
	if i == j {
		n = j
		goto f
	}
	k = d + 16
	l = l1 + 16
	t = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u != v {
		goto l
	}
	w = 1
	x = t + -1
	if x != 0 {
		k = k + w
		l = l + w
		t = x
		goto k
	}
	n = j
f:
	if n == 0 {
		e = g
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y == -1 {
		goto c
	}
	z = f + y
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if A != l1 {
		h = z
		d = A
		goto j
	}
	e = g
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	n = u - v
	goto f
}
func Fn5230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, q, J, g, K, r, s, h, t, d, e, L, i, N int32
	var j, k, l, u, v, w, x, y, n, z, o, A, O, P, Q, R int32
	var S, T, U, B, p, V, C, D, c, E, W, F, X, f int32
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		I = Fn5286(m, l1+16, H)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&12 == 0 {
		goto g
	}
	if q&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if S&64 != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U & -17
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + p
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	c = C + D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = C + (E|W)<<2
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	f = c
b:
	m.StepsLeft = b
	return f
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P) < uint32(Q) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
h:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g+(K|r)<<2)))
	if s == -1 {
		goto c
	}
	h = g + s
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == l1 {
		f = h
		goto b
	}
	d = h
	e = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L != r {
		goto d
	}
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != N {
		goto d
	}
	j = 0
	if i == j {
		n = j
		goto f
	}
	k = e + 16
	l = l1 + 16
	u = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != w {
		goto l
	}
	x = 1
	y = u + -1
	if y != 0 {
		k = k + x
		l = l + x
		u = y
		goto k
	}
	n = j
f:
	if n == 0 {
		f = d
		goto b
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto c
	}
	o = g + z
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != l1 {
		d = o
		e = A
		goto j
	}
	f = o
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	n = v - w
	goto f
}
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, f, I, t, g, h, J, u, K, c, v, k, l, L, w, N int32
	var n, x, O, y, z, o, P, A, i, j, Q, B, R, d, C, p int32
	var q, S, D, T, r, E, U, F, G, s, V, e int32
	H = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if H != 0 {
		goto e
	}
	e = 0
a:
	m.StepsLeft = a
	return e
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if I&4 == 0 {
		goto f
	}
	t = 0
	g = 8
	h = t
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		e = t
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = J + g
	K = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if K == 0 {
		goto h
	}
	c = u + -8
	v = f
	k = g
	l = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) <= uint32(l) {
		e = c
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = L + k
	N = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if N == 0 {
		o = c
		goto b
	}
	n = w + -8
	m.StepsLeft = a - 1
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, n)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if l2 == 0 {
		goto j
	}
	if x < 0 {
		goto k
	}
	y = c
l:
	o = y
b:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = o
	v = P
	k = k + 16
	l = l + 1
	goto i
f:
	A = 0
	i = 8
	j = A
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == j {
		e = A
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = Q + i
	R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if R == 0 {
		goto n
	}
	d = B + -8
	C = f
	p = i
	q = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) <= uint32(q) {
		e = d
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	D = S + p
	T = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if T == 0 {
		s = d
		goto d
	}
	r = D + -8
	m.StepsLeft = a - 1
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, r)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if l2 == 0 {
		goto p
	}
	if E < 0 {
		goto q
	}
	F = d
r:
	s = F
d:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = s
	C = V
	p = p + 24
	q = q + 1
	goto o
h:
	g = g + 16
	h = h + 1
	goto g
c:
	m.StepsLeft = a
	return 0
j:
	if 0 < x {
		goto s
	}
	z = c
t:
	o = z
	goto b
k:
	y = n
	goto l
s:
	z = n
	goto t
n:
	i = i + 24
	j = j + 1
	goto m
p:
	if 0 < E {
		goto u
	}
	G = d
v:
	s = G
	goto d
q:
	F = r
	goto r
u:
	G = r
	goto v
}
func Fn5283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, p, h, i, j, C, D, q, E, F, G, r, H, I, J int32
	var s, c, k, t, e, K, L, N, f, u, v, w, O, d, P, Q int32
	var R, l, x, n, S, y, T, g, z, U, o, V, W int32
	_ = V
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = B * 24
	i = p
	j = p + 20
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D == 0 {
		goto b
	}
h:
	q = 24
	h = h + -24
	i = i + q
	j = j + q
	goto f
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	r = Fn5201(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 0
	c = J
	k = I
	t = s
	e = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto j
	}
	m.StepsLeft = b
	return r
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
k:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K&4 == 0 {
		goto l
	}
	f = t
	u = e + 1
	v = c + 16
	w = e
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 0 {
		goto n
	}
	if f != 0 {
		l = f
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5115(m, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		l = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + -1
	l = d
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		o = c
		goto d
	}
	if x&255 != 10 {
		g = c
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 1 {
		g = c
		goto e
	}
	y = n + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if T == 0 {
		o = y
		goto d
	}
	g = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	o = g
d:
	m.StepsLeft = b - 1
	V = Fn5226(m, r, l, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	c = v
	k = k + -1
	t = f
	e = u
	goto i
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = L
	u = e
	v = c + 24
	w = N
	goto m
}
func Fn5384(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, n, d, o, e, h, p, i, A, q, r, j, s, t, u int32
	var f, k, B, C, v, w, D, E, F, G, H, I, l, x, g, J int32
	var K, L, y, N, O int32
	c = *(*int32)(unsafe.Add(a, _consts[170]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	n = z << 1
	if uint32(n^-1) < uint32(l0) {
		goto e
	}
	d = n + l0
	o = 8
	if uint32(o) < uint32(d) {
		goto f
	}
	e = o
g:
	if 3072 < uint32(d) {
		goto h
	}
	h = e + -1
	if 64 < uint32(d) {
		goto i
	}
	i = int32(uint32(h) >> 3)
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = i << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	j = A + r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) < uint32(s) {
		goto k
	}
	t = j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = c + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f+r+-4)))
	v = B ^ C
	w = 16711935
	if k != base.I32_rotr(v&w, int32(8))|base.I32_rotr(v, int32(24))&w {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	g = f
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if J != 1 {
		goto c
	}
	if d == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+221)))
	base.MemoryFill(m, g, K, d)
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	y = g + L
p:
	m.StepsLeft = b
	return y
o:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn5368(m, 8454345)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = d
	goto g
d:
	x = 0
	if l == x {
		y = x
		goto p
	}
	g = l
	goto b
m:
	m.StepsLeft = b - 1
	H = Fn5377(m, c, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
	goto d
h:
	if 2093056 < uint32(d) {
		goto q
	}
	m.StepsLeft = b - 1
	D = Fn5378(m, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
	goto d
i:
	p = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-p)%32)) - p<<2 + 104
	goto j
k:
	t = s
	goto l
q:
	m.StepsLeft = b - 1
	F = Fn5379(m, c, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		g = F
		goto b
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L, q, N, r, O, s, c, e, t, f, P, g, Q, u, R int32
	var v, w, x, y, S, h, z, i, T, j, U, A, V, B, C, D int32
	var W, X, Y, E, d, k, F, l, Z, n, aa, G, ab, H, I, J int32
	var K, ac, o int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if 6 < uint32(p) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5453(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	o = 0
b:
	m.StepsLeft = b
	return o
c:
	q = -1
	if p != 8 {
		o = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(N)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	if O&16 == 0 {
		o = q
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		g = c
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = t + c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(P) {
		v = f
		w = e
		x = t
		goto f
	}
	g = f
e:
	m.StepsLeft = b - 1
	Fn5447(m, l0, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = g
	w = u
	x = R
f:
	if c == 0 {
		goto g
	}
	y = 16
	base.MemoryCopy(m, w+x+y, s+y, c)
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto h
	}
	j = 2
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = j
	D = V
j:
	W = 14906
	*(*uint16)(unsafe.Add(a, uint32(B+D)+16)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	d = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		n = d
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = F + d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(Z) {
		H = l
		I = k
		J = F
		goto l
	}
	n = l
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = n
	I = G
	J = ab
l:
	if d == 0 {
		goto m
	}
	K = 16
	base.MemoryCopy(m, I+J+K, E+K, d)
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = z + 2
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(T) {
		B = h
		C = i
		D = z
		goto j
	}
	j = i
	goto i
}
func Fn5482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	b := m.M
	var g, a, c, r, s, t, u, v, h, i, j, w, x, k, y, l int32
	var z, n, A, o, B, p, d, C, e, q, D int32
	g = 0
	a = l0
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c == 112 {
		goto e
	}
	if c == 119 {
		goto f
	}
	if c == 0 {
		k = g
		goto c
	}
	if 1 < uint32((c+-125)&255) {
		goto g
	}
	if l2 < g {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[172]))))
	a = a + r
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[172]))))
	e = d + C
	if l1 == 0 {
		a = e
		goto a
	}
	if 55 < uint32((c+-29)&255) {
		a = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e+-1))))
	if uint32(q) < 192 {
		a = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q&63)+uint32(_consts[173]))))
	a = e + D
	goto a
h:
	o = 2
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((B+-15)&255) < uint32(o) {
		goto i
	}
	p = 0
j:
	d = a + p
	goto b
k:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + A
	goto b
l:
	if int32(1)<<(uint(h)%32)&3647 != 0 {
		goto h
	}
	l = 2
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((z+-15)&255) < uint32(l) {
		goto m
	}
	n = 0
n:
	d = a + n
	goto b
o:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[172]))))
	a = a + y
	goto a
c:
	m.StepsLeft = f
	return k
d:
	k = a
	goto c
g:
	h = c + -85
	if uint32(h) <= 12 {
		goto l
	}
	i = c + -137
	if 25 < uint32(i) {
		d = a
		goto b
	}
	j = int32(1) << (uint(i) % 32)
	if j&44695552 != 0 {
		goto k
	}
	if j&99 == 0 {
		d = a
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	if w<<8|x != l2 {
		goto o
	}
	goto d
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	a = a + u<<8 + v
	goto a
e:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = a + s<<8 + t
	goto a
m:
	n = l
	goto n
i:
	p = o
	goto j
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aJ, y, S, u, aK, c, K, aL, aM, aN, aO, aP, aQ, aR, T int32
	var aS, aT, aU, aV, L, aW, z, U, p, aX, j, N, aY, V, aZ, a0 int32
	var W, X, a1, a2, a3, a4, a5, a6, a7, Y, a8, A, a9, ba, bb, Z int32
	var bc, bd, aa, be, d, ab, bf, bg, ac, ad, v, bh, B, ae, q, bi int32
	var k, O, bj, af, bk, bl, ag, ah, bm, bn, bo, bp, bq, br, bs, ai int32
	var bt, C, bu, bv, bw, aj, bx, by, ak, bz, e, w, bA, D, al, r int32
	var bB, l, P, bC, am, bD, bE, an, ao, bF, bG, bH, bI, bJ, bK, bL int32
	var ap, bM, E, bN, bO, bP, aq, bQ, bR, ar, bS, f, bT, bU, bV, bW int32
	var F, as, s, bX, n, Q, bY, at, bZ, b0, au, av, b1, b2, b3, b4 int32
	var b5, b6, b7, aw, b8, G, b9, ca, cb, ax, cc, cd, ay, ce, g, cf int32
	var H, az, t, cg, o, R, ch, aA, ci, cj, aB, aC, ck, cl, cm, cn int32
	var co, cp, cq, aD, cr, I, cs, ct, cu, aE, cv, cw, aF, cx, h, aG int32
	var cy, J, cz, cA, cB, aH, cC, cD, aI, cE, i int32
	x = l3 + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = l0
	S = aJ
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[172]))))
	c = y + aK
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch K + -118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto p
	case 1:
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto n
	case 10, 11, 12, 14:
		goto n
	case 21, 26:
		goto r
	case 36, 38, 40, 42, 44:
		goto s
	case 49:
		goto t
	case 51, 52:
		goto n
	default:
	}
	if !(2 <= uint32(K+-4)) {
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch L + -127 {
	case 0, 4:
		goto u
	case 1, 2, 3, 5, 7:
		i = u
		goto a
	case 6:
		goto v
	case 8, 9, 13, 14:
		goto w
	case 10, 11, 15, 16:
		goto x
	case 12, 17:
		goto y
	default:
	}
	if uint32(L) <= 27 {
		goto z
	}
A:
	aG = L + -85
	if 9 < uint32(aG) {
		i = u
		goto a
	}
	if int32(1)<<(uint(aG)%32)&515 == 0 {
		i = u
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cy != 13 {
		i = u
		goto a
	}
	J = 0
	if J < l3 {
		i = J
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cz&l1 != 0 {
		i = J
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cA|l4 != 0 {
		i = J
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cB&128 != 0 {
		i = J
		goto a
	}
g:
	aH = 120
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	aI = y + cC<<8 + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cE == aH {
		y = aI
		S = aH
		goto o
	}
	i = 1
a:
	m.StepsLeft = b
	return i
z:
	if int32(1)<<(uint(L)%32)&134217734 != 0 {
		goto g
	}
	goto A
v:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = c
	az = cf
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[172]))))
	m.StepsLeft = b - 1
	o = Fn5517(m, H+cg, t)
	a = m.M
	b = m.StepsLeft
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch R + -127 {
	case 0, 4:
		goto C
	case 1, 2, 3, 5, 7:
		h = t
		goto b
	case 6:
		goto D
	case 8, 9, 13, 14:
		goto E
	case 10, 11, 15, 16:
		goto F
	case 12, 17:
		goto G
	default:
	}
	if uint32(R) <= 27 {
		goto H
	}
I:
	aD = R + -85
	if 9 < uint32(aD) {
		h = t
		goto b
	}
	if int32(1)<<(uint(aD)%32)&515 == 0 {
		h = t
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cr != 13 {
		h = t
		goto b
	}
	I = 0
	if I < x {
		h = I
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cs&l1 != 0 {
		h = I
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ct|l4 != 0 {
		h = I
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cu&128 != 0 {
		h = I
		goto b
	}
h:
	aE = 120
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aF = H + cv<<8 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cx == aE {
		H = aF
		az = aE
		goto B
	}
	h = 1
b:
	if h == 0 {
		i = u
		goto a
	}
	goto g
y:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+bT<<8+bU))))
	if bV != 120 {
		i = u
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = c
	as = bW
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[172]))))
	m.StepsLeft = b - 1
	n = Fn5517(m, F+bX, s)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch Q + -127 {
	case 0, 4:
		goto K
	case 1, 2, 3, 5, 7:
		g = s
		goto c
	case 6:
		goto L
	case 8, 9, 13, 14:
		goto M
	case 10, 11, 15, 16:
		goto N
	case 12, 17:
		goto O
	default:
	}
	if uint32(Q) <= 27 {
		goto P
	}
Q:
	aw = Q + -85
	if 9 < uint32(aw) {
		g = s
		goto c
	}
	if int32(1)<<(uint(aw)%32)&515 == 0 {
		g = s
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if b8 != 13 {
		g = s
		goto c
	}
	G = 0
	if G < l3 {
		g = G
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if b9&l1 != 0 {
		g = G
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ca|l4 != 0 {
		g = G
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cb&128 != 0 {
		g = G
		goto c
	}
i:
	ax = 120
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	ay = F + cc<<8 + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ce == ax {
		F = ay
		as = ax
		goto J
	}
	g = 1
c:
	if g != 0 {
		goto g
	}
	i = u
	goto a
u:
	w = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = c
	al = bA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[172]))))
	m.StepsLeft = b - 1
	l = Fn5517(m, D+bB, r)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch P + -127 {
	case 0, 4:
		goto S
	case 1, 2, 3, 5, 7:
		f = r
		goto d
	case 6:
		goto T
	case 8, 9, 13, 14:
		goto U
	case 10, 11, 15, 16:
		goto V
	case 12, 17:
		goto W
	default:
	}
	if uint32(P) <= 27 {
		goto X
	}
Y:
	ap = P + -85
	if 9 < uint32(ap) {
		f = r
		goto d
	}
	if int32(1)<<(uint(ap)%32)&515 == 0 {
		f = r
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bM != 13 {
		f = r
		goto d
	}
	E = 0
	if E < l3 {
		f = E
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bN&l1 != 0 {
		f = E
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bO|w != 0 {
		f = E
		goto d
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bP&128 != 0 {
		f = E
		goto d
	}
j:
	aq = 120
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ar = D + bQ<<8 + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bS == aq {
		D = ar
		al = aq
		goto R
	}
	f = 1
d:
	if f != 0 {
		goto g
	}
	i = u
	goto a
x:
	ab = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ac = bf<<8 | bg
	if uint32(ac) < 32 {
		goto Z
	}
	ad = ab
aa:
	v = ad | l1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = c
	ae = bh
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[172]))))
	m.StepsLeft = b - 1
	k = Fn5517(m, B+bi, q)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch O + -127 {
	case 0, 4:
		goto ac
	case 1, 2, 3, 5, 7:
		e = q
		goto e
	case 6:
		goto ad
	case 8, 9, 13, 14:
		goto ae
	case 10, 11, 15, 16:
		goto af
	case 12, 17:
		goto ag
	default:
	}
	if uint32(O) <= 27 {
		goto ah
	}
ai:
	ai = O + -85
	if 9 < uint32(ai) {
		e = q
		goto e
	}
	if int32(1)<<(uint(ai)%32)&515 == 0 {
		e = q
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bt != 13 {
		e = q
		goto e
	}
	C = 0
	if C < l3 {
		e = C
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bu&v != 0 {
		e = C
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bv|l4 != 0 {
		e = C
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bw&128 != 0 {
		e = C
		goto e
	}
k:
	aj = 120
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ak = B + bx<<8 + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bz == aj {
		B = ak
		ae = aj
		goto ab
	}
	e = 1
e:
	if e != 0 {
		goto g
	}
	i = u
	goto a
w:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = c
	U = aW
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[172]))))
	m.StepsLeft = b - 1
	j = Fn5517(m, z+aX, p)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch N + -127 {
	case 0, 4:
		goto ak
	case 1, 2, 3, 5, 7:
		d = p
		goto f
	case 6:
		goto al
	case 8, 9, 13, 14:
		goto am
	case 10, 11, 15, 16:
		goto an
	case 12, 17:
		goto ao
	default:
	}
	if uint32(N) <= 27 {
		goto ap
	}
aq:
	Y = N + -85
	if 9 < uint32(Y) {
		d = p
		goto f
	}
	if int32(1)<<(uint(Y)%32)&515 == 0 {
		d = p
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if a8 != 13 {
		d = p
		goto f
	}
	A = 0
	if A < l3 {
		d = A
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if a9&l1 != 0 {
		d = A
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ba|l4 != 0 {
		d = A
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bb&128 != 0 {
		d = A
		goto f
	}
l:
	Z = 120
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	aa = z + bc<<8 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if be == Z {
		z = aa
		U = Z
		goto aj
	}
	d = 1
f:
	if d != 0 {
		goto g
	}
	i = u
	goto a
p:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[172]))))
	c = c + aV
	goto m
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[172]))))
	c = c + aT + aU
	goto m
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aP != 149 {
		goto n
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	T = c + aQ<<8 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aS != 121 {
		goto n
	}
	c = T + 3
	goto m
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c = c + aN<<8 + aO + 4
	goto m
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	c = c + aL<<8 + aM
	goto m
ap:
	if int32(1)<<(uint(N)%32)&134217734 != 0 {
		goto l
	}
	goto aq
al:
	m.StepsLeft = b - 1
	a7 = Fn5509(m, j, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		d = p
		goto f
	}
	goto l
ao:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+a3<<8+a4))))
	if a5 != 120 {
		d = p
		goto f
	}
	m.StepsLeft = b - 1
	a6 = Fn5509(m, j, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto l
	}
	d = p
	goto f
ak:
	m.StepsLeft = b - 1
	a2 = Fn5509(m, j, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto l
	}
	d = p
	goto f
an:
	V = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	W = aZ<<8 | a0
	if uint32(W) < 32 {
		goto ar
	}
	X = V
as:
	m.StepsLeft = b - 1
	a1 = Fn5509(m, j, X|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto l
	}
	d = p
	goto f
am:
	m.StepsLeft = b - 1
	aY = Fn5509(m, j, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto l
	}
	d = p
	goto f
ar:
	X = V << (uint(W) % 32)
	goto as
Z:
	ad = ab << (uint(ac) % 32)
	goto aa
ah:
	if int32(1)<<(uint(O)%32)&134217734 != 0 {
		goto k
	}
	goto ai
ad:
	m.StepsLeft = b - 1
	bs = Fn5509(m, k, v, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		e = q
		goto e
	}
	goto k
ag:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k+bo<<8+bp))))
	if bq != 120 {
		e = q
		goto e
	}
	m.StepsLeft = b - 1
	br = Fn5509(m, k, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto k
	}
	e = q
	goto e
ac:
	m.StepsLeft = b - 1
	bn = Fn5509(m, k, v, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto k
	}
	e = q
	goto e
af:
	af = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	ag = bk<<8 | bl
	if uint32(ag) < 32 {
		goto at
	}
	ah = af
au:
	m.StepsLeft = b - 1
	bm = Fn5509(m, k, ah|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto k
	}
	e = q
	goto e
ae:
	m.StepsLeft = b - 1
	bj = Fn5509(m, k, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto k
	}
	e = q
	goto e
at:
	ah = af << (uint(ag) % 32)
	goto au
X:
	if int32(1)<<(uint(P)%32)&134217734 != 0 {
		goto j
	}
	goto Y
T:
	m.StepsLeft = b - 1
	bL = Fn5509(m, l, l1, l2, l3+w, w)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		f = r
		goto d
	}
	goto j
W:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+bH<<8+bI))))
	if bJ != 120 {
		f = r
		goto d
	}
	m.StepsLeft = b - 1
	bK = Fn5509(m, l, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto j
	}
	f = r
	goto d
S:
	m.StepsLeft = b - 1
	bG = Fn5509(m, l, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto j
	}
	f = r
	goto d
V:
	am = 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	an = bD<<8 | bE
	if uint32(an) < 32 {
		goto av
	}
	ao = am
aw:
	m.StepsLeft = b - 1
	bF = Fn5509(m, l, ao|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto j
	}
	f = r
	goto d
U:
	m.StepsLeft = b - 1
	bC = Fn5509(m, l, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto j
	}
	f = r
	goto d
av:
	ao = am << (uint(an) % 32)
	goto aw
P:
	if int32(1)<<(uint(Q)%32)&134217734 != 0 {
		goto i
	}
	goto Q
L:
	m.StepsLeft = b - 1
	b7 = Fn5509(m, n, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		g = s
		goto c
	}
	goto i
O:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b3<<8+b4))))
	if b5 != 120 {
		g = s
		goto c
	}
	m.StepsLeft = b - 1
	b6 = Fn5509(m, n, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		goto i
	}
	g = s
	goto c
K:
	m.StepsLeft = b - 1
	b2 = Fn5509(m, n, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto i
	}
	g = s
	goto c
N:
	at = 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	au = bZ<<8 | b0
	if uint32(au) < 32 {
		goto ax
	}
	av = at
ay:
	m.StepsLeft = b - 1
	b1 = Fn5509(m, n, av|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto i
	}
	g = s
	goto c
M:
	m.StepsLeft = b - 1
	bY = Fn5509(m, n, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto i
	}
	g = s
	goto c
ax:
	av = at << (uint(au) % 32)
	goto ay
H:
	if int32(1)<<(uint(R)%32)&134217734 != 0 {
		goto h
	}
	goto I
D:
	m.StepsLeft = b - 1
	cq = Fn5509(m, o, l1, l2, l3+2, l4)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		h = t
		goto b
	}
	goto h
G:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o+cm<<8+cn))))
	if co != 120 {
		h = t
		goto b
	}
	m.StepsLeft = b - 1
	cp = Fn5509(m, o, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cl = Fn5509(m, o, l1, l2, x, 1)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto h
	}
	h = t
	goto b
F:
	aA = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aB = ci<<8 | cj
	if uint32(aB) < 32 {
		goto az
	}
	aC = aA
aA:
	m.StepsLeft = b - 1
	ck = Fn5509(m, o, aC|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	ch = Fn5509(m, o, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto h
	}
	h = t
	goto b
az:
	aC = aA << (uint(aB) % 32)
	goto aA
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, d, G, g, l, r, H, s, h, i, j, c, n, t, I int32
	var u, J, v, w, x, o, K, y, L, z, N, A, B, C, p, O int32
	var D, E int32
	var F, k, e int64
	f = l0 + 104
	q = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = q & 7
	G = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	F = base.I64_extend_i32_u(l2 << 3)
	g = 95
	l = 0
	k = F
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g+-64 < 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
c:
	r = l0 + g
	H = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	s = base.I32_wrap_i64(k)&255 + l + H
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(s)
	g = g + -1
	l = int32(uint32(s) >> 8)
	k = int64(uint64(k) >> 8)
	goto b
a:
	h = 8 - d
	i = l1
	j = q
	c = G
	n = 0 - l2<<3
	e = F
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(e) < 9 {
		goto e
	}
	t = f + c
	I = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	J = I | int32(uint32(u)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(J)
	v = j + h
	if v == 512 {
		goto f
	}
	x = v
	o = c + 1
g:
	K = u << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(f+o))) = uint8(K)
	i = i + 1
	j = x + d
	c = o
	n = n + 8
	e = e + -8
	goto d
e:
	if e == 0 {
		goto h
	}
	y = f + c
	L = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	N = L | int32(uint32(z)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(N)
	if e == 8 {
		goto i
	}
h:
	D = j - n
	E = c
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = D
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5689(m, l0)
	b = m.M
	a = m.StepsLeft
	w = 0
	x = w
	o = w
	goto g
i:
	A = j + h
	if A == 512 {
		goto k
	}
	C = A
	p = c + 1
l:
	O = z << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(f+p))) = uint8(O)
	D = C + d
	E = p
	goto j
k:
	m.StepsLeft = a - 1
	Fn5689(m, l0)
	b = m.M
	a = m.StepsLeft
	B = 0
	C = B
	p = B
	goto l
}
func Fn5833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, c, d, F, l, e, G, H, n, I, J, f, K, o, p int32
	var L, N, q, r, O, s, P, t, u, v, Q, R, w, x, S, T int32
	var g, U, V, W, y, z, h, i, j, A, B, C, D, X int32
	k = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(d+-5) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	A = 1
	B = k
	C = l
	D = l
h:
	m.StepsLeft = b - 1
	Fn3421(m, A, B, 0, C, D)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
k:
	f = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 6 {
		goto l
	}
	q = f
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = 0
	if d == 2 {
		g = s
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P + -2 {
	case 0:
		goto n
	case 1:
		t = 1
		goto c
	default:
	}
	u = 3
	v = l0 + 80
	m.StepsLeft = b - 1
	Q = Fn3443(m, v, c+7, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	h = u
	i = 2
	j = v
e:
	A = 9
	B = h
	C = i
	D = j
	goto h
a:
	m.StepsLeft = b
	return
f:
	h = y
	i = 4
	j = z
	goto e
j:
	n = 1
	m.StepsLeft = b - 1
	I = Fn3453(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		y = n
		z = e
		goto f
	}
	goto k
l:
	o = c + 12
	p = 2
	m.StepsLeft = b - 1
	L = Fn3453(m, f, o, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		y = p
		z = f
		goto f
	}
	q = o
	goto m
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	Fn5830(m, l1, U, r+16, O, V, 1, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
d:
	w = 4
	if d != w {
		g = s
		goto b
	}
	x = l0 + 96
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if S == 7 {
		goto o
	}
	h = w
	i = 6
	j = x
	goto e
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(t)
	goto d
n:
	t = 0
	goto c
o:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	g = T
	goto b
}
func Fn6072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, u, d, h, v, w, i, x, y, z int32
	var A, j, B, k, l, C, D, f, E, F, e, g, G, H, n, I int32
	var J, K, L, N, O int32
	_ = N
	o = m.G0
	c = o - 32
	m.G0 = c
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	r = Fn3462(m, q, 8568273, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if t != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 7
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(u+-16)))
	if d != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = *(*int32)(unsafe.Add(a, _consts[174]))
	if v == w {
		goto b
	}
h:
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8408976, i)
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
g:
	m.StepsLeft = b - 1
	y = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if A&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[129]))
	k = *(*int32)(unsafe.Add(a, uint32(B+j)))
	if k == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto d
	}
i:
	m.StepsLeft = b - 1
	C = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
d:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = F
	g = E * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if H&I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+20)))
	m.StepsLeft = b - 1
	Fn6073(m, J, n, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	N = Fn5241(m, L, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	e = e + 24
	g = g + -24
	goto j
c:
	f = d + 128
	goto d
}
func Fn6087(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, s, t, g, u, v, w, x, y, h, z, A int32
	var e, B, C, D, i, E, F, G, H, I, j, k, l, J, K, n int32
	var o, L, N, O, p, P, Q, R, S, T, U, V int32
	_, _, _ = x, G, U
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r+-16)))
	if d != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	if s == t {
		goto a
	}
d:
	g = 0
	m.StepsLeft = b - 1
	Fn5351(m, g, 8408976, g)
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
c:
	m.StepsLeft = b - 1
	v = Fn3473(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto a
	}
	x = 324
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+64))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = y
	if e == 0 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&1 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D + i
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	G = Fn3405(m, F, E, 8429980, c+i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 16
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	U = Fn3405(m, T, S, 8413561, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto g
	}
	k = 0
h:
	l = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if J&8 == l {
		n = l
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = K
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn4818(m, e, o, L, 0, j, k, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[52]))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P | 256
	goto a
g:
	k = l0 + 48
	goto h
}
func Fn6098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, p, I, J, q, K, r, L, s, N, i, j, O, t, e int32
	var P, u, v, k, l, w, x, Q, R, y, f, z, g, A, S, n int32
	var T, U, B, C, D, E, V, W, h, d, X, Y, F, Z, o, aa int32
	var G, ab int32
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(H+-16)))
	if c != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = *(*int32)(unsafe.Add(a, _consts[174]))
	if I == J {
		goto a
	}
f:
	q = 0
	m.StepsLeft = b - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == r {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	i = 0
	B = i
	C = i
	D = r
	E = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, D, B, C, 0, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	W = Fn108(m, n)
	a = m.M
	b = m.StepsLeft
	h = W + 24
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X == 10 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if F&65280 == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	m.StepsLeft = b
	return
g:
	j = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 8 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if e == c {
		n = t
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if u != 0 {
		goto m
	}
	A = 0
n:
	if A == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	n = S
k:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = 1
	C = U + 16
	D = 3
	E = j
	goto h
b:
	A = g
	goto n
l:
	y = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto o
	}
	g = z
	goto b
m:
	v = u + 1
	k = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = v + -1
	w = 0
	x = base.B2i32(l != w)
	if l == w {
		g = x
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+k)))
	if R != c {
		v = l
		k = k + 4
		goto p
	}
	g = x
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if G&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto a
}
func Fn6157(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, y, V, d, e, W, c, X, i, f, Y, z, A, j, k int32
	var B, C, Z, aa, D, g, E, h, F, ab, l, ac, G, H, ad, ae int32
	var I, af, ag, n, J, ah, o, p, q, r, s, ai, K, t, L, aj int32
	var u, v, N, O, P, Q, R, S, T, w, ak, al int32
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U == x {
		goto g
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = 0
	o = d
	p = x
	q = d
	r = d
	s = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, s, r, o, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(G)))
	if K == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if t != 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	e = l0 + 48
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		n = c
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if z != 0 {
		goto l
	}
	F = 0
m:
	if F == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ab
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(ac+-16)))
	if G != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	if H == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[174]))
	if ad == ae {
		goto c
	}
o:
	I = 0
	m.StepsLeft = b - 1
	Fn5351(m, I, 8408976, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	J = 1
	if n != 0 {
		goto p
	}
	o = 18
	p = 9
	q = e
	r = W
	s = J
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, _consts[175]))
	n = ag
	goto e
a:
	F = h
	goto m
k:
	D = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(g == c)
	if g == c {
		h = E
		goto a
	}
	if g != 0 {
		D = g
		goto q
	}
	h = E
	goto a
l:
	A = z + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = A + -1
	B = 0
	C = base.B2i32(k != B)
	if k == B {
		h = C
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+j)))
	if aa != c {
		A = k
		j = j + 4
		goto r
	}
	h = C
	goto a
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 0
	p = 3
	q = e
	r = ah + 16
	s = J
	goto d
j:
	L = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aj != 3 {
		goto s
	}
	u = L + 16
	v = 8408171
	N = 3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O != P {
		goto u
	}
	Q = 1
	R = N + -1
	if R != 0 {
		u = u + Q
		v = v + Q
		N = R
		goto t
	}
	S = 0
v:
	if S == 0 {
		T = t
		goto w
	}
s:
	T = t + 4
w:
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	if w != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
u:
	S = O - P
	goto v
x:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	Fn5949(m, ak, w, 0, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, H, d, q, I, J, r, K, L, s, N, t int32
	var u, O, P, f, e, v, Q, R, i, j, S, w, k, x, g, h int32
	var T, y, U, V, z, l, A, n, o, W, X, B, Y, Z, aa, ab int32
	var C, ac, ad, ae, p, af, ag, ah, ai, aj, ak int32
	_, _, _ = Q, aa, ah
	D = m.G0
	c = D - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	F = Fn3462(m, E, 8523688, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(H+-16)))
	if d != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if q == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	J = *(*int32)(unsafe.Add(a, _consts[174]))
	if I == J {
		goto b
	}
i:
	r = 0
	m.StepsLeft = b - 1
	Fn5351(m, r, 8408976, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if L&1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if s == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	t = *(*int32)(unsafe.Add(a, uint32(N+s)))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		f = u
		goto e
	}
j:
	m.StepsLeft = b - 1
	O = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		i = v
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = R
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(S|i)<<2)))
	if w == -1 {
		goto f
	}
	k = j + w
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto g
	}
	g = k
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if T != i {
		goto c
	}
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != U {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn7207(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		n = g
		goto g
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto f
	}
	l = j + z
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto l
	}
	n = l
g:
	o = n
m:
	if o != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X + B
	*(*int32)(unsafe.Add(a, uint32(c))) = W + B
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	aa = Fn3405(m, Z, Y, 8399152, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	f = d + 128
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if ac&64 != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + p
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	ah = Fn3405(m, ag, af, 8481982, c+p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
f:
	o = 0
	goto m
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn6195(m, d, aj, C, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6381(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, d, p, h, q, r, s, e, t, u, v, w, x int32
	var f, y, z, i, A, g, B, C, D, E, F, G, H, I, j, J int32
	var k, K, L int32
	var N int64
	_, _ = t, F
	l = m.G0
	b = l - 96
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3419(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if p != -1 {
		goto d
	}
	h = 0
	m.StepsLeft = c - 1
	Fn5351(m, h, 8507004, h)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(d+-120)))
	s = *(*int32)(unsafe.Add(a, uint32(d+-104)))
	e = 0
	m.StepsLeft = c - 1
	t = Fn349(m, r, s, e, 8459861, 11, b+80, e, e, e)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	if v == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+80)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	f = *(*int32)(unsafe.Add(a, uint32(d+-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		i = 6
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	i = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	A = *(*int32)(unsafe.Add(a, uint32(d+-24)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = c - 1
	F = Fn3474(m, l1, E, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	k = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn5416(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6423(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, u, i, v, j, e, k, w, x, y int32
	var z, f, A, B, C, D, E, F, l, G, H, I, J, K, g, L int32
	var N, O, P, n, Q, R, S, T, o, U, V, W, h, X, Y, Z int32
	var aa, ab, ac int32
	_ = X
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn3462(m, q, 8526769, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if u != -1 {
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	Fn5351(m, i, 8507004, i)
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
e:
	j = d + -40
	e = d + -24
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+-96)))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+64))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6244(m, j, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(d+-96)))
	if g == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+64))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	h = d + -120
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn6424(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z != ab {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6425(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6244(m, j, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, l, n, o, p, z, f, q, d, A, B, C, D, E, r int32
	var s, t, F, u, g, v, G, H, h, i, j, k, I, J, e, K int32
	var L, w, N, O, P, Q, R, S, x, T, U int32
	_ = T
	y = m.G0
	c = y - 16
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto f
	}
	p = 1
	m.StepsLeft = b - 1
	Fn3420(m, p, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	h = f
	i = f
	j = p
	k = f
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, h, 0, k, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 7 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if K != 1 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if w&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto b
f:
	q = 9
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch A + -7 {
	case 0:
		r = 1
		goto i
	case 1:
		goto j
	default:
	}
	r = 0
i:
	s = r
k:
	if s != 0 {
		goto l
	}
	h = l
	i = d
	j = q
	k = 10
	goto d
a:
	m.StepsLeft = b
	return
l:
	t = 1
	if n == t {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F + -2 {
	case 0:
		goto m
	case 1:
		u = t
		goto e
	default:
	}
	g = 2
	v = l0 + 64
	m.StepsLeft = b - 1
	G = Fn3443(m, v, c+15, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	h = g
	i = v
	j = q
	k = g
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	E = Fn5172(m, C, D)
	a = m.M
	b = m.StepsLeft
	s = E
	goto k
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	goto c
m:
	u = 0
	goto e
g:
	m.StepsLeft = b - 1
	Q = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if S != 0 {
		goto n
	}
	x = 3320
o:
	m.StepsLeft = b - 1
	T = Fn6432(m, d, x, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	O = Fn5261(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
n:
	x = 3319
	goto o
}
func Fn6516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, d, g, h, w, i, c, x, j, k, l, y, z, n, o int32
	var p, q, A, B, r, C, D, E, F, e, s, G, H, I, J, K int32
	var L, N, t, u, O, P, Q, R int32
	f = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) < 2 {
		goto g
	}
	h = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = 0
	n = h
	o = f
	p = i
	q = i
h:
	m.StepsLeft = b - 1
	Fn3421(m, n, o, 0, q, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	if B == 0 {
		goto i
	}
	r = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	if C != 46 {
		e = r
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	if D != 0 {
		goto j
	}
	s = 1
k:
	if s == 0 {
		goto l
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch x + -2 {
	case 0:
		goto m
	case 1:
		j = 1
		goto e
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	y = Fn3443(m, l, d+15, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	n = 9
	o = k
	p = l
	q = 2
	goto h
b:
	m.StepsLeft = b
	return
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(j)
	goto c
m:
	j = 0
	goto e
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+-8))))
	switch G + -3 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	H = Fn6479(m, c+-4168)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	m.StepsLeft = b - 1
	Fn2453(m, J, 18, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 2 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = N & 61440
	if t == 40960 {
		goto p
	}
	if t == 16384 {
		goto q
	}
	u = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto a
d:
	s = e
	goto k
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	if E != 46 {
		e = r
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	e = base.B2i32(F == 0)
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if O != 0 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))))
	if P&64 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
q:
	u = 3
	goto r
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	m.StepsLeft = b - 1
	Fn2453(m, Q, 13, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, D, E, F, G, i int32
	var H, j, I, g, J, K, k, l, L, N, O, h, n, o, P, p int32
	var q, r, Q, R, S, T, s, e, U, V, W, X, Y, Z, f, aa int32
	var ab, ac, ad, ae, d int32
	_ = J
	t = m.G0
	c = t - 32
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if u&8 == 0 {
		goto e
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1)+108)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+109)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	y = Fn6547(m, l1, v, w, x, 0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, _consts[182]))
	if B == C {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6527(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	F = Fn2932(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	i = -1
	if l2 != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn6533(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	ad = Fn6548(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g = 0
	m.StepsLeft = b - 1
	J = Fn349(m, j, I, l1+104, 8485434, 14, c+16, g, g, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l == 0 {
		d = k
		goto b
	}
	if l == 6 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = c + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 10 {
		p = h
		q = n
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = P
i:
	r = q & 255
	switch r {
	case 0:
		s = 8464064
		goto d
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn3416(m, r)
	a = m.M
	b = m.StepsLeft
	e = T
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8506493, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = k
	goto b
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if W != 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if X == 0 {
		goto n
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = Y + 1
n:
	m.StepsLeft = b - 1
	Fn6527(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aa&64 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = 0
	goto b
d:
	e = s
	goto c
k:
	s = 8477836
	goto d
j:
	e = 8481809
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = S + 16
	goto c
}
func Fn6549(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, l, b, e, n, o, p, q, r, f, s, t, u, g, h, v int32
	var w, x, i, y, j, z, A, B, C, k, D int32
	d = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4059))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 56
	m.StepsLeft = c - 1
	q = Fn3462(m, p, 8522349, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		g = o
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 1 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3433(m, 2, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == 0 {
		i = n
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 1 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3433(m, 3, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = u
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	j = Fn6546(m, y, e+-4168, 4)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == -500 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	k = Fn2900(m, A, B, base.I32_extend8_s(g), base.I32_extend8_s(i), j, C)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if -1 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = x
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
}
func Fn6566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, i, g, r, d, s, t, e, u, v, w, x, y int32
	var f, z, A, j, B, C, D, E, h, k, F, G, H, I, J, l int32
	var n, K int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn6483(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = q
	i = -4168
	g = c + i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = I
	m.StepsLeft = b - 1
	Fn3222(m, c, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0+i, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	m.StepsLeft = b - 1
	Fn6461(m, g, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191])))
	if z <= f {
		goto h
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn6463(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if y&4096 == 0 {
		goto j
	}
	j = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	if B != 46 {
		h = j
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	if C != 0 {
		goto k
	}
	k = 1
l:
	if k != 0 {
		goto i
	}
j:
	f = f + 1
	goto g
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	if d == 0 {
		goto m
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = d
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[180])))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = f
	goto b
c:
	k = h
	goto l
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	if D != 46 {
		h = j
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	h = base.B2i32(E == 0)
	goto c
}
func Fn6613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, s, j, t, u, f, v, w, k, x, y int32
	var z, A, e, g, B, h, C, D, i, E, F, l, G, n, H, I int32
	var J, K, L, N int32
	_ = J
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+56))
	m.StepsLeft = b - 1
	j = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	f = Fn5201(m, u+1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5260(m, f, j, 117)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	y = *(*int32)(unsafe.Add(a, uint32(d+-56)))
	z = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	A = *(*int32)(unsafe.Add(a, uint32(d+-44)))
	e = z
	g = A
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	C = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn3484(m, c+32, 8467630, 3, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = h + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if G == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
g:
	m.StepsLeft = b - 1
	Fn3484(m, c+32, 8475189, 3, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn5240(m, k, c+32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	e = e + (y<<1&8 ^ 24)
	g = g + -1
	goto d
a:
	m.StepsLeft = b
	return
e:
	L = *(*int32)(unsafe.Add(a, _consts[192]))
	m.StepsLeft = b - 1
	Fn6231(m, L, 8491329, 7, f, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto c
}
func Fn6659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, u, v, w, f, g, d, x, y, z, A, B, j, k, l int32
	var n, o, h, c, i, p, C, D, E, F, G, H, q, I, J, r int32
	var K, L, N, s, O, P, Q, R int32
	t = m.G0
	e = t - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.StepsLeft = b - 1
	v = Fn3462(m, u, 8466404, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g+-40)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < x {
		goto e
	}
d:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	Fn3435(m, z, 1, 8490932, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(g+-28)))
	j = B & 2
	k = 0
	if j != 0 {
		goto f
	}
	l = 4
g:
	if j != 0 {
		goto h
	}
	n = 0
i:
	o = d + n
	h = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto c
	}
	if f <= h {
		goto c
	}
	o = c + l
	h = h + 1
	goto j
k:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	Fn3435(m, Q, 1, 8407268, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
m:
	if i == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != D {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
o:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != F {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + -1
	q = g + -36
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != c {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
q:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	l = k
	goto g
h:
	n = 4
	goto i
c:
	goto l
}
func Fn6699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, e, w, x, y, p, z, i, f, g, d, c, h, A, B, C int32
	var q, D, E, F, G, r, s, H, j, k, t, l, I, n, o, J int32
	var K, L, N, u int32
	v = m.G0
	e = v - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(e))) = e + 12
	m.StepsLeft = a - 1
	x = Fn3462(m, w, 8466404, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if -1 < p {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = i + -12
	g = i + -8
	d = i + -16
	c = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == h {
		goto b
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6689(m, d, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
g:
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	if -1 < B {
		goto b
	}
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn6700(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = q
	*(*int32)(unsafe.Add(b, uint32(f))) = q
d:
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if u != c {
		c = u
		goto f
	}
	goto b
h:
	if c <= h {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	E = Fn5421(m, D, c, 16, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	r = 4
	s = G << (uint(r) % 32)
	H = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j = c<<(uint(r)%32) - s
	k = H + s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 1
	j = j + -16
	k = k + 16
	goto j
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	t = 4
	l = c << (uint(t) % 32)
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	n = I + l
	o = h<<(uint(t)%32) - l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn5095(m, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = n + 16
	o = o + -16
	goto l
k:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	goto d
m:
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn5417(m, K, l)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = L
	goto d
}
func Fn6703(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, i, e, C, j, o, p, D, k, t, l, E, q, r, u, n int32
	var h, F, v, w, G, x, f, H, I, J, g, K, L, N, O, P int32
	var Q, y, R, S, T, d int32
	var c, z, s, A float64
	B = m.G0
	i = B - 16
	m.G0 = i
	e = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch C + -2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	}
d:
	y = 0
	R = *(*int32)(unsafe.Add(a, _consts[194]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	Fn5352(m, S, e, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	d = y
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
h:
	d = 1
	goto a
g:
	d = 0
	goto a
l:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d = Q
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	e = N + 8
	goto f
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	d = L
	goto a
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	g = 0
e:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		d = g
		goto a
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		d = g
		goto a
	}
	if base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = g
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 47 < o {
		goto o
	}
	if o != 45 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((D+-58)&255) <= 245 {
		goto d
	}
o:
	k = j + 16
	t = i + 12
	l = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = base.B2i32(E == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(k+q))))
	if uint32(p) < 2 {
		goto p
	}
	if r == 48 {
		f = l
		goto b
	}
p:
	u = p - q
	if 10 < u {
		f = l
		goto b
	}
	if r < 51 {
		goto q
	}
	if u == 10 {
		f = l
		goto b
	}
q:
	n = q + 1
	h = r + -48
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if p != n {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F != 45 {
		goto t
	}
	v = 0
	if h+-1 < v {
		f = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - h
u:
	f = 1
b:
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = H
	goto a
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	x = (G + -48) & 255
	if 9 < uint32(x) {
		f = l
		goto b
	}
	n = n + 1
	h = h*10 + x
	goto r
t:
	w = 0
	if h < w {
		f = w
		goto b
	}
	goto u
n:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto w
	}
v:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	z = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	A = s
y:
	g = base.I32_trunc_sat_f64_u(A)
	goto e
c:
	m.StepsLeft = b
	return 0
w:
	g = base.I32_trunc_sat_f64_s(c)
	goto e
x:
	A = base.F64_add(base.F64_ceil(s), z)
	goto y
}
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, C, D, E, F, g, o, p, G, q, r, s, t, h, d int32
	var H, i, I, u, v, e, j, J, w, K, L, N, O, P, Q, c int32
	var k, x, y, R, f, z, A, S, T, B, U, V, W, X, Y int32
	_, _, _ = L, V, X
	l = l0 + -16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		g = n
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	E = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
h:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o != 0 {
		t = o
		goto d
	}
	if g != 0 {
		goto j
	}
	m.StepsLeft = b
	return 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	m.StepsLeft = b - 1
	i = Fn5201(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l1 == 5 {
		goto f
	}
	u = 0
	if u < h {
		goto k
	}
	v = u
l:
	e = H
	j = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if J == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
n:
	m.StepsLeft = b - 1
	L = Fn5240(m, i, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = e + 16
	j = j + -1
	goto m
d:
	h = t
	d = g
	goto e
g:
	m.StepsLeft = b
	return s
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if r != 0 {
		h = r
		d = q
		goto e
	}
	s = q
	goto g
a:
	m.StepsLeft = b
	return 0
j:
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if G == p {
		s = p
		goto g
	}
	t = 0
	goto d
f:
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Q
	k = P * 24
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if x != 12 {
		f = c
		z = x
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	f = y
	z = R
p:
	if z&255 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if T == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
q:
	if A == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	V = Fn5228(m, i, A, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	c = c + 24
	k = k + -24
	goto o
k:
	v = h
	goto l
b:
	m.StepsLeft = b
	return i
r:
	m.StepsLeft = b - 1
	X = Fn5242(m, i, S, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, j, o, p, q, k, r, s, f, t, e, u, v, w, x int32
	var y, z, A, h, B, d, i, C, D, E, g, F, G, H, I, J int32
	var K, L, l, N, O int32
	_, _ = H, J
	n = m.G0
	c = n - 48
	m.G0 = c
	j = l1 + -16
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(o) < 1073741824 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn121(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
b:
	t = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	e = Fn5201(m, t+3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5260(m, e, f, 117)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 4
	w = *(*int32)(unsafe.Add(b, uint32(l1+-12)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = w
	m.StepsLeft = a - 1
	Fn6231(m, l0, 8421456, 5, e, c+32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = z&1 | 2
	m.StepsLeft = a - 1
	Fn6231(m, l0, 8501878, 11, e, c+32)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	d = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(j)))
	C = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if uint32(C) <= uint32(d) {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)))
	E = *(*int32)(unsafe.Add(b, uint32(i)+28))
	g = D + E*d
	F = *(*int32)(unsafe.Add(b, _consts[195]))
	if l0 != F {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6743(m, c, g, 3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5242(m, h, d, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = d + 1
	goto e
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if k != 0 {
		f = k
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn3113(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = r
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6231(m, l0, 8447798, 4, e, c+16)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	J = Fn5242(m, h, d, g)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g)+9)))
	if L == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	N = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = N + 1
	goto c
}
func Fn6806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, c, U, v, w, V, i, x, y, W, X, j, z, A, B int32
	var C, D, E, F, Y, Z, G, H, aa, k, l, I, J, K, L, N int32
	var O, P, ab, ac, ad, Q, ae, g, af, ag, d, ah, n, o, ai, aj int32
	var f, p, ak, q, e, r, al, am, an, ao, ap, aq, ar, as, s, t int32
	var at, au, av, aw, ax, ay, R, az, S, aA, h, aB, aC, aD int32
	_ = af
	u = 0
	T = m.G0
	c = T - 80
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = 1
	if U == v {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = 0
	B = i
	C = i
	D = i
	E = u
	F = v
i:
	m.StepsLeft = b - 1
	Fn3421(m, F, C, E, D, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aa != 17 {
		goto d
	}
	k = H + 16
	l = 8464362
	I = 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J != K {
		goto m
	}
	L = 1
	N = I + -1
	if N != 0 {
		k = k + L
		l = l + L
		I = N
		goto l
	}
	O = 0
n:
	if O != 0 {
		goto d
	}
	P = 0
	m.StepsLeft = b - 1
	Fn6840(m, P, 8192, 8562583, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[52]))
	if ac != 0 {
		goto c
	}
	ad = 0
	Q = *(*int32)(unsafe.Add(a, _consts[196]))
	if Q == ad {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5254(m, Q)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
h:
	x = l0 + 48
	y = 0
	m.StepsLeft = b - 1
	W = Fn3457(m, x, y, c+32, c+12, y, c+8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto p
	}
	z = 9
q:
	if j != 0 {
		goto r
	}
	A = 12
s:
	B = x
	C = 1
	D = A
	E = j
	F = z
	goto i
a:
	m.StepsLeft = b
	return
p:
	z = 2
	goto q
r:
	A = 0
	goto s
d:
	m.StepsLeft = b - 1
	d = Fn6803(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[196]))
	if o == n {
		h = n
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f = aj
	p = ai * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		h = n
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ak == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if al&4 == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if am&4 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != ao {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap != aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar != as {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s != t {
		goto u
	}
g:
	h = f
e:
	m.StepsLeft = b - 1
	Fn6805(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if h == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, _consts[196]))
	m.StepsLeft = b - 1
	Fn5246(m, aC, h)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
k:
	g = 0
	m.StepsLeft = b - 1
	af = Fn3537(m, c+40, g, g, g, c+12, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
m:
	O = J - K
	goto n
b:
	f = f + 24
	p = p + -24
	goto t
u:
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	az = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if R != az {
		goto b
	}
	S = 16
	m.StepsLeft = b - 1
	aA = Fn7207(m, s+S, t+S, R)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto g
	}
	goto b
f:
	if r != q {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at != au {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av != aw {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == ay {
		goto g
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn6927(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, b, p, q, R, r, S, s, o, t, T, f, u, v, U, w int32
	var g, x int32
	var y, z, i, j, A, d, B, k, l, C, h, D, E, F, V, W int64
	var X, G, Y, Z, aa, H, e, I, J, n, K, L, N, O, P, ab int64
	var ac int64
	_, _ = R, S
	Q = m.G0
	b = Q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if l1|(l2^int64(-9223372036854775807-1)) != 0 {
		goto c
	}
	y = 0
	if l4 == y {
		goto d
	}
	p = base.B2i32(l4 != y)
e:
	if p != 0 {
		goto b
	}
a:
	e = 32
	I = int64(uint64(l1) >> (uint(e) % 64))
	J = int64(uint64(l3) >> (uint(e) % 64))
	n = 4294967295
	K = l1 & n
	L = l3 & n
	N = K * L
	O = int64(uint64(N)>>(uint(e)%64)) + K*J
	P = O&n + I*L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l2*l3 + l4*l1 + I*J + int64(uint64(O)>>(uint(e)%64)) + int64(uint64(P)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = P<<(uint(e)%64) | N&n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
c:
	if l3|(l4^int64(-9223372036854775807-1)) != 0 {
		goto f
	}
	z = 0
	if l2 == z {
		goto g
	}
	q = base.B2i32(l2 != z)
h:
	if q != 0 {
		goto b
	}
	goto a
d:
	p = base.B2i32(1 < uint64(l3))
	goto e
f:
	i = 0
	R = base.B2i32(l2 < i)
	if l2 < i {
		goto i
	}
	j = l1
j:
	A = 0
	if l2 < i {
		goto k
	}
	d = l2
l:
	B = 0
	if d == B {
		goto m
	}
	r = base.B2i32(d < B)
n:
	if r != 0 {
		goto a
	}
	k = 0
	S = base.B2i32(l4 < k)
	if l4 < k {
		goto o
	}
	l = l3
p:
	C = 0
	if l4 < k {
		goto q
	}
	h = l4
r:
	D = 0
	if h == D {
		goto s
	}
	s = base.B2i32(h < D)
t:
	if s != 0 {
		goto a
	}
	E = 63
	F = l2>>(uint(E)%64) ^ l4>>(uint(E)%64)
	if F|F != 0 {
		goto u
	}
	o = 16
	t = b + o
	T = m.G0
	f = T - o
	m.G0 = f
	m.StepsLeft = c - 1
	Fn7265(m, f, -1, 9223372036854775807, l, h, 0)
	a = m.M
	c = m.StepsLeft
	V = *(*int64)(unsafe.Add(a, uint32(f)+8))
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = V
	m.G0 = f + o
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if d == G {
		goto v
	}
	u = base.B2i32(uint64(G) < uint64(d))
w:
	if u != 0 {
		goto b
	}
	goto a
g:
	q = base.B2i32(1 < uint64(l1))
	goto h
i:
	j = i - l1
	goto j
k:
	d = A - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != A)))
	goto l
m:
	r = base.B2i32(uint64(j) < 2)
	goto n
o:
	l = k - l3
	goto p
q:
	h = C - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != C)))
	goto r
s:
	s = base.B2i32(uint64(l) < 2)
	goto t
u:
	v = b + 32
	U = m.G0
	w = 16
	g = U - w
	m.G0 = g
	m.StepsLeft = c - 1
	Fn7265(m, g, 0, int64(-9223372036854775807-1), l, h, 0)
	a = m.M
	c = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Y
	m.G0 = g + w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if d == H {
		goto x
	}
	x = base.B2i32(uint64(d) <= uint64(H))
y:
	if x != 0 {
		goto a
	}
	goto b
v:
	u = base.B2i32(uint64(X) < uint64(j))
	goto w
x:
	x = base.B2i32(uint64(j) <= uint64(aa))
	goto y
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, aa, ab, ac, l, F, c, t, G, ad, ae, H, j, n, af int32
	var f, u, v, g, o, I, d, ag, ah, J, K, L, N, p, h, ai int32
	var q, aj, r, ak, s, al, w, i, O, P, Q, R, x, S, T, U int32
	var y, V, W, am, k, X, z, A, e, an, ao, ap, aq, B, Y, ar int32
	var Z, as, at, C int32
	_ = ao
	D = -1
	E = 67117056
	if l0 == -2 {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa != 47 {
		goto k
	}
j:
	m.StepsLeft = a - 1
	ab = Fn7008(m, l1, E, 0)
	b = m.M
	a = m.StepsLeft
	l = ab
l:
	if l < 0 {
		C = D
		goto c
	}
	F = 0
	m.StepsLeft = a - 1
	c = Fn7235(m, 40)
	b = m.M
	a = m.StepsLeft
	if c == F {
		H = F
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn7235(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	if t != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn7238(m, c)
	b = m.M
	a = m.StepsLeft
	j = 0
f:
	if j == 0 {
		C = D
		goto c
	}
	n = 0
	af = *(*int32)(unsafe.Add(b, _consts[45]))
	f = n
	u = -4
	v = n
	g = n
	o = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	*(*int32)(unsafe.Add(b, _consts[45])) = I
	m.StepsLeft = a - 1
	d = Fn6922(m, j)
	b = m.M
	a = m.StepsLeft
	if d == I {
		e = g
		goto d
	}
	if l3 == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	ag = m.T0[l3].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	if ag == 0 {
		goto g
	}
n:
	if uint32(o) <= uint32(f) {
		goto o
	}
	N = o
	p = g
p:
	h = d + 9
	if h&3 == 0 {
		i = h
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ai != 0 {
		goto q
	}
	X = h - h
r:
	z = X + 17
	m.StepsLeft = a - 1
	A = Fn7236(m, z)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(p+f<<2))) = A
	if A != 0 {
		goto s
	}
	e = p
d:
	m.StepsLeft = a - 1
	an = Fn6921(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ao = Fn6946(m, an)
	b = m.M
	a = m.StepsLeft
	ap = 0
	aq = *(*int32)(unsafe.Add(b, _consts[45]))
	if aq == ap {
		goto t
	}
	if e == 0 {
		goto i
	}
	if f == 0 {
		goto i
	}
	B = e + u
	Y = v
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = *(*int32)(unsafe.Add(b, uint32(B)))
	m.StepsLeft = a - 1
	Fn7239(m, ar)
	b = m.M
	a = m.StepsLeft
	Z = Y + 1
	if Z != 0 {
		B = B + -4
		Y = Z
		goto u
	}
i:
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return C
k:
	m.StepsLeft = a - 1
	ac = Fn6984(m, l0, l1, E)
	b = m.M
	a = m.StepsLeft
	l = ac
	goto l
e:
	j = H
	goto f
m:
	m.StepsLeft = a - 1
	G = Fn6960(m, l, t, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn7238(m, ad)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7238(m, c)
		b = m.M
		a = m.StepsLeft
		ae = 0
		*(*int32)(unsafe.Add(b, _consts[45])) = G
		j = ae
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	H = c
	goto e
t:
	as = 0
	*(*int32)(unsafe.Add(b, _consts[45])) = af
	if l4 == as {
		goto v
	}
	m.StepsLeft = a - 1
	Fn7200(m, e, f, 4, l4)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
v:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	C = f
	goto c
s:
	if z == 0 {
		goto w
	}
	base.MemoryCopy(m, A, d, z)
w:
	f = f + 1
	u = u + 4
	v = v + -1
	g = p
	o = N
	goto g
h:
	m.StepsLeft = a
	return 0
o:
	J = o << 1
	if 1073741823 < uint32(J) {
		e = g
		goto d
	}
	K = J | 1
	m.StepsLeft = a - 1
	L = Fn7241(m, g, K<<2)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		e = g
		goto d
	}
	N = K
	p = L
	goto p
b:
	X = k - h
	goto r
a:
	O = i + -5
	P = i + -4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 4
	R = O + Q
	x = P + Q
	S = *(*int32)(unsafe.Add(b, uint32(x)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = x
		goto x
	}
	U = R
	y = x
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 1
	W = U + V
	am = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if am != 0 {
		U = W
		y = y + V
		goto y
	}
	k = W
	goto b
q:
	q = d + 10
	if q&3 == 0 {
		i = q
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aj == 0 {
		k = q
		goto b
	}
	r = d + 11
	if r&3 == 0 {
		i = r
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ak == 0 {
		k = r
		goto b
	}
	s = d + 12
	if s&3 == 0 {
		i = s
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if al == 0 {
		k = s
		goto b
	}
	w = d + 13
	if w&3 != 0 {
		k = w
		goto b
	}
	i = w
	goto a
}
func Fn7000(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, e, aN, aO, aP, i, O, P, aQ, Q, R, w, aR, S, x, o int32
	var aS, T, U, y, aT, z, aU, aV, V, W, A, aW, aX, B, X, aY int32
	var Y, aZ, C, a0, a1, D, a2, Z, aa, a3, f, E, ab, F, ac, a4 int32
	var a5, a6, ad, a7, ae, d, a8, p, a9, q, ba, af, r, bb, G, g int32
	var ag, ah, ai, aj, H, ak, al, am, I, an, ao, bc, j, s, c, bd int32
	var be, ap, aq, ar, as, bf, at, au, bg, t, bh, u, bi, av, v, bj int32
	var J, h, aw, ax, ay, az, K, aA, aB, aC, L, aD, aE, bk, k, aF int32
	var aG, aH, N, aI, aJ, l, bl, aK, bm, bn, bo, aL, bp, bq, br, n int32
	_, _, _, _, _, _, _, _ = aN, aO, aR, aU, aX, a3, bm, bo
	aM = m.G0
	e = aM - 160
	m.G0 = e
	aN = 28034700
	aO = 28034704
	aP = m.G0
	i = aP - 16
	m.G0 = i
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch O + -46 {
	case 0:
		goto k
	case 1:
		B = l0
		goto f
	default:
	}
	if O != 0 {
		w = l0
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[197]))
	if R != 0 {
		B = R
		goto f
	}
l:
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	f = -1
g:
	m.G0 = i + 16
	if f == -1 {
		n = -1
		goto e
	}
	E = -1
	ab = 0
	F = *(*int32)(unsafe.Add(a, _consts[199]))
	ac = e + 8
	if f == -2 {
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a4 != 47 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	a5 = Fn7025(m, F, ac, ab)
	a = m.M
	b = m.StepsLeft
	ad = a5
o:
	if ad == -1 {
		n = E
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a7&61440 == 16384 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 54
	n = E
e:
	m.G0 = e + 160
	m.StepsLeft = b
	return n
q:
	aY = *(*int32)(unsafe.Add(a, _consts[198]))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aZ = Fn7221(m, Y)
	a = m.M
	b = m.StepsLeft
	C = aZ + 1
	if uint32(aY) < uint32(C) {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[199]))
	Z = Y
	aa = a0
s:
	m.StepsLeft = b - 1
	a3 = Fn7215(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	f = X
	goto g
f:
	m.StepsLeft = b - 1
	X = Fn7029(m, B, e+156, i+12)
	a = m.M
	b = m.StepsLeft
	if X != -1 {
		goto q
	}
	f = -1
	goto g
h:
	aR = 0
	S = *(*int32)(unsafe.Add(a, _consts[200]))
	x = *(*int32)(unsafe.Add(a, _consts[197]))
	m.StepsLeft = b - 1
	o = Fn7221(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn7221(m, w)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x+o+-1))))
	U = base.B2i32(T != 47)
	y = o + aS + U + 1
	aT = *(*int32)(unsafe.Add(a, _consts[201]))
	if uint32(y) <= uint32(aT) {
		V = S
		W = x
		goto t
	}
	m.StepsLeft = b - 1
	z = Fn7241(m, S, y)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto l
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[201])) = y
	*(*int32)(unsafe.Add(a, _consts[200])) = z
	aV = *(*int32)(unsafe.Add(a, _consts[197]))
	V = z
	W = aV
t:
	m.StepsLeft = b - 1
	A = Fn7215(m, V, W)
	a = m.M
	b = m.StepsLeft
	if T == 47 {
		goto u
	}
	aW = 47
	*(*uint16)(unsafe.Add(a, uint32(A+o))) = uint16(aW)
u:
	m.StepsLeft = b - 1
	aX = Fn7215(m, A+o+U, w)
	a = m.M
	b = m.StepsLeft
	B = A
	goto f
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if P == 0 {
		goto i
	}
	if P == 47 {
		goto v
	}
	Q = 0
w:
	w = l0 + Q
	goto h
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aQ == 0 {
		goto i
	}
	Q = 2
	goto w
r:
	a1 = *(*int32)(unsafe.Add(a, _consts[199]))
	m.StepsLeft = b - 1
	D = Fn7241(m, a1, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		*(*int32)(unsafe.Add(a, _consts[45])) = 48
		f = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = C
	*(*int32)(unsafe.Add(a, _consts[199])) = D
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = a2
	aa = D
	goto s
n:
	m.StepsLeft = b - 1
	a6 = Fn6992(m, f, F, ac, ab)
	a = m.M
	b = m.StepsLeft
	ad = a6
	goto o
p:
	ae = 0
	d = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if d&3 == ae {
		g = d
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 != 0 {
		goto x
	}
	s = d - d
y:
	c = *(*int32)(unsafe.Add(a, _consts[199]))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bd != 46 {
		goto j
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if be != 0 {
		goto j
	}
	ap = 1
	aq = 0
	ar = s + ap
	aG = ar
	aH = ap
	N = aq
	aI = ar
	aJ = aq
z:
	m.StepsLeft = b - 1
	l = Fn7236(m, aG+aJ+1)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	n = E
	goto e
b:
	s = j - d
	goto y
a:
	ag = g + -5
	ah = g + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 4
	aj = ag + ai
	H = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = H
		goto B
	}
	am = aj
	I = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = am + an
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bc != 0 {
		am = ao
		I = I + an
		goto C
	}
	j = ao
	goto b
x:
	p = d + 1
	if p&3 == 0 {
		g = p
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == 0 {
		j = p
		goto b
	}
	q = d + 2
	if q&3 == 0 {
		g = q
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ba == 0 {
		j = q
		goto b
	}
	af = 3
	r = d + af
	if r&af == 0 {
		g = r
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bb == 0 {
		j = r
		goto b
	}
	G = d + 4
	if G&3 != 0 {
		j = G
		goto b
	}
	g = G
	goto a
j:
	as = s + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = 0
	au = base.B2i32(bf != at)
	if c&3 == at {
		h = c
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg != 0 {
		goto D
	}
	aF = c - c
E:
	aG = as + au
	aH = ae
	N = au
	aI = as
	aJ = aF
	goto z
d:
	aF = k - c
	goto E
c:
	aw = h + -5
	ax = h + -4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	az = aw + ay
	K = ax + ay
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = -2139062144
	if (16843008-aA|aA)&aB == aB {
		aw = az
		ax = K
		goto F
	}
	aC = az
	L = K
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bk != 0 {
		aC = aE
		L = L + aD
		goto G
	}
	k = aE
	goto d
D:
	t = c + 1
	if t&3 == 0 {
		h = t
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh == 0 {
		k = t
		goto d
	}
	u = c + 2
	if u&3 == 0 {
		h = u
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bi == 0 {
		k = u
		goto d
	}
	av = 3
	v = c + av
	if v&av == 0 {
		h = v
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bj == 0 {
		k = v
		goto d
	}
	J = c + 4
	if J&3 != 0 {
		k = J
		goto d
	}
	h = J
	goto c
A:
	bl = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bl)
	aK = l + 1
	m.StepsLeft = b - 1
	bm = Fn7214(m, aK, d)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto H
	}
	bn = 47
	*(*uint8)(unsafe.Add(a, uint32(l+aI))) = uint8(bn)
H:
	if aH == 0 {
		m.StepsLeft = b - 1
		bo = Fn7214(m, aK+s+N, c)
		a = m.M
		b = m.StepsLeft
	}
	aL = 0
	bp = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = l
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	if bq != aL {
		m.StepsLeft = b - 1
		Fn7239(m, bp)
		a = m.M
		b = m.StepsLeft
	}
	br = 1
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(br)
	n = aL
	goto e
}
func Fn7103(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s+-1072693248|D != 0 {
		goto h
	}
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if uint32(h) < 1141899264 {
		goto i
	}
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto c
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
e:
	return v
h:
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) != 0 {
		goto j
	}
	switch p {
	default:
		z = l0
	case 2:
		goto k
	case 3:
		goto l
	}
f:
	return z
c:
	v = u
	goto e
i:
	if 1071382527 < uint32(h) {
		goto m
	}
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto a
	}
	u = l0
	goto c
a:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(h) {
		goto n
	}
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto e
m:
	e = base.F64_abs(l0)
	if 1072889855 < uint32(h) {
		goto o
	}
	if 1072037887 < uint32(h) {
		goto p
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto a
o:
	if 1073971199 < uint32(h) {
		goto q
	}
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto a
p:
	a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
	k = 1
	goto a
q:
	a = base.F64_div(float64(-1), e)
	k = 3
	goto a
n:
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[203])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[204])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto r
	}
	K = J
s:
	u = K
	goto c
r:
	K = base.F64_neg(J)
	goto s
j:
	q = s & 2147483647
	if q|D != 0 {
		goto t
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
l:
	return float64(-3.141592653589793)
k:
	return float64(3.141592653589793)
t:
	if q != 2146435072 {
		goto u
	}
	if l == 2146435072 {
		S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[205])))
		return S
	}
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[206])))
	z = V
	goto f
u:
	if l == 2146435072 {
		goto v
	}
	if uint32(l) <= uint32(q+67108864) {
		goto w
	}
v:
	return base.F64_copysign(float64(1.5707963267948966), l0)
w:
	if F == 0 {
		goto x
	}
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto y
	}
x:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if uint32(i) < 1141899264 {
		goto z
	}
	if base.F64_ne(f, f) != 0 {
		x = f
		goto d
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
g:
	o = y
y:
	switch p {
	default:
		z = o
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
d:
	y = x
	goto g
z:
	if 1071382527 < uint32(i) {
		goto D
	}
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto b
	}
	x = f
	goto d
b:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(i) {
		goto E
	}
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto g
D:
	g = base.F64_abs(f)
	if 1072889855 < uint32(i) {
		goto F
	}
	if 1072037887 < uint32(i) {
		goto G
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto b
F:
	if 1073971199 < uint32(i) {
		goto H
	}
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto b
G:
	c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
	n = 1
	goto b
H:
	c = base.F64_div(float64(-1), g)
	n = 3
	goto b
E:
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[203])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[204])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto I
	}
	P = O
J:
	x = P
	goto d
I:
	P = base.F64_neg(O)
	goto J
C:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
B:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
A:
	return base.F64_neg(o)
}
func Fn7144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, e, x, g, y, ak, k, o, al, z, A, B, p, C, q, D int32
	var E, l, F, am, G, H, an, c, r, I, J, ao, K, s, t, L int32
	var N, ap, O, P, aq, h, Q, ar, R, as, S, at, f, T, n, au int32
	var U, d, av, i, V, aw, W, X, Y, ax, j, Z, aa, ay, az, u int32
	var aA, ab, ac, v, w int32
	var ad, ae, af, ag, ah, ai int64
	aj = m.G0
	e = aj - 32
	m.G0 = e
	x = 8515888
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	y = 4
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	if ak == g&255 {
		C = x
		q = y
		goto i
	}
	k = x
	o = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	z = al ^ g&255*16843009
	A = -2139062144
	if (16843008-z|z)&A != A {
		D = k
		E = o
		goto k
	}
	B = k + 4
	p = o + -4
	if 3 < uint32(p) {
		k = B
		o = p
		goto j
	}
	C = B
	q = p
i:
	if q == 0 {
		goto e
	}
	D = C
	E = q
k:
	l = D
	F = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am != g&255 {
		goto m
	}
	H = l
n:
	if H != 0 {
		goto o
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
	w = an
f:
	m.G0 = e + 32
	m.StepsLeft = b
	return w
o:
	m.StepsLeft = b - 1
	c = Fn7236(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto p
	}
	w = 0
	goto f
e:
	H = 0
	goto n
m:
	G = F + -1
	if G != 0 {
		l = l + 1
		F = G
		goto l
	}
	goto e
p:
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	I = 43
	m.StepsLeft = b - 1
	J = Fn7212(m, l1, I)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao == I {
		goto q
	}
	K = r
r:
	if K != 0 {
		t = r
		goto s
	}
	if g == 114 {
		goto t
	}
	s = 4
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = s
s:
	L = 101
	m.StepsLeft = b - 1
	N = Fn7212(m, l1, L)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap == L {
		goto v
	}
	O = 0
w:
	if O == 0 {
		S = g
		goto x
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	aq = m.G0
	h = aq - 32
	m.G0 = h
	switch P {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
a:
	m.G0 = h + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	S = as
x:
	if S&255 != 97 {
		Y = t
		goto A
	}
	at = m.G0
	f = at - 32
	m.G0 = f
	switch int32(2) {
	case 0:
		d = 3
		goto c
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
g:
	d = -1
c:
	m.G0 = f + 32
	if d&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d | 1
	av = m.G0
	i = av - 32
	m.G0 = i
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto F
	case 3:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
b:
	m.G0 = i + 32
E:
	X = t | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	Y = X
A:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if Y&8 != 0 {
		goto h
	}
	ax = m.G0
	j = ax - 32
	m.G0 = j
	m.StepsLeft = b - 1
	Z = Fn6952(m, l0, j+8)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		u = Z
		goto d
	}
	aa = 59
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ay != 2 {
		u = aa
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if az&36 != 0 {
		u = aa
		goto d
	}
	ab = 1
H:
	m.G0 = j + 32
	if ab == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	m.StepsLeft = b - 1
	ac = Fn7178(m)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	if v == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = c
I:
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	m.StepsLeft = b - 1
	Fn7179(m)
	a = m.M
	b = m.StepsLeft
	w = c
	goto f
q:
	K = J
	goto r
t:
	s = 8
	goto u
v:
	O = N
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e + 20
	ar = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	R = Fn6953(m, l0, ar&4095)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto J
	}
	goto a
y:
	m.StepsLeft = b - 1
	Q = Fn6952(m, l0, h+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		*(*int32)(unsafe.Add(a, _consts[45])) = Q
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(h)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto K
	}
	if ae == 0 {
		goto a
	}
	goto a
K:
	if ae == 0 {
		goto a
	}
	goto a
J:
	*(*int32)(unsafe.Add(a, _consts[45])) = R
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	au = *(*int32)(unsafe.Add(a, 0))
	m.StepsLeft = b - 1
	U = Fn6953(m, l0, au&4095)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto L
	}
	d = 0
	goto c
C:
	m.StepsLeft = b - 1
	T = Fn6952(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = T
	goto g
B:
	d = 0
	goto c
M:
	af = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ag = af & 64
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if af&16386 == 0 {
		goto N
	}
	if ag == 0 {
		goto O
	}
	d = n | 335544320
	goto c
N:
	if ag == 0 {
		goto P
	}
	d = n | 268435456
	goto c
O:
	d = n | 67108864
	goto c
P:
	d = n | 134217728
	goto c
L:
	*(*int32)(unsafe.Add(a, _consts[45])) = U
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e + 4
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	W = Fn6953(m, l0, aw&4095)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto Q
	}
	goto b
F:
	m.StepsLeft = b - 1
	V = Fn6952(m, l0, i+8)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		*(*int32)(unsafe.Add(a, _consts[45])) = V
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ai = ah & 64
	if ah&16386 == 0 {
		goto R
	}
	if ai == 0 {
		goto b
	}
	goto b
R:
	if ai == 0 {
		goto b
	}
	goto b
Q:
	*(*int32)(unsafe.Add(a, _consts[45])) = W
	goto b
d:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = u
	ab = aA
	goto H
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, h, n, o, p, B, q, r, s, i, j, t, u, v int32
	var d, w, x, k, e, y, z, C, l, A int32
	if l3 != 0 {
		goto d
	}
	c = 28037144
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != 0 {
		goto f
	}
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	c = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b
	return -2
b:
	m.StepsLeft = b
	return l
a:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = 25
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	l = -1
	goto b
f:
	if l2 == 0 {
		l = -2
		goto b
	}
	if f == 0 {
		goto g
	}
	i = l1
	j = f
	t = l2
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(uint32(u) >> 3)
	if 7 < uint32(v+-16|(j>>26+v)) {
		goto a
	}
	d = t + -1
	w = j
	x = u
	k = i + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = x&255 + -128 | w<<6
	if e < 0 {
		goto j
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if l0 == y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
k:
	m.StepsLeft = b
	return l2 - d
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.I32_extend8_s(g)
	if h < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
m:
	m.StepsLeft = b
	return base.B2i32(h != 0)
l:
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if n != 0 {
		p = n
		goto n
	}
	o = 28034768
	*(*int32)(unsafe.Add(a, _consts[41])) = o
	p = o
n:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B != 0 {
		goto o
	}
	if l0 == 0 {
		l = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & 57343
	m.StepsLeft = b
	return 1
o:
	q = g + -194
	if 50 < uint32(q) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[208])))
	s = l2 + -1
	if s == 0 {
		A = r
		goto c
	}
	i = l1 + 1
	j = r
	t = s
	goto h
j:
	if d == 0 {
		A = e
		goto c
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if z < -64 {
		d = d + -1
		w = e
		x = z
		k = k + 1
		goto i
	}
	goto a
	goto a
}
