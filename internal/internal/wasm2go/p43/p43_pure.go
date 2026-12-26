package p43

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p37"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, d, D, E, e, F, G, H, I, J, j, K, L, N, k int32
	var l, O, n, P, Q, R, S, T, U, V, o, g, W, X, p, q int32
	var f, h, Y, r, Z, aa, ab, ac, s, t, c, ad, i, ae, af, u int32
	var v, ag, w, x, ah, ai, y, z, aj, A, ak int32
	var al int64
	_, _, _ = I, R, U
	m.StepsLeft = b - 1
	B = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	d = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l1, B, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	e = E - 16
	m.G0 = e
	if l2 != 0 {
		goto f
	}
	o = 104
g:
	g = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	p = X<<(uint(g)%32)&8 ^ 24
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	f = W + p*(q-g)
	h = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		s = g
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Y != 0 {
		goto i
	}
j:
	f = f + (0 - p)
	h = h - 1
	goto h
a:
	m.StepsLeft = b
	return
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if F != 6 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if H&64 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn4751(m, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 2 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L+j)))
	k = N + 12
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto l
	}
	n = 262
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 4 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	U = Fn4539(m, l, T, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	o = 128
	goto g
d:
	k = l0 + 312
	goto k
l:
	n = 6
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	R = Fn4550(m, l, Q, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 11
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4928(m, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	i = 64
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1028
	*(*int64)(unsafe.Add(a, uint32(c))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af&i != 0 {
		goto q
	}
	u = 262
r:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = u
	if ae&64 != 0 {
		goto s
	}
	v = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	if l2 != 0 {
		goto u
	}
	w = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	x = Fn783(m, l0, d, e, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 64
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ai | y
	m.G0 = e + 16
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&y != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	if z&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	goto p
x:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	s = ac + 1
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if Z&64 != 0 {
		goto x
	}
	goto j
q:
	u = 6
	goto r
s:
	v = 6
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ag
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = al
	w = c + 104
	goto v
w:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, d, N, O, u, v, w, x, y, o, p, z, P, A, k int32
	var Q, l, B, f, e, i, n, R, C, S, D, g, T, U, E, j int32
	var F, V, G, W, q, H, X, Y, r, s, Z, aa, ab, ac, I, ad int32
	var ae, J, K, af, ag, ah, t, c int32
	var ai, aj, ak, al int64
	h = 0
	L = m.G0
	d = L - 32
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(N) < uint32(O) {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 4096
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if w&v != 0 {
		goto h
	}
	x = 1
i:
	if x == 0 {
		c = h
		goto a
	}
	y = 16384
	o = u & y
	p = w & y
	if p != 0 {
		goto j
	}
	z = 1
k:
	if z == 0 {
		c = h
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	A = 14
	k = P + int32(uint32(p)>>(uint(A)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Q + int32(uint32(o)>>(uint(A)%32))
	if uint32(l) < uint32(k) {
		goto l
	}
	B = l
m:
	f = h
	e = 2
	i = h
	n = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != B {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if Z&32 == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aa&32 == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = 16
	ak = *(*int64)(unsafe.Add(a, uint32(ae-J)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(ad-J)))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	m.StepsLeft = b - 1
	K = Fn348(m, l1, d+8, l3, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	switch K {
	case 0:
		goto q
	default:
		c = K
	case 2:
		goto c
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
h:
	x = u & v
	goto i
j:
	z = o
	goto k
l:
	B = k
	goto m
b:
	c = t
	goto a
o:
	if uint32(i) < uint32(k) {
		goto r
	}
	C = 0
	if p == C {
		g = C
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	D = 20
	g = S + k*D - D
e:
	if uint32(i) < uint32(l) {
		goto s
	}
	if o == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = 20
	j = U + l*E - E
u:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	if j == 0 {
		c = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(F&33554431 == 0)|base.B2i32(F&262143 == 1022) != 0 {
		q = e
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V&33554431 == 0 {
		c = f
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	m.StepsLeft = b - 1
	G = Fn348(m, l3, d+24, l1, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	switch G {
	case 0:
		c = G
		goto a
	default:
	case 2:
		q = e
		goto g
	}
	q = -1
g:
	H = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if (X^Y)&100663296 != 0 {
		c = H
		goto a
	}
	r = H
	s = q
f:
	f = r
	e = s
	i = i + 1
	n = n + 20
	goto n
r:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = R + n
	goto e
t:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	t = f
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = T + n
	goto u
d:
	m.StepsLeft = b
	return 0
c:
	t = e
	goto b
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab-9))))
	if ac&32 == 0 {
		t = f
		goto b
	}
	if e == 2 {
		goto v
	}
	I = e
w:
	c = I
	goto a
v:
	I = 1
	goto w
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(ag-12)))
	c = int32(uint32(ah)>>29) & 1
	goto a
}
func Fn432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, q, r, h, e, d, s, t, u, v, w, x, y, z int32
	var A, f, B, i, j, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y int32
	var k, l, n, o, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	g = m.G0
	c = g + -64
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = m.G0
	h = 16
	e = r - h
	m.G0 = e
	d = g + -56
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	A = m.G0
	f = A - h
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	i = Fn10427(m, B, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	l = *(*int64)(unsafe.Add(a, uint32(f)+8))
	n = 1000000000
	o = base.I64_div_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	Z = l - o*n
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(Z)
d:
	m.G0 = f + 16
	aa = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa + ab*1000000000 - ac
	ad = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	j = 16
	m.G0 = e + j
	m.StepsLeft = b - 1
	C = Fn4508(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8527346, 7, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8581714, 9, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	Fn723(m, l1, 8510078, 4, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8441476, 4, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8582646, 9, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8574758, 9, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8532263, 11, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8431391, 5, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8551449, 16, base.F64_div(base.F64_convert_i64_u(ag), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8551415, 14, base.F64_div(base.F64_convert_i64_u(ah), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8551399, 15, base.F64_div(base.F64_convert_i64_u(ai), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn724(m, l1, 8551466, 9, base.F64_div(base.F64_convert_i64_u(aj), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[11])) = i
	goto d
}
func Fn442(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, an, d, H, ao, y, ap, aq, I, J, ar, f, as, K, L, N int32
	var at, O, P, Q, R, S, T, U, au, n, av, aw, ax, V, W, X int32
	var c, e, o, ay, Y, p, z, q, az, Z, r, A, s, aA, B, t int32
	var C, u, aB, aa, ab, g, h, k, aC, v, D, aD, ac, ad, ae, af int32
	var E, ag, F, i, j, w, ah, aE, ai, aj, x, aF, aG, aH, aI, aJ int32
	var aK, ak, aL, aM, aN, aO, al, aP, G, aQ, aR, aS, aT, aU, am int32
	l = 0
	an = m.G0
	d = an - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H&-2 != 2 {
		goto k
	}
	y = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 6 {
		goto l
	}
	I = 1
	m.StepsLeft = b - 1
	J = Fn689(m, y, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J != 0 {
		f = J
		goto g
	}
	O = y
	P = I
	Q = 4
m:
	R = O
	S = P
	T = Q
	U = 9
n:
	m.StepsLeft = b - 1
	Fn672(m, U, S, 0, T, R)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av == 3 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(V) < 2 {
		goto f
	}
	W = f + 16
	X = V + W
	c = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X-2) < uint32(c) {
		goto f
	}
	e = X - 1 - c
	o = 0
	if base.B2i32(c&3 == o)|base.B2i32(e == o) == o {
		goto r
	}
	g = c
	h = e
	k = base.B2i32(e != o)
e:
	if k == 0 {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(58 == aC)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	ag = g
	F = h
t:
	if F == 0 {
		goto h
	}
	i = ag
	j = F
c:
	w = i
	ah = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 58 == aE {
		goto v
	}
	ai = 1
	aj = ah - ai
	if aj != 0 {
		w = w + ai
		ah = aj
		goto u
	}
h:
	x = 0
w:
	if x == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if aF != 58 {
		c = x + 1
		goto q
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8418789, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
x:
	n = base.B2i32(N != 0)
	goto d
y:
	n = 0
	goto d
k:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		R = l
		S = l
		T = l
		U = 1
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	if H == 2 {
		n = l
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch as - 2 {
	case 0:
		goto y
	case 1:
		n = 1
		goto d
	default:
	}
	K = 3
	L = l0 + 80
	m.StepsLeft = b - 1
	N = Fn693(m, L, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if N != 2 {
		goto x
	}
	O = L
	P = K
	Q = 2
	goto m
l:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	f = aq
	goto g
o:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8393654, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	if ax != 0 {
		goto b
	}
	goto p
f:
	if n != 0 {
		goto z
	}
A:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ != 7 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if aK == 0 {
		goto i
	}
	ak = l0 - -64
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	aM = Fn443(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn444(m, d, ak)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2147483392
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aR&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	m.StepsLeft = b - 1
	aT = Fn403(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto D
	}
	am = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	goto b
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay == 58 {
		goto F
	}
	Y = 1
	p = e - Y
	z = 0
	q = c + Y
	if base.B2i32(q&3 == z)|base.B2i32(p == z) != 0 {
		g = q
		h = p
		k = base.B2i32(p != z)
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 58 {
		i = q
		j = p
		goto c
	}
	Z = 2
	r = e - Z
	A = 0
	s = c + Z
	if base.B2i32(s&3 == A)|base.B2i32(r == A) != 0 {
		g = s
		h = r
		k = base.B2i32(r != A)
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 58 {
		i = s
		j = r
		goto c
	}
	B = 3
	t = e - B
	C = 0
	u = c + B
	if base.B2i32(u&B == C)|base.B2i32(t == C) != 0 {
		g = u
		h = t
		k = base.B2i32(t != C)
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB == 58 {
		i = u
		j = t
		goto c
	}
	aa = 4
	ab = e - aa
	g = c + aa
	h = ab
	k = base.B2i32(ab != 0)
	goto e
F:
	i = c
	j = e
	goto c
s:
	v = g
	D = h
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = aD ^ 976894522
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		i = v
		j = D
		goto c
	}
	ae = 4
	af = v + ae
	E = D - ae
	if 3 < uint32(E) {
		v = af
		D = E
		goto G
	}
	ag = af
	F = E
	goto t
v:
	x = w
	goto w
z:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8679214, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	if aI != 0 {
		goto b
	}
	goto A
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if al&65280 == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
	goto j
B:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
	goto C
D:
	am = 3
	goto E
}
func Fn497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, I, c, p, q, J, r, K, e, s, f, L, t, N, u, O int32
	var P, v, Q, R, d, g, S, T, w, U, V, x, W, y, h, X int32
	var z, Y, A, Z, aa, ab, i, ac, ad, B, ae, C, j, af, D, ag int32
	var k, ah, ai, aj, l, ak, E, F, al, n, G, am, an, ao, ap, aq int32
	var ar, as, H, at, au, av int32
	o = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	if base.B2i32(l0 == o)|base.B2i32(l1 == o) != 0 {
		goto a
	}
	if l0 == l1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(p == 12621836)|base.B2i32(p == 12622168) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 12621836 {
		goto c
	}
	if q != 12622168 {
		goto g
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&-1008 == 0 {
		goto e
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4369(m, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn4630(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	e = c + 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if s != f {
		goto i
	}
	u = f
j:
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+104))
	m.StepsLeft = b - 1
	v = Fn793(m, u, l1, P, 1, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	d = v
	g = base.B2i32(R != 10)
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 8 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == U {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if y != h {
		goto n
	}
	A = h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	m.StepsLeft = b - 1
	i = Fn793(m, A, Z, ab, 1, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ad == 10 {
		goto p
	}
	B = i
q:
	d = B
	g = 1
	goto f
i:
	m.StepsLeft = b - 1
	L = Fn4717(m, s, f)
	a = m.M
	b = m.StepsLeft
	if L&1 != 0 {
		goto r
	}
	t = 12621812
s:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N
	goto j
r:
	t = 12621688
	goto s
b:
	m.StepsLeft = b
	return
p:
	d = i
	g = 0
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	if C != j {
		goto t
	}
	k = j
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	m.StepsLeft = b - 1
	l = Fn793(m, k, ah, aj, 1, c+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E == 10 {
		goto v
	}
	n = l
	G = E
w:
	if G == 1 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if ar != l1 {
		e = n
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at&-1008 != 0 {
		goto a
	}
	goto e
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	B = S + 8
	goto q
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if x == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W&-1008 == 0 {
		goto e
	}
	goto a
n:
	m.StepsLeft = b - 1
	X = Fn4717(m, y, h)
	a = m.M
	b = m.StepsLeft
	if X&1 != 0 {
		goto y
	}
	z = 12621812
z:
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y
	goto o
y:
	z = 12621688
	goto z
t:
	m.StepsLeft = b - 1
	af = Fn4717(m, C, j)
	a = m.M
	b = m.StepsLeft
	if af&1 != 0 {
		goto A
	}
	D = 12621812
B:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	k = ag
	goto u
A:
	D = 12621688
	goto B
v:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	n = F + 8
	G = al
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+104))
	m.StepsLeft = b - 1
	Fn784(m, k, am, ao, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq - 1
	goto a
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, O, P, Q, w, R, x, S, y, z, T, e, A, B, U int32
	var V, n, o, C, W, X, f, Y, Z, aa, d, ab, p, ac, D, ad int32
	var E, ae, af, F, q, G, c, H, g, h, ag, i, I, J, ah, ai int32
	var K, L, aj, ak, r, j, al, s, am, N, an, k, ao, ap, t, aq int32
	var ar int32
	var l int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn549(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		t = -1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	w = Q
j:
	if w&255 != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto e
	}
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(S)
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y < 0 {
		goto l
	}
	z = y
m:
	T = m.G0
	e = T - 32
	m.G0 = e
	m.StepsLeft = b - 1
	A = Fn10428(m, z, e+8)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		n = A
		goto c
	}
	B = 59
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 2 {
		n = B
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if V&36 != 0 {
		n = B
		goto c
	}
	o = 1
n:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 248
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 249
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 250
	C = o
o:
	if C != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch f + 1 {
	case 0:
		t = f
		goto b
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	Z = Fn4981(m, 1, f, 32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	d = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	p = Fn554(m, l0, d+ab, f-d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < p {
		d = p + d
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= p {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return -1
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return t
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	t = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
i:
	w = v
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = R
	goto o
l:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8
	z = -1
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[11])) = n
	o = 0
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if r == 0 {
		goto s
	}
	N = j
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = N + an
	l = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(k))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	goto g
f:
	E = 4096
	m.StepsLeft = b - 1
	ae = Fn4970(m, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	q = ae
	G = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	c = F
	H = q
	g = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn554(m, l0, c+H, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h <= 0 {
		goto w
	}
	i = c + h
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = g - h
	if J != 0 {
		c = i
		H = I
		g = J
		goto v
	}
	m.StepsLeft = b - 1
	ah = Fn4983(m, I, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = i
	q = ah
	G = i
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	r = d
	j = D
	goto d
w:
	if h < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 0)|base.B2i32(31 < uint32(g)) != 0 {
		r = c
		j = K
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn4983(m, K, c, 1, 32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = ak
	j = L
	goto d
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4979(m, al, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	N = s
	goto t
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aa, c, i, D, d, j, f, E, k, g, F, G, e, l, H int32
	var h, I, n, ab, o, ac, ad, J, ae, K, L, N, af, O, p, ag int32
	var q, ah, ai, P, aj, Q, R, S, ak, al, am, an, r, T, s, ao int32
	var t, ap, aq, U, ar, V, W, X, as, at, au, u, av, v, aw, w int32
	var ax, ay, az, x, Y, aA, aB, aC, y, aD, z, aE, A, aF, aG, aH int32
	var B, Z, aI, aJ int32
	_, _, _, _, _ = ac, ah, ap, ax, aF
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if C != 256 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn606(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aw) {
		x = v
		Y = u
		goto f
	}
	w = v
g:
	m.StepsLeft = b - 1
	ax = Fn5011(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w
	Y = az
f:
	aA = 123
	*(*uint8)(unsafe.Add(a, uint32(x+Y+15))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = x
	m.StepsLeft = b - 1
	Fn615(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aE) {
		B = z
		Z = y
		goto i
	}
	A = z
j:
	m.StepsLeft = b - 1
	aF = Fn5011(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = A
	Z = aH
i:
	aI = 125
	*(*uint8)(unsafe.Add(a, uint32(B+Z+15))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = B
	m.StepsLeft = b
	return
d:
	if C != 64 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aa != 6 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = i + 16
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = 0
	if d == j {
		h = j
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = 255
	if base.B2i32(base.B2i32(f == 95)|base.B2i32(126 < uint32(f))|base.B2i32(229 < uint32((f-91)&E)) == 0)&base.B2i32(uint32((f-123)&E) < 230) != 0 {
		h = j
		goto b
	}
	k = i + 17
	g = d - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = base.B2i32(g == 0)
	if g == 0 {
		h = F
		goto b
	}
	G = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 255
	H = 229
	if base.B2i32(126 < uint32(e))|base.B2i32(245 < uint32((e-58)&l))|base.B2i32(e == 95)|(base.B2i32(uint32(H) < uint32((e-91)&l))|base.B2i32(uint32(H) < uint32((e-123)&l))) != 0 {
		k = k + G
		g = g - G
		goto k
	}
	h = F
b:
	if h != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = O + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ag) {
		Q = p
		R = c
		S = O
		goto n
	}
	q = p
o:
	m.StepsLeft = b - 1
	ah = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = q
	R = P
	S = aj
n:
	ak = 10107
	*(*uint16)(unsafe.Add(a, uint32(R+S)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = Q
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn628(m, l0, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = T + 2
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(ao) {
		V = r
		W = s
		X = T
		goto q
	}
	t = s
r:
	m.StepsLeft = b - 1
	ap = Fn5011(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U
	W = t
	X = ar
q:
	as = 32039
	*(*uint16)(unsafe.Add(a, uint32(V+X)+16)) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = W
	m.StepsLeft = b
	return
l:
	if c != 0 {
		goto s
	}
	o = d
t:
	m.StepsLeft = b - 1
	ac = Fn5011(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = o
	L = J
	N = ae
u:
	if d != 0 {
		goto v
	}
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = K
	m.StepsLeft = b
	return
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = I + d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ab) {
		K = n
		L = c
		N = I
		goto u
	}
	o = n
	goto t
a:
	m.StepsLeft = b
	return
v:
	base.MemoryCopy(m, L+N+16, D, d)
	goto w
m:
	q = 2
	goto o
p:
	t = 2
	goto r
e:
	w = 1
	goto g
h:
	A = 1
	goto j
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, b, y, z, R, g, S, T, d, n, U, h, V, A, W int32
	var e, B, o, C, X, p, Y, q, Z, f, aa, ab, ac, D, E, i int32
	var ad, r, ae, af, F, s int32
	var G, ag, ah, ai, aj, H, ak, al, t, am, an, j, u, I, J, ao int64
	var ap, K, L, N, v, O, aq, P, k, w, x int64
	_, _, _, _ = R, U, aa, ad
	l = 0
	G = 0
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	m.StepsLeft = c - 1
	y = Fn10411(m, l0, 3, b+32)
	a = m.M
	c = m.StepsLeft
	z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y | z
	m.StepsLeft = c - 1
	R = Fn10411(m, l0, z, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = 52
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if l4 != 0 {
		goto g
	}
h:
	if g != 26 {
		goto i
	}
	if l1 != 0 {
		s = l
		goto c
	}
	if l2 != 0 {
		goto j
	}
	j = G
	u = G
	h = 0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = 12291
	A = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	B = -1
	if h == A {
		o = B
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2147482 < uint64(I) {
		o = B
		goto d
	}
	J = 1000
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ap = base.I64_div_s(ao, J)
	o = base.I32_wrap_i64(I*J + ap)
d:
	m.StepsLeft = c - 1
	C = Fn10412(m, e+8, 1, o)
	a = m.M
	c = m.StepsLeft
	X = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	m.G0 = e + 16
	if 0 < C {
		goto k
	}
	p = C
l:
	if p < 0 {
		goto m
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	ac = m.G0
	D = 32
	E = ac - D
	m.G0 = E
	*(*int32)(unsafe.Add(a, _consts[11])) = 50
	m.G0 = E + D
	i = -1
b:
	if l1 == 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l4 != 0 {
		goto q
	}
r:
	if r == 0 {
		s = i
		goto c
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ae = Fn820(m, r)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto s
	}
	F = ae
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
e:
	s = -1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	goto h
i:
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	S = Fn820(m, g)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		F = S
		goto t
	}
s:
	m.StepsLeft = c
	return 0
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	d = b + 56
	n = b + 72
	m.StepsLeft = c - 1
	U = Fn10417(m, d)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	H = ai + aj
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	t = ak + al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	if 1000000 <= t {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(b)+64))
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	j = an
	u = am
	h = n
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = H + 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t - 1000000
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
k:
	p = X
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	if Y != 27 {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	q = b + 40
	Z = m.G0
	f = Z - 16
	m.G0 = f
	if q != 0 {
		goto x
	}
y:
	m.G0 = f + 16
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if j == v {
		goto z
	}
	if j <= v {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = aq
A:
	k = u - P
	if k < 0 {
		goto B
	}
	w = k
C:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = j + k>>63 - v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	if 0 <= x {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w - 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x + 1
	goto a
w:
	i = -1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = c - 1
	aa = Fn10427(m, 0, 1000, f+8)
	a = m.M
	c = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = 1000000000
	N = base.I64_div_u_s(K, L)
	*(*int64)(unsafe.Add(a, uint32(q))) = N
	ab = base.I32_div_u_s(base.I32_wrap_i64(K-N*L), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ab)
	goto y
z:
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if O < u {
		P = O
		goto A
	}
	goto f
B:
	w = k + 1000000
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	m.StepsLeft = c - 1
	ad = Fn10411(m, l0, 4, b)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto r
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, c, o, b, g, C, p, q, r, e, D, h, E, F, f, G int32
	var s, t, u, v, H, I, k, w, x, y, i, j, J, z, K, A int32
	var L, N, B, O, P, Q, l int32
	n = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 != 0 {
		l = n
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o&4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	p = g
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = q & 64
	e = l2 + p
	if uint32(g) < uint32(e) {
		goto h
	}
	if r == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	z = j + 16
	if i != 0 {
		goto k
	}
l:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(K)
	A = j
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
c:
	if l2 == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(B+O)+16)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + l2
	l = l2
a:
	m.StepsLeft = d
	return l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = C
	goto g
h:
	if r != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto d
	}
	m.StepsLeft = d - 1
	h = Fn4995(m, b, 1, e, 24)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if h == 0 {
		l = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F & -513
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(w) <= uint32(g) {
		goto c
	}
	x = w - g
	if x == 0 {
		goto c
	}
	base.MemoryFill(m, k+g+16, int32(0), x)
	goto c
d:
	m.StepsLeft = d - 1
	f = Fn4990(m, e&-8+24)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if f == 0 {
		l = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(s) {
		goto q
	}
	t = s
r:
	u = t + 1
	if u != 0 {
		goto s
	}
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		k = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	k = f
	goto e
b:
	m.StepsLeft = d
	return 0
q:
	t = e
	goto r
s:
	v = 16
	base.MemoryCopy(m, f+v, b+v, u)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q & -577
	A = b
	goto m
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(y) < 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y - 1
	goto j
k:
	base.MemoryCopy(m, z, b+16, i)
	goto l
n:
	m.StepsLeft = d
	return 0
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, L+N+16, l1, l2)
	goto p
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, b, d, F, g, s, k, t, G, l, H, u, I, n, o int32
	var v, e, h, w, J, p, K, x, q, L, y, N, f, z, O, P int32
	var i, A, Q, R, B, S, T, C, j int32
	var D int64
	r = 0
	E = m.G0
	b = E - 4112
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn10596(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if uint32(d-4095) <= 4294963201 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 47 {
		goto g
	}
	o = 1
	v = d + o
	if v == 0 {
		e = d
		h = o
		goto a
	}
	base.MemoryCopy(m, b+16, l1, v)
	e = d
	h = o
a:
	if l2 == 2 {
		p = 0
		goto c
	}
	w = 0
	if e == w {
		p = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+15))))
	p = base.B2i32(J == 47)
c:
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	if K != 0 {
		goto h
	}
	D = -1
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	x = 0
	m.StepsLeft = c - 1
	q = Fn1418(m, b+16, h, e, b+12, b, l2, x, x)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if q == -1 {
		goto j
	}
	y = 0
	if h|base.B2i32(q != y) == y {
		goto k
	}
	f = q
l:
	if base.B2i32(f == 0)|(p^1) != 0 {
		i = f
		goto e
	}
	z = b + 16 + f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	if O == 47 {
		i = f
		goto e
	}
	if 4094 < uint32(f) {
		j = -1
		goto b
	}
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	i = f + 1
e:
	A = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	B = Fn4979(m, R, i+1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = T + 1
	if C != 0 {
		goto m
	}
n:
	j = 0
b:
	m.G0 = b + 4112
	m.StepsLeft = c
	return j
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 28
	j = 1
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto o
	}
	k = 1
	t = d + g
	if uint32(t+k) <= 4094 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 37
	j = k
	goto b
o:
	s = d + 1
	if s != 0 {
		goto q
	}
r:
	e = d
	h = r
	goto a
q:
	base.MemoryCopy(m, b+16, l1, s)
	goto r
p:
	if g != 0 {
		goto s
	}
t:
	l = b + 16 + g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if H == 47 {
		goto u
	}
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	n = d + 1
	if n != 0 {
		goto v
	}
w:
	e = n + g
	h = k
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b+16, G, g)
	goto t
u:
	u = d + 1
	if u != 0 {
		goto x
	}
y:
	e = t
	h = k
	goto a
x:
	base.MemoryCopy(m, l, l1, u)
	goto y
v:
	base.MemoryCopy(m, l+1, l1, n)
	goto w
h:
	D = 0
	goto i
d:
	m.StepsLeft = c
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	j = 1
	goto b
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	f = 1
	goto l
m:
	base.MemoryCopy(m, B, A, C)
	goto n
}
func Fn1516(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var i, F, e, f, c, j, k, G, r, s, t, l, u, v, w, H int32
	var x, I, y, g, h, z, J, A, B, K, d, n, o, p, C, D int32
	var q, L, E, N int32
	i = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == i {
		e = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = l0 + e
			if e == 908 {
				break
			}
			w = f + 8
			H = *(*int32)(unsafe.Add(a, uint32(f+1596)))
			x = *(*int32)(unsafe.Add(a, uint32(f+12)))
			I = *(*int32)(unsafe.Add(a, uint32(w)))
			y = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = H ^ int32(uint32(x&2147483646|I&-2147483648)>>(uint(y)%32)) ^ (0-x&y)&-1727483681
			e = e + 4
			continue
			break
		}
		c = f + 12
		j = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = c - 4
			G = *(*int32)(unsafe.Add(a, uint32(k)))
			r = G & -2147483648
			s = *(*int32)(unsafe.Add(a, uint32(c-912)))
			if j != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				l = 1
				*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(r|t&2147483646)>>(uint(l)%32)) ^ (0-t&l)&-1727483681 ^ s
				c = c + 4
				j = j + l
				continue
			}
			break
			break
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		v = 1
		*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(u&2147483646|r)>>(uint(v)%32)) ^ (0-u&v)&-1727483681 ^ s
	} else {
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g != 908 {
				z = h + 8
				J = *(*int32)(unsafe.Add(a, uint32(h+1596)))
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = 1
				K = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(z))) = J ^ (0-A&B)&-1727483681 ^ int32(uint32(K&2147483646|A&-2147483648)>>(uint(B)%32))
				g = g + 4
				continue
			}
			break
			break
		}
		d = h + 12
		n = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = d - 4
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			C = p & -2147483648
			D = *(*int32)(unsafe.Add(a, uint32(d-912)))
			if n != 0 {
				q = 1
				L = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&q)&-1727483681 ^ int32(uint32(L&2147483646|C)>>(uint(q)%32)) ^ D
				d = d + 4
				n = n + q
				continue
			}
			break
			break
		}
		E = 1
		N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&E)&-1727483681 ^ int32(uint32(N&2147483646|C)>>(uint(E)%32)) ^ D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, D, bk, ac, bl, bm, bn, aB, bo, E, aC, bp, bq, F, h int32
	var G, br, ad, bs, bt, bu, aD, bv, aE, bw, bx, ae, w, aF, x, g int32
	var e, d, p, H, by, I, af, J, bz, K, ag, L, bA, aG, N, ah int32
	var O, bB, aH, j, k, y, aI, bC, P, ai, bD, aJ, aK, aL, aM, aj int32
	var aN, ak, q, r, Q, aO, bE, aP, aQ, aR, al, aS, aT, aU, aV, bF int32
	var f, s, i, R, bG, aW, S, am, T, bH, aX, U, an, V, bI, ao int32
	var W, ap, X, bJ, aY, aZ, l, n, z, a0, bK, Y, aq, bL, a1, a2 int32
	var a3, a4, ar, a5, as, t, u, Z, a6, bM, a7, a8, v, bN, at, au int32
	var av, a9, ba, bb, aw, bc, ax, bO, A, aa, ab, ay, bP, bd, be, o int32
	var B, bQ, bR, bS, bT, bf, C, bg, az, bh, bi, bU, aA, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		F = l1
		h = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ac&65280 != 0 {
		goto p
	}
	aB = ac
q:
	if aB&255 == 6 {
		goto r
	}
	E = c + 16
	m.StepsLeft = b - 1
	aC = Fn702(m, E, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aC != 0 {
		F = E
		h = aC
		goto g
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = E
	bi = l2
s:
	m.StepsLeft = b - 1
	Fn4647(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = bi
t:
	if aA == c {
		goto u
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		ae = l2
		w = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ad&65280 != 0 {
		goto v
	}
	aD = ad
w:
	if aD&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE != 0 {
		ae = c
		w = aE
		goto h
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = c
y:
	if F != c+16 {
		aA = az
		goto t
	}
	bh = F
	bi = az
	goto s
p:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aB = bn
	goto q
r:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aF = 16
	x = w + aF
	g = h + aF
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		C = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto B
v:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aD = bu
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = c
	w = bv
	goto h
b:
	if C != 0 {
		goto D
	}
	bg = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	az = ae
	goto y
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto F
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto l
	}
	aI = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aI == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto G
	}
	aN = j
	ak = k
H:
	if ak == 0 {
		goto l
	}
	q = aN
	r = ak
c:
	Q = q
	aO = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto J
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
l:
	aR = 0
K:
	C = aR
	goto b
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto L
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto c
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto c
	}
	aG = 3
	N = e - aG
	ah = 0
	O = h + 19
	if base.B2i32(O&aG == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto c
	}
	aH = e - 4
	j = h + 20
	k = aH
	y = base.B2i32(aH != 0)
	goto e
L:
	q = g
	r = e
	goto c
G:
	P = j
	ai = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = bD ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		q = P
		r = ai
		goto c
	}
	aL = 4
	aM = P + aL
	aj = ai - aL
	if 3 < uint32(aj) {
		P = aM
		ai = aj
		goto M
	}
	aN = aM
	ak = aj
	goto H
J:
	aR = Q
	goto K
i:
	C = 0
	goto b
A:
	aS = d - 2
	aT = al - d
	aU = 1
	aV = d - aU
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aV))))
	f = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(f) {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aT + aU - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto O
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto m
	}
	a0 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a0 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto P
	}
	a5 = l
	as = n
Q:
	if as == 0 {
		goto m
	}
	t = a5
	u = as
d:
	Z = t
	a6 = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Z = Z + a7
		a6 = a8
		goto R
	}
m:
	v = 0
T:
	if v == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aV))))
	if bN == bF {
		goto U
	}
V:
	f = v + 1
	goto N
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto W
	}
	aW = 1
	S = i - aW
	am = 0
	T = f + aW
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto d
	}
	aX = 2
	U = i - aX
	an = 0
	V = f + aX
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto d
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto d
	}
	aY = 4
	aZ = i - aY
	l = f + aY
	n = aZ
	z = base.B2i32(aZ != 0)
	goto f
W:
	t = f
	u = i
	goto d
P:
	Y = l
	aq = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = bL ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		t = Y
		u = aq
		goto d
	}
	a3 = 4
	a4 = Y + a3
	ar = aq - a3
	if 3 < uint32(ar) {
		Y = a4
		aq = ar
		goto X
	}
	a5 = a4
	as = ar
	goto Q
S:
	v = Z
	goto T
U:
	at = 0
	if aS == at {
		ax = at
		goto n
	}
	au = w + 17
	av = v + 1
	a9 = aS
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ba == bb {
		goto Z
	}
	ax = ba - bb
n:
	if ax == 0 {
		C = v
		goto b
	}
	goto V
Z:
	aw = 1
	bc = a9 - aw
	if bc != 0 {
		au = au + aw
		av = av + aw
		a9 = bc
		goto Y
	}
	ax = at
	goto n
aa:
	C = bf
	goto b
o:
	m.G0 = A + 1024
	goto aa
j:
	bf = 0
	goto o
C:
	ab = d
	ay = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ac
	}
	be = al - d
	o = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(o) {
		goto j
	}
	B = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bf = o
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ae
	}
	if o == be {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ad
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	bd = 1
	ab = ab - bd
	ay = ay + bd
	goto ab
D:
	bg = 3
	goto E
u:
	m.StepsLeft = b - 1
	Fn4647(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, at, bb, d, W, e, t, bc, au, u, X, v, bd, av, w, Y int32
	var x, be, Z, y, aa, z, bf, aw, ax, g, h, q, ay, bg, A, ab int32
	var bh, az, aA, aB, aC, ac, aD, ad, l, n, B, aE, bi, aF, aG, ae int32
	var aH, aI, bj, aJ, C, af, bk, bl, i, aK, bm, bn, bo, aL, aM, D int32
	var bp, bq, aN, ag, br, E, aO, aP, aQ, ah, bs, F, G, r, aR, bt int32
	var ai, c, H, aS, f, I, bu, aT, J, aj, K, bv, aU, L, ak, N int32
	var bw, al, O, am, P, bx, aV, aW, j, k, s, aX, by, Q, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, R, a3, bA, a4, a5, S, aq int32
	var a6, a7, a8, a9, ba, T, U, ar, as, bB int32
	V = 0
	if l4 != 0 {
		goto l
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[20]))))
	C = aI
	af = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = af
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[20]))))
	C = C + 1
	af = af + base.B2i32(bl == aJ)
	goto m
e:
	if i == 0 {
		goto n
	}
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn4978(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	E = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = aO
	aP = 16
	aQ = E + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	H = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = F - c
	I = 0
	if base.B2i32(c&3 == I)|base.B2i32(f == I) == I {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != I)
c:
	if s == 0 {
		goto g
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto g
	}
	o = a2
	p = ap
a:
	R = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		R = R + a4
		a3 = a5
		goto x
	}
g:
	S = 0
z:
	if S != 0 {
		goto A
	}
	T = c
	U = H
B:
	if uint32(F) <= uint32(T) {
		as = U
		goto h
	}
	ar = F - T
	if ar != 0 {
		goto C
	}
D:
	as = ar + U
h:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return E
l:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto i
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ad = h
H:
	if ad == 0 {
		goto i
	}
	l = aD
	n = ad
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
i:
	ae = 0
K:
	if ae == 0 {
		i = W
		aK = V
		goto e
	}
	aH = 1
	d = ae + aH
	W = W + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	X = 0
	v = d + au
	if base.B2i32(v&3 == X)|base.B2i32(u == X) != 0 {
		g = v
		h = u
		q = base.B2i32(u != X)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	Y = 0
	x = d + av
	if base.B2i32(x&3 == Y)|base.B2i32(w == Y) != 0 {
		g = x
		h = w
		q = base.B2i32(w != Y)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Z = 3
	y = e - Z
	aa = 0
	z = d + Z
	if base.B2i32(z&Z == aa)|base.B2i32(y == aa) != 0 {
		g = z
		h = y
		q = base.B2i32(y != aa)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	ab = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = ab
		goto b
	}
	aB = 4
	aC = A + aB
	ac = ab - aB
	if 3 < uint32(ac) {
		A = aC
		ab = ac
		goto M
	}
	aD = aC
	ad = ac
	goto H
J:
	ae = B
	goto K
j:
	m.StepsLeft = a
	return l0
n:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto j
o:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto p
q:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	D = Fn4992(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	E = D
	aO = aM + aL*i
	goto r
f:
	m.StepsLeft = a
	return 0
N:
	m.StepsLeft = a
	return 0
s:
	G = ah
	r = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= uint32(G) {
		as = r
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[20]))))
	if bt == aK {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
k:
	G = G + 1
	r = r + ai
	goto O
P:
	if l3 == 0 {
		ai = l3
		goto k
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto k
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto Q
	}
	aT = 1
	J = f - aT
	aj = 0
	K = c + aT
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		j = K
		k = J
		s = base.B2i32(J != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv == l1&255 {
		o = K
		p = J
		goto a
	}
	aU = 2
	L = f - aU
	ak = 0
	N = c + aU
	if base.B2i32(N&3 == ak)|base.B2i32(L == ak) != 0 {
		j = N
		k = L
		s = base.B2i32(L != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bw == l1&255 {
		o = N
		p = L
		goto a
	}
	al = 3
	O = f - al
	am = 0
	P = c + al
	if base.B2i32(P&al == am)|base.B2i32(O == am) != 0 {
		j = P
		k = O
		s = base.B2i32(O != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bx == l1&255 {
		o = P
		p = O
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
Q:
	o = c
	p = f
	goto a
v:
	Q = j
	an = k
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(Q)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = Q
		p = an
		goto a
	}
	a0 = 4
	a1 = Q + a0
	ao = an - a0
	if 3 < uint32(ao) {
		Q = a1
		an = ao
		goto R
	}
	a2 = a1
	ap = ao
	goto w
y:
	S = R
	goto z
A:
	aq = S - c
	if aq != 0 {
		goto S
	}
T:
	a6 = H + aq
	if l3 != 0 {
		goto U
	}
V:
	a7 = 1
	a8 = S + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		H = a9
		aS = ba
		goto t
	}
	T = a8
	U = a9
	goto B
S:
	base.MemoryCopy(m, H, c, aq)
	goto T
U:
	base.MemoryCopy(m, a6, l2, l3)
	goto V
C:
	base.MemoryCopy(m, U, T, ar)
	goto D
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, j, d, u, q, v, n, k, b, f, w, x, o, y, z, A int32
	var B, C, D, E, r, p, F, G, H, e, I, g, J, K, i, L int32
	var N, h, O, s, P, Q, l int32
	t = m.G0
	j = t - 256
	m.G0 = j
	m.StepsLeft = c - 1
	d = Fn4981(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1567(m, l2, l3, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	i = Fn4983(m, d, 1, g, 24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N & -513
	l = i
c:
	m.G0 = j + 256
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if w != 0 {
		goto h
	}
	o = b
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	e = o + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch f - 7 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
	r = 7
	p = 48
	F = f&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(F)
	G = int32(uint32(f)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	H = int32(uint32(f)>>3)&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	e = b + 4
	goto a
h:
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if uint32((f-127)&255) <= 160 {
		goto j
	}
	o = b + 1
	goto i
p:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
l:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
o:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
k:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
q:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
m:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
n:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, s)
	goto s
}
func Fn1659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, e, K, q, L, k, N, O, r, s, P, c, l, Q, t int32
	var u, R, S, v, w, x, y, z, A, B, T, U, f, V, n, W int32
	var X, Y, d, Z, C, i, aa, D, E, g, o, F, ab, G, h, H int32
	var I, j, ac int32
	p = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, k, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto d
	}
	y = 9
	z = k
	A = r
	B = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, y, A, 0, B, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	if f < 0 {
		goto j
	}
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = U
	goto e
f:
	y = x
	z = v
	A = w
	B = 0
	goto i
g:
	q = 2
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		v = p
		w = p
		x = 1
		goto f
	}
b:
	m.StepsLeft = b
	return
d:
	l = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto n
	}
	u = 2
	m.StepsLeft = b - 1
	R = Fn696(m, l, e+12, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto m
	}
	v = l
	w = u
	x = 9
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	c = O
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	f = t
	goto e
j:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
o:
	if f == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	d = Fn4992(m, n, f, 24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f * n
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa&512 | 22
	D = 16
	E = c + D
	g = d + D
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = i * o
	if i == C {
		goto q
	}
	if i != 0 {
		goto r
	}
s:
	G = g + F
	h = i + g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) <= uint32(h) {
		goto c
	}
	H = h - g
	I = G - h
	if H < I {
		goto u
	}
	j = I
v:
	if j != 0 {
		goto w
	}
x:
	h = h + j
	goto t
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(d+F)+16)) = uint8(ac)
	goto a
q:
	if o == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	base.MemoryFill(m, g, ab, o)
	goto c
r:
	base.MemoryCopy(m, g, E, i)
	goto s
u:
	j = H
	goto v
w:
	base.MemoryCopy(m, h, g, j)
	goto x
}
func Fn1872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, n, H, o, I, p, q, J, r, s, t, u, K, e, L int32
	var v, N, O, P, d, h, w, x, Q, i, j, y, z, R, S, T int32
	var U, V, A, B, W, C, f, X, Y, Z, aa, k, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, g, ap, aq int32
	var ar, as, l, at int32
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto h
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
j:
	m.StepsLeft = b - 1
	Fn672(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	w = d + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch x - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4672(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto p
	}
	F = d
	g = D
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8488387
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457473, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	o = 1
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = 0
		r = p
		s = n
		t = 0
		u = p
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, z, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto v
	}
	C = d
	f = A
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	k = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8488387
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457473, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = j + i
	if base.B2i32(i < 0) == base.B2i32(y < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4672(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = W
	goto w
x:
	k = 8510066
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4672(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4672(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	g = ao
	goto q
r:
	l = 8510066
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
}
func Fn1873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, k, H, l, I, n, o, J, p, q, r, s, K, e, L int32
	var N, O, P, d, h, t, u, Q, v, w, x, y, R, S, T, U int32
	var V, z, A, W, B, f, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, C, D, ao, E, g, ap, aq, ar int32
	var as, j, at int32
	var F int64
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto h
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	p = 6
	q = o
	r = 9
	s = 1
j:
	m.StepsLeft = b - 1
	Fn672(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	t = d + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch u - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4677(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto p
	}
	E = d
	g = C
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	j = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8492291
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457473, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	l = 1
	m.StepsLeft = b - 1
	Fn671(m, l, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, y, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto v
	}
	B = d
	f = z
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	i = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8492291
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457473, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(v) * base.I64_extend_i32_s(w)
	x = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) == x>>31 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(v), base.F64_convert_i32_s(w))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4677(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	f = W
	goto w
x:
	i = 8510066
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4677(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4677(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	g = ao
	goto q
r:
	j = 8510066
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = ar + 16
	goto f
}
func Fn2108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, x, e, g, c, j, s, y, z, n, A, B, C, f, D, t int32
	var E, F, G, H, I, J, K, L, N, u, O, P, Q, R, v, S int32
	var h, k, T, o, p, q, U, l, V, w, W, i, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, d int32
	_ = X
	r = 0
	x = m.G0
	e = x - 48
	m.G0 = e
	g = r
	c = r
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g&1 == 0 {
		goto d
	}
	j = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s == -1 {
		d = c
		goto b
	}
	if s != 255 {
		goto g
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = j
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8471819, e+16)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch n - 192 {
	case 0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 13, 14, 15:
		goto h
	case 4, 8, 12, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 28, 29, 30, 31, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto i
	case 25, 26:
		d = c
		goto b
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto j
	case 63:
		goto d
	default:
	}
	if n == -1 {
		d = c
		goto b
	}
i:
	m.StepsLeft = a - 1
	B = Fn2114(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = 1
		goto c
	}
	d = c
b:
	m.G0 = e + 48
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
g:
	j = j + 1
	goto f
j:
	if l1 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	af = Fn2114(m, l0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		g = 1
		goto c
	}
	d = c
	goto b
h:
	if c == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Q = Fn2114(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		g = 1
		goto c
	}
	d = c
	goto b
l:
	m.StepsLeft = a - 1
	f = Fn4986(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = F
	m.StepsLeft = a - 1
	H = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = H
	m.StepsLeft = a - 1
	J = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = J
	m.StepsLeft = a - 1
	L = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = L
	if base.B2i32(l1 == 0)|base.B2i32(uint32(t) < 8) != 0 {
		d = f
		goto b
	}
	u = 1
	m.StepsLeft = a - 1
	O = Fn3139(m, l0, t-8, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		g = u
		c = f
		goto c
	}
	d = f
	goto b
k:
	m.StepsLeft = a - 1
	v = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(v) < 2 {
		d = c
		goto b
	}
	h = v - 2
	m.StepsLeft = a - 1
	k = Fn4978(m, h)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	p = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn3126(m, l0, p, h-o)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = q + o
	V = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if base.B2i32(h == l)|base.B2i32(uint32(V) <= uint32(q)) == 0 {
		goto n
	}
	if uint32(l) < uint32(h) {
		o = l
		p = p + q
		goto m
	}
	w = l
o:
	if w != h {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = n - 224
	i = e + 32
	m.StepsLeft = a - 1
	X = Fn880(m, i, 16, 8602968, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	aa = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn4501(m, Z, i, aa)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto q
	}
e:
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 1
	goto c
n:
	w = 0
	goto o
p:
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = c
	goto b
q:
	m.StepsLeft = a - 1
	ac = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn727(m, l1, i, ac, k, h)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, i, Z, aa, r, s, ab, t, ac, ad, j, ae, af, ag, ah int32
	var u, v, w, x, k, ai, y, aj, ak, z, d, l, e, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, f int32
	var X, n, o, aw, q, p, ax, ay, g int32
	h = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Z = Fn3126(m, l0, i+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		g = h
		goto b
	}
	if l1 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ab
h:
	m.StepsLeft = b - 1
	ac = Fn3139(m, l0, t-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn3126(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 == u)))))
	x = (v | w<<8) * 12
	m.StepsLeft = b - 1
	k = Fn4979(m, j, x+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x + 4
	m.StepsLeft = b - 1
	aj = Fn3126(m, l0, k+2, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == y {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 16711935
	t = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	goto h
i:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = h
	goto b
j:
	z = 0
	d = z
	l = h
	e = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != w*3072+v*12 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(e == q) != 0 {
		g = q
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	g = p
	goto b
l:
	c = l + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch an<<8 | ao - 1 {
	case 0, 5:
		goto u
	default:
		n = d
		o = e
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	d = n
	l = l + 12
	e = o
	goto k
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = am | al<<8
	switch X - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		n = d
		o = e
		goto d
	}
y:
	T = c + 10
	if l1 != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
A:
	f = W
	goto c
w:
	P = c + 10
	if l1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
C:
	f = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	f = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	f = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	goto C
z:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	goto A
f:
	n = d
	o = f
	goto d
e:
	n = f
	o = e
	goto d
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn2119(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn2119(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn2118(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn2147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, n, o, y, I, j, J, z, A, K, B, k, C, L, N, f int32
	var D, E, c, p, O, P, Q, q, R, S, F, T, d, e, U, V int32
	var W, X, Y, G, Z, aa, l, ab, g, ac, ad, ae, h, af, ag, H int32
	var ah, ai, r, s, i, aj, ak, al, t, u, v, w, am int32
	x = 0
	if l2 != 0 {
		goto g
	}
	n = 3
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n) <= uint32(o-1) {
		goto i
	}
	j = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto d
	}
	f = 0
k:
	if l2 != 0 {
		goto l
	}
	if o == 1 {
		goto m
	}
	D = 64
	E = 3
	c = l0 - -64
n:
	if uint32(E) <= uint32(o) {
		goto o
	}
	p = 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		goto e
	}
	if c != 0 {
		goto q
	}
	H = p
r:
	m.StepsLeft = b - 1
	ah = Fn2143(m, l2, f+16, 0, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = H
	s = ah
s:
	if r == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aj != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4648(m, i+8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn672(m, t, w, 0, v, u)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = 2
	goto h
i:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		t = y
		u = 0
		v = x
		w = x
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	C = 16
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	N = Fn10596(m, k+C)
	a = m.M
	b = m.StepsLeft
	if L == N {
		f = k
		goto k
	}
	t = 9
	u = j
	v = C
	w = 1
	goto c
j:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, j, z)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if A != 0 {
		k = A
		goto d
	}
	t = 9
	u = j
	v = 16
	w = z
	goto c
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if R == 7 {
		goto u
	}
	m.StepsLeft = b - 1
	G = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 10 {
		goto v
	}
	g = c
w:
	m.StepsLeft = b - 1
	Fn4648(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	h = g
b:
	m.StepsLeft = b - 1
	af = Fn2143(m, 2, f+16, h, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = p
	s = af
	goto s
e:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		H = 0
		goto r
	}
	goto e
l:
	D = 48
	E = 2
	c = 0
	goto n
o:
	p = l0 + D + 16
	goto p
u:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 10 {
		goto x
	}
	d = q
	e = c
y:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(U) < 2 {
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4533(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		h = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	h = e
	goto b
x:
	F = q + 8
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	d = T
	e = F
	goto y
z:
	m.StepsLeft = b - 1
	ad = Fn780(m, l, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto f
	}
	h = l + 8
	goto b
v:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab != 0 {
		goto z
	}
	g = l + 8
	goto w
t:
	m.StepsLeft = b - 1
	Fn774(m, i, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ac, n, b, o, ad, ae, y, af, p, z, ag, ah, ai, A, e, q int32
	var r, aj, g, s, B, ak, C, D, E, al, F, am, G, t, an, ao int32
	var ap, H, h, f, i, aq, d, j, k, ar, I, J, K, l, L, u int32
	var v, as, w, N, O, P, at, Q, x, au, R, S, T, U, V, av int32
	var W, aw, X, Y, Z, ax, aa, ay, az, aA, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = ac
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(n) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b) <= 127 {
		goto i
	}
	if b == 58853 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 65510 < uint32(b) {
		g = 65535
		goto a
	}
	if uint32(b) <= 40891 {
		goto k
	}
	if uint32(b) < 57344 {
		g = 65535
		goto a
	}
	if b == 65510 {
		g = 65535
		goto a
	}
	q = 12411008
	r = -114688
e:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r+(q+b<<1)))))
	g = aj
a:
	s = g & 65535
	if s != 65535 {
		goto l
	}
	if uint32(A) < uint32(e+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	if b != 59335 {
		goto m
	}
	w = 7457
n:
	N = 12600
	O = base.I32_div_u_s(w, N)
	P = 127
	at = O - P
	*(*uint8)(unsafe.Add(a, uint32(ap+e))) = uint8(at)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + x
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = w - O*N
	S = 65535
	T = 1260
	U = base.I32_div_u_s(R&S, T)
	V = 48
	av = U | V
	*(*uint8)(unsafe.Add(a, uint32(Q+au))) = uint8(av)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + x
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = R - U*T
	Y = 10
	Z = base.I32_div_u_s(X&S, Y)
	ax = Z - P
	*(*uint8)(unsafe.Add(a, uint32(W+aw))) = uint8(ax)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = X - Z*Y | V
	*(*uint8)(unsafe.Add(a, uint32(aa+ay))) = uint8(az)
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aA + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	n = ab
	goto g
o:
	m.StepsLeft = c
	return 15
h:
	m.StepsLeft = c
	return 0
b:
	goto o
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == ad {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae+o))) = uint8(b)
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(af) < uint32(p+z) {
		goto b
	}
	if p != 0 {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto c
p:
	m.StepsLeft = c
	return 1
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+z, y, p)
	goto r
k:
	if uint32(b-164) < 942 {
		goto s
	}
	if uint32(b) <= 7742 {
		g = 65535
		goto a
	}
	q = 12344704
	r = -15486
	goto e
s:
	q = 12342816
	r = -328
	goto e
l:
	if uint32(A) < uint32(e+2) {
		goto b
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 65535
	D = 190
	E = base.I32_div_u_s(s&C, D)
	al = E - 127
	*(*uint8)(unsafe.Add(a, uint32(ak+e))) = uint8(al)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + B
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = F + am
	t = s - E*D
	if !(uint32(t&C) <= 62) {
		ao = t + 65
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
		goto c
	}
	an = t | 64
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(an)
	goto c
m:
	h = 207
	f = H
	i = H
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) <= uint32(i) {
		goto t
	}
	d = int32(uint32(h-i)>>1) + i
	j = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[22])))
	if uint32(j) < uint32(b) {
		goto u
	}
	if uint32(b) < uint32(j) {
		goto v
	}
	I = d
	J = j
w:
	u = J
	v = I
f:
	as = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[23])))
	w = as + b - u
	goto n
v:
	K = 0
	l = d - 1
	if l == K {
		h = K
		f = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[22])))
	if uint32(b) < uint32(L) {
		h = l
		f = d
		goto d
	}
	u = L
	v = l
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[22])))
	I = f
	J = aq
	goto w
u:
	k = d + 1
	if uint32(h) <= uint32(k) {
		f = d
		i = k
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[22])))
	if uint32(ar) <= uint32(b) {
		f = d
		i = k
		goto d
	}
	u = j
	v = d
	goto f
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d := m.M
	var h, f, i, j, k, l, n, o, c, g, a, b, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _ = j, A
	h = m.G0
	f = h - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(d, _consts[24]))
	m.StepsLeft = e - 1
	j = Fn718(m, f+16, i)
	d = m.M
	e = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, _consts[24]))
	n = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn791(m, l, n, 8403582, 7, l2)
	d = m.M
	e = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	default:
		a = 8517455
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	p = *(*int32)(unsafe.Add(d, _consts[25]))
	m.StepsLeft = e - 1
	q = Fn269(m, p, a)
	d = m.M
	e = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(f))) = q
	s = *(*int32)(unsafe.Add(d, _consts[24]))
	t = *(*int32)(unsafe.Add(d, uint32(f)+16))
	u = *(*int32)(unsafe.Add(d, _consts[18]))
	v = *(*int32)(unsafe.Add(d, uint32(u)+20))
	m.StepsLeft = e - 1
	Fn784(m, s, t, v, f)
	d = m.M
	e = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(d, _consts[24]))
	y = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn788(m, x, y, 8544047, 7, b)
	d = m.M
	e = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = e - 1
	A = Fn4551(m, l0, f+16)
	d = m.M
	e = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = f + 32
		m.StepsLeft = e
		return b
	}
c:
	m.StepsLeft = e
	return 0
b:
	a = g
	b = 0
	goto a
E:
	g = 8405070
	goto b
D:
	g = 8468773
	goto b
C:
	a = 8575926
	b = c
	goto a
B:
	a = 8560960
	b = c
	goto a
A:
	a = 8524492
	b = c
	goto a
z:
	g = 8444194
	goto b
y:
	g = 8429686
	goto b
x:
	a = 8508765
	b = c
	goto a
w:
	g = 8429792
	goto b
v:
	g = 8420210
	goto b
u:
	a = 8431281
	b = c
	goto a
t:
	a = 8410055
	b = c
	goto a
s:
	a = 8411880
	b = c
	goto a
r:
	a = 8452125
	b = c
	goto a
q:
	a = 8452149
	b = c
	goto a
p:
	a = 8411886
	b = c
	goto a
o:
	a = 8494133
	b = c
	goto a
n:
	a = 8452131
	b = c
	goto a
m:
	a = 8494157
	b = c
	goto a
l:
	a = 8588286
	b = c
	goto a
k:
	a = 8410080
	b = c
	goto a
j:
	g = 8410036
	goto b
i:
	a = 8410099
	b = c
	goto a
h:
	a = 8431264
	b = c
	goto a
g:
	g = 8410008
	goto b
f:
	a = 8411836
	b = c
	goto a
e:
	a = 8411857
	b = c
	goto a
d:
	g = 8563875
	goto b
}
func Fn2806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, q, r, F, s, k, G, t, u, H, I, v, w, x int32
	var y, J, K, e, l, z, L, N, O, A, h, f, c, n, i, B int32
	var o, j, P, Q, R, S, g, T, U, C, D, V, W, X, Y, Z int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	if q == 1 {
		e = p
		goto d
	}
	k = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn696(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn672(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+16))))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255))|base.B2i32(c == f) == 0 {
		goto k
	}
	if uint32(f-c) < 3 {
		goto c
	}
	o = base.B2i32((i-43)&253 == 0)
	j = h + o + c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if P != 48 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if Q|32 != 98 {
		goto c
	}
	if i != 45 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4978(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	C = f - o - c - 2
	if C != 0 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(D)
	m.StepsLeft = b - 1
	V = Fn10580(m, g, D, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = K
	goto d
e:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		s = 0
		v = r
		w = s
		x = s
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto d
i:
	if z == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4660(m, l, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	A = L
	goto p
c:
	m.StepsLeft = b - 1
	Y = Fn10580(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
k:
	B = 1
	c = c + B
	n = n - B
	goto j
l:
	m.StepsLeft = b - 1
	R = Fn10580(m, j+18, 0, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
m:
	base.MemoryCopy(m, g+o, j+18, C)
	goto n
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, N, d, p, O, q, P, r, k, Q, R, s, t, S, u, v int32
	var w, x, T, h, y, e, f, z, U, V, A, g, i, B, c, W int32
	var X, Y, C, D, Z, aa, ab, E, F, l, G, ac, n, H, I, ad int32
	var ae, af, J, ag, K, L, ah, j, ai, aj, ak, al, am int32
	_ = ad
	o = 0
	N = m.G0
	d = N - 32
	m.G0 = d
	p = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != p {
		goto f
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 6 {
		goto g
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, k, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto c
	}
	u = s
	v = k
	w = 9
	x = 4
h:
	m.StepsLeft = b - 1
	Fn672(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	y = h + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == e {
		goto j
	}
	z = f + h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if U == 28 {
		goto k
	}
l:
	f = f + 1
	goto i
f:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		r = 0
		u = r
		v = o
		w = p
		x = r
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	h = R
	goto c
m:
	g = A
	i = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(g) {
		goto b
	}
	B = g + 5
	if uint32(e) <= uint32(B) {
		goto b
	}
	c = g + y
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 28 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	C = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	if C < 0 {
		goto o
	}
	F = C << 8
	l = B
	G = 4
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	n = ac | F
	if uint32(e) < uint32(n) {
		goto b
	}
	H = n + l
	if uint32(e) < uint32(H) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	I = 16
	m.StepsLeft = b - 1
	ad = Fn880(m, d+I, I, 8602753, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	J = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = J
r:
	L = d + 16
	m.StepsLeft = b - 1
	ah = Fn10596(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4547(m, K, L, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj == 1 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn736(m, j, l+y, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = H
	i = i - 1
	goto n
e:
	goto m
j:
	A = e
	goto e
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z+17))))
	if uint32((V-1)&255) < 2 {
		A = f
		goto e
	}
	goto l
u:
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	goto u
o:
	D = g + 9
	if uint32(e) <= uint32(D) {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	E = 8
	F = Z<<16 | aa<<24 | ab<<(uint(E)%32)
	l = D
	G = E
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = af
	goto r
s:
	m.StepsLeft = b - 1
	ak = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	goto t
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, E, af, F, i, u, v, ag, o, j, ah, w, x, G int32
	var H, f, p, ai, aj, I, g, ak, al, am, an, ao, h, J, ap, K int32
	var L, k, aq, ar, N, O, l, as, n, at, au, av, P, aw, Q, ax int32
	var R, S, q, ay, az, r, aA, aB, aC, aD, aE, e, T, U, aF, aG int32
	var y, z, aH, V, A, W, s, t, aI, X, aJ, aK, Y, B, Z, C int32
	var D, aL, aM, aN, aO, aP, aQ, d, aR, aS, aa, aT, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ac, a2, a3, a4, a5, a6, a7, a8 int32
	_, _, _, _, _ = al, an, aF, a4, a7
	ad = m.G0
	c = ad - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) <= 1 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K == 48 {
		e = h
		goto f
	}
	L = K
q:
	if 57 < base.I32_extend8_s(L) {
		e = h
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	aq = Fn4653(m, h+16, J, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 4 {
		e = N
		goto f
	}
	O = 0
	m.StepsLeft = b - 1
	l = Fn10579(m, N+16, O, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if at&4 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (ax|l)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	q = S + Q
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == ay {
		goto t
	}
u:
	R = q + 12
	goto s
n:
	if l1 == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u <= 47 {
		goto x
	}
y:
	o = i + 16
	j = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ah == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		g = j
		goto c
	}
	G = v - w
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= x) != 0 {
		g = j
		goto c
	}
	f = x - 48
	p = w + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if v == p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	I = (aj - 48) & 255
	if 9 < uint32(I) {
		g = j
		goto c
	}
	f = f*10 + I
	p = p + 1
	goto z
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	goto w
d:
	m.StepsLeft = b - 1
	an = Fn4537(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	if u != 45 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ag-58)&255) < 246 {
		goto d
	}
	goto y
B:
	if g == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4553(m, F, ak, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	goto B
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 45 {
		goto C
	}
	if f < 0 {
		g = j
		goto c
	}
D:
	g = 1
	goto c
C:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto D
a:
	m.StepsLeft = b
	return
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR != 7 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a1 != 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a4 = Fn4551(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto K
	}
	y = U
L:
	z = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if V == -1 {
		goto i
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == e {
		C = A
		goto j
	}
	s = A
	t = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aI != y) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn10583(m, t+16, e+16, X)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = s
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto i
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != e {
		s = B
		t = Z
		goto M
	}
	C = B
j:
	D = C
N:
	if D != 0 {
		d = D
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn4539(m, aN, aO, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	L = ap
	goto q
O:
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aD = Fn4550(m, aC, l, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto e
h:
	goto O
g:
	r = 0
	goto h
r:
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(au) <= uint32(l) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = av + l<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aw != 0 {
		r = P
		goto h
	}
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if az == 0 {
		r = q
		goto h
	}
	goto u
K:
	m.StepsLeft = b - 1
	aF = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto L
i:
	D = 0
	goto N
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aS == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	aW = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	goto F
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a7 = Fn737(m, a6, l2, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 != 0 {
		goto m
	}
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto J
}
func Fn3176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ae, e, E, F, af, o, ag, G, H, ah, I, p, J, ai, aj int32
	var K, ak, L, N, O, al, q, r, s, t, am, u, P, v, an, i int32
	var f, ao, g, z, Q, ap, A, R, S, j, aq, B, k, ar, T, C int32
	var as, at, au, av, d, c, l, U, V, D, aw, W, w, X, ax, ay int32
	var Y, Z, aa, ab, ac, az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, aV, aW, n int32
	var aX, ad, aY int32
	var aZ, a0 int64
	_, _, _, _ = aq, au, ax, aA
	y = 0
	ae = m.G0
	e = ae - 1200
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 6 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 0 {
		p = I
		goto f
	}
	K = 0
i:
	if E == 1 {
		u = 0
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ak - 2 {
	case 0:
		goto j
	case 1:
		u = 1
		goto b
	default:
	}
	L = 2
	N = l0 - -64
	m.StepsLeft = b - 1
	O = Fn693(m, N, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if O != 2 {
		goto k
	}
	q = 9
	r = N
	s = 2
	t = L
d:
	m.StepsLeft = b - 1
	Fn672(m, q, s, 0, t, r)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = e + 1200
	m.StepsLeft = b
	return
b:
	P = 0
	m.StepsLeft = b - 1
	v = Fn3160(m, K+16, 8608286, 8, P, P)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = e + 176
	m.StepsLeft = b - 1
	f = Fn3126(m, v, i, 1024)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 < f {
		goto n
	}
	m.StepsLeft = b - 1
	as = Fn3128(m, v)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn3120(m, v, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = e + 160
	c = e + 8
	l = e + 32
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = 63
	D = U & V
	aw = 128
	*(*uint8)(unsafe.Add(a, uint32(l+D))) = uint8(aw)
	W = D + 1
	w = D ^ V
	if 7 < uint32(w) {
		goto o
	}
	if w != 0 {
		goto p
	}
q:
	X = 64
	m.StepsLeft = b - 1
	ax = Fn3175(m, c, l, X)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	Z = X
	aa = ay
r:
	ab = Z - 8
	if ab != 0 {
		goto s
	}
t:
	ac = aa << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = az
	m.StepsLeft = b - 1
	aA = Fn3175(m, c, l, 64)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = 8
	aD = int32(uint32(aC) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = int32(uint32(aH) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = int32(uint32(aM) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = int32(uint32(aR) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aS)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aU)
	m.StepsLeft = b - 1
	Fn10581(m, c, 152)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto u
	}
	if u != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	n = Fn4957(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ad = 16
	m.StepsLeft = b - 1
	Fn4487(m, n+ad, e+160, ad)
	a = m.M
	b = m.StepsLeft
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(n+48))) = uint8(aY)
	goto c
k:
	u = base.B2i32(O != 0)
	goto b
j:
	u = 0
	goto b
g:
	F = 1
	m.StepsLeft = b - 1
	Fn671(m, F, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		q = F
		r = y
		s = y
		t = y
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	J = 16
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	aj = Fn10596(m, p+J)
	a = m.M
	b = m.StepsLeft
	if ai == aj {
		K = p
		goto i
	}
	q = 9
	r = o
	s = 1
	t = J
	goto d
h:
	G = 1
	m.StepsLeft = b - 1
	H = Fn689(m, o, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if H != 0 {
		p = H
		goto f
	}
	q = 9
	r = o
	s = G
	t = 16
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	g = e + 8
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = (z + f) & 536870911
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap + base.B2i32(uint32(Q) < uint32(z)) + int32(uint32(f)>>29)
	A = z & 63
	if A != 0 {
		goto w
	}
	B = i
	k = f
x:
	if uint32(k) < 64 {
		goto y
	}
	m.StepsLeft = b - 1
	ar = Fn3175(m, g, B, k&-64)
	a = m.M
	b = m.StepsLeft
	T = ar
	C = k & 63
z:
	if C == 0 {
		goto e
	}
	base.MemoryCopy(m, e+32, T, C)
e:
	goto m
w:
	R = e + 32
	S = R + A
	j = 64 - A
	if uint32(f) < uint32(j) {
		goto A
	}
	if j != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	aq = Fn3175(m, g, R, 64)
	a = m.M
	b = m.StepsLeft
	B = i + j
	k = f - j
	goto x
A:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, S, i, f)
	goto e
B:
	base.MemoryCopy(m, S, i, j)
	goto C
y:
	T = B
	C = k
	goto z
o:
	Y = W
	Z = w
	aa = U
	goto r
p:
	base.MemoryFill(m, W+l, int32(0), w)
	goto q
s:
	base.MemoryFill(m, Y+l, int32(0), ab)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
v:
	m.StepsLeft = b - 1
	h = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+160))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+168))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a0
	goto c
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, d, k, l, n, e, f, o, g, h, p, i, q, r int32
	j = m.G0
	a = j - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto d
	}
	d = a + 80
e:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l7
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	m.StepsLeft = c - 1
	k = Fn3203(m, a+32, a+12)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[16]))
	if n != 0 {
		goto b
	}
	e = 8762000
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		goto f
	}
	g = e
	h = e
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = p + i
	m.StepsLeft = c - 1
	Fn4466(m, i, 8454464, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l3
	goto e
b:
	if l3 == 0 {
		goto h
	}
c:
	m.G0 = a + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = o + 16
	h = 8665129
	goto g
h:
	m.StepsLeft = c - 1
	Fn4647(m, a+80)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 12715888
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn3270(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 12715888
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4668(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, g, l, n, P, e, o, p, Q, q, r, s, t, u, R int32
	var S, h, v, T, w, x, U, V, y, W, X, i, Y, Z, aa, c int32
	var z, ab, ac, A, ad, ae, af, B, ag, ah, C, d, D, E, F, ai int32
	var j, G, aj, f, ak, H, I, J, al, k, am, K, an, L, ao, ap int32
	var aq int32
	var ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 12 {
		goto h
	}
	e = g
	o = l
i:
	switch o&255 - 8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3270(m, w, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 12715888
m:
	m.StepsLeft = b - 1
	Fn3488(m, e, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto b
	}
	d = 12715888
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto e
	}
	if D&255 == 10 {
		goto o
	}
	j = d
p:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
	f = j
e:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+H))) = ar
	I = ak
	J = H
q:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = I
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if am == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 56
g:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	A = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, N, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	C = 0
	if base.B2i32(ah == C)|base.B2i32(A == C) != 0 {
		goto b
	}
	d = A
	goto n
r:
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		c = i
		z = i
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = 0
	J = aa
	goto q
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u == 0 {
		goto s
	}
	h = t
	v = u
t:
	if v&255 != 6 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	z = T
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Q != 8 {
		goto k
	}
	q = p + 8
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = P
	goto i
s:
	m.StepsLeft = b - 1
	Fn3270(m, s, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
		h = 12715888
		v = S
		goto t
	}
a:
	m.StepsLeft = b
	return 0
l:
	y = x
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ai == 0 {
		f = F
		goto e
	}
	j = F
	goto p
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, e, H, n, I, o, p, J, g, K, L, h, N, O, i int32
	var P, q, Q, r, R, S, T, U, V, W, X, s, c, Y, Z, t int32
	var aa, ab, ac, u, ad, ae, v, d, w, x, y, af, j, z, ag, f int32
	var ah, A, ai, aj, k, ak, B, al, C, am, an, ao, l, ap, D, aq int32
	var E, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, e, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto e
	}
	d = 12715888
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		f = d
		goto f
	}
	if w&255 == 10 {
		goto m
	}
	j = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(A))) = au
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ak == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ap == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
h:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	m.StepsLeft = b - 1
	t = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, s, l0+F, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ac - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	v = 0
	if base.B2i32(ae == v)|base.B2i32(t == v) != 0 {
		goto e
	}
	d = t
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		s = h
		c = h
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if P == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if I != 8 {
		goto k
	}
	o = n + 8
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	s = L
	c = 0
	goto h
a:
	m.StepsLeft = b
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if af == 0 {
		f = y
		goto f
	}
	j = y
	goto n
}
func Fn3514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3270(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 12715888
l:
	m.StepsLeft = b - 1
	Fn3488(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 12715888
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3270(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = 12715888
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, o, C, D, E, p, F, q, r, s, t, G, H, I, J int32
	var d, u, h, v, K, L, N, O, P, i, Q, R, S, T, U, w int32
	var V, j, W, e, k, X, x, Y, f, Z, l, aa, ab, n, y, ac int32
	var g, ad, z, ae, af, ag, ah, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	s = c + 12
	m.StepsLeft = b - 1
	t = Fn3268(m, s, o, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t != 0 {
		d = t
		u = s
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = J
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if K&33554431 != 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if O == 0 {
		e = d
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto n
	}
	j = d
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if x&65280 == 0 {
		f = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	f = e
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ab
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if y&65280 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ah + 56
	goto l
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F + o
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 0 {
		goto c
	}
	d = r
	u = q + 8
	goto f
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 1
	if uint32(p) < uint32(E&15-p) {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
	goto k
m:
	m.StepsLeft = b - 1
	L = Fn3489(m, v, d, h, c+8, 1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if Q != 0 {
		goto q
	}
	w = i + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if V == 0 {
		e = w
		goto g
	}
	j = w
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	T = Fn3273(m, d, h, 1, int32(uint32(S)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
	goto d
p:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, r, i, s, D, E, c, t, u, F, v, j, w, G int32
	var H, k, I, J, h, K, x, l, y, L, N, O, P, Q, R, d int32
	var n, S, T, U, V, W, X, e, Y, o, Z, aa, p, z, ab, ac int32
	var ad, ae, q, af, A, ag, B, ah, ai, aj int32
	_ = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto j
	}
	if i != 8 {
		goto k
	}
	s = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if D != 0 {
		c = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 12715888
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t - 8 {
	case 0:
		v = f
		goto g
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3488(m, f, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
j:
	c = l0 + g
	goto c
k:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3540(m, j, w, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aa
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if S&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3539(m, n, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, w, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto n
	}
	if x != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3520(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = y
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if F != 8 {
		goto d
	}
	v = u + 8
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, q, C, D, e, E, F, r, G, H, c, I, h, J, K, L int32
	var N, k, O, d, g, P, s, t, l, Q, R, u, S, T, n, i int32
	var U, v, V, W, w, x, y, o, X, p, Y, Z, f, z, A, aa int32
	var j, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	q = Fn3216(m, 0, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + D
	if q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	E = Fn718(m, e, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if J != 60 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 56
a:
	m.StepsLeft = b
	return 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 2 {
		n = t
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto i
	}
	u = l
j:
	if u != 0 {
		n = 2
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = T
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = i + U + 3
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 1 {
		goto k
	}
	y = v
l:
	o = y << 4
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(X-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = p + o
	f = p
	z = 2097928
n:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
	j = f
	goto b
o:
	k = h<<4 + 48
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(O-d) < uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10373136
	j = d
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
d:
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	if L == 0 {
		goto o
	}
	goto c
p:
	m.StepsLeft = b - 1
	g = Fn3225(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10373136
	j = g
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	u = R
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(i) {
		goto q
	}
	x = i
r:
	y = W + v - x
	goto l
q:
	x = w
	goto r
m:
	m.StepsLeft = b - 1
	Y = Fn3225(m, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	z = 2360072
	goto n
}
func Fn3762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, d, ag, I, ah, t, ai, e, h, aj, ak, f, u, v, al, n int32
	var J, l, am, w, x, K, L, i, o, an, ao, N, j, ap, aq, ar int32
	var as, at, au, c, O, av, aw, y, z, ax, P, A, Q, p, q, ay int32
	var R, az, aA, S, B, T, C, D, aB, k, aC, aD, aE, U, aF, V int32
	var aG, W, X, r, aH, aI, E, aJ, F, aK, g, Y, Z, aa, aL, G int32
	var ab, aM, s, aN, ac, aO, aP, H, aQ, ad, aR, ae, aS, aT, aU int32
	var aV int64
	_ = av
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ai == 7 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3760(m, t, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aQ == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aR - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4646(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aU + 28
d:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Y&65280 == 0 {
		s = g
		goto i
	}
	if Y&255 == 10 {
		goto p
	}
	G = g
q:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	s = G
i:
	aV = *(*int64)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + aN
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ac))) = aV
	goto o
e:
	g = 12715888
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aC&4 != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = V + (aG|k)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto t
	}
	r = X + V
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aH {
		goto u
	}
v:
	W = r + 12
	goto s
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto w
	}
	y = O
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z+(ax|y)<<2)))
	if P == -1 {
		goto j
	}
	A = P + z
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Q == c {
		C = A
		goto k
	}
	p = A
	q = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(ay != y) != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != az {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn10583(m, q+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		C = p
		goto k
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == -1 {
		goto j
	}
	B = S + z
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T != c {
		p = B
		q = T
		goto y
	}
	C = B
k:
	D = C
z:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3256(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto e
n:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	h = I
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aj - 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	aq = Fn3265(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	switch aq - 4 {
	case 0:
		goto E
	default:
		goto e
	case 2:
		goto F
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	h = ap + 8
	goto A
C:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto G
	}
H:
	n = f + 16
	J = d + 12
	l = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(am == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	K = v - w
	L = 10
	if base.B2i32(L < K)|base.B2i32(K == L)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	o = w + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	if v == o {
		goto J
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	N = (ao - 48) & 255
	if 9 < uint32(N) {
		j = l
		goto a
	}
	i = i*10 + N
	o = o + 1
	goto I
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto f
G:
	if u != 45 {
		c = f
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((al-58)&255) < 246 {
		c = f
		goto c
	}
	goto H
K:
	if j != 0 {
		goto f
	}
	c = f
	goto c
a:
	goto K
J:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 45 {
		goto L
	}
	if i < 0 {
		j = l
		goto a
	}
M:
	j = 1
	goto a
L:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0 - i
	goto M
E:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	goto f
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	c = as
	goto c
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	av = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aw
	goto x
j:
	D = 0
	goto z
g:
	m.StepsLeft = b - 1
	Fn3254(m, F)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aD) <= uint32(k) {
		F = k
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = aE + k<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aF == 0 {
		F = k
		goto g
	}
	g = U
	goto d
N:
	if E != 0 {
		g = E
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aJ
	goto g
m:
	goto N
t:
	E = 0
	goto m
u:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aI == 0 {
		E = r
		goto m
	}
	goto v
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = Z + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aL == 0 {
		s = aa
		goto i
	}
	G = aa
	goto q
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, o, E, p, q, F, h, G, H, i, I, J, K, r int32
	var d, L, N, O, c, P, Q, R, s, S, T, t, u, v, U, j int32
	var w, V, f, W, x, X, Y, e, y, Z, aa, k, l, ab, z, ac int32
	var ad, n, ae, A, af, B, ag, ah, ai int32
	var aj, ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D - 8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 28
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, r, 3, 0, l0+L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+T != c {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i != 0 {
		r = i
		d = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E != 8 {
		goto i
	}
	p = o + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	r = H
	d = 0
	goto f
b:
	m.StepsLeft = b
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto m
	}
	j = c
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	f = j
g:
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(x))) = aj
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		f = v
		goto g
	}
	j = v
	goto n
k:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	h = 12715888
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3907(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, c, x, j, H, I, g, J, K, L, k, h, e, l, n, o int32
	var N, p, q, r, y, z, A, s, B, t, O, P, Q, R, u, S int32
	var T, C, b, D, U, v, V, f, i, E, W, F, X, G, Y, Z int32
	var aa, ab int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = x | 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H + I
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == J {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 0
	l = x
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e != h {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&16384 == 0 {
		v = w
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	b = h
a:
	D = b + 1
	if D != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = U
k:
	V = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = V & 2147483647
b:
	m.StepsLeft = d
	return l1 + 28
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(D) <= 12 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(F) <= uint32(b) {
		goto p
	}
	G = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+G*20)+11)))
	if Z&6 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa | -2147483648
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = K
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != k {
		goto r
	}
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		b = e
		goto a
	}
f:
	e = e + 1
	l = l + 20
	goto i
r:
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != N {
		goto f
	}
	p = 0
	if o == p {
		t = p
		goto g
	}
	q = k + 16
	r = n + 16
	y = o
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z == A {
		goto w
	}
	t = z - A
g:
	if t != 0 {
		goto f
	}
	goto s
w:
	s = 1
	B = y - s
	if B != 0 {
		q = q + s
		r = r + s
		y = B
		goto v
	}
	t = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	b = e
	goto a
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R&8 != 0 {
		b = e
		goto a
	}
	goto c
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q&64 == 0 {
		goto c
	}
	b = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	b = C
	goto a
l:
	if u&524288 != 0 {
		b = h
		goto a
	}
	goto d
m:
	if u&4194304 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if T == 0 {
		goto d
	}
	b = h
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if int32(uint32(W)>>(uint(b<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = E & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E | -2147483648
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab & 2147483647
	goto b
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if X&64 == 0 {
		goto e
	}
	G = F
	goto q
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, t, u, O, P, Q, v, w, R, S, x, T, U, V, W int32
	var n, d, i, X, y, z, o, p, A, B, Y, Z, C, j, D, k int32
	var E, aa, c, F, ab, ac, e, ad, ae, q, af, ag, ah, r, ai, G int32
	var H, aj, I, ak, l, h, al, J, am, an, ao, s, ap, K, aq, ar int32
	var as, at, L, au, av, f int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	if t == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(P+Q&-2)))
	if v == 0 {
		goto j
	}
	n = t
	d = v
k:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d != i {
		goto l
	}
	c = n
m:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = F
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ad == 0 {
		s = e
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ae != 10 {
		l = e
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if af == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3274(m, e, g, 2, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = at + 28
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	au = Fn3293(m, l0, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	f = au
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if O != 1 {
		f = u
		goto c
	}
	L = u
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn3219(m, R, S, 384)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(U+V&-2))) = x
		W = *(*int32)(unsafe.Add(a, _consts[16]))
		n = W
		d = x
		goto k
	}
b:
	m.StepsLeft = b
	return 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ap - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	J = al - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
o:
	I = q + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if ak == 0 {
		s = I
		goto e
	}
	l = I
	goto f
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&1 != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if aj == 1 {
		L = H
		goto g
	}
	f = H
	goto c
l:
	if d == 0 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto s
	}
	C = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto t
	}
	k = D
d:
	E = k
u:
	if E == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	c = aa
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto v
	}
	z = y + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z - 1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		k = B
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if Z != d {
		z = p
		o = o + 4
		goto w
	}
	k = B
	goto d
v:
	E = 0
	goto u
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if ai == 149 {
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = r
	G = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	f = G
	goto c
q:
	m.StepsLeft = b - 1
	Fn4646(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
p:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, H, h, I, q, J, K, i, L, r, N, s, O, P, f int32
	var t, Q, R, S, c, T, U, V, W, X, Y, j, Z, u, aa, v int32
	var ab, ac, ad, k, ae, af, w, ag, ah, l, ai, x, aj, y, ak, al int32
	var am, an, z, n, g, ao, A, ap, aq, B, C, D, o, ar, p, as int32
	var at, d, E, au, av, F int32
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Q, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto g
	}
	w = k
h:
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&16 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	z = t
	n = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = g + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto k
	}
	D = A
l:
	o = D << 4
	ar = *(*int32)(unsafe.Add(a, _consts[28]))
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(ar-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = p + o
	d = p
	E = n
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	F = l1 + 28
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return F
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto o
e:
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8526454, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	if U == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3257(m, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
g:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	w = af
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = an
	n = 776
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) < uint32(g) {
		goto r
	}
	C = g
s:
	D = aq + A - C
	goto l
r:
	C = B
	goto s
m:
	m.StepsLeft = b - 1
	as = Fn3225(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	E = n | 262144
	goto n
}
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, U, V, x, W, X, Y, y, c, z, A, l, B int32
	var C, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, D, al int32
	var n, am, an, E, ao, e, ap, aq, F, G, g, ar, H, I, o, p int32
	var J, K, as, at, L, h, N, i, O, au, q, j, k, av, P, aw int32
	var ax, Q, R, S, r, ay, s, az, aA, aB, aC, f, T, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn3219(m, U, V, 512)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = X
	c = x
	z = Y
i:
	A = *(*int32)(unsafe.Add(a, uint32(z+y+4)))
	if A != 0 {
		e = A
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if C != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ab = Fn4429(m, c, B, l+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
k:
	if d == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&12 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ai&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aj + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = c
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 2 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto m
	}
	E = n
n:
	if E != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = d
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&16 != 0 {
		q = c
		j = 0
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aq != 8 {
		goto g
	}
	F = 776
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c == g {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 != 0 {
		goto p
	}
	L = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == c)
	if h == c {
		i = N
		goto d
	}
	if h != 0 {
		L = h
		goto q
	}
	i = N
d:
	O = i
r:
	if O == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = au
	j = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	P = k + av + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 1 {
		goto s
	}
	S = P
t:
	r = S << 4
	ay = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(r) <= uint32(ay-s) {
		goto u
	}
	m.StepsLeft = b - 1
	az = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
	T = j | 262144
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
u:
	*(*int32)(unsafe.Add(a, _consts[29])) = s + r
	f = s
	T = j
	goto v
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
h:
	y = u
	c = v
	z = t
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Z = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3257(m, c, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+n)))
	E = an
	goto n
g:
	m.StepsLeft = b - 1
	Fn3258(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
o:
	q = G
	j = F
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if H == 0 {
		goto w
	}
	I = H + 1
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = I - 1
	J = 0
	K = base.B2i32(p != J)
	if p == J {
		i = K
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+288))
	at = *(*int32)(unsafe.Add(a, uint32(as+o)))
	if at != c {
		I = p
		o = o + 4
		goto x
	}
	i = K
	goto d
w:
	O = 0
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Q) < uint32(k) {
		goto y
	}
	R = k
z:
	S = ax + P - R
	goto t
y:
	R = Q
	goto z
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, u, U, V, n, v, w, W, X, Y, Z, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, x, ai, o, aj, ak, y, al, e int32
	var am, an, z, A, i, ao, B, C, p, q, D, E, ap, aq, F, j int32
	var G, k, H, ar, as, r, at, I, J, au, av, h, g, l, aw, K int32
	var ax, ay, L, N, O, s, az, t, aA, aB, f, P, aC, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn3216(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = S + T
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == U {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn4429(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
i:
	if d == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ad&12 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if af&2 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ag + ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai != 2 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto k
	}
	y = o
l:
	if y != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&16 == 0 {
		goto m
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(at&15-I) {
		h = c
		g = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 8 {
		h = J
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+16))
	h = av
	g = r
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = l + aw + 3
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 1 {
		goto n
	}
	O = K
o:
	s = O << 4
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(az-t) < uint32(s) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = s + t
	f = t
	P = g
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD
a:
	m.StepsLeft = b
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = V
	goto d
h:
	m.StepsLeft = b - 1
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3257(m, c, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	y = ak
	goto l
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		goto r
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if c == i {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao&1 != 0 {
		goto t
	}
	F = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto u
	}
	k = G
e:
	H = k
v:
	if H != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = ar
		g = z
		goto c
	}
r:
	m.StepsLeft = b - 1
	Fn3258(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	h = A
	g = z
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto w
	}
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	if aq != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto e
w:
	H = 0
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) < uint32(l) {
		goto y
	}
	N = l
z:
	O = ay + K - N
	goto o
y:
	N = L
	goto z
p:
	m.StepsLeft = b - 1
	aA = Fn3225(m, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	P = g | 262144
	goto q
}
func Fn3961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3216(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4470(m, Q, 8526454, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn4429(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3257(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn3225(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, K, L, N, O, P, k, l, s, Q, t, n, u, h, i int32
	var R, v, S, T, w, o, x, p, f, U, V, W, j, X, y, Y int32
	var Z, z, c, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, A, B int32
	var q, al, am, an, d, g, ao, ap, C, aq, D, E, ar, F, as, G int32
	var H, at, au int32
	var r, av, I float64
	_ = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K&10 != 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if L&16 == 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = P
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l+(s|Q)<<2)))
	if t == -1 {
		goto d
	}
	n = t + l
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == e {
		p = n
		goto e
	}
	h = n
	i = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(R != s) != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != S {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn10583(m, i+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		p = h
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto d
	}
	o = w + l
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != e {
		h = o
		i = x
		goto m
	}
	p = o
e:
	f = p
n:
	if f == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 12 {
		goto p
	}
	j = f
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&1 == 0 {
		goto r
	}
	c = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aa - 3 {
	case 0:
		goto b
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
A:
	d = 0
a:
	g = d ^ 1
g:
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	if ao != 0 {
		goto B
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C != 18 {
		goto C
	}
	if g&1 != 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ar != 1 {
		G = E
		goto h
	}
	H = E
E:
	m.StepsLeft = b - 1
	at = Fn3293(m, l0, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	k = 12716056
	goto l
j:
	m.StepsLeft = b - 1
	N = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto k
	}
c:
	m.StepsLeft = b
	return 0
d:
	f = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = U
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	j = W
	goto q
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 10 {
		goto F
	}
	z = y
G:
	g = base.B2i32(1 < uint32(z&255))
	goto g
F:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	z = Z
	goto G
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(an != 0)
	goto a
b:
	d = 1
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(r, r) != 0 {
		goto H
	}
	I = r
I:
	if base.F64_ne(I, float64(0)) != 0 {
		goto b
	}
	goto A
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 1 < uint32(B) {
		goto b
	}
	q = 0
	if B == q {
		d = q
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if al == 48 {
		d = q
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	d = base.B2i32(ak != 0)
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ag == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	d = ah
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = base.B2i32(ad != 0)
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ab + 8
	goto s
H:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	I = av
	goto I
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap
h:
	m.StepsLeft = b
	return G
J:
	if g&1 == 0 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if as == 1 {
		H = F
		goto E
	}
	G = F
	goto h
C:
	if C == 34 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto L
	}
	D = 2
M:
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = D
	m.StepsLeft = b
	return l1 + 28
L:
	D = 3
	goto M
D:
	m.StepsLeft = b
	return l1 + 56
K:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, x, e, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, l, n, L, o, g, N, O, P, Q, i, p, R, c, S, j int32
	var T, q, U, r, V, W, X, s, Y, h, Z, aa, t, ab, ac, ad int32
	var ae, af, d, k, ag, ah, ai, u, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, v int32
	_, _, _, _, _ = af, ak, am, aq, as
	w = m.G0
	f = w - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch y - 6 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 10 {
		goto k
	}
	o = e
	g = l
l:
	if g == 0 {
		goto m
	}
	if g == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	p = 0
	m.StepsLeft = b - 1
	Fn4470(m, p, 8557714, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = p
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if T == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	if X != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ax + 28
p:
	m.G0 = f + 16
	m.StepsLeft = b
	return v
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = Fn4014(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = Fn4017(m, D, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = Fn4016(m, z, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		c = B
		goto c
	}
a:
	m.StepsLeft = b
	return 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	g = L
	goto l
m:
	i = 8510066
	goto d
n:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = P + 16
	goto d
o:
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if Y&4 != 0 {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = c
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = av
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4422(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
s:
	af = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[29])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = ah
	*(*int32)(unsafe.Add(a, _consts[32])) = k
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ai - d
	if u == 16384 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	if 31 < uint32(ao) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	if u == ap {
		aq = 12717308
		ar = *(*int32)(unsafe.Add(a, _consts[35]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
		*(*int32)(unsafe.Add(a, _consts[35])) = d
		as = 12717312
		at = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, _consts[33])) = at + 1
		goto b
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, _consts[36]))
	if 31 < uint32(aj) {
		goto g
	}
	ak = 12717316
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	am = 12717320
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = an + 1
	goto b
}
func Fn4020(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, i, v, w, x, y, j, e, k, z, l, A, n int32
	var B, C, o, f, D, E, F, d, g, G, H, I, p, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, h, X, q, r int32
	_, _, _, _, _ = F, K, N, R, T
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(s)+56))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if x == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f&134479872 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = c
b:
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	if W != 0 {
		goto j
	}
	r = l1 + 28
k:
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	e = c + 48
	k = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if z == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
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
c:
	o = k - 1
	if o != 0 {
		e = e + 16
		k = o
		goto l
	}
	goto h
i:
	if f&134217728 != 0 {
		goto m
	}
n:
	if f&262144 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = c
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto n
o:
	F = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[29])) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[28])) = H
	*(*int32)(unsafe.Add(a, _consts[32])) = g
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = I - d
	if p == 16384 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	if 31 < uint32(P) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if p == Q {
		R = 12717308
		S = *(*int32)(unsafe.Add(a, _consts[35]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int32)(unsafe.Add(a, _consts[35])) = d
		T = 12717312
		U = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, _consts[33])) = U + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if 31 < uint32(J) {
		goto d
	}
	K = 12717316
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	N = 12717320
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = O + 1
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if X == 149 {
		r = h
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = h
	q = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b
	return q
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn3270(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	f = 12715888
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn4157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn3268(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, e, u, f, v, w, ab, o, G, k, ac, x, y, H, I int32
	var h, p, ad, ae, J, i, af, ag, ah, ai, aj, ak, al, l, am, an int32
	var ao, K, ap, L, aq, ar, as, at, au, av, aw, d, N, ax, ay, z int32
	var A, az, O, B, P, q, r, aA, Q, aB, aC, R, C, S, D, T int32
	var aD, n, j, aE, aF, aG, U, aH, V, aI, W, X, s, aJ, aK, E int32
	var t int32
	var c, Y, F, Z float64
	_ = ax
	aa = m.G0
	g = aa - 16
	m.G0 = g
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch u - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
	case 7:
		goto v
	case 8:
		goto w
	}
	if 1 < uint32(u) {
		goto x
	}
	if u == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599317, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	d = aw
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto A
	}
	z = N
B:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A+(az|z)<<2)))
	if O == -1 {
		goto i
	}
	B = O + A
	P = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if P == d {
		D = B
		goto j
	}
	q = B
	r = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aA != z) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != aB {
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn10583(m, r+16, d+16, Q)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		D = q
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if R == -1 {
		goto i
	}
	C = R + A
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S != d {
		q = C
		r = S
		goto C
	}
	D = C
j:
	T = D
D:
	t = base.B2i32(T != 0)
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&4 != 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aI|j)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto g
	}
	s = X + V
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == aJ {
		goto G
	}
l:
	W = s + 12
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	j = n
	goto f
m:
	t = 0
	goto e
x:
	m.StepsLeft = b - 1
	Fn3718(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
v:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	n = at
	goto d
r:
	n = 1
	goto d
q:
	n = 0
	goto d
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ai&64 == 0 {
		goto H
	}
I:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto J
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto K
	}
	l = base.I32_trunc_sat_f64_s(c)
n:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(l)) == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if K != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4565(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto m
w:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ah + 8
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	n = ag
	goto d
u:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto N
	}
O:
	o = f + 16
	G = g + 12
	k = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = base.B2i32(ac == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(o+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		i = k
		goto b
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		i = k
		goto b
	}
	h = y - 48
	p = x + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	if w == p {
		goto Q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	J = (ae - 48) & 255
	if 9 < uint32(J) {
		i = k
		goto b
	}
	h = h*10 + J
	p = p + 1
	goto P
N:
	if v != 45 {
		d = f
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ab-58)&255) < 246 {
		d = f
		goto c
	}
	goto O
R:
	if i == 0 {
		d = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = af
	goto f
b:
	goto R
Q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 45 {
		goto S
	}
	if h < 0 {
		i = k
		goto b
	}
T:
	i = 1
	goto b
S:
	if h-1 < 0 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - h
	goto T
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + 1
	goto I
J:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		l = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(F, float64(0)) != 0 {
		goto U
	}
	Z = F
V:
	l = base.I32_trunc_sat_f64_u(Z)
	goto n
U:
	Z = base.F64_add(base.F64_ceil(F), Y)
	goto V
L:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
o:
	L = 0
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	if aq == L {
		j = l
		goto f
	}
	t = L
	goto e
y:
	m.StepsLeft = b - 1
	Fn3264(m, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	ax = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = ay
	goto B
i:
	T = 0
	goto D
W:
	t = base.B2i32(E != 0)
	goto e
h:
	goto W
g:
	E = 0
	goto h
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aF) <= uint32(j) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aG + j<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH != 0 {
		E = U
		goto h
	}
	goto g
G:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aK == 0 {
		E = s
		goto h
	}
	goto l
	goto l
}
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, g, P, s, t, Q, u, R, v, S, T, k, U, w, V int32
	var x, l, W, d, e, X, Y, Z, y, aa, ab, ac, n, ad, z, ae int32
	var A, B, af, C, D, h, ag, ah, o, f, E, F, G, ai, p, H int32
	var aj, i, ak, I, al, am, q, an, J, ao, K, ap, aq, ar, r, as int32
	var L, at, N, j, au, av, aw int32
	var ax int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch P - 7 {
	case 0:
		l = g
		goto e
	default:
		u = g
	case 3:
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	Fn3760(m, u, c+v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	j = k
c:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3756(m, l, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		j = n
		goto c
	}
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q == 7 {
		l = t
		goto e
	}
	u = t
	goto j
k:
	v = 16
	goto l
b:
	m.StepsLeft = b
	return 0
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3254(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if as == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	j = r
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E&65280 == 0 {
		i = f
		goto g
	}
	if E&255 == 10 {
		goto n
	}
	p = f
o:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	i = p
g:
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		j = q
		goto c
	}
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = B + (af|d)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto r
	}
	h = D + B
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == ag {
		goto s
	}
t:
	C = h + 12
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X&4 == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Y) <= uint32(d) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = Z + d<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aa != 0 {
		f = y
		goto f
	}
	goto d
u:
	if o == 0 {
		goto d
	}
	f = o
	goto f
h:
	goto u
r:
	o = 0
	goto h
s:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ah == 0 {
		o = h
		goto h
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		i = G
		goto g
	}
	p = G
	goto o
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, i, l, w, x, e, y, n, z, A, B, C, g, D, E int32
	var F, G, H, o, h, I, p, f, q, J, K, j, k, r, L, N int32
	var O, s, t, P, Q, R, S, T, U, V, W, u, X, Y, Z, aa int32
	var ab, ac, ad, ae, d int32
	var af int64
	_ = E
	v = m.G0
	c = v - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i)+228))
	if l == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = b - 1
	Fn3205(m, l, l0, i, c+16, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p == 10 {
		goto e
	}
	s = p
f:
	t = s & 255
	if t != 7 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if T == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(X) <= 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Z
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) < 1073741824 {
		goto j
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y&-1073741824 == 1073741824 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	G = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
l:
	m.G0 = e + 16
	d = o
	goto b
k:
	m.StepsLeft = b - 1
	n = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if A&64 != 0 {
		goto m
	}
	g = l0
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	m.StepsLeft = b - 1
	E = Fn4543(m, n, 8567921, 8, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		o = n
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	B = Fn4372(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8397894, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if r&65280 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	s = O
	goto f
p:
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
g:
	if t != 1 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8597821, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	R = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	V = Fn4533(m, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = u
	goto b
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, h, d, y, S, T, U, V, W, X, Y, Z, e, z int32
	var g, aa, j, A, ab, B, k, ac, l, C, ad, D, n, ae, o, E int32
	var af, F, G, ag, p, H, I, ah, J, K, q, ai, r, aj, s, t int32
	var u, L, N, O, v, P, w, f, ak, Q, al, R int32
	x = 0
	i = x
	c = 5381
	h = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	y = l1 + h
	if 8 <= uint32(y) {
		goto j
	}
	g = l0 - h
	switch y - 1 {
	case 0:
		goto k
	case 1:
		o = g
		E = c
		goto a
	case 2:
		goto l
	case 3:
		l = g
		C = c
		goto b
	case 4:
		goto m
	case 5:
		j = g
		A = c
		goto c
	case 6:
		goto n
	default:
		p = c
	}
o:
	H = p | -2147483648
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	J = I + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn4982(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = f + 16
	if l1 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Q))) = uint8(al)
	R = f
v:
	m.StepsLeft = b
	return R
j:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	i = i + z
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - z
	goto i
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	p = ag + F*33
	goto o
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = af + E*33
	G = o + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	E = ae + D*33
	goto a
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = ad + C*33
	n = l + 1
	goto e
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	C = ac + B*33
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = ab + A*33
	k = j + 1
	goto f
n:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = l0 - h + 1
	A = aa + c*33
	goto c
k:
	F = c
	G = g
	goto d
l:
	D = c
	n = g
	goto e
m:
	B = c
	k = g
	goto f
q:
	q = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto g
	}
	s = 0
	if l1 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l0
	L = l1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto x
	}
	w = N - O
h:
	if w == 0 {
		R = r
		goto v
	}
g:
	J = q + 12
	goto p
x:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto w
	}
	w = s
	goto h
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, Q, l0, l1)
	goto u
}
func Fn4554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	var G, H, g, I, J, l, K, L, N, O, P, Q, n, o, p, e int32
	var R, q, S, T, U, r, s, V, W, h, t, u, X, Y, i, Z int32
	var aa, ab int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != -2147483648 {
		goto g
	}
	c = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto i
	}
	if k&8 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N) < uint32(O) {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4540(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		h = -1
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	e = o + p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (R | c) << 2
	S = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T+q))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U <= c {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = e
c:
	m.StepsLeft = b
	return h
g:
	c = j
	goto h
d:
	t = 1
	u = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + t
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Y + c<<4
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.StepsLeft = b
	return i
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto d
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(v) <= uint32(int32(uint32(d)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4511(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	h = -1
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(y) {
		goto m
	}
n:
	m.StepsLeft = b - 1
	z = Fn4518(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto n
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn4517(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto b
	}
	h = -1
	goto c
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto p
	}
	if f == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	G = Fn4990(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
f:
	if g == 0 {
		goto r
	}
	I = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - J<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto d
p:
	m.StepsLeft = b - 1
	C = Fn4928(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto f
q:
	m.StepsLeft = b - 1
	E = Fn4990(m, 136)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto f
r:
	m.StepsLeft = b
	return -1
k:
	r = c + 1
	if r < c {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto l
s:
	s = 2147483647
	goto t
}
func Fn4594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, ae, af, K, v, w, x, ag, k, y, z, ah, o, L, l int32
	var ai, A, B, N, O, e, p, aj, ak, P, f, C, al, am, an, ao int32
	var ap, D, aq, ar, as, c, E, Q, R, at, g, S, T, h, U, F int32
	var au, V, av, q, W, aw, r, G, H, ax, s, X, n, ay, I, J int32
	var Y, Z, i, t, az, aA, aa, j, aB, ab, aC, aD, aE, aF, ac, u int32
	_, _ = aC, aE
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = af * 24
	w = K
	x = K + 20
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ag == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == 0 {
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y <= 47 {
		goto l
	}
m:
	o = k + 16
	L = d + 12
	l = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = base.B2i32(ai == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(o+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		f = l
		goto b
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		f = l
		goto b
	}
	e = B - 48
	p = A + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	if z == p {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	P = (ak - 48) & 255
	if 9 < uint32(P) {
		f = l
		goto b
	}
	e = e*10 + P
	p = p + 1
	goto n
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	D = Fn4508(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = as
	E = ar * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Q == 12 {
		goto s
	}
	g = c
	S = Q
t:
	if S&255 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U&65280 == 0 {
		r = g
		goto i
	}
	if U&255 != 10 {
		q = g
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if au != 1 {
		q = g
		goto j
	}
	V = F + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if av == 0 {
		r = V
		goto i
	}
	q = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	r = q
i:
	if h != 0 {
		goto u
	}
	ab = T
v:
	m.StepsLeft = b - 1
	aC = Fn4553(m, D, ab, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
h:
	ac = 24
	c = c + ac
	E = E - ac
	goto q
g:
	if l1 != 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		u = l0
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	u = l0
	goto d
a:
	C = 24
	v = v - C
	w = w + C
	x = x + C
	goto k
l:
	if y != 45 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((ah-58)&255) < 246 {
		goto a
	}
	goto m
x:
	if f != 0 {
		goto p
	}
	goto a
b:
	goto x
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 45 {
		goto y
	}
	if e < 0 {
		f = l
		goto b
	}
z:
	f = 1
	goto b
y:
	if e-1 < 0 {
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - e
	goto z
w:
	m.StepsLeft = b - 1
	al = Fn4533(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		u = al
		goto d
	}
f:
	m.StepsLeft = b
	return 0
r:
	u = D
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	g = R
	S = at
	goto t
e:
	m.StepsLeft = b - 1
	aE = Fn4537(m, D, h, r)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	goto h
u:
	G = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G <= 47 {
		goto A
	}
B:
	s = h + 16
	X = d + 12
	n = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = base.B2i32(ay == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(s+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	Y = H - I
	Z = 10
	if base.B2i32(Z < Y)|base.B2i32(Y == Z)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	t = I + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	if H == t {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	aa = (aA - 48) & 255
	if 9 < uint32(aa) {
		j = n
		goto c
	}
	i = i*10 + aa
	t = t + 1
	goto C
A:
	if G != 45 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ax-58)&255) < 246 {
		goto e
	}
	goto B
E:
	if j == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = aB
	goto v
c:
	goto E
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if az == 45 {
		goto F
	}
	if i < 0 {
		j = n
		goto c
	}
G:
	j = 1
	goto c
F:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0 - i
	goto G
}
func Fn4661(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, d, v, w, x, h, y, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, j, N, e, k, O int32
	var P, f, g, Q, l, R int32
	var S, n, T, o float64
	var U int64
	p = m.G0
	c = p - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch q - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto a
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l&65280 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, i, c+16, 5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	T = *(*float64)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if N == j {
		goto n
	}
	o = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if A != 0 {
		goto p
	}
	n = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	S = Fn288(m, d+16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(s)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	m.StepsLeft = b
	return
p:
	n = float64(1)
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456687, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto m
n:
	o = T
	goto o
k:
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4664(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, g, w, x, h, y, z int32
	var A, B, C, D, E, i, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, j, d, k, T, U, e, f, V, l, W, X int32
	var Y float64
	var Z, aa int64
	n = m.G0
	c = n - 48
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch o - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto b
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if l&65280 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, i, c+32, 6)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	if L == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	j = 6
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto b
g:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8494425, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	goto b
f:
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn4666(m, Y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn4665(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto p
	}
	h = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	s = Fn4447(m, 0, 8603267, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
a:
	m.StepsLeft = b
	return
p:
	h = 6
	goto q
l:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = K
	goto o
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8525572, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
k:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4669(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, k, x, y, z, A, B, e, C, l, D, E int32
	var F, g, c, G, n, H, I, J, K, h, L, N, O, P, Q, o int32
	var R, S, f, p, T, U, i, j, V, q, W, X, Y, r, Z, aa int32
	var ab, ac, ad int32
	var ae int64
	var s float64
	_ = aa
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch t - 1 {
	case 0:
		goto e
	default:
	case 6:
		goto d
	case 7:
		goto i
	case 9:
		goto j
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X != 5 {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(s, s) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4663(m, 7)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	r = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn4550(m, r, 0, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	ac = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	m.StepsLeft = b
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p - 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if q&65280 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	if u == v {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if y != 253 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z&-1073741824 == 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn4384(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.StepsLeft = b
	return
c:
	g = 1
	m.StepsLeft = b - 1
	c = Fn4440(m, l0, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != 0 {
		h = g
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J != 10388308 {
		h = g
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = int32(uint32(K&32) >> 5)
h:
	m.StepsLeft = b - 1
	L = Fn4594(m, c, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4670(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4670(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4653(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4653(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4782(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4782(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4782(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4782(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4670(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, e, f, B, k, C, D, l, E, n, s, F, t, G int32
	var g, u, H, I, j, J, o, K, L, v, N, O, h, P, w, Q int32
	var R, x, S, T, U, V, W, X, Y, y, Z, aa, d, ab, ac, p int32
	var q, r, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = Q, S, Z, ag, al, ap
	i = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B != 256 {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if C != 64 {
		g = i
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 6 {
		g = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l == n {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s != F {
		g = i
		goto b
	}
	t = 16
	m.StepsLeft = b - 1
	G = Fn10583(m, l+t, n+t, s)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(G == 0)
b:
	u = g
i:
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8444941, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8403208, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8626926, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4821(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4828(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J != 256 {
		h = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if K != 64 {
		h = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L != 6 {
		h = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != 7 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn10583(m, v+16, 8626981, 7)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	w = 1
	m.StepsLeft = b - 1
	Q = Fn4883(m, c+56, f, w, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	S = Fn4829(m, c+32, e, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == 256 {
		goto m
	}
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == 67 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Y == 8 {
		goto d
	}
	y = c + 32
	m.StepsLeft = b - 1
	Z = Fn4776(m, y, 140, y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	d = Fn4884(m, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ac != 4 {
		goto o
	}
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(uint32(q-768) < 3) | base.B2i32(q == 516) | base.B2i32(q == 550)
	if d == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if z != 174 {
		goto q
	}
	ai = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj&-2 | r
	if l0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
s:
	m.StepsLeft = b - 1
	al = Fn4854(m, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	if l0 == 0 {
		goto e
	}
	switch l2 {
	case 0, 3:
		goto t
	default:
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 64 {
		goto d
	}
	goto n
o:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(p-768) < 3)|base.B2i32(p == 516)|base.B2i32(p == 550) != 0 {
		goto k
	}
	goto p
f:
	m.StepsLeft = b - 1
	an = Fn4776(m, l0, 30, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	goto g
q:
	if z != 85 {
		goto f
	}
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae&-2 | r
	if l0 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(af)
v:
	m.StepsLeft = b - 1
	ag = Fn4854(m, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto s
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	ap = Fn4831(m, l0, 31, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, L, c, e, d, N, j, O, P, k, Q, l, p, R, q, S int32
	var f, r, T, U, V, W, s, t, X, u, Y, Z, aa, ab, ac, ad int32
	var v, ae, af, ag, ah, ai, aj, ak, w, al, x, am, an, ao, ap, aq int32
	var ar, as, y, at, z, au, av, aw, ax, ay, az, aA, A, aB, B, aC int32
	var aD, aE, C, n, h, o, aF, i, D, aG, aH, E, F, G, aI, aJ int32
	var H, aK, I, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV, aW int32
	var K, aX, aY, aZ, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, af, ai, an, aq, av, ay, aD, aL, aN, aS, aU
	g = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if N != 256 {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	O = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if O != 64 {
		f = g
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	if P != 6 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, _consts[18]))
	l = *(*int32)(unsafe.Add(b, uint32(Q)+88))
	if k == l {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)+12))
	R = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != R {
		f = g
		goto c
	}
	q = 16
	m.StepsLeft = a - 1
	S = Fn10583(m, k+q, l+q, p)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(S == 0)
c:
	r = f
f:
	if r == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8444941, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = a - 1
	Fn4466(m, 64, 8537287, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 1
	goto f
g:
	m.StepsLeft = a - 1
	Fn4821(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if U == 512 {
		goto i
	}
	s = 0
j:
	if s == 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(b, _consts[44]))
	u = c + 24
	m.StepsLeft = a - 1
	Y = Fn4883(m, u, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4814(m, c, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn4884(m, X)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if ad&65534 == 64 {
		goto m
	}
	v = 4
n:
	ae = *(*int32)(unsafe.Add(b, uint32(d+v)))
	*(*int32)(unsafe.Add(b, _consts[45])) = ae
	m.StepsLeft = a - 1
	af = Fn4831(m, l0, 22, u, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
o:
	C = 0
	n = d + 12
	h = C
	o = C
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(o) < uint32(aF) {
		goto q
	}
	if h != 0 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aP == 256 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn4814(m, c, e)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto t
	}
	K = l0
u:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4847(m, K, d, c, aX, l3)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aZ)
	goto b
v:
	ax = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	ay = Fn4887(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4814(m, c, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn4884(m, ax)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 2
	*(*uint8)(unsafe.Add(b, uint32(A)+27)) = uint8(B)
	aC = 24
	*(*uint8)(unsafe.Add(b, uint32(A)+24)) = uint8(aC)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(B)
	m.StepsLeft = a - 1
	aD = Fn4854(m, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	ap = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	aq = Fn4885(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4886(m, c, e, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4884(m, ap)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 2
	*(*uint8)(unsafe.Add(b, uint32(y)+27)) = uint8(z)
	au = 23
	*(*uint8)(unsafe.Add(b, uint32(y)+24)) = uint8(au)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	m.StepsLeft = a - 1
	av = Fn4854(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	ah = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	ai = Fn4883(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4814(m, c, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4884(m, ah)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 2
	*(*uint8)(unsafe.Add(b, uint32(w)+27)) = uint8(x)
	am = 25
	*(*uint8)(unsafe.Add(b, uint32(w)+24)) = uint8(am)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(x)
	m.StepsLeft = a - 1
	an = Fn4854(m, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	W = Fn4888(m, V)
	b = m.M
	a = m.StepsLeft
	s = W
	goto j
k:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch t - 512 {
	case 0:
		goto w
	case 1, 2:
		goto v
	case 3:
		goto x
	default:
	}
	if t == 129 {
		goto o
	}
	goto l
m:
	v = 20
	goto n
q:
	i = *(*int32)(unsafe.Add(b, uint32(n)))
	if i != 0 {
		goto y
	}
	G = h
z:
	n = n + 4
	h = G
	o = o + 1
	goto p
y:
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aG != 129 {
		goto A
	}
	m.StepsLeft = a - 1
	E = Fn4845(m, D)
	b = m.M
	a = m.StepsLeft
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(E)
	F = E
B:
	G = base.B2i32((F|h)&65535 != 0)
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	F = aH
	goto B
r:
	m.StepsLeft = a - 1
	aI = Fn4834(m, e)
	b = m.M
	a = m.StepsLeft
	if aI != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aJ = Fn4833(m, e)
	b = m.M
	a = m.StepsLeft
	H = aJ
D:
	if H == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4828(m, e)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 1
	m.StepsLeft = a - 1
	aL = Fn4829(m, c, e, I, I)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn4776(m, c, 140, c, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
C:
	H = 1
	goto D
s:
	m.StepsLeft = a - 1
	aQ = Fn4816(m, c+24, e, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto E
	}
	m.StepsLeft = a - 1
	aU = Fn4831(m, c, 31, c+24, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
E:
	J = 0
	m.StepsLeft = a - 1
	aS = Fn4823(m, c, e, J, J)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
t:
	K = 0
	goto u
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, e, j, k, l, n, o, p int32
	_ = o
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4504(m, l0, f, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(h)
	m.StepsLeft = a - 1
	Fn4870(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l1 + 12
	e = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(e) < uint32(j) {
		goto c
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	o = Fn4559(m, l0, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = d + 4
	e = e + 1
	goto b
}
func Fn4870(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, d, c, e, g, D, E, f, F, G, H, h, i, I, w, j int32
	var k, l, x, y, z, n, A, o, J, K, L, p, q, N, O, P int32
	var r, s, t, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, B, u, v, ae, af int32
	_, _ = J, T
	C = m.G0
	d = C - 48
	m.G0 = d
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if e == 256 {
		goto g
	}
	if e&128 != 0 {
		goto h
	}
	if e != 3 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	c = ad
	goto c
a:
	m.G0 = d + 48
	m.StepsLeft = a
	return
j:
	if e&64 != 0 {
		goto a
	}
	B = 8
	u = int32(uint32(e) >> (uint(B) % 32))
	v = c + B
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	Fn4870(m, l0, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	u = u - 1
	v = v + 4
	goto k
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	D = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if D != 64 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if E != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	F = Fn4769(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[18]))
	h = *(*int32)(unsafe.Add(b, uint32(H)+88))
	if f == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	I = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i == I {
		goto l
	}
m:
	m.StepsLeft = a - 1
	J = Fn4549(m, l0, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
d:
	L = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(L)
	c = g
	goto c
b:
	m.StepsLeft = a
	return
l:
	w = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = f + w
	l = h + w
	x = i
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y == z {
		goto o
	}
	o = y - z
e:
	if o == 0 {
		goto a
	}
	goto m
o:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto n
	}
	o = j
	goto e
h:
	p = 0
	q = c + 12
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(N) <= uint32(p) {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn4870(m, l0, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	p = p + 1
	q = q + 4
	goto p
i:
	switch e - 69 {
	case 0:
		goto q
	default:
		goto j
	case 3:
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+24))
	W = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn4867(m, d, V, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+44)))
	if Y == 1 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if aa != 0 {
		goto t
	}
f:
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
q:
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if r == 0 {
		goto a
	}
	s = 0
	t = r + 12
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(Q) <= uint32(s) {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(t)))
	S = *(*int32)(unsafe.Add(b, uint32(R)+8))
	m.StepsLeft = a - 1
	T = Fn4549(m, l0, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	s = s + 1
	t = t + 4
	goto u
r:
	Z = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(Z)
	goto s
t:
	m.StepsLeft = a - 1
	Fn4571(m, l0, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5098(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, i, b, t, j, n, u, o, e, p, v, q, f, r, w, s int32
	var g, k, x, y, z, A, d, C, D, l, E, h int32
	B = m.G0
	i = B - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((j-48)&255) < 10 {
		n = -48
		goto c
	}
	if uint32((j-65)&255) < 6 {
		n = -55
		goto c
	}
	if 6 <= uint32((j-97)&255) {
		goto g
	}
	n = -87
c:
	u = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	o = (j + n) << 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 10 <= uint32((e-48)&255) {
		goto h
	}
	p = e + o - 48
d:
	v = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	q = p << 4
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 10 <= uint32((f-48)&255) {
		goto i
	}
	r = f + q - 48
e:
	w = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + w
	s = r << (uint(w) % 32)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 10 <= uint32((g-48)&255) {
		goto j
	}
	h = g + s - 48
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return h
b:
	x = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 8420533
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	A = -1
	d = 0
	m.StepsLeft = c - 1
	C = Fn5494(m, d, d, d, d, d, 14, x, 3, d, z, y, d, k-y+1, 8735765, i)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	if 0 <= C {
		h = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	m.StepsLeft = c - 1
	Fn5484(m, l, l, l, 14, l)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	h = A
	goto a
g:
	k = b
	goto b
h:
	if !(6 <= uint32((e-65)&255)) {
		p = e + o - 55
		goto d
	}
	if 5 < uint32((e-97)&255) {
		k = t
		goto b
	}
	p = e + o - 87
	goto d
i:
	if !(6 <= uint32((f-65)&255)) {
		r = f + q - 55
		goto e
	}
	if 5 < uint32((f-97)&255) {
		k = u
		goto b
	}
	r = f + q - 87
	goto e
j:
	if !(6 <= uint32((g-65)&255)) {
		h = g + s - 55
		goto a
	}
	if 5 < uint32((g-97)&255) {
		k = v
		goto b
	}
	h = g + s - 87
	goto a
f:
	m.StepsLeft = c
	return 0
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, k, l, n, D, E, F, o, e, G, p, f, H, q, g int32
	var I, r, d, J, K, L, s, h, t, u, N, O, v, P, w, Q int32
	var R, i, S, x, j, T, y, z, A, B, U, V, W, X, Y, Z int32
	C = m.G0
	c = C - 80
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	m.StepsLeft = a - 1
	n = Fn5175(m, k, base.B2i32(l == 2), l1, l2, l3, l4, l5, c+76)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch n - 107 {
	case 0:
		goto f
	default:
	case 10:
		goto g
	}
d:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	r = 1
	d = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, r, r, 3, d, d, d, d, 8727074, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	if l4 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+76))
	L = *(*int32)(unsafe.Add(b, uint32(K)+64))
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = s<<2 - 4
	t = s + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = t - 1
	if 0 < u {
		goto i
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	w = P
j:
	m.StepsLeft = a - 1
	Q = Fn5169(m, l4, w, c+72)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if i == 0 {
		goto k
	}
	if i == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	z = 0
	if z < y {
		goto m
	}
	A = z
n:
	B = A
o:
	if 2001 <= B {
		goto p
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+76))
	Z = *(*int32)(unsafe.Add(b, uint32(c)+72))
	*(*int32)(unsafe.Add(b, uint32(Y)+64)) = Z
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l1
	q = 1
	g = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, q, 117, q, l1, g, g, g, 8702969, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
f:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if F == 0 {
		goto a
	}
	if l == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l1
	p = 1
	f = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, p, 107, p, l1, f, f, f, 8729767, c+48)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
q:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	o = 1
	e = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, o, 107, o, l1, e, e, e, 8729716, c+32)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(b, uint32(N+h)))
	v = *(*int32)(unsafe.Add(b, uint32(O)+4))
	if v == 0 {
		h = h - 4
		t = u
		goto h
	}
	w = v
	goto j
k:
	if Q < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l4
	x = 1
	j = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, x, 91, x, l4, j, j, j, 8735892, c+16)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
r:
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
l:
	B = 0
	goto o
m:
	A = y
	goto n
p:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 114, 8523261)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+72))
	W = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var k, p, v, w, O, q, a, c, e, P, x, Q, y, z, l, A int32
	var B, r, s, C, D, i, j, E, F, R, S, G, H, I, J, n int32
	var t, o, u, f, g, h, K, L, N int32
	_ = Q
	k = 0
	if base.B2i32(l4 == k)|(base.B2i32(l1 == k)|base.B2i32(l2 == k)) == k {
		goto c
	}
	N = -1
d:
	m.StepsLeft = d
	return N
c:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l4)))
	if v <= 0 {
		o = l1
		u = l3
		goto b
	}
	w = v + l3
	O = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = l1 + O&-2
	a = l1
	c = l3
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= e {
		goto g
	}
	x = e & 255
	if uint32(e) <= 4294967263 {
		goto h
	}
	Q = base.B2i32(uint32(e) < 4294967280)
	if uint32(e) < 4294967280 {
		goto i
	}
	y = 65536
j:
	if uint32(e) < 4294967280 {
		goto k
	}
	z = 4
l:
	l = z
	A = y
	B = x & 15
m:
	if w-c < l {
		o = a
		u = c
		goto b
	}
	r = B
	s = 1
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C = -2
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+s))))
	if D&192 != 128 {
		f = a
		g = c
		h = C
		goto a
	}
	i = r << 6
	j = i | D&63
	E = s + 1
	if l != E {
		r = j
		s = E
		goto n
	}
	if base.B2i32(uint32(j) < uint32(A))|base.B2i32(1114111 < uint32(i))|base.B2i32(r&67108832 == 864) != 0 {
		f = a
		g = c
		h = C
		goto a
	}
	if uint32(i) <= 65535 {
		goto o
	}
	if q-a < 4 {
		goto p
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(j)
	F = j - 65536
	R = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(R)
	S = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(S)
	G = 3
	H = G
	I = int32(uint32(i)>>8)&G | -36
	J = 4
q:
	*(*uint8)(unsafe.Add(b, uint32(a+H))) = uint8(I)
	n = c + l
	t = a + J
r:
	if uint32(n) < uint32(w) {
		a = t
		c = n
		goto f
	}
	o = t
	u = n
b:
	f = o
	g = u
	h = o - l1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f - l1
	K = h
	L = g - l3
s:
	*(*int32)(unsafe.Add(b, uint32(l4))) = L
	N = K
	goto d
e:
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = p
	K = p
	L = p
	goto s
g:
	if !(uint32(q) <= uint32(a)) {
		P = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(e)
		n = c + 1
		t = a + 2
		goto r
	}
	f = a
	g = c
	h = -3
	goto a
h:
	if !(uint32(e) < 4294967234) {
		l = 2
		A = 128
		B = x & 31
		goto m
	}
	f = a
	g = c
	h = -2
	goto a
i:
	y = 2048
	goto j
k:
	z = 3
	goto l
o:
	if !(uint32(q) <= uint32(a)) {
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
		H = 1
		I = int32(uint32(i) >> 8)
		J = 2
		goto q
	}
	f = a
	g = c
	h = -3
	goto a
p:
	f = a
	g = c
	h = -3
	goto a
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, r, ap, e, aq, c, ar, H, as, at, au, av, aw, I, ax int32
	var J, ay, az, f, K, L, N, O, P, Q, R, s, S, t, T, U int32
	var u, V, W, X, Y, v, w, x, y, Z, aa, z, ab, ac, ad, d int32
	var A, ae, aA, af, aB, aC, aD, aE, aF, ag, B, C, ah, aG, g, o int32
	var aH, aI, aJ, aK, n, ai, aL, aj, j, aM, aN, aO, aP, aQ, aR, k int32
	var aS, ak, D, h, E, aT, aU, aV, al, aW, aX, aY, p, aZ, l, F int32
	var am, a0, a1, an, a2, a3, a4, a5, q int32
	var ao int64
	i = 0
	if base.B2i32(l3 == i)|(base.B2i32(l1 == i)|base.B2i32(l2 == i)) != 0 {
		q = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if G == 0 {
		goto n
	}
	e = G
o:
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	c = m.T0[aq].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	H = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if H == 0 {
		goto p
	}
	if l0 == 0 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if at&2 == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+436))
	if av != 5 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	I = Fn5022(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if I != 0 {
		J = 0
		goto g
	}
	E = c
q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aT&2 != 0 {
		goto r
	}
	al = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, al, aW, aX, 23, al)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = E
h:
	F = 0
	if l == F {
		q = F
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if am != 0 {
		goto s
	}
t:
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if an != 0 {
		goto u
	}
i:
	a4 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = F
d:
	m.StepsLeft = b
	return q
v:
	p = 0
	m.StepsLeft = b - 1
	Fn5484(m, p, p, p, 23, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = h
	goto h
b:
	if l0 == 0 {
		goto v
	}
	E = h
	goto q
n:
	m.StepsLeft = b - 1
	r = Fn5100(m, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = r
	if r == 0 {
		h = i
		goto b
	}
	e = r
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	h = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	m.StepsLeft = b - 1
	az = Fn5450(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	f = 0
	if base.B2i32(e == f)|base.B2i32(l2 == f) != 0 {
		g = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K == 0 {
		g = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if P != 0 {
		goto w
	}
	u = O
	V = N
x:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = u * 81
	Y = 7
	v = 5
	w = base.I32_rotl(X+base.I32_rotl(V+u*9, Y)*v, Y) * v
	x = w ^ X + base.I32_rotl(w, int32(14))
	y = x ^ w + base.I32_rotl(x, int32(26))
	Z = y ^ x + base.I32_rotl(y, v)
	aa = Z ^ y + base.I32_rotl(Z, int32(24))
	z = K - 1
	ab = aa & z
	ac = W + ab*20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		g = f
		goto c
	}
	d = ac
	A = 0
	ae = ad
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != aa|-2147483648 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aA == 0)|base.B2i32(af != l2) != 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aD = Fn10589(m, af, l2)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto k
	}
f:
	ag = A + (ab + 1)
	if ag&z != 0 {
		goto z
	}
	B = W
A:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		g = f
		goto c
	}
	ah = A + 1
	if uint32(ah) <= uint32((ag-C)&z) {
		d = B
		A = ah
		ae = C
		goto y
	}
	g = f
c:
	if g != 0 {
		n = g
		goto l
	}
	m.StepsLeft = b - 1
	o = Fn5314(m, 2893, 2894)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if o == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn5104(m, e, l2, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 < aI {
		n = o
		goto l
	}
	m.StepsLeft = b - 1
	Fn5318(m, o)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	J = l3
	goto g
l:
	ai = 1
	if n == 0 {
		D = ai
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = aL
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if j != aM {
		goto D
	}
E:
	aR = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	k = m.T0[aR].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if k == 0 {
		D = ai
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	D = 0
m:
	if D == 0 {
		q = c
		goto d
	}
	h = c
	goto b
w:
	Q = P
	R = O
	s = l2 + 1
	S = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = (R + Q&255) * 9
	T = base.I32_rotl(t+S, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if U != 0 {
		Q = U
		R = t
		s = s + 1
		S = T
		goto F
	}
	u = t
	V = T
	goto x
G:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aG
	goto c
k:
	goto G
z:
	B = d + 20
	goto A
B:
	h = c
	goto b
D:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, aN, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 0 < aP {
		aj = j
		goto C
	}
	goto E
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = E
	goto h
s:
	a0 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto t
u:
	a2 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, T, U, g, V, w, x, W, aB, X, n, aC, Y, e, aD, Z int32
	var c, aE, aa, h, y, z, A, ab, aF, ac, i, o, ad, p, aG, ae int32
	var B, C, D, aH, af, j, aI, ag, ah, E, F, ai, q, G, H, I int32
	var aj, aJ, ak, k, r, al, s, aK, am, J, K, L, aL, an, l, aM int32
	var ao, ap, N, O, aq, P, ar, Q, R, as, aN, at, t, u, aO, aP int32
	var au, f, av, aQ, d, aR, aw, aS, ax, aT, ay, aU, aV, az, aW, aX int32
	var aY, aZ, aA int32
	var S int64
	_, _ = aI, aM
	v = 1
	if l2 == 0 {
		f = v
		goto b
	}
	T = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = T
	if l0 == T {
		f = v
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if U == 18 {
		f = v
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if g != 0 {
		goto q
	}
	Y = U
r:
	e = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aD == 1 {
		goto t
	}
	au = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if au != 0 {
		e = au
		goto s
	}
	m.StepsLeft = a
	return 0
u:
	av = *(*int32)(unsafe.Add(b, uint32(g)+52))
	if av == 0 {
		goto v
	}
	aA = av
w:
	*(*int32)(unsafe.Add(b, uint32(l2))) = aA
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
q:
	V = 8568525
	if l1 == V {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	w = l1
	x = V
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W != aB {
		goto A
	}
	X = 1
	if W != 0 {
		w = w + X
		x = x + X
		goto z
	}
	n = 1
f:
	if n != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	Y = aC
	goto r
x:
	n = 1
	goto f
y:
	n = 0
	goto f
A:
	n = 0
	goto f
t:
	Z = base.B2i32(Y != 2)
	c = e
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aE == 1 {
		goto C
	}
D:
	P = 0
	if g != 0 {
		f = P
		goto b
	}
	ar = 8568525
	if l1 == ar {
		goto E
	}
	if l1 == 0 {
		goto F
	}
	Q = l1
	R = ar
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if as != aN {
		goto H
	}
	at = 1
	if as != 0 {
		Q = Q + at
		R = R + at
		goto G
	}
	t = 1
g:
	if t == 0 {
		f = P
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn5446(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if u == 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(b, uint32(e)+48))
	*(*int32)(unsafe.Add(b, uint32(u))) = aP
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(b, uint32(l2))) = u
	f = P
	goto b
C:
	aa = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if aa != 0 {
		goto J
	}
K:
	if l0 == c {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if G == l1 {
		goto L
	}
	if G == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	H = G
	I = l1
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aj != aJ {
		goto P
	}
	ak = 1
	if aj != 0 {
		H = H + ak
		I = I + ak
		goto O
	}
	k = 1
d:
	if k == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if Z|r == 0 {
		goto c
	}
	al = 0
	if l0 == c {
		goto Q
	}
	s = l0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(s)+4))
	switch aK - 1 {
	case 0:
		goto S
	default:
	case 4, 16:
		goto T
	}
j:
	l = *(*int32)(unsafe.Add(b, uint32(s)+20))
	aM = base.B2i32(l != c)
	if l != c {
		goto U
	}
	ao = 0
V:
	if ao != 0 {
		s = l
		goto R
	}
	if l != c {
		goto W
	}
	ap = 1
X:
	O = ap
k:
	if O != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	m.StepsLeft = a
	return 0
J:
	h = aa
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if y == l1 {
		goto Z
	}
	if y == 0 {
		goto aa
	}
	if l1 == 0 {
		goto ab
	}
	z = y
	A = l1
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ab != aF {
		goto ad
	}
	ac = 1
	if ab != 0 {
		z = z + ac
		A = A + ac
		goto ac
	}
	i = 1
e:
	if i == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if Z|o == 0 {
		goto l
	}
	ad = 0
	if l0 == c {
		goto ae
	}
	p = l0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(p)+4))
	switch aG - 1 {
	case 0:
		goto ag
	default:
	case 4, 16:
		goto ah
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(p)+20))
	aI = base.B2i32(j != c)
	if j != c {
		goto ai
	}
	ag = 0
aj:
	if ag != 0 {
		p = j
		goto af
	}
	if j != c {
		goto ak
	}
	ah = 1
al:
	F = ah
n:
	if F == 1 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = h
		m.StepsLeft = a
		return 0
	}
l:
	ai = *(*int32)(unsafe.Add(b, uint32(h)))
	if ai != 0 {
		h = ai
		goto Y
	}
	goto K
Z:
	i = 1
	goto e
aa:
	i = 0
	goto e
ab:
	i = 0
	goto e
ad:
	i = 0
	goto e
ae:
	F = 1
	goto n
h:
	F = E
	goto n
ah:
	E = -1
	goto h
ag:
	ae = *(*int32)(unsafe.Add(b, uint32(p)+48))
	if ae == 0 {
		goto m
	}
	B = ae
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)+12))
	if o|C == 0 {
		E = ad
		goto h
	}
	D = 0
	if base.B2i32(o == D)|base.B2i32(C == D) == D {
		goto an
	}
ao:
	af = *(*int32)(unsafe.Add(b, uint32(B)))
	if af != 0 {
		B = af
		goto am
	}
	goto m
an:
	m.StepsLeft = a - 1
	aH = Fn5025(m, C, o)
	b = m.M
	a = m.StepsLeft
	if aH != 0 {
		E = ad
		goto h
	}
	goto ao
ai:
	ag = j
	goto aj
ak:
	ah = -1
	goto al
c:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if aq != 0 {
		c = aq
		goto B
	}
	goto D
L:
	k = 1
	goto d
M:
	k = 0
	goto d
N:
	k = 0
	goto d
P:
	k = 0
	goto d
Q:
	O = 1
	goto k
i:
	O = N
	goto k
T:
	N = -1
	goto i
S:
	am = *(*int32)(unsafe.Add(b, uint32(s)+48))
	if am == 0 {
		goto j
	}
	J = am
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(J)+12))
	if r|K == 0 {
		N = al
		goto i
	}
	L = 0
	if base.B2i32(r == L)|base.B2i32(K == L) == L {
		goto aq
	}
ar:
	an = *(*int32)(unsafe.Add(b, uint32(J)))
	if an != 0 {
		J = an
		goto ap
	}
	goto j
aq:
	m.StepsLeft = a - 1
	aL = Fn5025(m, K, r)
	b = m.M
	a = m.StepsLeft
	if aL != 0 {
		N = al
		goto i
	}
	goto ar
U:
	ao = l
	goto V
W:
	ap = -1
	goto X
E:
	t = 1
	goto g
F:
	t = 0
	goto g
H:
	t = 0
	goto g
a:
	m.StepsLeft = a
	return 0
I:
	m.StepsLeft = a
	return -1
v:
	aQ = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	d = m.T0[aQ].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if d != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(b, uint32(g)+52)) = 0
	m.StepsLeft = a
	return -1
au:
	*(*int32)(unsafe.Add(b, uint32(g)+52)) = d
	aA = d
	goto w
as:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = S
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = S
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 18
	m.StepsLeft = a - 1
	aw = Fn5022(m, 8568525)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aw
	if aw != 0 {
		goto av
	}
o:
	az = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if az == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32))(m, az)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	aY = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto at
av:
	m.StepsLeft = a - 1
	ax = Fn5022(m, 8509289)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ax
	if ax != 0 {
		goto au
	}
	ay = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if ay == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32))(m, ay)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, l, F, p, q, r, G, s, t, e, i, H, I, u int32
	var J, o, v, w, x, y, f, K, L, z, j, g, N, O, A, P int32
	var c, Q, n, R, S, T, k, U int32
	var B, C float64
	var h int64
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	p = 1
	q = l - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != p {
		goto h
	}
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = r + q<<2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	if e == i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	switch I - 1 {
	case 0, 8:
		goto k
	case 1:
		k = e
		goto d
	case 2:
		goto l
	case 3:
		goto m
	default:
		f = i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, K, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O - 1
	k = g
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(r+l<<2-8)))
	s = G
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
l:
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		f = i
		goto b
	}
	if o == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	w = 0
	if w < v {
		goto o
	}
	x = w
p:
	y = x
q:
	f = base.B2i32(y != 0)
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		f = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(J != 0)
	goto b
n:
	y = 0
	goto q
o:
	x = v
	goto p
e:
	A = 0
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		k = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+132))
	S = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5484(m, R, 0, S, 12, n+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = A
	goto d
r:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	k = c
	goto d
}
func Fn5583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, n, o, p, I, q, r, c, s, J int32
	var i, K, L, t, u, N, O, h, v, w, x, P, y, z, e, A int32
	var Q, j, R, S, T, U, V, W, X, B, Y, f, C, Z, aa, ab int32
	var ac, k, ad, ae, D, af int32
	E = m.G0
	d = E - 32
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto i
	}
	n = 1
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != n {
		goto j
	}
	q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = p + o<<2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if c == s {
		i = 0
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 4 {
		goto l
	}
	i = c
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, K, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	t = l1 + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto n
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if e == A {
		j = 0
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 4 {
		goto q
	}
	j = e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, R, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, T, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	i = 0
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(p+g<<2-8)))
	q = I
	goto k
r:
	m.StepsLeft = b - 1
	Fn5525(m, l0, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	B = Fn5036(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = 0
	if f == C {
		k = C
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5484(m, Z, 0, aa, 12, f+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = ac
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	m.StepsLeft = b - 1
	Fn5526(m, k, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = t - 1
	if 2 < uint32(D) {
		t = D
		goto m
	}
	goto r
n:
	j = 0
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = P
	goto p
}
func Fn5584(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, d, W, t, X, w, Y, x, Z, aa, y, ab, ac, l, z int32
	var A, B, C, D, u, ad, E, F, n, G, f, o, H, ae, af, ag int32
	var e, I, J, K, ah, L, N, g, O, ai, p, q, aj, ak, al, am int32
	var an, r, h, P, v, Q, R, S, ao, c, T, i, U, ap, V, j int32
	var aq, ar, as, at, au, av, aw int32
	s = 0
	k = m.G0
	d = k + -64
	m.G0 = d
	if l0 == s {
		goto b
	}
	if l1 != 2 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t <= 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if Y == 4 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab == 4 {
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, k+-48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, k+-16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = 0
	if base.B2i32(r == P)|base.B2i32(h == P) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	if v <= 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == 0 {
		goto e
	}
	R = 0
	if R < v {
		goto q
	}
	S = R
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = r
	T = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&255 != ao {
		goto g
	}
	if c == h {
		goto t
	}
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	if U != ap {
		goto g
	}
	if i == S-1 {
		goto v
	}
	if U != 0 {
		i = i + 1
		goto u
	}
	j = c
c:
	m.StepsLeft = b - 1
	aq = Fn5585(m, l0, base.B2i32(j != 0))
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, at, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, av, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aj, p)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, al, q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, k+-32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	G = F + n<<2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == o {
		e = n
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae == 4 {
		e = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ag
i:
	if e <= 0 {
		p = o
		q = f
		goto d
	}
	I = 1
	J = e - I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != I {
		goto w
	}
	L = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = K + J<<2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if g == O {
		p = o
		q = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 4 {
		goto o
	}
	p = g
	q = f
	goto d
j:
	ad = *(*int32)(unsafe.Add(a, uint32(u+C<<2-8)))
	E = ad
	F = u
	n = D
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto y
	}
	z = 1
	A = l - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == z {
		E = s
		F = B
		n = 0
		goto h
	}
	C = l
	D = A
	u = B
	goto j
m:
	x = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = t
	D = x
	u = Z
	goto j
y:
	p = 0
	q = s
	goto d
w:
	ah = *(*int32)(unsafe.Add(a, uint32(K+e<<2-8)))
	L = ah
	goto x
e:
	j = 0
	goto c
p:
	j = r
	goto c
q:
	S = v
	goto r
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V != 0 {
		c = c + 1
		T = V
		goto s
	}
	goto e
t:
	j = c
	goto c
v:
	j = c
	goto c
}
func Fn5641(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, j, k, y, q, O, r, z, s, t, P, A, Q, B int32
	var g, u, R, S, c, T, l, U, v, C, e, n, h, D, V, E int32
	var i, F, W, G, w, X, Y, Z, d, aa, o, ab, ac, ad, H, ae int32
	var af, p, x, I, ag int32
	var f, J int64
	K = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if K == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[49]))
	if N != 0 {
		goto d
	}
	j = 8627432
	k = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn10588(m, j, 61)
	a = m.M
	b = m.StepsLeft
	if j == y {
		goto h
	}
	q = y - j
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))))
	if O != 0 {
		g = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	if r == 0 {
		g = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z == 0 {
		g = k
		goto b
	}
	s = z
	t = r + 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn10598(m, j, s, q)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		s = B
		t = t + 4
		goto i
	}
	g = k
b:
	u = g
l:
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	if u != 0 {
		goto n
	}
	v = 8522442
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if C != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[49])) = c
d:
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(ag)
	goto g
a:
	m.StepsLeft = b
	return
h:
	u = 0
	goto l
r:
	g = A + 1
	goto b
j:
	A = s + q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q == 61 {
		goto r
	}
	goto k
m:
	l = 0
	m.StepsLeft = b - 1
	Fn5484(m, l, l, l, 20, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
n:
	v = u
	goto o
p:
	e = v
	n = C
	h = c + 60
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch n {
	case 0:
		p = e
		x = h
		goto c
	default:
	case 9, 10, 13, 32:
		goto s
	}
	E = n
	i = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch E {
	case 0, 9, 10, 13, 32:
		goto u
	default:
	}
	F = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+i+F))))
	E = W
	i = i + F
	goto t
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 0 {
		e = p
		n = I
		h = x
		goto e
	}
	goto q
s:
	D = e + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	e = D
	n = V
	goto e
u:
	G = e + i
	m.StepsLeft = b - 1
	w = Fn5021(m, e, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	d = m.T0[Z].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	m.StepsLeft = b - 1
	ac = Fn5022(m, w)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	H = d
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = G
	x = H
	goto c
v:
	p = G
	x = h
	goto c
w:
	o = 0
	m.StepsLeft = b - 1
	Fn5484(m, o, o, o, 20, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = h
	goto x
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, P, d, Q, u, v, w, c, e, f, g, R, x, S, q, T int32
	var y, U, n, h, z, i, A, V, B, W, X, C, D, E, Y, Z int32
	var aa, r, s, j, F, G, o, H, t, I, p, J, ab, K, ac, ad int32
	var L, N, O, ae, k int32
	l = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if Q != 0 {
		k = l
		goto a
	}
	u = l1
	v = l
	w = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = u
	e = v
	f = w
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if 2 <= uint32(g-3) {
		goto c
	}
e:
	if e == 0 {
		goto j
	}
	q = f + 1
	T = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if q < T {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn5513(m, e, 4, d+12, 10)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	n = q
	h = y
f:
	z = 2
	*(*int32)(unsafe.Add(b, uint32(h+f<<(uint(z)%32)))) = c
	*(*int32)(unsafe.Add(b, uint32(h+n<<(uint(z)%32)))) = 0
	s = n
	j = h
m:
	if l1 == c {
		k = j
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if F != 0 {
		u = F
		v = j
		w = s
		goto g
	}
	G = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(G)+28))
	if base.B2i32(o == 0)|base.B2i32(l1 == o) != 0 {
		k = j
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(o)+32))
	if H == 0 {
		G = o
		goto n
	}
	c = H
	e = j
	f = s
	goto d
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
o:
	p = 0
	if l0 != 0 {
		goto p
	}
	L = p
	N = p
	O = p
q:
	m.StepsLeft = a - 1
	Fn5484(m, O, L, N, 18, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	k = 0
	goto a
r:
	t = r
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(t)+28)) = c
	I = *(*int32)(unsafe.Add(b, uint32(t)+32))
	if I != 0 {
		t = I
		goto s
	}
	c = r
	goto d
c:
	if uint32(g-10) <= 9 {
		goto t
	}
u:
	s = f
	j = e
	goto m
i:
	if base.B2i32(int32(1)<<(uint(g)%32)&440 == 0)|base.B2i32(8 < uint32(g)) != 0 {
		goto c
	}
	goto e
h:
	if g == 9 {
		goto e
	}
	goto c
l:
	i = 0
	if l0 != 0 {
		goto v
	}
	C = i
	D = i
	E = i
w:
	m.StepsLeft = a - 1
	Fn5484(m, E, D, C, 18, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[Z].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	k = i
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 10
	R = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	x = m.T0[R].(func(*base.Module, int32) int32)(m, 40)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	n = f + 1
	h = x
	goto f
b:
	m.StepsLeft = a
	return 0
k:
	n = q
	h = e
	goto f
v:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if A == 0 {
		goto x
	}
	B = i
y:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = W + 1
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = X
	D = B
	E = A
	goto w
x:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = V
	goto y
t:
	r = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if r != 0 {
		goto r
	}
	goto u
p:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if J == 0 {
		goto z
	}
	K = p
A:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ac + 1
	ad = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = K
	N = ad
	O = J
	goto q
z:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	K = ab
	goto A
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, I, J, f, o, K, L, g, h, N, p, O, q, P, i int32
	var Q, r, R, s, S, T, U, j, t, V, W, d, X, u, v, Y int32
	var w, Z, aa, ab, x, y, z, A, B, e, C, ac, ad, ae, c, af int32
	var ag, ah, ai, D, E, k, F, aj, ak, G, H, al int32
	l = 0
	if l0 == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&8 != 0 {
		goto b
	}
	if n&3 != 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if q == 0 {
		goto e
	}
	j = q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t < V {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn5513(m, j, 24, l0+52, 8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = 24
	z = d + x*y - y
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	A = d
	B = x
	e = z
i:
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != ad {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == l1 {
		goto b
	}
c:
	c = A + B*24
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	D = 0
	E = l3
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = aj
	H = ak
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al + 1
b:
	m.StepsLeft = b
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if I != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	h = L
q:
	if h|g != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = N
s:
	m.StepsLeft = b - 1
	Fn5710(m, l0, l1, p, g, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5709(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	o = 0
	g = o
	h = o
	goto q
r:
	p = h
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 34359738368
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	i = m.T0[P].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		j = i
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto t
	}
	s = l
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, r, s, T, 19, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = R
	goto u
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = j
	B = t
	e = W
	goto i
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == u {
		goto v
	}
	w = u
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, v, w, aa, 19, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Y
	goto w
j:
	m.StepsLeft = b - 1
	af = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	ah = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 1
	E = ah
	goto k
l:
	F = 0
	G = F
	H = F
	goto m
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, O, e, P, q, f, r, Q, c, R, y, s, t, z, S, A int32
	var i, B, T, U, C, u, v, D, V, E, j, W, X, Y, Z, g int32
	var aa, ab, ac, ad, k, F, G, ae, d, af, H, h, l, n, ag, ah int32
	var o, ai, aj, p, I, J, ak, K, al, am, L, an, N, w, ao, ap int32
	var aq, ar, as, at, au int32
	_ = ao
	x = 0
	O = m.G0
	e = O - 48
	m.G0 = e
	P = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if P == x {
		goto b
	}
	q = l0
	f = -1
	r = x
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	c = Fn5470(m, Q, 8550752)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	if r != 0 {
		goto i
	}
j:
	k = f
	F = 1
k:
	G = *(*int32)(unsafe.Add(b, uint32(q)+44))
	if G != 0 {
		q = G
		f = k
		r = F
		goto g
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	d = Fn5692(m, l1, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if k == 1 {
		goto l
	}
	H = 19
m:
	*(*int32)(unsafe.Add(b, uint32(d))) = H
	h = l0
	l = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if n != 0 {
		goto o
	}
	I = l
p:
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = d
	J = *(*int32)(unsafe.Add(b, uint32(h)+44))
	if J != 0 {
		h = J
		l = I
		goto n
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = d
	if k == 1 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if ak != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	K = Fn5100(m, 10)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = K
	if K != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = 0
	m.StepsLeft = a - 1
	Fn5687(m, l1, am, 1046, 8742208, L, L)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	y = 8568250
	if c == y {
		goto r
	}
	if c == 0 {
		goto s
	}
	s = c
	t = y
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if z != S {
		goto u
	}
	A = 1
	if z != 0 {
		s = s + A
		t = t + A
		goto t
	}
	i = 1
d:
	if i != 0 {
		goto v
	}
	C = 8535450
	if c == C {
		goto w
	}
	if c == 0 {
		goto x
	}
	u = c
	v = C
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if D != V {
		goto z
	}
	E = 1
	if D != 0 {
		u = u + E
		v = v + E
		goto y
	}
	j = 1
e:
	if j != 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, Y, 1114, 8758928, l2, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = f
c:
	aa = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = g
	F = r
	goto k
r:
	i = 1
	goto d
s:
	i = 0
	goto d
u:
	i = 0
	goto d
v:
	if f != 0 {
		goto B
	}
	B = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, T, 1010, 8758186, l2, B)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = B
	goto c
B:
	g = 1
	goto c
w:
	j = 1
	goto e
x:
	j = 0
	goto e
z:
	j = 0
	goto e
A:
	if f != 1 {
		goto C
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, W, 1010, 8758186, l2, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 1
	goto c
C:
	g = 0
	goto c
i:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, ac, 1054, 8740789, l2, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto j
l:
	H = 17
	goto m
o:
	ag = *(*int32)(unsafe.Add(b, uint32(n)+32))
	if ag != 0 {
		goto D
	}
	p = n
E:
	if l == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l)+32)) = p
G:
	I = p
	goto p
D:
	ah = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	o = Fn5692(m, l1, ah)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = 18
	aj = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = aj
	p = o
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = p
	goto G
f:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = N + 1
	*(*int32)(unsafe.Add(b, uint32(e))) = N
	w = e + 16
	m.StepsLeft = a - 1
	ao = Fn10564(m, w, 32, 8602932, e)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	ar = Fn5109(m, aq, w, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 <= ar {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, at, 1046, 8742249, w, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, n, o, v, T, w, d, U, V, W, e, p, X, Y, x int32
	var Z, q, r, s, y, aa, z, f, ab, ac, ad, A, ae, B, af, ag int32
	var C, D, E, ah, h, ai, F, G, i, H, t, I, aj, J, K, L int32
	var N, O, u, P, ak, Q, R, S, j, al, am, k, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if l == g {
		goto k
	}
	if l == 0 {
		goto l
	}
	if g == 0 {
		goto m
	}
	n = l
	o = g
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if v != T {
		goto o
	}
	w = 1
	if v != 0 {
		n = n + w
		o = o + w
		goto n
	}
	d = 1
d:
	if d != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	Fn5706(m, l0, 13, U, V, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
h:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	if ag == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if C == 0 {
		goto e
	}
	D = C
q:
	E = 0
	m.StepsLeft = a - 1
	Fn5706(m, l0, 19, D, E, E)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
k:
	d = 1
	goto d
l:
	d = 0
	goto d
m:
	d = 0
	goto d
o:
	d = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if h == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(b, uint32(h)))
	F = ai - 2
	if F != 0 {
		goto s
	}
	if l0 == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = G | 1
	i = G
u:
	H = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if H == 0 {
		goto i
	}
	t = H
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn5741(m, l0, t, l2)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if I == 1 {
		goto w
	}
	if 0 <= I {
		goto x
	}
	if l0 == 0 {
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = i
	m.StepsLeft = a
	return -1
p:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+36))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if X != 0 {
		goto y
	}
	if p == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if A != 0 {
		D = A
		goto q
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	B = 0
	m.StepsLeft = a - 1
	Fn5706(m, l0, 19, ae, B, B)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
y:
	if p == 0 {
		goto z
	}
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if q == e {
		goto A
	}
	if q == 0 {
		goto B
	}
	if e == 0 {
		goto C
	}
	r = q
	s = e
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != aa {
		goto E
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto D
	}
	f = 1
f:
	if f != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	ac = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn5706(m, l0, 17, ab, ac, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
z:
	Y = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	x = 0
	m.StepsLeft = a - 1
	Fn5706(m, l0, 15, Y, x, x)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
A:
	f = 1
	goto f
B:
	f = 0
	goto f
C:
	f = 0
	goto f
E:
	f = 0
	goto f
r:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return c
F:
	if l0 == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = L | 1
	N = L
H:
	O = *(*int32)(unsafe.Add(b, uint32(h)+40))
	if O == 0 {
		goto j
	}
	u = O
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn5741(m, l0, u, l2)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if P == 1 {
		goto J
	}
	if 0 <= P {
		goto K
	}
	S = -1
	if l0 != 0 {
		k = S
		goto g
	}
	c = S
	goto b
s:
	if F == 15 {
		goto F
	}
	c = -1
	goto b
t:
	i = 0
	goto u
i:
	if l0 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = i
	m.StepsLeft = a
	return 1
w:
	J = 0
	if l0 == J {
		c = J
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = i
	goto c
x:
	K = *(*int32)(unsafe.Add(b, uint32(t)+32))
	if K == 0 {
		goto i
	}
	t = K
	goto v
L:
	m.StepsLeft = a
	return 1
G:
	N = 0
	goto H
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = N
	c = k
	goto b
j:
	j = 0
	if l0 == j {
		c = j
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if al <= 0 {
		k = j
		goto g
	}
	m.StepsLeft = a - 1
	Fn5723(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = j
	goto g
J:
	Q = 1
	if l0 != 0 {
		k = Q
		goto g
	}
	c = Q
	goto b
K:
	R = *(*int32)(unsafe.Add(b, uint32(u)+32))
	if R == 0 {
		goto j
	}
	u = R
	goto I
}
func Fn5760(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, P, d, u, Q, R, S, n, T, U, V, W, X, Y, v, w int32
	var o, x, Z, c, y, p, z, A, i, B, j, aa, C, D, q, E int32
	var ab, F, ac, ad, ae, e, G, af, ag, f, g, H, k, I, l, ah int32
	var J, K, r, L, ai, N, aj, ak, al, s, h, O, am, an, ao int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t != 0 {
		goto k
	}
	d = 0
l:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch u - 2 {
	case 0:
		goto m
	default:
	case 12:
		goto n
	case 16:
		goto o
	}
	if u == 5 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if l1 == T {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 0
b:
	V = *(*int32)(unsafe.Add(b, _consts[53]))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, _consts[54]))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(20 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&1572866 == 0) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if w == 0 {
		goto d
	}
	o = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a - 1
	Fn5763(m, l0, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		o = x
		goto r
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if c == l1+44 {
		goto e
	}
	y = 0
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if int32(1)<<(uint(p)%32)&1572898 != 0 {
		goto s
	}
	z = y
t:
	if base.B2i32(c == y)|z != 0 {
		e = p
		goto u
	}
	if d != 0 {
		goto v
	}
	F = c
w:
	ac = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = ae
u:
	if base.B2i32(int32(1)<<(uint(e)%32)&1572866 == 0)|base.B2i32(20 < uint32(e)) != 0 {
		f = e
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if G == 0 {
		f = e
		goto f
	}
	m.StepsLeft = a - 1
	Fn5392(m, G)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = ag
f:
	switch f - 3 {
	case 0, 5:
		s = f
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g == 0 {
		s = f
		goto g
	}
	if d != 0 {
		goto x
	}
	N = g
y:
	aj = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[aj].(func(*base.Module, int32))(m, N)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
z:
	al = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	s = al
g:
	switch s - 1 {
	case 0, 2:
		goto A
	default:
	}
h:
	an = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	P = *(*int32)(unsafe.Add(b, uint32(t)+296))
	d = P
	goto l
m:
	m.StepsLeft = a - 1
	Fn5763(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn5390(m, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn5394(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
p:
	m.StepsLeft = a - 1
	Fn5764(m, l0, n)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
s:
	z = base.B2i32(uint32(p) <= 20)
	goto t
v:
	A = -1
	if c == 0 {
		q = A
		goto i
	}
	i = d
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = A
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if B != 0 {
		goto C
	}
D:
	D = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if D != 0 {
		i = D
		goto B
	}
	q = 0
i:
	E = q
E:
	if E != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	F = ab
	goto w
C:
	j = B
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(j+20) {
		goto G
	}
	aa = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if !(uint32(aa) < uint32(c)) {
		E = 1
		goto E
	}
G:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	if C != 0 {
		j = C
		goto F
	}
	goto D
x:
	H = -1
	if g == 0 {
		r = H
		goto j
	}
	k = d
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		r = H
		goto j
	}
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if I != 0 {
		goto I
	}
J:
	K = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if K != 0 {
		k = K
		goto H
	}
	r = 0
j:
	L = r
K:
	if L != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = ai
	goto y
I:
	l = I
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(l+20) {
		goto M
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if !(uint32(ah) < uint32(g)) {
		L = 1
		goto K
	}
M:
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J != 0 {
		l = J
		goto L
	}
	goto J
A:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(h)+368))
	if 99 < O {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(h)+372))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = am
	*(*int32)(unsafe.Add(b, uint32(h)+372)) = l1
	*(*int32)(unsafe.Add(b, uint32(h)+368)) = O + 1
	m.StepsLeft = a
	return
}
func Fn5884(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o int64
	var p, q, r, d, E, F, G, H, I, l, J, K, s, e, L, N int32
	var O, t, u, v, f, g, w, x, y, i, h, z, c, P, j, Q int32
	var R, S, T, U, V, A, k, W, X, n, Y, B, C, Z, aa, D int32
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = o
	p = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		goto d
	}
	C = q
e:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+48))
	m.StepsLeft = b - 1
	Fn5115(m, Z, 2982, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = 0
f:
	m.StepsLeft = b
	return D
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r != 0 {
		c = r
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5813(m, 8686645)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	if d == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	w = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if w != 0 {
		f = w
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	h = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if h == 0 {
		c = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	z = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if z != 0 {
		i = z
		goto j
	}
	c = d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	j = m.T0[P].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	A = 0
	base.MemoryFill(m, j, A, int32(84))
	k = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = k
	if k == A {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	n = Fn5834(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	C = B
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	F = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn5036(m, F, 8402891)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn5036(m, H, 8756649)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch K - 1 {
	case 0:
		goto n
	case 1:
		s = 1818
		goto c
	default:
	}
o:
	if l == 0 {
		D = -1
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
c:
	e = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, s, e, e, l, 8402462, e, e, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto o
n:
	s = 3069
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5484(m, S, T, U, 16, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b
	return -1
m:
	m.StepsLeft = b
	return -1
}
func Fn5995(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, b, k, l, G, n, o, H, g, p, q, r, s, I, t, u int32
	var J, v, w, x, y, h, z, A, B, C, K, c int32
	var i, D, E, F, j, f float64
	e = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((k-58)&255) < 246 {
		c = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((l-58)&255) < 246 {
		c = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if G != 58 {
		c = e
		goto a
	}
	n = k*10 + l
	if 552 < uint32(n) {
		goto c
	}
	o = n << 9 & 15872
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o | H&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((p-58)&255) < 246 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((q-58)&255) < 246 {
		c = e
		goto a
	}
	r = p*10 + q
	if 587 < uint32(r) {
		goto d
	}
	s = r<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s | g&-1032193
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I != 58 {
		c = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32((t-58)&255) < 246 {
		c = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32((u-58)&255) < 246 {
		c = e
		goto a
	}
	i = base.F64_convert_i32_u(t*10 + u - 528)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 46 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((v-48)&255) {
		c = e
		goto a
	}
	w = b + 9
	x = v
	D = i
	E = float64(1)
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	y = 48
	F = base.F64_div(E, float64(10))
	j = base.F64_add(base.F64_mul(base.F64_convert_i32_u(x-y), F), D)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = j
	h = w + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((z-y)&255) < 10 {
		w = h
		x = z
		D = j
		E = F
		goto f
	}
	A = h
	f = j
g:
	B = 0
	C = 12288
	if base.B2i32(base.B2i32(base.F64_ge(f, float64(0)) == B)|base.B2i32(g&C == C) == B)&base.F64_lt(f, float64(60)) != 0 {
		goto b
	}
	if o != 4096 {
		goto h
	}
	if s&1032192 != 0 {
		goto i
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto b
	}
	m.StepsLeft = d
	return 2
a:
	m.StepsLeft = d
	return c
c:
	m.StepsLeft = d
	return 2
d:
	m.StepsLeft = d
	return 2
e:
	A = b + 8
	f = i
	goto g
b:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 1680 < uint32(base.I32_extend16_s(K<<3)>>4+840) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto a
h:
	m.StepsLeft = d
	return 2
i:
	m.StepsLeft = d
	return 2
}
func Fn6324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, t, aa, w, u, ab, x, y, z, p, A, B, c, C, ac, ad int32
	var ae, af, q, d, D, i, j, r, E, ag, ah, ai, aj, ak, al, n int32
	var e, F, G, am, f, an, H, I, ao, ap, J, K, aq, ar, L, N int32
	var as, at, O, P, au, av, Q, R, aw, ax, S, T, ay, az, U, V int32
	var aA, aB, g, W, o, aC, aD, h, k, l, X, Y, s, Z int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(t) < uint32(aa) {
		goto d
	}
	w = int32(uint32(v) >> 2)
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = u - ab + 262
	if uint32(x) <= uint32(u) {
		goto f
	}
	y = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(z) < uint32(p) {
		goto h
	}
	A = p
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = B + u
	C = t + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = l1
	d = t
	D = w
	i = ac
	j = ad
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + B
	E = r + d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ag != i {
		h = d
		k = i
		l = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if ah != j {
		h = d
		k = i
		l = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != aj {
		h = d
		k = i
		l = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ak != al {
		h = d
		k = i
		l = j
		goto b
	}
	n = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = n + c
	F = 3
	G = e + F
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	f = n + r
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	if am != an {
		g = G
		goto a
	}
	H = 4
	I = e + H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if ao != ap {
		g = I
		goto a
	}
	J = 5
	K = e + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	if aq != ar {
		g = K
		goto a
	}
	L = 6
	N = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	if as != at {
		g = N
		goto a
	}
	O = 7
	P = e + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if au != av {
		g = P
		goto a
	}
	Q = 8
	R = e + Q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+Q))))
	if aw != ax {
		g = R
		goto a
	}
	S = 9
	T = e + S
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	if ay != az {
		g = T
		goto a
	}
	U = n + 8
	V = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f+V))))
	if aA == aB {
		goto l
	}
m:
	g = U + c + 2
a:
	W = g - (c + 258)
	o = W + 258
	if o <= d {
		h = d
		k = i
		l = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	if A <= o {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+c+257))))
	h = o
	k = aC
	l = aD
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(af+q&ae<<1))))
	if uint32(X) <= uint32(y) {
		s = h
		goto c
	}
	Y = D - 1
	if Y != 0 {
		q = X
		d = h
		D = Y
		i = k
		j = l
		goto j
	}
	s = h
c:
	if uint32(s) < uint32(p) {
		goto o
	}
	Z = p
p:
	m.StepsLeft = b
	return Z
d:
	w = v
	goto e
f:
	y = x
	goto g
h:
	A = z
	goto i
l:
	if uint32(n+2) < 250 {
		n = U
		goto k
	}
	goto m
n:
	s = o
	goto c
o:
	Z = s
	goto p
}
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, v, k, l, w, x, n, ao, ap, d, aZ, aq, y, ar, e, a0 int32
	var z, as, A, B, C, D, E, F, G, H, at, a1, a2, au, I, J int32
	var K, L, N, O, P, Q, av, a3, a4, aw, ax, a5, ay, o, R, az int32
	var aA, a6, S, T, U, g, V, W, X, a7, a8, h, Y, Z, i, aB int32
	var p, a9, aa, ab, ac, j, aC, q, ba, f, aD, ad, ae, af, ag, r int32
	var aE, s, ah, ai, bb, bc, bd, aF, aG, aj, be, aH, aI, aJ, ak, t int32
	var al, aK, aL, aM, aN, aO, aP, aQ, aR, bf, u, am, aS, aT, bg, bh int32
	var c, bi, bj, bk, bl, an, bm, aU, aV, aW, bn, bo, aX int32
	aY = m.G0
	v = aY - 32
	m.G0 = v
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(k) {
		goto d
	}
	w = l
e:
	if uint32(w) < uint32(l2) {
		goto f
	}
	x = w
g:
	n = l + k
	if uint32(x) < uint32(n) {
		goto h
	}
	ao = n
i:
	ap = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = l + ap
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aq = 1
	y = d + aZ - aq
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = k + ar
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	z = e + a0 - aq
	as = 4
	if base.B2i32(uint32(as) < uint32(e))|base.B2i32(uint32(as) < uint32(d)) == 0 {
		goto j
	}
	S = d + e
	T = 3
	U = 2
	g = int32(uint32(S+T) >> (uint(U) % 32))
	V = int32(uint32(d+T) >> (uint(U) % 32))
	W = int32(uint32(e+T) >> (uint(U) % 32))
	X = g + (V + W)
	if 9 <= uint32(X) {
		goto k
	}
	h = v
l:
	Y = h
	Z = z
	i = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto n
	}
	aa = h + W<<2
	ab = aa
	ac = y
	j = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto p
	}
	f = aa + V<<2
	aD = 0
	ad = g
	ae = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad != 0 {
		goto r
	}
	af = aD
	ag = f
	r = aD
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == r {
		goto t
	}
	if 42 <= uint32(af) {
		goto u
	}
	aE = af
v:
	s = ag
	ah = V
	ai = aa
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto x
	}
	aG = 1
	af = aE + aG
	ag = ag + 4
	r = r + aG
	goto s
d:
	w = k
	goto e
f:
	x = l2
	goto g
h:
	ao = x
	goto i
b:
	bi = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = base.B2i32(bj != bi)
	bk = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bk - n
	bl = *(*int32)(unsafe.Add(b, uint32(c)+8))
	an = bl
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bm != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aU) < 2 {
		goto c
	}
	aV = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = aU - aV
	aW = an + aV
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aW
	an = aW
	goto y
j:
	if e != 4 {
		goto z
	}
	m.StepsLeft = a - 1
	a2 = Fn6414(m, z-3)
	b = m.M
	a = m.StepsLeft
	au = a2
A:
	if d != 4 {
		goto B
	}
	m.StepsLeft = a - 1
	a4 = Fn6414(m, y-3)
	b = m.M
	a = m.StepsLeft
	aw = a4
C:
	m.StepsLeft = a - 1
	ax = Fn6400(m, d+e, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	o = ay + (ap + n + ar) - 1
	R = au * aw
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o) < uint32(ay) {
		c = ax
		goto b
	}
	az = 10
	aA = base.I32_div_u_s(R, az)
	a6 = R - aA*az
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(a6)
	o = o - 1
	R = aA
	goto D
z:
	B = z
	D = e
	F = 1
	H = 0
	A = B
	C = D
	E = F
	G = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		au = G
		goto A
	}
	at = 1
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	B = A - at
	D = C - at
	F = E * 10
	H = E*a1 + G
	A = B
	C = D
	E = F
	G = H
	goto E
B:
	J = y
	L = d
	O = 1
	Q = 0
	I = J
	K = L
	N = O
	P = Q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		aw = P
		goto C
	}
	av = 1
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	J = I - av
	L = K - av
	O = N * 10
	Q = N*a3 + P
	I = J
	K = L
	N = O
	P = Q
	goto F
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	a7 = Fn4981(m, X, 4, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = a7
	goto l
n:
	aB = 4
	if uint32(aB) <= uint32(i) {
		goto G
	}
	p = i
H:
	m.StepsLeft = a - 1
	a9 = Fn6419(m, Z, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(Y))) = a9
	Y = Y + 4
	Z = Z - p
	i = i - p
	goto m
G:
	p = aB
	goto H
p:
	aC = 4
	if uint32(aC) <= uint32(j) {
		goto I
	}
	q = j
J:
	m.StepsLeft = a - 1
	ba = Fn6419(m, ac, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(ab))) = ba
	ab = ab + 4
	ac = ac - q
	j = j - q
	goto o
I:
	q = aC
	goto J
K:
	m.StepsLeft = a - 1
	aj = Fn6400(m, S, 0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	aI = 1
	aJ = g - aI
	ak = f
	t = S + aH - aI
	al = aJ
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al != 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(b, uint32(f+aJ<<2)))
	u = t
	am = bf
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aH) <= uint32(u) {
		goto O
	}
	if uint32(X) < 9 {
		c = aj
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = aj
	goto b
t:
	m.StepsLeft = a - 1
	Fn6422(m, f, g)
	b = m.M
	a = m.StepsLeft
	goto K
r:
	*(*int32)(unsafe.Add(b, uint32(ae))) = 0
	ad = ad - 1
	ae = ae + 4
	goto q
u:
	m.StepsLeft = a - 1
	Fn6422(m, f, g)
	b = m.M
	a = m.StepsLeft
	aE = 0
	goto v
x:
	bb = *(*int32)(unsafe.Add(b, uint32(s)))
	bc = *(*int32)(unsafe.Add(b, uint32(ai)))
	bd = *(*int32)(unsafe.Add(b, uint32(h+r<<2)))
	*(*int32)(unsafe.Add(b, uint32(s))) = bb + bc*bd
	aF = 4
	s = s + aF
	ah = ah - 1
	ai = ai + aF
	goto w
M:
	aK = *(*int32)(unsafe.Add(b, uint32(ak)))
	aL = 100
	aM = base.I32_div_u_s(aK, aL)
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aK-aM*aL)+uint32(_consts[55]))))
	aO = 4
	aP = 3855
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aM)+uint32(_consts[55]))))
	*(*int32)(unsafe.Add(b, uint32(t-3))) = (aN<<(uint(aO)%32)|aN)&aP<<16 | (aQ<<(uint(aO)%32)|aQ)&aP
	aR = 4
	ak = ak + aR
	t = t - aR
	al = al - 1
	goto L
O:
	aS = 10
	aT = base.I32_div_u_s(am, aS)
	bg = am - aT*aS
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bg)
	u = u - 1
	am = aT
	goto N
P:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	bo = Fn6408(m, c, bn)
	b = m.M
	a = m.StepsLeft
	if bo != 0 {
		goto Q
	}
R:
	m.G0 = v + 32
	m.StepsLeft = a
	return c
c:
	goto P
Q:
	aX = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aX
	goto R
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, f, q, r, s, e, t, u, g, v, w, x, y int32
	var d, z, h, A, B, C, D, E, F, i, j int32
	var k, l int64
	_, _ = x, C
	n = m.G0
	c = n - 416
	m.G0 = c
	m.StepsLeft = b - 1
	Fn315(m, 10608848, l1, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	f = c + 84
	base.MemoryFill(m, f, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8474841, 13, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 10608928
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	m.StepsLeft = b - 1
	e = Fn760(m, f, 0, 73760)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn762(m, e, 1, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	x = Fn771(m, e, w, c - -64, 641, g, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	d = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(h)
	A = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	l = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	C = Fn771(m, e, d, c+40, 641, h, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[59])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 3143
	j = 12718940
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = j
	base.MemoryCopy(m, j, int32(10388308), int32(92))
	*(*int32)(unsafe.Add(a, _consts[60])) = 3144
	*(*int32)(unsafe.Add(a, _consts[61])) = 3145
	*(*int32)(unsafe.Add(a, _consts[62])) = 3146
	*(*int32)(unsafe.Add(a, _consts[63])) = 3147
	*(*int32)(unsafe.Add(a, _consts[64])) = 16
	*(*int32)(unsafe.Add(a, _consts[65])) = 3148
	*(*int32)(unsafe.Add(a, _consts[66])) = 3149
	*(*int32)(unsafe.Add(a, _consts[67])) = 3150
	*(*int32)(unsafe.Add(a, _consts[68])) = 3151
	*(*int32)(unsafe.Add(a, _consts[69])) = 3152
	*(*int32)(unsafe.Add(a, _consts[70])) = 3153
	*(*int32)(unsafe.Add(a, _consts[71])) = 3154
	m.G0 = c + 416
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn6455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn689(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn689(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 12718924
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn696(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn6456(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn6456(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn6412(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn6416(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn689(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn689(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 12718924
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn696(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn6456(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn6456(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn6417(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn6416(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn689(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn689(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 12718924
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn696(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn6456(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn6456(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn6418(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn6416(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, c, l, K, e, L, N, n, o, O, f, g, P, Q, p int32
	var q, R, h, r, i, S, s, T, U, t, V, u, W, j, v, w int32
	var X, k, x, Y, Z, aa, y, ab, z, ac, ad, ae, af, ag, ah, ai int32
	var aj, A, B, C, D, E, F, G, H, I, ak int32
	d = 0
	J = m.G0
	c = J - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto g
	}
	e = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto h
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn689(m, e, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o == 0 {
		A = e
		B = n
		goto d
	}
	f = o
i:
	g = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto j
	}
	p = 2
	m.StepsLeft = b - 1
	q = Fn689(m, g, p)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	h = q
k:
	r = 12718924
	if l == 2 {
		j = r
		goto b
	}
	i = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch S - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	T = Fn696(m, i, c+284, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto n
	}
	C = i
	D = s
	E = 1
o:
	F = E
	G = C
	H = D
	I = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, I, H, 0, F, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		F = 0
		G = d
		H = d
		I = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	C = A
	D = B
	E = 4
	goto o
h:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Q
	goto k
b:
	v = 16
	*(*int32)(unsafe.Add(a, _consts[72])) = c + v
	w = f + v
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = 0
	m.StepsLeft = b - 1
	Y = Fn6435(m, c+280, w, w+X, k, x, x)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto q
	}
	y = h + 16
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = 0
	m.StepsLeft = b - 1
	ac = Fn6435(m, c+276, y, y+ab, k, z, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ah = Fn6410(m, af, ag, k, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
c:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	goto e
f:
	if 0 <= u {
		j = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = V
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	j = r
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, c, p, A, S, q, T, U, B, C, V, D, r, s, W int32
	var X, E, Y, Z, F, k, d, aa, t, l, ab, G, H, u, v, I int32
	var J, ac, ad, K, n, L, o, N, ae, af, w, ag, O, f, g, h int32
	var i, j, ah, x, P, Q, ai, y, z, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av int32
	e = 0
	R = m.G0
	c = R - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto j
	}
	q = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto k
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn689(m, q, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto f
	}
	f = 9
	g = B
	h = q
	i = e
	j = 4
b:
	m.StepsLeft = b - 1
	Fn672(m, f, g, i, j, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	m.G0 = c + 272
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c+260))) = z
	m.StepsLeft = b - 1
	ak = Fn6456(m, c+264, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+264))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+268))
	m.StepsLeft = b - 1
	ap = Fn6439(m, an, ao, y, c+260)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+260))
	m.StepsLeft = b - 1
	as = Fn6416(m, ar, ap)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
h:
	m.StepsLeft = b - 1
	Fn6401(m, c+264)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+260)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	goto g
d:
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(x-P)))
	if uint32(Q-1) < uint32(P) {
		y = Q
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8563343, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
j:
	A = 1
	m.StepsLeft = b - 1
	Fn671(m, A, 3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = A
		g = e
		h = e
		i = e
		j = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	r = 1
	if p == r {
		y = r
		goto c
	}
	s = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto m
	}
	E = 2
	m.StepsLeft = b - 1
	Y = Fn696(m, s, c+268, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	F = 0
	f = 9
	g = E
	h = s
	i = F
	j = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	D = U
	goto f
i:
	if p != 3 {
		y = r
		goto c
	}
	k = l0 + 80
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 8 {
		goto n
	}
	w = d
o:
	if w == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = 3
	f = O
	g = O
	h = k
	i = ag + 16
	j = 0
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = X
	goto i
n:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		x = t
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if l == d {
		x = t
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto q
	}
	K = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(n == d)
	if n == d {
		o = L
		goto e
	}
	if n != 0 {
		K = n
		goto r
	}
	o = L
e:
	N = o
s:
	if N != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	w = af
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if G == 0 {
		goto u
	}
	H = G + 1
	u = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = H - 1
	I = 0
	J = base.B2i32(v != I)
	if v == I {
		o = J
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	if ad != d {
		H = v
		u = u + 4
		goto v
	}
	o = J
	goto e
u:
	N = 0
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	x = ae
	goto d
p:
	f = 9
	g = 3
	h = k
	i = 0
	j = 18
	goto b
l:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, f, q, r, s, g, t, u, v, h, w, x int32
	var d, y, z, A, B, C, i, D, E, F, j, G, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, k, ae int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
	}
	if c != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if l != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, n, o, 14)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q | 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3446
	goto c
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ac, l1, 27)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ae | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if c == 39 {
		goto m
	}
	if c != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if D&1 != 0 {
		goto p
	}
	j = i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = v
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, U, l1, 33)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if W&16 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aa = Fn6732(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3443
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, L, l1, 33)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn6732(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3442
	goto c
n:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = F
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
v:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, e, h, q, r, s, t, u, c, i, D, E, F, v, G int32
	var H, f, I, J, K, L, N, j, w, n, O, x, y, k, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, z, ad, ae, af int32
	var A, ag, ah, o, ai, aj, ak, B, al, am, p, an, ao, C, d int32
	_ = O
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	g = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = g + 4
	if uint32(l2) < uint32(l) {
		u = g
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 16843009
	q = -1
	r = e ^ 1010580540
	s = ((e^640034342-h|(e^218959117-h|(e-h)))&(e^q) | (r-h)&(r^q)) & -2139062144
	if s == 0 {
		g = l
		goto d
	}
	t = 16843009
	u = l + int32(uint32((s-1)&t*t)>>24) - 5
e:
	c = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto g
	}
	m.StepsLeft = b - 1
	an = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto h
	}
	C = c
i:
	d = C
b:
	m.StepsLeft = b
	return d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if P == 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if B == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, al, c, 45)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = c
c:
	c = p + 1
	goto f
j:
	if i != 13 {
		goto m
	}
	f = c + 1
	if uint32(l2) <= uint32(f) {
		goto n
	}
	m.StepsLeft = b - 1
	K = Fn6744(m, l0, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 10
	*(*uint8)(unsafe.Add(a, uint32(N-1))) = uint8(j)
	w = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = w
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	O = base.B2i32(n == j)
	if n == j {
		goto o
	}
	x = f
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
	if n == j {
		goto q
	}
	y = c
r:
	p = y
	goto c
m:
	if i != 38 {
		goto s
	}
	v = c + 1
	m.StepsLeft = b - 1
	G = Fn6744(m, l0, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3447
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3449
	m.StepsLeft = b
	return v
s:
	if i != 60 {
		p = c
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = l2
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3448
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	I = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3447
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3425
	m.StepsLeft = b
	return f
o:
	x = w
	goto p
q:
	y = f
	goto r
k:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if S == T {
		d = l2
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 2
	m.StepsLeft = b - 1
	V = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		d = l2
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ab&16 == 0 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+44)))
	if ad&1 != 0 {
		goto x
	}
	A = z
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	if o == 0 {
		goto z
	}
	base.MemoryFill(m, o, int32(0), int32(48))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ak
	m.StepsLeft = b
	return l2
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	goto u
v:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = af
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aj != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13
	m.StepsLeft = b
	return l2
h:
	C = l2
	goto i
}
func Fn6799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, h, k, e, i, r, s, t, u, v, c int32
	var l, K, L, N, O, P, f, Q, R, w, S, n, T, x, U, V int32
	var W, X, y, Y, Z, g, aa, ab, ac, ad, ae, j, z, o, af, A int32
	var B, ag, C, ah, D, ai, aj, ak, al, am, an, ao, ap, aq, p, ar int32
	var as, E, d int32
	_ = af
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(q)+28))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G != 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	h = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = h + 4
	if uint32(l2) < uint32(k) {
		v = h
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = 16843009
	r = -1
	s = e ^ 572662306
	t = ((e^640034342-i|(e^218959117-i|(e-i)))&(e^r) | (s-i)&(s^r)) & -2139062144
	if t == 0 {
		h = k
		goto e
	}
	u = 16843009
	v = k + int32(uint32((t-1)&u*u)>>24) - 5
f:
	c = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
	m.StepsLeft = b - 1
	ar = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto i
	}
	E = c
j:
	d = E
b:
	m.StepsLeft = b
	return d
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ag == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	al = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	an = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		d = l2
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ap, c, 45)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = c
d:
	c = p + 1
	goto g
k:
	if l != 13 {
		goto m
	}
	g = c + 1
	if uint32(l2) <= uint32(g) {
		goto n
	}
	m.StepsLeft = b - 1
	ac = Fn6744(m, l0, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = l2
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 10
	*(*uint8)(unsafe.Add(a, uint32(ae-1))) = uint8(j)
	z = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = base.B2i32(o == j)
	if o == j {
		goto o
	}
	A = g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A
	if o == j {
		goto q
	}
	B = c
r:
	p = B
	goto d
m:
	switch l - 34 {
	case 0:
		goto s
	default:
		p = c
		goto d
	case 4:
	}
	y = c + 1
	m.StepsLeft = b - 1
	Y = Fn6744(m, l0, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3460
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3478
	m.StepsLeft = b
	return y
s:
	m.StepsLeft = b - 1
	K = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(P)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = Q - R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	n = Fn2358(m, S, w+1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	if n == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x != 0 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3479
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, n, U, x)
	goto v
n:
	m.StepsLeft = b - 1
	aa = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3460
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3425
	m.StepsLeft = b
	return g
o:
	A = z
	goto p
q:
	B = g
	goto r
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ai != 0 {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, aj, C, 16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
w:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	goto x
i:
	E = l2
	goto j
}
func Fn7137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, h, V, x, W, o, X, Y, y, z, Z, p, q, i, aa int32
	var ab, A, B, ac, C, D, E, F, G, H, ad, I, ae, c, J, af int32
	var ag, r, f, K, ah, ai, aj, s, d, L, N, ak, t, O, al, am int32
	var an, u, P, ao, Q, j, g, ap, aq, ar, as, at, au, av, aw, e int32
	var ax, k, R, S, ay, v, T, az, aA, aB, aC, aD, aE, aF, l, aG int32
	var aH, aI, aJ, aK, w, aL, aM, aN, aO int32
	_ = av
	n = 0
	U = m.G0
	h = U - 16
	m.G0 = h
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 2 {
		goto h
	}
	o = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto i
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn689(m, o, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == 0 {
		C = o
		D = y
		goto j
	}
	p = z
k:
	q = l0 - -64
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto l
	}
	A = 2
	m.StepsLeft = b - 1
	B = Fn689(m, q, A)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B != 0 {
		I = B
		goto d
	}
	C = q
	D = A
j:
	E = C
	F = 4
	G = D
	H = 9
m:
	m.StepsLeft = b - 1
	Fn672(m, H, G, 0, F, E)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	if i == 0 {
		goto n
	}
	c = p + 16
	J = 0
	m.StepsLeft = b - 1
	af = Fn10729(m, c, J, J)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = r - 16
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K == 0 {
		goto p
	}
	s = I + 16
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = r - 12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N)+24)))
	if ak != 2 {
		goto e
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if O == t {
		u = t
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if al != 13 {
		u = t
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	an = Fn6526(m, d, am)
	a = m.M
	b = m.StepsLeft
	u = an
f:
	if u != 0 {
		goto q
	}
	j = c
r:
	m.StepsLeft = b - 1
	g = Fn7653(m, d, c, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	e = Fn5452(m, d, 0, j, s)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	if k != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if az == 2 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB != 13 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aC != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aE = Fn5025(m, aD, 8576377)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 2
c:
	if j == c {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
h:
	x = 2
	m.StepsLeft = b - 1
	Fn671(m, x, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		E = n
		F = n
		G = n
		H = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
i:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Y
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	I = ab
	goto d
n:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn6548(m, 5, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, h)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	l = Fn7135(m, f, d, c, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch aH - 16 {
	case 0:
		goto g
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	m.StepsLeft = b - 1
	Fn7331(m, f, l)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn7624(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	w = Fn7139(m, d, c, s)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aN == 18 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn7586(m, w, l1, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	P = Fn4728(m, c, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if P != 0 {
		goto z
	}
	Q = c
A:
	j = Q
	goto r
z:
	Q = P
	goto A
s:
	m.StepsLeft = b - 1
	Fn7331(m, f, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7646(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	at = Fn5404(m, as, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn5432(m, g, at)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
t:
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if ay == S {
		goto B
	}
	v = 3
C:
	if uint32(v) < uint32(R) {
		goto D
	}
	T = v
E:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	goto u
B:
	v = S
	goto C
D:
	T = R
	goto E
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8538737, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn7189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, ai, aj, ak, l, A, B, al, am, an, d, ao, C, ap int32
	var aq, D, E, ar, n, f, F, as, o, p, G, q, r, H, at, I int32
	var h, au, av, s, aw, e, ax, ay, J, az, K, aA, L, aB, aC, aD int32
	var i, N, t, O, g, u, aE, P, aF, Q, j, R, S, T, U, V int32
	var v, k, w, x, W, X, y, Y, Z, aa, ab, ac, ad, aG, ae, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, af, z, aP int32
	_, _, _ = aC, aH, aJ
	ag = m.G0
	c = ag - 48
	m.G0 = c
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 39
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 38
	m.StepsLeft = b - 1
	aj = Fn709(m, ai, 8719233, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l - 16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = 0
	m.StepsLeft = b - 1
	ap = Fn10729(m, ao, C, C)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto k
	}
	D = l - 12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		goto l
	}
	n = 0
m:
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if F == f {
		e = f
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if as != 13 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n == 0 {
		goto n
	}
	if o == 0 {
		e = f
		goto b
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = 8509363
	if p == G {
		goto p
	}
	if p == 0 {
		goto q
	}
	q = p
	r = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != at {
		goto s
	}
	I = 1
	if H != 0 {
		q = q + I
		r = r + I
		goto r
	}
	h = 1
e:
	if h == 0 {
		e = f
		goto b
	}
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	s = Fn4728(m, au, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if s == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	e = s
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	J = Fn7135(m, A, d, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if J == 0 {
		goto u
	}
	if K&1 == 0 {
		goto v
	}
w:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	aN = Fn7141(m, d, J, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto x
	}
	af = 3
y:
	z = af
g:
	if e != 0 {
		goto z
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	al = *(*int32)(unsafe.Add(a, uint32(l)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	Fn6548(m, 5, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	n = base.B2i32(ar == 2)
	goto m
n:
	if o != 0 {
		goto o
	}
	goto t
p:
	h = 1
	goto e
q:
	h = 0
	goto e
s:
	h = 0
	goto e
c:
	z = 3
	goto g
u:
	if K&1 != 0 {
		goto A
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if aA&1 == 0 {
		z = 2
		goto g
	}
A:
	if n != 0 {
		goto B
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	N = c + 32
	t = 0
	if base.B2i32(i == t)|base.B2i32(N == t) != 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 58 {
		goto f
	}
	g = t
	u = O
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto i
	}
	if u != 58 {
		goto D
	}
	P = i + g + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aF == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	Q = P
E:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Q != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aH = Fn7139(m, d, j, 8762000)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
B:
	L = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	aC = Fn5452(m, d, L, aB, L)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
f:
	Q = 0
	goto E
i:
	goto f
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+(i+1)))))
	g = g + 1
	u = aE
	goto C
H:
	m.StepsLeft = b - 1
	aJ = Fn5389(m, d, 8762000, j+S+1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
F:
	R = 8664812
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = S + 1
	if T == 0 {
		goto I
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		goto J
	}
	V = 1
	v = j + V
	k = R
	w = T - V
	x = U
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(w == W)|(base.B2i32(x != X)|base.B2i32(X == W)) != 0 {
		aa = k
		ab = x
		goto L
	}
	y = 1
	Y = k + y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Z != 0 {
		v = v + y
		k = Y
		w = w - y
		x = Z
		goto K
	}
	aa = Y
	ab = 0
L:
	ac = aa
	ad = ab
M:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = ad - aG
N:
	if ae == 0 {
		goto H
	}
	goto G
I:
	ae = 0
	goto N
J:
	ac = R
	ad = 0
	goto M
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if aL&1 != 0 {
		goto c
	}
	goto w
x:
	af = 2
	goto y
z:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, u, v, O, w, x, P, Q, R, y, z, S, T, d, U int32
	var V, W, g, X, h, c, Y, A, Z, aa, B, ab, i, ac, ad, j int32
	var ae, C, k, af, D, ag, E, l, ah, s, ai, e, F, n, aj, ak int32
	var G, o, al, H, p, am, I, q, an, ao, ap, J, r, aq, K, L int32
	var N, ar, as, at int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	t = 1
	u = base.I32_rotl(f-t, int32(31))
	if t<<(uint(u)%32)&113 != 0 {
		goto m
	}
	v = 0
n:
	if v == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if l4 != O {
		goto o
	}
	if l3 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if R == l1 {
		goto g
	}
	if l0 != 0 {
		goto p
	}
q:
	z = 10786296
r:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(z)+9)))
	m.StepsLeft = a - 1
	Fn6548(m, 8, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8415614, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
d:
	if l0 != 0 {
		goto s
	}
i:
	N = 10786296
t:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(N)+9)))
	m.StepsLeft = a - 1
	Fn6548(m, 3, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
m:
	v = base.B2i32(uint32(u) <= 6)
	goto n
o:
	if l0 != 0 {
		goto u
	}
v:
	x = 10786296
w:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn6548(m, 4, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
u:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if w != 0 {
		x = w
		goto w
	}
	goto v
a:
	m.StepsLeft = a
	return 0
g:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		h = d
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	V = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if U != V {
		h = d
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if W == 9 {
		goto j
	}
	g = l1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		h = d
		goto e
	}
	if g == l2 {
		goto j
	}
	X = *(*int32)(unsafe.Add(b, uint32(g)+20))
	g = X
	goto x
p:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		z = y
		goto r
	}
	goto q
y:
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if c == 2 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if Y != 2 {
		goto b
	}
	if int32(1)<<(uint(c)%32)&12896 != 0 {
		goto z
	}
	A = 0
A:
	if base.B2i32(15 <= uint32(c))|A != 0 {
		goto d
	}
	switch f - 9 {
	case 0, 4:
		goto B
	default:
	}
C:
	if c == 14 {
		goto D
	}
	if f != 13 {
		goto b
	}
E:
	switch c - 11 {
	case 0:
		goto F
	case 1, 2:
		goto b
	case 3:
		goto G
	default:
	}
	if c != 1 {
		goto b
	}
	I = l1 + 12
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(I)))
	if q != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
	if l3 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ap != 14 {
		goto L
	}
M:
	goto h
e:
	goto y
j:
	h = -1
	goto e
k:
	m.StepsLeft = a
	return K
b:
	K = 1
	goto k
z:
	A = base.B2i32(uint32(c) <= 13)
	goto A
B:
	if uint32(c-3) <= 1 {
		goto N
	}
	switch f - 9 {
	case 0, 4:
		goto E
	default:
		goto C
	}
N:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8415827, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8415721, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
G:
	F = l1 + 12
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(F)))
	if n != 0 {
		goto P
	}
Q:
	if n != 0 {
		goto R
	}
	if l3 != 0 {
		goto S
	}
	H = l1 + 12
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(H)))
	if p != 0 {
		goto U
	}
V:
	if base.B2i32(p != 0) == 0 {
		goto b
	}
W:
	goto h
F:
	B = 0
	ab = m.G0
	i = ab - 16
	m.G0 = i
	m.StepsLeft = a - 1
	ac = Fn7206(m, l2, i+15)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = B
		goto f
	}
	j = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(i)+15)))
	if ae != j {
		e = j
		goto f
	}
	C = l1 + 12
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(C)))
	if k != 0 {
		goto Y
	}
Z:
	if k != 0 {
		s = 8415667
		goto l
	}
	if l3 == 0 {
		e = j
		goto f
	}
	D = 8415614
	ag = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ag == 14 {
		s = D
		goto l
	}
	E = l3
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(E)+24))
	if l != 0 {
		goto ab
	}
ac:
	if base.B2i32(l != 0) == 0 {
		e = j
		goto f
	}
	s = D
l:
	m.StepsLeft = a - 1
	Fn6547(m, 3, s, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 0
f:
	m.G0 = i + 16
	if e != 0 {
		goto b
	}
	K = B
	goto k
Y:
	af = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if af != 1 {
		C = k + 24
		goto X
	}
	goto Z
ab:
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ah != 14 {
		E = l
		goto aa
	}
	goto ac
P:
	aj = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if aj != 14 {
		F = n + 24
		goto O
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8546218, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
S:
	G = l3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(G)+28))
	if o != 0 {
		goto ae
	}
af:
	if o != 0 {
		goto W
	}
	goto b
ae:
	al = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if al != 1 {
		G = o
		goto ad
	}
	goto af
U:
	am = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if am != 1 {
		H = p + 24
		goto T
	}
	goto V
I:
	an = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if an != 1 {
		I = q + 24
		goto H
	}
	goto J
K:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8415667, 1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
L:
	J = l3
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(J)+24))
	if r != 0 {
		goto ah
	}
ai:
	if base.B2i32(r != 0) == 0 {
		goto b
	}
	goto M
ah:
	aq = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if aq != 14 {
		J = r
		goto ag
	}
	goto ai
s:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L != 0 {
		N = L
		goto t
	}
	goto i
	goto i
}
func Fn7517(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, D, E, n, o, p, F, G, H, i, q, r, s int32
	var I, J, K, t, L, N, u, O, P, j, k, Q, d, e, R, S int32
	var T, g, U, V, f, W, v, w, x, y, X, Y, l, Z, h, aa int32
	var z int32
	_ = O
	A = m.G0
	b = A - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	m.StepsLeft = c - 1
	D = Fn709(m, B, 8719292, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = n - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		u = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if L == i {
		u = t
		goto d
	}
	m.StepsLeft = c - 1
	Fn6548(m, 4, 1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8623891, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 3664
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	m.StepsLeft = c - 1
	O = Fn7512(m, b+48, o, i, u)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	h = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto j
	}
	z = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8623891, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	k = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+16)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == k {
		h = k
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	g = Fn4983(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -513
	l = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	h = l
	goto c
l:
	h = d
	goto c
e:
	m.StepsLeft = c - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(v) {
		goto m
	}
	w = v
n:
	x = w + 1
	if x != 0 {
		goto o
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		l = f
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	l = f
	goto f
m:
	w = e
	goto n
o:
	y = 16
	base.MemoryCopy(m, f+y, d+y, x)
	goto p
j:
	z = 6
	goto k
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, z, c, o, A, B, p, q, C, D, E, F, l, G, H, h int32
	var I, g, J, r, s, K, t, L, N, u, O, P, v, i, Q, w int32
	var f, R, S, T, x, U, V, j, W, X, y, n, Y, Z, aa, ab int32
	var ac, k, ad, d int32
	_, _, _ = A, C, aa
	e = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch o {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
	p = 1
	q = o - p
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = q
	if q != p {
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8559890)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(F) < uint32(l2) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	h = Fn7782(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if l2 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = h
	g = h
l:
	m.StepsLeft = a - 1
	Fn7833(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	s = 768
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if K&32 != 0 {
		goto m
	}
	t = base.B2i32(r&2048 == 0)
n:
	if t == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	N = Fn2088(m, L, g, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = N
f:
	u = 0
	m.StepsLeft = a - 1
	O = Fn7840(m, l0, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = e
		goto b
	}
	v = 8570795
	if l2 == 0 {
		k = v
		goto c
	}
	i = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(i+g))))
	if Q == 0 {
		f = i
		goto p
	}
	w = i + 1
	if l2 != w {
		i = w
		goto o
	}
	f = l2
p:
	if uint32(f-80) < 4294967217 {
		k = v
		goto c
	}
	if uint32(l2) < uint32(f+3) {
		goto q
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(f+g)+1)))
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = -1
	x = f + 2
	m.StepsLeft = a - 1
	U = Fn7867(m, l0, l2, x, c+28)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		goto s
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	k = X
c:
	m.StepsLeft = a - 1
	Fn7795(m, l0, k)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = e
	goto b
g:
	m.StepsLeft = a - 1
	A = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	aa = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = e
	goto b
h:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(l2) <= uint32(G) {
		g = l
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn7779(m, l0, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	base.MemoryFill(m, h, int32(0), l2)
	goto k
m:
	t = base.B2i32(r&s != s)
	goto n
q:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8583625)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = e
	goto b
r:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8546750)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = e
	goto b
t:
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x+(j+y)))) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j + f + 2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	m.StepsLeft = a - 1
	Y = Fn7804(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		k = 8393314
		goto c
	}
	d = 3
	goto b
s:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if j != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8428182)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn7951(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, g, c, r, s, I, J, d, t, u, v, w, K, L, N, j float64
	var k, O, P, Q, R, e, S, l, n, T, U, V, W, f, E, F float64
	var G, X, Y, x, H float64
	var o, y, p, z, q, A, Z, h, B, aa, ab, i, C, ac int32
	D = float64(0)
	if base.F64_ne(l0, D) != 0 {
		g = base.F64_mul(l0, float64(3.141592653589793))
		if base.F64_eq(g, float64(0)) != 0 {
			x = D
		} else {
			if base.F64_lt(g, float64(0)) != 0 {
				c = base.F64_neg(g)
			} else {
				c = g
			}
			if base.F64_lt(c, float64(8)) != 0 {
				r = float64(1)
				o = 56
				y = 7
				s = float64(2701.1227108923235)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= y {
						I = *(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[77])))
						J = *(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[78])))
						r = base.F64_add(base.F64_mul(c, base.F64_mul(c, r)), I)
						o = o - 8
						y = y - 1
						s = base.F64_add(base.F64_mul(c, base.F64_mul(c, s)), J)
						continue
					}
					break
					break
				}
				x = base.F64_mul(g, base.F64_div(s, r))
			} else {
				d = base.F64_div(float64(8), c)
				p = 32
				z = 4
				t = float64(1)
				u = float64(1.2571716929145342)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if z < 0 {
						break
					}
					X = *(*float64)(unsafe.Add(b, uint32(p)+uint32(_consts[79])))
					Y = *(*float64)(unsafe.Add(b, uint32(p)+uint32(_consts[80])))
					p = p - 8
					z = z - 1
					t = base.F64_add(base.F64_mul(d, base.F64_mul(d, t)), X)
					u = base.F64_add(base.F64_mul(d, base.F64_mul(d, u)), Y)
					continue
					break
				}
				q = 32
				A = 4
				v = float64(1)
				w = float64(0.03532840052740124)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= A {
						K = *(*float64)(unsafe.Add(b, uint32(q)+uint32(_consts[81])))
						L = *(*float64)(unsafe.Add(b, uint32(q)+uint32(_consts[82])))
						q = q - 8
						A = A - 1
						v = base.F64_add(base.F64_mul(d, base.F64_mul(d, v)), K)
						w = base.F64_add(base.F64_mul(d, base.F64_mul(d, w)), L)
						continue
					}
					break
					break
				}
				Z = m.G0
				h = Z - 16
				m.G0 = h
				B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
				if uint32(B) <= 1072243195 {
					if uint32(B) < 1045430272 {
						e = c
					} else {
						m.StepsLeft = a - 1
						N = Fn10510(m, c, float64(0), 0)
						b = m.M
						a = m.StepsLeft
						e = N
					}
				} else {
					if 2146435072 <= uint32(B) {
						e = base.F64_sub(c, c)
					} else {
						m.StepsLeft = a - 1
						aa = Fn10509(m, c, h)
						b = m.M
						a = m.StepsLeft
						j = *(*float64)(unsafe.Add(b, uint32(h)+8))
						k = *(*float64)(unsafe.Add(b, uint32(h)))
						switch aa&3 - 1 {
						case 0:
							m.StepsLeft = a - 1
							P = Fn10508(m, k, j)
							b = m.M
							a = m.StepsLeft
							e = P
						case 1:
							m.StepsLeft = a - 1
							Q = Fn10510(m, k, j, 1)
							b = m.M
							a = m.StepsLeft
							e = base.F64_neg(Q)
						case 2:
							m.StepsLeft = a - 1
							R = Fn10508(m, k, j)
							b = m.M
							a = m.StepsLeft
							e = base.F64_neg(R)
						default:
							m.StepsLeft = a - 1
							O = Fn10510(m, k, j, 1)
							b = m.M
							a = m.StepsLeft
							e = O
						}
					}
				}
				m.G0 = h + 16
				ab = m.G0
				i = ab - 16
				m.G0 = i
				C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
				if uint32(C) <= 1072243195 {
					if uint32(C) < 1044816030 {
						f = float64(1)
					} else {
						m.StepsLeft = a - 1
						S = Fn10508(m, c, float64(0))
						b = m.M
						a = m.StepsLeft
						f = S
					}
				} else {
					if 2146435072 <= uint32(C) {
						f = base.F64_sub(c, c)
					} else {
						m.StepsLeft = a - 1
						ac = Fn10509(m, c, i)
						b = m.M
						a = m.StepsLeft
						l = *(*float64)(unsafe.Add(b, uint32(i)+8))
						n = *(*float64)(unsafe.Add(b, uint32(i)))
						switch ac&3 - 1 {
						case 0:
							m.StepsLeft = a - 1
							U = Fn10510(m, n, l, 1)
							b = m.M
							a = m.StepsLeft
							f = base.F64_neg(U)
						case 1:
							m.StepsLeft = a - 1
							V = Fn10508(m, n, l)
							b = m.M
							a = m.StepsLeft
							f = base.F64_neg(V)
						case 2:
							m.StepsLeft = a - 1
							W = Fn10510(m, n, l, 1)
							b = m.M
							a = m.StepsLeft
							f = W
						default:
							m.StepsLeft = a - 1
							T = Fn10508(m, n, l)
							b = m.M
							a = m.StepsLeft
							f = T
						}
					}
				}
				m.G0 = i + 16
				E = float64(0.7071067811865475)
				F = base.F64_mul(base.F64_sqrt(base.F64_div(float64(2), base.F64_mul(c, float64(3.141592653589793)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(e, f), E), base.F64_div(u, t)), base.F64_mul(base.F64_mul(base.F64_add(e, f), E), base.F64_mul(d, base.F64_div(w, v)))))
				if base.F64_lt(g, float64(0)) != 0 {
					G = base.F64_neg(F)
				} else {
					G = F
				}
				x = G
			}
		}
		H = base.F64_div(x, base.F64_add(l0, l0))
	} else {
		H = float64(0.7853981633974483)
	}
	m.StepsLeft = a
	return H
}
func Fn7980(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, O, w, d, c, P, x, Q, y, R, z, A, S, B, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, C, ad, D, p, ae, i, q, af int32
	var ag, ah, r, j, f, ai, aj, E, F, G, H, ak, al, s, I, am int32
	var an, g, ao, ap, t, aq, k, ar, as, l, n, u, at, h, o, v int32
	var au, av, aw, J, ax, K, L, ay, N int32
	e = 0
	O = m.G0
	w = 16
	d = O - w
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn4990(m, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	H = -1
g:
	s = H
d:
	if s == 0 {
		goto h
	}
	N = e
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return N
c:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = -1
	goto d
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		s = -1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		goto c
	}
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y < 0 {
		z = -1
		goto k
	}
	if y&128 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn7976(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn7976(m, l0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	if B == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	V = Fn7704(m, 4, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Z = Fn7704(m, X<<2, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn4990(m, ab*ac<<2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	if C == 0 {
		goto b
	}
	D = e
	p = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if !(p < ae) {
		*(*int32)(unsafe.Add(b, uint32(d+12))) = c
		H = 0
		goto g
	}
	i = 0
	q = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i < af {
		goto n
	}
	D = q
	p = p + 1
	goto l
o:
	i = i + 8
	q = f
	goto m
n:
	m.StepsLeft = a - 1
	ag = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = i
	j = 7
	f = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == -1 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r < ai {
		goto q
	}
	F = f
r:
	G = 1
	r = r + G
	j = j - G
	f = F
	goto p
q:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = 1
	*(*int32)(unsafe.Add(b, uint32(aj+f<<2))) = int32(uint32(ag)>>(uint(j)%32)) & E
	F = f + E
	goto r
h:
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	am = *(*int32)(unsafe.Add(b, uint32(I)+4))
	an = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	g = Fn7711(m, am, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	t = 255
	m.StepsLeft = a - 1
	aq = Fn7720(m, g, t, t, t, 0)
	b = m.M
	a = m.StepsLeft
	k = 0
	m.StepsLeft = a - 1
	ar = Fn7720(m, g, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = as
	n = e
	u = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if at <= n {
		K = l
		L = g
		goto e
	}
	h = 0
	o = l
	v = u << 2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if h < au {
		goto v
	}
	l = o
	n = n + 1
	u = h + u
	goto t
e:
	m.StepsLeft = a - 1
	Fn7978(m, K)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L
	goto i
s:
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	K = ap
	L = 0
	goto e
v:
	av = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(b, uint32(av+v)))
	if aw == 1 {
		goto w
	}
	J = ar
x:
	m.StepsLeft = a - 1
	Fn7725(m, g, h, n, J)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = h + 1
	o = ax
	v = v + 4
	goto u
w:
	J = aq
	goto x
}
func Fn8068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, ab, aK, L, e, aL, aM, q, aN, ac, ad, N, O, ae, af int32
	var aO, aP, ag, r, ah, s, ai, aj, P, ak, aQ, d, t, aR, Q, u int32
	var aS, al, am, R, S, an, ao, aT, aU, ap, v, aq, w, ar, aV, aW int32
	var T, as, aX, at, au, av, x, y, z, A, B, aY, U, aZ, aw, c int32
	var k, a0, a1, f, C, a2, a3, V, D, a4, a5, a6, a7, E, F, G int32
	var H, ax, a8, l, ay, az, aA, aB, g, h, i, n, o, a9, ba, bb int32
	var aC, bc, aD, bd, aE, be, aF, W, X, p, aG, I, J, K, Y, Z int32
	var aH, bf, aa, bg, aI, bh int32
	j = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aQ + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(aZ-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = k
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	if a1 != 0 {
		goto d
	}
	f = 0
	C = 5156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 <= f {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	if a3 != 0 {
		goto p
	}
	D = k + C
	a4 = *(*int32)(unsafe.Add(a, uint32(D+1044)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-5140)))
	E = a4
	F = a5
	G = a6
	H = a7
q:
	ax = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if a8 == ax {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn671(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aX + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if q == e {
		d = e
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[83]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+N)))
	if aP != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aS&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, _consts[83]))
	T = aW
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+R)))
	if aU != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aV
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = Z - 16
	m.StepsLeft = b - 1
	Fn4647(m, aH)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z-12))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa
	if aI&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = 0
	if ay < l {
		goto J
	}
	az = ay
K:
	aA = -1
	aB = c + 6200
	g = aB
	h = ax
	i = aA
	n = aA
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != az {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aB))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aG = X
P:
	Y = aG
	goto i
J:
	az = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if a9 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if h == ba {
		I = i
		J = n
		K = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bb - G
	bc = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bc - H
	bd = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bd - F
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = be - E
	W = aC*aC + aD*aD + aE*aE + aF*aF
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aG = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	goto I
}
func Fn8069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, ab, aL, L, e, aM, aN, q, aO, ac, ad, N, O, ae, af int32
	var aP, aQ, ag, r, ah, s, ai, aj, P, ak, aR, d, t, aS, Q, u int32
	var aT, al, am, R, S, an, ao, aU, aV, ap, v, aq, w, ar, aW, aX int32
	var T, as, aY, at, au, av, x, y, z, A, B, aZ, U, a0, aw, c int32
	var k, a1, a2, f, C, a3, a4, V, D, ax, a5, a6, a7, a8, E, F int32
	var G, H, ay, a9, l, az, aA, aB, aC, g, h, i, n, o, ba, bb int32
	var bc, aD, bd, aE, be, aF, bf, aG, W, X, p, aH, I, J, K, Y int32
	var Z, aI, bg, aa, bh, aJ, bi int32
	j = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aR + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(a0-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	if a2 != 0 {
		goto d
	}
	f = 0
	C = 4132
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 <= f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	if a4 != 0 {
		goto p
	}
	D = k + C
	ax = 2068
	a5 = *(*int32)(unsafe.Add(a, uint32(D+ax)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	E = a5
	F = a6
	G = a7
	H = a8
q:
	ay = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if a9 == ay {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn671(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aY + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if q == e {
		d = e
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[83]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if aQ != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[83]))
	T = aX
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	if aV != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aW
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = Z - 32
	m.StepsLeft = b - 1
	Fn4647(m, aI)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-24))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z-28))) = bh
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	if aJ&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 0
	if az < l {
		goto J
	}
	aA = az
K:
	aB = -1
	aC = c + 6200
	g = aC
	h = ay
	i = aB
	n = aB
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != aA {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aC))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aH = X
P:
	Y = aH
	goto i
J:
	aA = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	ba = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if ba != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if h == bb {
		I = i
		J = n
		K = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aD = bc - G
	bd = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aE = bd - H
	be = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aF = be - F
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = bf - E
	W = aD*aD + aE*aE + aF*aF + aG*aG
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aH = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	goto I
}
func Fn8101(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, L, c, N, v, O, k, e, P, Q, l, R, w, x, p, q int32
	var y, z, S, T, A, n, B, o, C, U, r, D, V, s, W, X int32
	var E, Y, Z, t, aa, ab, F, ac, ad, u, G, ae, af, ag, ah, f int32
	var g, h, i, j, ai, H, aj, I, ak, J, al, am, an, K int32
	d = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 4 {
		goto i
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto j
	}
	r = e
k:
	D = 1
	if r == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = 0
	g = D
	h = k
	i = V + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, j, g, i, f, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 256 <= uint32(H) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 256 <= uint32(I) {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 256 <= uint32(J) {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(am-40)))
	m.StepsLeft = b - 1
	K = Fn7720(m, an, H, I, J, 0)
	a = m.M
	b = m.StepsLeft
	if K < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto c
i:
	v = 4
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	s = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto q
	}
	E = 2
	m.StepsLeft = b - 1
	Y = Fn696(m, s, c+44, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	f = 0
	g = E
	h = s
	i = d
	j = 9
	goto b
j:
	if e == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == e {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if R&1 != 0 {
		goto r
	}
	A = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == e)
	if n == e {
		o = B
		goto e
	}
	if n != 0 {
		A = n
		goto s
	}
	o = B
e:
	C = o
t:
	if C != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	r = U
	goto k
r:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto u
	}
	x = w + 1
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = x - 1
	y = 0
	z = base.B2i32(q != y)
	if q == y {
		o = z
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	if T != e {
		x = q
		p = p + 4
		goto v
	}
	o = z
	goto e
u:
	C = 0
	goto t
l:
	f = 18
	g = D
	h = k
	i = d
	j = 9
	goto b
g:
	t = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto w
	}
	F = 3
	m.StepsLeft = b - 1
	ac = Fn696(m, t, c+40, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	f = 0
	g = F
	h = t
	i = d
	j = 9
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	goto g
h:
	u = l0 + 96
	G = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == G {
		goto x
	}
	m.StepsLeft = b - 1
	ag = Fn696(m, u, c+36, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto f
	}
	f = 0
	g = G
	h = u
	i = d
	j = 9
	goto b
w:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn8116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, c, ai, J, aj, p, j, ak, al, q, am, K, L, w, x int32
	var N, O, an, ao, P, r, Q, s, R, ap, y, S, z, aq, ar, T int32
	var as, at, au, A, av, aw, U, ax, ay, B, V, az, aA, aB, aC, C int32
	var aD, aE, W, aF, aG, D, aH, X, Y, aI, aJ, e, f, g, h, i int32
	var aK, aL, E, aM, t, k, l, n, o, F, aN, Z, aa, G, ab, ac int32
	var H, aO, ad, ae, I, af, ag, u, v int32
	d = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 6 {
		goto k
	}
	p = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[83]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 8 {
		goto l
	}
	y = j
m:
	S = 1
	if y != 0 {
		goto n
	}
	e = 18
	f = p
	g = S
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	t = *(*int32)(unsafe.Add(a, uint32(aM-40)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(k != n)|base.B2i32(l != o) == 0 {
		goto p
	}
	if o < l {
		goto q
	}
	F = o
r:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = aN - 1
	if F < Z {
		goto s
	}
	aa = Z
t:
	if l < o {
		goto u
	}
	G = o
v:
	ab = 0
	if ab < G {
		goto w
	}
	ac = ab
x:
	if n < k {
		goto y
	}
	H = n
z:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = aO - 1
	if H < ad {
		goto A
	}
	ae = ad
B:
	if k < n {
		goto C
	}
	I = n
D:
	af = 0
	if af < I {
		goto E
	}
	ag = af
F:
	u = ac
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < u {
		goto f
	}
	v = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= ae {
		goto I
	}
	u = u + 1
	goto G
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aL
	goto e
k:
	J = 6
	m.StepsLeft = b - 1
	Fn671(m, J, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	A = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto K
	}
	U = 3
	m.StepsLeft = b - 1
	ax = Fn696(m, A, c+24, U)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto h
	}
	e = 0
	f = A
	g = U
	h = d
	i = 9
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = 0
	f = p
	g = S
	h = au + 16
	i = 3
	goto a
c:
	z = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto L
	}
	T = 2
	m.StepsLeft = b - 1
	as = Fn696(m, z, c+28, T)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto g
	}
	e = 0
	f = z
	g = T
	h = d
	i = 9
	goto a
l:
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q == j {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto M
	}
	P = q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(r == j)
	if r == j {
		s = Q
		goto d
	}
	if r != 0 {
		P = r
		goto N
	}
	s = Q
d:
	R = s
O:
	if R != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	y = ap
	goto m
M:
	K = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if K == 0 {
		goto P
	}
	L = K + 1
	w = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L - 1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		s = O
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+w)))
	if ao != j {
		L = x
		w = w + 4
		goto Q
	}
	s = O
	goto d
P:
	R = 0
	goto O
L:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	goto g
h:
	B = l0 + 96
	V = 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if az == V {
		goto R
	}
	m.StepsLeft = b - 1
	aB = Fn696(m, B, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto i
	}
	e = 0
	f = B
	g = V
	h = d
	i = 9
	goto a
K:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	goto h
i:
	C = l0 + 112
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aD == 4 {
		goto S
	}
	W = 5
	m.StepsLeft = b - 1
	aF = Fn696(m, C, c+16, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto j
	}
	e = 0
	f = C
	g = W
	h = d
	i = 9
	goto a
R:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	goto i
j:
	D = l0 + 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aH == 4 {
		goto T
	}
	Y = 6
	m.StepsLeft = b - 1
	aI = Fn696(m, D, c+12, Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto J
	}
	e = 0
	f = D
	g = Y
	h = d
	i = 9
	goto a
S:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	E = X
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto o
f:
	goto U
p:
	m.StepsLeft = b - 1
	Fn7725(m, t, k, l, E)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	F = l
	goto r
s:
	aa = F
	goto t
u:
	G = l
	goto v
w:
	ac = G
	goto x
y:
	H = k
	goto z
A:
	ae = H
	goto B
C:
	I = k
	goto D
E:
	ag = I
	goto F
I:
	m.StepsLeft = b - 1
	Fn7725(m, t, v, u, E)
	a = m.M
	b = m.StepsLeft
	v = v + 1
	goto H
}
func Fn8291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var C, q, D, r, d, E, n, s, F, G, H, e, f, g, I, J int32
	var K, L, N, O, h, t, P, Q, R, S, b, u, v, w, x, T int32
	var i, j, k, y, U, z, V, A, W, B, o, l, p int32
	if l1 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D | base.B2i32(uint32(r) < uint32(l2|q))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(d+l2) <= uint32(r) {
		goto b
	}
	n = l1 + l2
	if d != 0 {
		goto c
	}
	h = l1
d:
	t = n - 16
	if uint32(h) <= uint32(t) {
		goto e
	}
	l = h
f:
	if uint32(n) <= uint32(l) {
		goto a
	}
	p = n - l
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
a:
	m.StepsLeft = c
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + l2
	m.StepsLeft = c
	return
i:
	base.MemoryCopy(m, l0+d+24, l1, l2)
	goto j
c:
	s = 16 - d
	if s != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = -2048144777
	f = 13
	g = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(G+H*e, f) * g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(I+J*e, f) * g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(K+L*e, f) * g
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(N+O*e, f) * g
	h = l1 - F + 16
	goto d
k:
	base.MemoryCopy(m, l0+24+d, l1, s)
	goto l
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = h
	u = P
	v = Q
	w = R
	x = S
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -2048144777
	j = 13
	k = -1640531535
	y = base.I32_rotl(T*i+x, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = base.I32_rotl(U*i+w, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = base.I32_rotl(V*i+v, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = base.I32_rotl(W*i+u, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	o = b + 16
	if uint32(o) <= uint32(t) {
		b = o
		u = B
		v = A
		w = z
		x = y
		goto m
	}
	l = o
	goto f
g:
	base.MemoryCopy(m, l0+24, l, p)
	goto h
}
func Fn8353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, c, o, Y, Z, B, p, q, C, D, E, r, i, F, e int32
	var G, H, I, J, K, L, N, O, s, t, u, v, w, x, P, aa int32
	var d, Q, f, j, R, ab, ac, g, ad, S, ae, af, ag, ah, y, k int32
	var l, ai, T, aj, ak, al, am, an, ao, ap, U, V, W, n, aq, z int32
	var ar, as, at, au, h, av int64
	_, _, _ = ag, aj, am
	A = 0
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == A {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	B = l2
	p = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q != 0 {
		goto l
	}
m:
	z = 0
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return z
f:
	z = -1
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aq
	p = n
	goto k
l:
	if q != 46 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = (U - 1) & p
	if V != 0 {
		goto o
	}
	W = 0
p:
	if ap != W+p {
		z = -1
		goto g
	}
	goto m
n:
	C = c + 44
	D = c + 40
	E = c + 36
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch i - 73 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	F = 2
	switch i - 81 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	switch i - 105 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	switch i - 113 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	I = H & (e - 1)
	if I != 0 {
		goto q
	}
	J = G
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = J + H
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(e) < uint32(K) {
		goto s
	}
	L = e
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = L
	N = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32((O-48)&255) {
		goto u
	}
	t = G
	v = N
	x = O
	s = t
	u = v
	w = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((w-48)&255) {
		d = s
		Q = u
		goto j
	}
	P = u + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	t = s*10 + w - 48
	v = P
	x = aa
	s = t
	u = v
	w = x
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = d*f + j
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if uint32(ac) < uint32(R) {
		goto f
	}
	if uint32((q-65)&255) < 26 {
		n = R
		goto d
	}
	if base.B2i32(f != 1)|base.B2i32(uint32(d) < 2) == 0 {
		goto x
	}
	y = d
	k = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto z
	}
	l = k + o
	switch f - 2 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = au
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(h)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = c + 16
	m.StepsLeft = b - 1
	aj = Fn4551(m, ai, T)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 8 {
		goto D
	}
E:
	y = y - 1
	k = f + k
	goto y
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 8
	goto c
h:
	e = 4
	goto c
q:
	J = e - I
	goto r
s:
	L = K
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	goto w
u:
	d = 1
	Q = N
	goto j
x:
	m.StepsLeft = b - 1
	g = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	S = g + 16
	if d != 0 {
		goto F
	}
G:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4551(m, af, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = d + j
	goto d
F:
	base.MemoryCopy(m, S, j+o, d)
	goto G
z:
	n = k
	goto d
C:
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	h = at
	goto e
B:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	h = as
	goto e
A:
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
	h = ar
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	av = int64(uint64(h) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(av)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	am = Fn4551(m, al, T)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto E
o:
	W = U - V
	goto p
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, av, c, aw, A, O, B, e, C, P, Q, R, D, t, S, d int32
	var T, U, V, W, X, Y, Z, aa, E, F, G, H, I, J, ab, ax int32
	var f, ac, j, k, ad, ay, az, l, aA, aB, aC, ae, aD, af, aE, ag int32
	var ah, u, aF, aG, n, aH, ai, aI, K, h, g, o, aJ, aK, aL, aj int32
	var aM, ak, aN, al, am, v, aO, aP, p, aQ, q, w, r, aR, aS, aT int32
	var an, aU, ao, aV, ap, aq, x, aW, aX, s, aY, L, ar, aZ, a0, as int32
	var at, au, y, N, a1, i int32
	var a2 int64
	z = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aw != 7 {
		i = -1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = l2
	B = z
	e = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if C != 0 {
		goto r
	}
s:
	i = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
t:
	i = -999
	goto a
l:
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a1
	B = y
	e = N
	goto q
r:
	if C != 46 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = (as - 1) & B
	if at != 0 {
		goto v
	}
	au = 0
w:
	if a0 != au+B {
		goto l
	}
	goto s
u:
	P = c + 12
	Q = c + 8
	R = c + 4
	D = *(*int32)(unsafe.Add(a, uint32(P)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch t - 73 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	S = 2
	switch t - 81 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	switch t - 105 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	switch t - 113 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	d = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = U & (d - 1)
	if V != 0 {
		goto x
	}
	W = T
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = W + U
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d) < uint32(X) {
		goto z
	}
	Y = d
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = Y
	Z = D + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32((aa-48)&255) {
		goto B
	}
	F = T
	H = Z
	J = aa
	E = F
	G = H
	I = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((I-48)&255) {
		f = E
		ac = G
		goto o
	}
	ab = G + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = E*10 + I - 48
	H = ab
	J = ax
	E = F
	G = H
	I = J
	goto C
D:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = f*j + k
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if uint32(az) < uint32(ad) {
		goto l
	}
	if uint32((C-65)&255) < 26 {
		goto E
	}
	if base.B2i32(j != 1)|base.B2i32(uint32(f) < 2) == 0 {
		goto F
	}
	K = f
	h = k
	g = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		y = h
		N = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aJ&4 != 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = ak + (aN|g)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto e
	}
	v = am + ak
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if g == aO {
		goto J
	}
K:
	al = v + 12
	goto I
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = 8
	goto c
m:
	d = 4
	goto c
x:
	W = d - V
	goto y
z:
	Y = X
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ac
	goto D
B:
	f = 1
	ac = Z
	goto o
E:
	y = ad
	N = e
	goto d
F:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA&4 != 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aE|e)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto f
	}
	u = ah + af
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if e == aF {
		goto N
	}
O:
	ag = u + 12
	goto M
P:
	if f != 0 {
		goto Q
	}
R:
	y = f + k
	N = e + 1
	goto d
g:
	i = -1000 - k
	goto a
S:
	if n == 0 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aH != 6 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aI == f {
		goto P
	}
	goto g
h:
	goto S
f:
	n = 0
	goto h
L:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aB) <= uint32(e) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aC + e<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aD != 0 {
		n = ae
		goto h
	}
	goto f
N:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aG == 0 {
		n = u
		goto h
	}
	goto O
Q:
	base.MemoryCopy(m, k+A, ai+16, f)
	goto R
T:
	q = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if j == 8 {
		goto U
	}
	L = h + A
	switch j - 2 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(w)
p:
	ar = q
X:
	K = K - 1
	h = h + j
	g = ar
	goto G
Y:
	if p != 0 {
		goto Z
	}
aa:
	i = -1000 - h
	goto a
i:
	goto Y
e:
	p = 0
	goto i
H:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aK) <= uint32(g) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = aL + g<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aM != 0 {
		p = aj
		goto i
	}
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aP == 0 {
		p = v
		goto i
	}
	goto K
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aQ == 4 {
		goto T
	}
	goto aa
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR&4 != 0 {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = ao + (aV|q)<<2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto j
	}
	x = aq + ao
	aW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if q == aW {
		goto ad
	}
ae:
	ap = x + 12
	goto ac
af:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(h+A))) = base.I64_extend_i32_u(w) | a2<<32
	ar = g + 2
	goto X
ag:
	if s != 0 {
		goto ah
	}
ai:
	i = -1000 - h
	goto a
k:
	goto ag
j:
	s = 0
	goto k
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(aS) <= uint32(q) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	an = aT + q<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aU != 0 {
		s = an
		goto k
	}
	goto j
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aX == 0 {
		s = x
		goto k
	}
	goto ae
ah:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aY == 4 {
		goto af
	}
	goto ai
W:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	goto p
V:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(w)
	goto p
v:
	au = as - at
	goto w
}
func Fn8370(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, z, U, k, d, V, s, l, W, A, B, t, u, C int32
	var D, X, Y, E, n, F, o, G, Z, p, H, aa, ab, v, ac, ad int32
	var ae, af, I, J, K, ag, w, L, ah, ai, x, aj, ak, N, al, am int32
	var O, f, g, h, i, j, an, P, ao, ap, aq, q, y, Q, R, r int32
	var ar, as, at, au, av, aw, S int32
	e = 0
	T = m.G0
	c = T - 1040
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto i
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto j
	}
	w = d
k:
	L = 1
	if w == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = L
	g = 0
	h = 3
	i = k
	j = ah + 16
b:
	m.StepsLeft = b - 1
	Fn672(m, h, f, j, g, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	m.G0 = c + 1040
	m.StepsLeft = b
	return
c:
	P = p - 12
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	q = aq
	y = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto f
	}
	Q = 1024
	if uint32(Q) <= uint32(q) {
		goto o
	}
	R = q
p:
	m.StepsLeft = b - 1
	r = Fn3126(m, ai, c, R)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if r <= 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	at = *(*int32)(unsafe.Add(a, uint32(p-16)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, as, c, r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	S = aw - r
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = S
	q = S
	y = r + y
	goto n
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		f = 0
		g = e
		h = 1
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if z == 2 {
		goto c
	}
	x = l0 + 80
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == 4 {
		goto q
	}
	N = 3
	m.StepsLeft = b - 1
	al = Fn696(m, x, c+1036, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	O = 0
	f = N
	g = O
	h = 9
	i = x
	j = O
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		p = s
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == d {
		p = s
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 != 0 {
		goto r
	}
	E = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto d
	}
	if n != 0 {
		E = n
		goto s
	}
	o = F
d:
	G = o
t:
	if G == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = Z
h:
	H = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 9 {
		goto v
	}
w:
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	if I != 0 {
		goto x
	}
	J = 9
y:
	if I != 0 {
		goto z
	}
	K = 14
A:
	f = 2
	g = K
	h = J
	i = H
	j = e
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, _consts[88]))
	w = ag
	goto k
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto B
	}
	B = A + 1
	t = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = B - 1
	C = 0
	D = base.B2i32(u != C)
	if u == C {
		o = D
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+t)))
	if Y != d {
		B = u
		t = t + 4
		goto C
	}
	o = D
	goto d
B:
	G = 0
	goto t
v:
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ab == ac {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[90]))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad == ae {
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
x:
	J = 1
	goto y
z:
	K = 0
	goto A
l:
	f = L
	g = 18
	h = 9
	i = k
	j = e
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = ak
	goto c
m:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8403590, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	goto D
o:
	R = Q
	goto p
}
func Fn8372(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, A, B, C, D, E, k, e, F, G, d, H, f, g int32
	var I, r, h, J, K, L, N, O, i, P, Q, l, R, s, S, T int32
	var U, V, W, X, Y, Z, t, aa, ab, ac, ad, u, ae, af, ag, ah int32
	var ai, aj, ak, al, am, v, an, ao, ap, aq, ar, as, at, j, au, w int32
	var x, n, o, p, av, aw, q, ax, ay, az, aA int32
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(y)
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	C = Fn709(m, A, 8607211, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	e = k - 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 0 {
		goto c
	}
	d = k - 16
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	h = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, h, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k-8))))
	if O&1 != 0 {
		goto d
	}
e:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn8361(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if at == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4981(m, f, 2, 24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = f << 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	n = x
	o = h
	p = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto h
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(az)
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8403590, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	i = k - 4
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	l = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != Q {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, U, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+32))
	af = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ad, h, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, h, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if v != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4930(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	s = R + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = S ^ 106
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(T)
	l = l + 1
	goto i
k:
	base.MemoryFill(m, al, int32(0), v)
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>4))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	q = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax&15)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(ay)
	n = n + 2
	o = o + q
	p = p - q
	goto g
}
func Fn8432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, g, h, i, r, s, t, u, c, j, f, v, w, x, y int32
	var k, l, z, A, B, C, D, E, F, G, n, o, p, d int32
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch q {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	default:
		d = e
	}
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	d = e
	goto b
m:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = int32(uint32(c)>>8) & 255
	f = int32(uint32(c) >> 24)
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>14)&1020|int32(uint32(j)>>4), v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if 0 <= x {
		goto d
	}
	m.StepsLeft = b
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u | (l0&63 ^ 32)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t | (l0<<8&16128 ^ 8192)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s | (l0<<16&4128768 ^ 2097152)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0<<24&1056964608 ^ 536870912
	goto a
h:
	if l0 != 10 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	r = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[92]))))
	if r != l0 {
		goto o
	}
	if i != 5 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 2
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g|base.B2i32(l0 != 98) == 0 {
		goto p
	}
	if l0 == 10 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g + 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 4294967297
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
d:
	if uint32(c) < 33554432 {
		goto e
	}
	k = -1
	l = c & 255
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, j<<4|int32(uint32(l)>>2), z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B < 0 {
		d = k
		goto b
	}
	if uint32(c) < 50331648 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0&63|l<<6^32, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F < 0 {
		d = k
		goto b
	}
e:
	if uint32(c) < 67108864 {
		goto r
	}
	n = 4
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	o = f - 3
	if uint32(o) <= uint32(f) {
		goto t
	}
	p = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p << 24
	goto a
c:
	m.StepsLeft = b
	return 0
r:
	n = 8
	goto s
t:
	p = o
	goto u
}
func Fn8567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, u, v, k, w, x, d, l, n, o, p, y int32
	var z, A, B, q, C, D, E, F, r, G, H, I, J, s, K, L int32
	var N, O, t, P, Q, R, S, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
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
	switch l0 - 14 {
	case 0:
		goto l
	case 1:
		e = 0
		goto c
	default:
	}
	if l0 == 27 {
		goto m
	}
	g = c & 16
	h = 0
	if base.B2i32(g == h)|base.B2i32(93 < uint32(l0-33)) == h {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(127 < uint32(l0))|g == 0 {
		goto o
	}
	k = -1
	m.StepsLeft = b - 1
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, k, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	f = k
d:
	m.StepsLeft = b
	return f
e:
	m.StepsLeft = b
	return -1
a:
	f = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	goto a
l:
	e = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if l0 == 67 {
		goto a
	}
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 0 <= R {
		goto a
	}
	f = t
	goto d
j:
	if l0 == 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	s = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		goto a
	}
	f = s
	goto d
i:
	if l0 == 36 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	r = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, r, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	f = r
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(d-33) <= 37 {
		goto r
	}
	if base.B2i32(d == 73)|base.B2i32(93 < uint32(l0-33))|base.B2i32(56 <= uint32(d-71)) != 0 {
		goto f
	}
	l = l0 + d*94 - 6674
	if 5202 < uint32(l) {
		goto g
	}
	n = l<<1 + 11148446
s:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		p = o
		goto t
	}
g:
	p = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, p, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		goto e
	}
	goto a
m:
	e = c + 2
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = 17
	goto c
o:
	m.StepsLeft = b - 1
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if 0 <= u {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	q = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	f = q
	goto d
r:
	if 94 <= uint32(l0-33) {
		goto f
	}
	if base.B2i32(d == 34)&base.B2i32(102 <= uint32(l0)) != 0 {
		goto g
	}
	n = d*380 + l0<<1 + 11121650
	goto s
q:
	e = c + 1
	goto c
p:
	e = c + 1
	goto c
}
func Fn8570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, i, v, w, x, y, j, k, h, f, l, n int32
	var e, z, A, B, C, o, D, E, F, G, p, H, I, J, K, L int32
	var q, N, O, P, Q, d, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l0 == 126 {
		d = c + 2
		goto a
	}
	if c == 16 {
		goto m
	}
	if base.B2i32(127 < uint32(l0))|c != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
h:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return g
c:
	g = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto c
l:
	p = 0
	if base.B2i32(l0 != 125)|base.B2i32(c != 18) == p {
		d = p
		goto a
	}
	switch l0 - 123 {
	case 0:
		goto n
	case 1, 2:
		goto f
	case 3:
		goto o
	default:
	}
	if l0 == 10 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c - 2
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto c
	}
	g = q
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	if 93 < uint32(l0-33) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto i
	}
	k = 192
	h = l0 + j*k
	f = h - k
	switch h - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if f == 6180 {
		e = 12539
		goto e
	}
r:
	if base.B2i32(f&32736 == 7200)|base.B2i32(uint32(f-6368) < 11) != 0 {
		goto j
	}
	l = h - 128
	if base.B2i32(l == 6499)|base.B2i32(uint32(f-7547) < 10) != 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[93]))))
	if n != 0 {
		e = n
		goto e
	}
j:
	e = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		goto h
	}
	goto c
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	g = i
	goto d
m:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 17
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	o = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	g = o
	goto d
s:
	e = 8741
	goto e
q:
	e = 8213
	goto e
p:
	d = c - 2
	goto a
o:
	if c != 2 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = L - 2
	goto a
n:
	if c != 2 {
		goto f
	}
	d = 16
	goto a
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, u, d, L, N, v, w, x, O, y, P, Q, R, S, z int32
	var f, A, T, U, p, q, V, B, r, C, j, k, W, D, X, Y int32
	var E, s, F, t, h, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, l, am, an, ao, G, ap, H, aq, I, J, n, ar, as int32
	var o, at, au, av, aw, ax, ay, az, g, aA, e int32
	_ = T
	K = m.G0
	c = K - 128
	m.G0 = c
	u = 12715888
	m.StepsLeft = b - 1
	d = Fn8817(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l2 == 0 {
		e = u
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	v = 0
	if base.B2i32(N == v)|base.B2i32(d == v) != 0 {
		e = u
		goto b
	}
	w = 1
	x = l3 - w
	if uint32(w) < uint32(x) {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if O == 0 {
		goto h
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8581254, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 12715904
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn8818(m, c+116, l0, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if f != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = H + (aq|l)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	n = J + H
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ar {
		goto r
	}
s:
	I = n + 12
	goto q
n:
	m.StepsLeft = b - 1
	Fn4471(m, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(x) < 2 {
		goto t
	}
	z = 12715888
u:
	e = z
	goto b
t:
	z = 12715904
	goto u
c:
	m.StepsLeft = b - 1
	Fn8819(m, c+116)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = g
	goto b
d:
	g = 12715888
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto v
	}
	p = A
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q+(V|p)<<2)))
	if B == -1 {
		goto i
	}
	r = B + q
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C == f {
		t = r
		goto j
	}
	j = r
	k = C
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(W != p) != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != X {
		goto k
	}
	m.StepsLeft = b - 1
	Y = Fn10583(m, k+16, f+16, D)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		t = j
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == -1 {
		goto i
	}
	s = E + q
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F != f {
		j = s
		k = F
		goto x
	}
	t = s
j:
	h = t
y:
	if h != 0 {
		goto z
	}
	switch l3 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	case 3, 5:
		goto d
	default:
		g = 0
		goto c
	}
v:
	m.StepsLeft = b - 1
	T = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = U
	goto w
i:
	h = 0
	goto y
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Z != 12 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 0 {
		g = i
		goto c
	}
	switch l3 {
	case 0:
		goto C
	case 1:
	case 2:
		goto D
	case 3, 5:
		goto d
	default:
		g = i
		goto c
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	g = i
	goto c
D:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715199, c+80)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto E
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715199, c - -64)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	ak = Fn4537(m, d, aj, c+96)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	goto c
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715199, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715199, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
F:
	if o != 0 {
		e = o
		goto b
	}
	switch l3 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	case 3, 5:
		goto f
	default:
		e = 0
		goto b
	}
g:
	goto F
e:
	o = 0
	goto g
p:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ao + l<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ap != 0 {
		o = G
		goto g
	}
	goto e
r:
	as = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if as == 0 {
		o = n
		goto g
	}
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	ay = Fn4553(m, d, ax, c+96)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603283, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
f:
	e = 12715888
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603283, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9181(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aF, d, ac, ad, aG, ae, k, e, aH, H, l, aI, af, ag, I int32
	var J, ah, ai, aJ, aK, aj, n, ak, o, al, aL, p, K, aM, aN, L int32
	var am, aO, an, ao, aP, aQ, q, r, s, t, u, aR, aS, v, N, ap int32
	var aT, aq, aU, ar, as, at, aV, c, au, av, aw, w, ax, x, aW, O int32
	var y, aX, aY, P, z, aZ, a0, A, Q, f, R, a1, ay, B, S, a2 int32
	var a3, C, T, a4, a5, D, az, E, aA, aB, a6, a7, a8, a9, ba, bb int32
	var g, h, U, bc, aC, F, V, bd, be, G, W, bf, bg, i, X, Y int32
	var aD, bh, bi, Z, aa, aE, bj, bk, ab, bl, bm, bn, bo, bp int32
	_, _, _ = ba, bl, bo
	j = 0
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac-3) <= 4294967293 {
		goto u
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH == 8 {
		goto v
	}
	L = e
w:
	am = 1
	if L == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = 3
	r = k
	s = am
	t = aO + 16
	u = 0
c:
	m.StepsLeft = b - 1
	Fn672(m, q, s, t, u, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bo = Fn9149(m, bn+-64, p, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	w = au - 16
	ax = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 != 0 {
		goto y
	}
	P = 8
	z = ax
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == x {
		A = x
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+P))))
	if a0 != 0 {
		goto A
	}
	P = P + 24
	z = z + 1
	goto z
k:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = at
	au = as
	av = aV
	aw = 4
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar
	at = ar + -64
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = N + -64
	if v == 0 {
		as = N
		at = ap
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aT&64 != 0 {
		goto C
	}
	aq = 262
D:
	c = ap
	au = N
	av = v
	aw = aq
	goto j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = aS
	goto l
u:
	ad = 1
	m.StepsLeft = b - 1
	Fn671(m, ad, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ae = 0
		q = ad
		r = j
		s = ae
		t = j
		u = ae
		goto c
	}
a:
	m.StepsLeft = b
	return
F:
	ao = 2
	m.StepsLeft = b - 1
	aP = Fn703(m, K, d+12, d+8, ao)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto E
	}
	q = 9
	r = K
	s = ao
	t = j
	u = 29
	goto c
G:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	v = an
	goto l
v:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		p = H
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if l == e {
		p = H
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 != 0 {
		goto H
	}
	aj = l
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(n == e)
	if n == e {
		o = ak
		goto e
	}
	if n != 0 {
		aj = n
		goto I
	}
	o = ak
e:
	al = o
J:
	if al == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	p = aL
m:
	if ac == 1 {
		goto i
	}
	K = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aM - 1 {
	case 0:
		goto i
	default:
		goto F
	case 3:
		goto B
	case 5:
		goto G
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[94]))
	L = aN
	goto w
H:
	af = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if af == 0 {
		goto L
	}
	ag = af + 1
	I = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ag - 1
	ah = 0
	ai = base.B2i32(J != ah)
	if J == ah {
		o = ai
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+288))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+I)))
	if aK != e {
		ag = J
		I = I + 4
		goto M
	}
	o = ai
	goto e
L:
	al = 0
	goto J
x:
	q = 9
	r = k
	s = am
	t = j
	u = 18
	goto c
C:
	aq = 6
	goto D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(f) < uint32(Q) {
		goto N
	}
	R = f
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = a1 & 4
	if ay != 0 {
		goto P
	}
	C = f
	T = f*24 + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == R {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+T))))
	if a5 != 0 {
		D = C
		goto o
	}
	C = C + 1
	T = T + 24
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = A
	goto n
y:
	O = 8
	y = ax
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == x {
		A = x
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+O))))
	if aY == 0 {
		O = O + 16
		y = y + 1
		goto R
	}
	A = y
	goto b
A:
	A = z
	goto b
S:
	m.StepsLeft = b - 1
	bl = Fn9149(m, c, p, d+16)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
g:
	if E != 0 {
		goto T
	}
	goto S
N:
	R = Q
	goto O
f:
	E = 0
	goto g
o:
	if uint32(Q) <= uint32(D) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay != 0 {
		goto U
	}
	E = az + D*24
	goto g
P:
	B = f
	S = f<<4 | 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == R {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+S))))
	if a3 != 0 {
		D = B
		goto o
	}
	B = B + 1
	S = S + 16
	goto V
U:
	E = az + D<<4
	goto g
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if aA != a6 {
		goto p
	}
	if 4 <= uint32(aA) {
		goto W
	}
X:
	a9 = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	ba = Fn506(m, a9, 8465948, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(h) < uint32(g) {
		goto Y
	}
	U = h
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = bc & 4
	if aC != 0 {
		goto aa
	}
	G = h
	W = h*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == U {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+W))))
	if bg != 0 {
		i = G
		goto q
	}
	G = G + 1
	W = W + 24
	goto ab
W:
	m.StepsLeft = b - 1
	a7 = Fn4708(m, d+16, aB+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto p
	}
	goto X
r:
	goto n
Y:
	U = g
	goto Z
h:
	goto r
q:
	if uint32(g) <= uint32(i) {
		goto h
	}
	if aC != 0 {
		goto ac
	}
	Z = i
	aa = i*24 + 32
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == g-1 {
		goto s
	}
	aE = Z + 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+aa))))
	if bk == 0 {
		Z = aE
		aa = aa + 24
		goto ad
	}
	ab = aE
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	goto r
aa:
	F = h
	V = h<<4 | 8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == U {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+V))))
	if be != 0 {
		i = F
		goto q
	}
	F = F + 1
	V = V + 16
	goto ae
s:
	ab = g
	goto t
ac:
	X = i
	Y = i<<4 + 24
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == g-1 {
		goto s
	}
	aD = X + 1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+Y))))
	if bi == 0 {
		X = aD
		Y = Y + 16
		goto af
	}
	ab = aD
	goto t
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, e, D, E, F, G, q, H, r, I, J, c, f, k, l int32
	var s, t, g, K, u, L, N, O, v, P, Q, h, w, x, R, S int32
	var T, y, n, i, j, U, z, V, A, W, B, d, o int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		o = -1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C | 2
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H - q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = I + J*r
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(int32(uint32(p-1)>>(uint(q)%32))) <= uint32(f) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	t = f << (uint(s) % 32)
	g = t | s
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != K {
		goto g
	}
	h = g
	w = k
	x = l
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, x+h*w, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 <= S {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = y + n*h
	j = y + f*n
	if n == 32 {
		goto i
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ag
	f = h
	goto f
a:
	m.StepsLeft = b
	return o
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 32 {
		ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = ac
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	goto c
b:
	m.StepsLeft = b
	return 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = U & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	if V != 0 {
		goto l
	}
m:
	A = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = W + B*f
	if d == c {
		o = A
		goto a
	}
	if B == 32 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	o = A
	goto a
d:
	goto k
g:
	u = t + 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l+k*u, l+g*k, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 < N {
		goto o
	}
	v = g
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = v
	w = Q
	x = P
	goto h
o:
	v = u
	goto p
i:
	ad = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ae
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z | 1
	goto m
n:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	m.StepsLeft = b
	return 0
}
func Fn9480(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, p, L, N, e, q, O, r, P, Q, s, R int32
	var g, S, T, h, t, u, U, V, W, X, Y, Z, aa, d, ab, i int32
	var j, v, w, x, k, y, z, ac, ad, ae, af, ag, l, n, A, B int32
	var C, o, D, E, ah, ai, aj, ak, al, am, an, ao, F, ap, aq, ar int32
	var as, f, at, au, av, aw, ax, ay, G, az int32
	_, _, _, _, _, _ = P, V, af, ak, ap, av
	H = m.G0
	c = H - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 88
	m.StepsLeft = b - 1
	J = Fn709(m, I, 8632701, c - -64)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(p)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = p - N
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	g = Fn9378(m, q, s+16, R, 1, c+92, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if X&32 != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch ab - 14 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	an = Fn9373(m, d+16, am)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	m.StepsLeft = b - 1
	f = Fn4447(m, 0, 8619901, c+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	au = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	av = Fn719(m, l1, au, 1, c+72, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ax&64 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	G = ay - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	r = 0
	m.StepsLeft = b - 1
	P = Fn527(m, O, r, 8424986, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
e:
	T = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	h = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if h != 0 {
		goto k
	}
	t = 8762000
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if h != 0 {
		goto m
	}
	u = 8762000
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	U = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	V = Fn527(m, U, 0, 8454315, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	t = 8723887
	goto l
m:
	u = h
	goto n
f:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
i:
	l = d + 16
	n = 8402490
	A = 15
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == C {
		goto p
	}
	E = B - C
q:
	if E != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	ak = Fn527(m, aj, 0, 8453836, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
h:
	i = d + 16
	j = 8480220
	v = 14
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == x {
		goto s
	}
	z = w - x
t:
	if z != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	af = Fn527(m, ae, 0, 8607387, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
s:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto r
	}
	z = 0
	goto t
p:
	o = 1
	D = A - o
	if D != 0 {
		l = l + o
		n = n + o
		A = D
		goto o
	}
	E = 0
	goto q
j:
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	F = 0
	m.StepsLeft = b - 1
	ap = Fn527(m, ao, F, 8392956, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, p, c, g, H, I, h, J, K, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, i, j, u, f, v, k, U, e, V, w, W int32
	var l, X, Y, d, x, y, Z, n, aa, z, o, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, A, B, ak, al, am, C, an, D, ao, ap, E, F int32
	var aq, ar int32
	_ = al
	G = m.G0
	p = 16
	c = G - p
	m.G0 = c
	g = l1 + p
	*(*int32)(unsafe.Add(b, _consts[97])) = g
	if l5 != 1 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		goto b
	}
	I = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(I)
	m.StepsLeft = a - 1
	h = Fn4987(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(K)
	m.StepsLeft = a - 1
	Fn89(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(b, _consts[99])) = q
	r = 12622680
	m.StepsLeft = a - 1
	N = Fn4501(m, r, 8672474, 3)
	b = m.M
	a = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(b, _consts[100])) = uint8(base.B2i32(N != s))
	t = 4
	m.StepsLeft = a - 1
	O = Fn4501(m, r, 8608451, t)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, _consts[101])) = uint8(base.B2i32(O != s))
	m.StepsLeft = a - 1
	Fn4504(m, 12724424, t, 5374, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4504(m, 12724380, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4504(m, 12724104, 4, 5374, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4504(m, 12724152, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 257
	*(*uint16)(unsafe.Add(b, _consts[102])) = uint16(T)
	i = h
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = c + 10
	f = c + 12
	if i != 0 {
		k = i
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		k = v
		goto d
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(D)
	*(*uint8)(unsafe.Add(b, _consts[103])) = uint8(D)
	m.StepsLeft = a - 1
	Fn4563(m, 12724424)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12724380)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 44
	base.MemoryCopy(m, int32(12724424), int32(12724104), E)
	base.MemoryCopy(m, int32(12724380), int32(12724152), E)
	F = 8
	*(*int32)(unsafe.Add(b, _consts[104])) = F
	*(*int32)(unsafe.Add(b, _consts[105])) = F
	m.StepsLeft = a - 1
	Fn4567(m, 12716304)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.MemoryFill(m, int32(12716304), int32(0), int32(44))
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	U = Fn10603(m, k, u)
	b = m.M
	a = m.StepsLeft
	e = U + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn10591(m, e, u)
	b = m.M
	a = m.StepsLeft
	l = W + e
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	d = e
	goto c
g:
	w = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	d = w
	goto c
h:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Y)
	*(*int32)(unsafe.Add(b, uint32(f))) = l + 1
	d = e
	goto c
f:
	x = 58
	m.StepsLeft = a - 1
	y = Fn10588(m, d, x)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if Z == x {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aa = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	z = aa
l:
	o = 0
	m.StepsLeft = a - 1
	ab = Fn9537(m, d, z, o, o, c+4, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(B)+232)) = j
	ak = *(*int32)(unsafe.Add(b, uint32(B)+180))
	m.StepsLeft = a - 1
	al = Fn3120(m, ak, 3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	an = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(an)+180)) = C
	i = C
	j = j + 1
	goto e
i:
	n = y
	goto j
k:
	z = n - d
	goto l
m:
	ad = 0
	*(*uint16)(unsafe.Add(b, _consts[102])) = uint16(ad)
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12724104)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[105])) = 8
	m.StepsLeft = a - 1
	Fn4563(m, 12724152)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = 8
	m.StepsLeft = a - 1
	Fn4563(m, 12724424)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12724380)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4567(m, 12716304)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	base.MemoryFill(m, int32(12716304), A, int32(44))
	*(*uint8)(unsafe.Add(b, _consts[98])) = uint8(A)
	goto b
}
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, z, o, k, A, p, q, r, B, d, s, c, C, e, D int32
	var E, F, G, H, I, J, t, K, L, N, O, u, P, l, Q, v int32
	var R, S, f, T, w, U, V, x, n, W, X, Y, Z, aa, ab, y int32
	var ac, ad, ae, af, j, g int32
	h = -1
	if 49 < uint32(l2) {
		goto d
	}
	switch l3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32(r-46) < 2)|base.B2i32(r == 0) != 0 {
		g = h
		goto c
	}
f:
	B = m.G0
	d = B - 144
	m.G0 = d
	s = l1 - l0 + l2
	m.StepsLeft = a - 1
	c = Fn4988(m, l0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn1421(m, c, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	t = 0
	m.StepsLeft = a - 1
	K = Fn3157(m, c, t, d, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn10584(m, c, 47, P+1)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto o
	}
p:
	v = 0
	m.StepsLeft = a - 1
	R = Fn3157(m, c, v, d, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	y = 1
	j = int32(uint32(ab)>>14)&y - y
e:
	m.G0 = d + 144
	g = j
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return -1
j:
	m.StepsLeft = a - 1
	k = Fn10604(m, l1, 8476369)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	if A == 47 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if base.B2i32(uint32(p-46) < 2)|base.B2i32(p == 0) != 0 {
		g = h
		goto c
	}
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32(q-46) < 2 {
		goto d
	}
	if q != 0 {
		goto f
	}
	g = h
	goto c
k:
	m.StepsLeft = a - 1
	i = Fn10604(m, l1, 8476369)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	if l1 != i {
		goto r
	}
s:
	if uint32(l1+l2-i) < 5 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+5)))
	if base.B2i32(uint32(o-46) < 2)|base.B2i32(o == 0) != 0 {
		goto f
	}
	g = h
	goto c
r:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if z == 47 {
		g = h
		goto c
	}
	goto s
h:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	goto e
i:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn4501(m, 12724104, e, E)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if G == 1 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
t:
	m.StepsLeft = a - 1
	H = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn4501(m, 12724424, e, H)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto i
	}
	goto u
n:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if O&64 != 0 {
		j = -1
		goto e
	}
	if l4 == 1 {
		goto v
	}
	u = 0
w:
	j = u
	goto e
v:
	u = -1
	goto w
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = -1
	goto e
o:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Q)
	goto p
x:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1421(m, c, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn10604(m, f, c)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	V = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn10584(m, f, 47, V+1)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto x
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(n)
	m.StepsLeft = a - 1
	W = Fn3157(m, f, n, d, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if Z&64 == 0 {
		goto b
	}
	goto h
y:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(s+w))) = uint8(U)
	goto z
}
func Fn9992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, e, o, p, q, r, d, s, t, u, f, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, g int32
	var h, L, N, O, P, i, Q, R, S, T int32
	_, _, _, _ = q, O, Q, S
	j = m.G0
	c = j - 352
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8633654, 8, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn4770(m, l, e, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = l1
	*(*int32)(unsafe.Add(a, _consts[107])) = l1
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	m.StepsLeft = b - 1
	Fn315(m, 11721792, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 12622892
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[110])) = r
	*(*int32)(unsafe.Add(a, _consts[109])) = 5693
	d = c + 20
	base.MemoryFill(m, d, int32(0), int32(332))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 8569733, 23, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 11722944
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	f = Fn763(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 5694
	base.MemoryFill(m, d, int32(0), int32(332))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, 8569795, 18, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 11723376
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	m.StepsLeft = b - 1
	z = Fn763(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = z
	base.MemoryFill(m, d, int32(0), int32(332))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 8569694, 38, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 11723456
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	E = Fn763(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = E
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	H = *(*int32)(unsafe.Add(a, _consts[112]))
	base.MemoryFill(m, d, int32(0), int32(332))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, 8471760, 14, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 11723552
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	g = 0
	m.StepsLeft = b - 1
	h = Fn760(m, d, g, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn762(m, h, 2, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = h
	m.StepsLeft = b - 1
	O = Fn400(m, 8646347, 20, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = b - 1
	Q = Fn400(m, 8642319, 16, i, i, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn400(m, 8640982, 18, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.G0 = c + 352
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn9998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, c, l, f, n, w, x, y, g, o, p, e, q, z, A int32
	var d, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, r, s, h, t, i, u, W, j, X, Y int32
	var Z int64
	_, _ = x, z
	k = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	l = -1
	f = k
	n = k
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 1 {
		goto c
	}
	e = f
	q = n
d:
	if q == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	d = e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn9935(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C != 0 {
		goto h
	}
i:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if E != 0 {
		goto j
	}
k:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if G != 0 {
		goto l
	}
m:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if I != 0 {
		goto n
	}
o:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if K != 0 {
		goto p
	}
q:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if N != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if P != 0 {
		goto t
	}
u:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if R != 0 {
		goto v
	}
w:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if T == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724952)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
x:
	m.G0 = c + 192
	m.StepsLeft = b
	return 0
a:
	V = int32(m.ExcTag)
	Z = int64(m.ExcVals[0])
	m.ExcPending = 0
	if V == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	m.StepsLeft = b
	return 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	if w != 2 {
		d = f
		goto g
	}
	x = 12716144
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	g = c + 16
	*(*int32)(unsafe.Add(a, _consts[115])) = g
	o = c + 12
	p = 0
	if 0|base.B2i32(o == p) == p {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	e = y
	q = 0
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto B
e:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	m.StepsLeft = b - 1
	z = Fn9964(m, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724824)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724840)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724856)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724872)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724888)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724904)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724920)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn4647(m, 12724936)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
	goto w
y:
	r = int32(Z)
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	t = c + 12
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(u == i)|base.B2i32(t == i) == i {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if j != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn10404(m, h, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W == t {
		goto F
	}
	j = 0
G:
	goto D
F:
	j = u
	goto G
E:
	X = *(*int32)(unsafe.Add(a, uint32(c)+188))
	l = j
	f = X
	n = s
	goto b
}
func Fn10008(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, F, ag, ah, h, ai, aj, ak, al, G, am, an, ao, ap int32
	var aq, ar, as, i, at, j, au, av, aw, ax, ay, az, e, d, v, w int32
	var aA, l, k, aB, x, y, H, I, f, n, aC, aD, J, g, o, aE int32
	var aF, aG, K, aH, L, aI, N, O, p, aJ, aK, z, P, aL, aM, A int32
	var B, aN, Q, C, R, q, r, aO, S, aP, aQ, T, D, U, E, V int32
	var s, t, aR, aS, W, aT, u, aU, aV, X, aW, Y, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4 int32
	var a5, Z, a6, a7 float64
	var aa, ab, ac, ad, a8, a9 int64
	_, _, _, _ = ai, aL, a0, a2
	ae = m.G0
	c = ae - 16
	m.G0 = c
	if l1 == 0 {
		goto n
	}
o:
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn9959(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != -1 {
		goto p
	}
q:
	ar = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(ar)
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F < ag {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_gt(a5, float64(0)) != 0 {
		goto r
	}
	G = F
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G + am
	goto o
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if c != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = base.F64_add(base.F64_div(base.F64_convert_i64_s(a8), float64(1e+06)), base.F64_convert_i64_s(a9))
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_lt(Z, a6) != 0 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, _consts[126]))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(Z, a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = al
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn10427(m, 0, 1000, h+8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = 1000000000
	ad = base.I64_div_u_s(ab, ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	aj = base.I32_div_u_s(base.I32_wrap_i64(ab-ad*ac), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(aj)
	goto u
v:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if as != 10 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if at != 7 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(au) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay - 1
i:
	az = *(*int32)(unsafe.Add(a, _consts[128]))
	e = *(*int32)(unsafe.Add(a, uint32(az)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v <= 47 {
		goto w
	}
x:
	l = d + 16
	k = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = base.B2i32(aB == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(l+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		g = k
		goto a
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		g = k
		goto a
	}
	f = y - 48
	n = x + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if w == n {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	J = (aD - 48) & 255
	if 9 < uint32(J) {
		g = k
		goto a
	}
	f = f*10 + J
	n = n + 1
	goto y
b:
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, _consts[108]))
	if aq == 2 {
		goto v
	}
	goto q
e:
	m.StepsLeft = b - 1
	a2 = Fn9964(m, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(a4)
	goto d
j:
	t = 0
	if s == t {
		u = t
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aR != 7 {
		u = t
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	W = Fn4501(m, aS, 8597262, 13)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		u = t
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	u = base.B2i32(aT == 3)
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aV = aU | u
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aV)
	X = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aW != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a0 = Fn4537(m, aY, aZ, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto C
	}
	A = P
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B+(aN|A)<<2)))
	if Q == -1 {
		goto k
	}
	C = Q + B
	R = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if R == d {
		E = C
		goto l
	}
	q = C
	r = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aO != A) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != aP {
		goto m
	}
	m.StepsLeft = b - 1
	aQ = Fn10583(m, r+16, d+16, S)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = q
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if T == -1 {
		goto k
	}
	D = T + B
	U = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if U != d {
		q = D
		r = U
		goto E
	}
	E = D
l:
	V = E
F:
	s = V
	goto j
w:
	if v != 45 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aA-58)&255) < 246 {
		goto c
	}
	goto x
G:
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aE&4 != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = L + (aI|o)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	p = O + L
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aJ {
		goto J
	}
K:
	N = p + 12
	goto I
a:
	goto G
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aC == 45 {
		goto L
	}
	if f < 0 {
		g = k
		goto a
	}
M:
	g = 1
	goto a
L:
	if f-1 < 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto M
N:
	s = z
	goto j
h:
	goto N
g:
	z = 0
	goto h
H:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aF) <= uint32(o) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aG + o<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aH != 0 {
		z = K
		goto h
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aK == 0 {
		z = p
		goto h
	}
	goto K
C:
	m.StepsLeft = b - 1
	aL = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aM
	goto D
k:
	V = 0
	goto F
A:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	goto B
}
func Fn10050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, D, E, F, G, H, p, i, q, r, j, I, s, J int32
	var t, K, g, L, u, N, v, w, x, k, O, y, P, h, Q, R int32
	var l, S, f, T, n, U, V, W, X, z, Y, Z, aa, ab, ac, A int32
	var ad, ae, B, af, o, ag, ah, ai, C, aj, ak int32
	_ = W
	e = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -20
	m.StepsLeft = b - 1
	E = Fn709(m, D, 8718362, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = p - 72
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8576524, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if J == 3 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn10029(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = O + 1
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn5383(m, P, d+-28)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto m
	}
	l = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	f = Fn5426(m, g, 0, l, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if U == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	z = Fn5466(m, g, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ab = Fn5389(m, f, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = ab
q:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ad|ae == 0 {
		o = e
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if B == 0 {
		o = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = af
e:
	m.StepsLeft = b - 1
	Fn10038(m, i, f, l1, 0, l, o, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		s = r
		goto j
	}
	goto i
k:
	t = 0
	m.StepsLeft = b - 1
	Fn10345(m, t, 2, 8448416, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	u = 0
	m.StepsLeft = b - 1
	Fn10345(m, u, 2, 8561756, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	l = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	W = Fn5389(m, f, n, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
p:
	A = z
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aN, c, w, aO, g, V, aP, aQ, p, W, x, J, aR, y, X, Y int32
	var aS, Z, aa, ab, aT, aU, z, aV, h, ac, aW, aX, q, ad, A, K int32
	var aY, B, ae, af, aZ, ag, ah, ai, a0, a1, C, a2, i, aj, a3, a4 int32
	var r, ak, D, L, a5, E, al, am, a6, an, a7, a8, a9, s, ba, ao int32
	var ap, bb, l, t, bc, d, bd, N, be, aq, ar, j, u, as, at, n int32
	var F, O, au, bf, av, aw, ax, P, G, bg, bh, bi, e, Q, bj, R int32
	var bk, ay, az, k, v, aA, aB, o, H, S, aC, bl, aD, aE, aF, T int32
	var I, bm, bn, bo, f, U, bp, bq, br, bs, bt, aG, aH, bu, bv, aI int32
	var aJ, bw, bx, by, bz int32
	var aK, bA, bB, aL, bC, bD, bE, aM int64
	_, _, _ = ba, bu, bw
	aN = m.G0
	c = aN - 4288
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	case 5:
		goto w
	}
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return
w:
	a9 = m.G0
	s = a9 - 16
	m.G0 = s
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 0
	aK = 1000000000
	m.StepsLeft = a - 1
	ba = Fn10427(m, 0, aK, s+8)
	b = m.M
	a = m.StepsLeft
	bA = *(*int64)(unsafe.Add(b, uint32(s)+8))
	bB = base.I64_div_u_s(bA, aK)
	if c+4232 != 0 {
		goto x
	}
y:
	m.G0 = s + 16
	ao = c + 4240
	aL = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[129])))
	if 18310926899920143615 <= uint64(aL-67908586878892801) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, _consts[11])) = 61
	l = 0
B:
	t = c + 4176
	bc = m.G0
	d = bc - 32
	m.G0 = d
	bd = *(*int32)(unsafe.Add(b, uint32(l)+24))
	N = bd + 131072
	if N == 14 {
		goto C
	}
	ar = 65535
	j = N & ar
	u = N >> 16
	if base.B2i32(j != ar)|base.B2i32(5 < u) == 0 {
		goto D
	}
	n = 8762000
	switch u - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		e = n
	case 3:
		goto G
	case 4:
		goto H
	}
b:
	Q = e
m:
	bj = *(*int32)(unsafe.Add(b, uint32(l)+16))
	R = bj + 131086
	if R == 14 {
		goto I
	}
	az = 65535
	k = R & az
	v = R >> 16
	if base.B2i32(k != az)|base.B2i32(5 < v) == 0 {
		goto J
	}
	o = 8762000
	switch v - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		f = o
	case 3:
		goto M
	case 4:
		goto N
	}
c:
	U = f
n:
	bD = *(*int64)(unsafe.Add(b, uint32(l)+8))
	bE = *(*int64)(unsafe.Add(b, uint32(l)))
	bp = *(*int32)(unsafe.Add(b, uint32(l)+20))
	*(*int32)(unsafe.Add(b, uint32(d+24))) = bp + 1900
	aM = 32
	*(*int64)(unsafe.Add(b, uint32(d+16))) = base.I64_rotl(bE, aM)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = base.I64_rotl(bD, aM)
	m.StepsLeft = a - 1
	bq = Fn10564(m, t, 26, 8745247, d)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 26 <= bq {
		goto O
	}
	m.G0 = d + 32
	if t != 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(b, _consts[130]))
	if aI != 0 {
		goto Q
	}
	aJ = 8686459
R:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aJ
	m.StepsLeft = a - 1
	bw = Fn880(m, c+80, 4096, 8758012, c+48)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
S:
	by = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	Fn10556(m, c+80, by)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = a - 1
	C = Fn4987(m, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if C == 0 {
		goto T
	}
	i = C
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj != 58 {
		goto V
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if a3 != 47 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	if a4 != 47 {
		goto e
	}
	r = i + 3
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ak == 0 {
		goto f
	}
	if ak == 64 {
		goto X
	}
	r = r + 1
	goto W
u:
	m.StepsLeft = a - 1
	z = Fn4987(m, l1)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if z == 0 {
		goto Y
	}
	h = z
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac != 58 {
		goto aa
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if aW != 47 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	if aX != 47 {
		goto g
	}
	q = h + 3
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ad == 0 {
		goto h
	}
	if ad == 64 {
		goto ac
	}
	q = q + 1
	goto ab
t:
	m.StepsLeft = a - 1
	w = Fn4987(m, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if w == 0 {
		goto ad
	}
	g = w
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if V != 58 {
		goto af
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if aP != 47 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if aQ != 47 {
		goto i
	}
	p = g + 3
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W == 0 {
		goto j
	}
	if W == 64 {
		goto ah
	}
	p = p + 1
	goto ag
a:
	m.StepsLeft = a
	return
o:
	*(*int32)(unsafe.Add(b, uint32(c))) = Z
	aa = *(*int32)(unsafe.Add(b, _consts[132]))
	if aa != 0 {
		goto ai
	}
	ab = 8762000
aj:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ab
	m.StepsLeft = a - 1
	Fn10345(m, 8562011, 2, 8701809, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, w)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
ad:
	Z = 8762000
	goto o
i:
	g = g + 1
	goto ae
j:
	Z = w
	goto o
af:
	if V == 0 {
		goto j
	}
	goto i
ah:
	x = 3
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = g + x
	if base.B2i32(uint32(J) < uint32(p))&base.B2i32(uint32(x-3) <= 2) != 0 {
		goto al
	}
	y = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = y + J
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(y+p))))
	if Y != 0 {
		goto an
	}
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(aS)
	goto j
al:
	aR = 46
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(aR)
	x = x + 1
	goto ak
an:
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(Y)
	y = y + 1
	goto am
ai:
	ab = aa
	goto aj
p:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ag
	ah = *(*int32)(unsafe.Add(b, _consts[132]))
	if ah != 0 {
		goto ao
	}
	ai = 8762000
ap:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = ai
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8701863, c+16)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, z)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto d
Y:
	ag = 8762000
	goto p
g:
	h = h + 1
	goto Z
h:
	ag = z
	goto p
aa:
	if ac == 0 {
		goto h
	}
	goto g
ac:
	A = 3
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = h + A
	if base.B2i32(uint32(K) < uint32(q))&base.B2i32(uint32(A-3) <= 2) != 0 {
		goto ar
	}
	B = 0
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = B + K
	af = int32(*(*uint8)(unsafe.Add(b, uint32(B+q))))
	if af != 0 {
		goto at
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aZ)
	goto h
ar:
	aY = 46
	*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(aY)
	A = A + 1
	goto aq
at:
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(af)
	B = B + 1
	goto as
ao:
	ai = ah
	goto ap
q:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = an
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8524009, c+32)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, C)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
T:
	an = 8762000
	goto q
e:
	i = i + 1
	goto U
f:
	an = C
	goto q
V:
	if aj == 0 {
		goto f
	}
	goto e
X:
	D = 3
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = i + D
	if base.B2i32(uint32(L) < uint32(r))&base.B2i32(uint32(D-3) <= 2) != 0 {
		goto av
	}
	E = 0
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = E + L
	am = int32(*(*uint8)(unsafe.Add(b, uint32(E+r))))
	if am != 0 {
		goto ax
	}
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(al))) = uint8(a6)
	goto f
av:
	a5 = 46
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a5)
	D = D + 1
	goto au
ax:
	*(*uint8)(unsafe.Add(b, uint32(al))) = uint8(am)
	E = E + 1
	goto aw
x:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[129]))) = bB
	goto y
z:
	ap = 0
	m.StepsLeft = a - 1
	Fn10475(m, c+4272, c+4276, ap, c+4280)
	b = m.M
	a = m.StepsLeft
	bC = int64(*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[133]))))
	m.StepsLeft = a - 1
	bb = Fn10474(m, aL+bC, ao)
	b = m.M
	a = m.StepsLeft
	if ap <= bb {
		l = ao
		goto B
	}
	goto A
C:
	be = *(*int32)(unsafe.Add(b, _consts[134]))
	if be != 0 {
		goto ay
	}
	aq = 8637728
az:
	Q = aq
	goto m
ay:
	aq = 8666661
	goto az
D:
	as = *(*int32)(unsafe.Add(b, uint32(u<<2)+uint32(_consts[134])))
	if as != 0 {
		goto aA
	}
	at = 8647525
aB:
	Q = at
	goto m
aA:
	at = as + 8
	goto aB
r:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bg == 0 {
		e = G
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(u<<2)+uint32(_consts[134])))
	m.StepsLeft = a - 1
	bi = Fn10499(m, G, bh)
	b = m.M
	a = m.StepsLeft
	e = bi
	goto b
k:
	if j != 0 {
		goto aC
	}
	P = F
aD:
	if u == 1 {
		e = P
		goto b
	}
	G = P
	goto r
H:
	if 3 < uint32(j) {
		e = n
		goto b
	}
	F = 11743696
	goto k
G:
	if j == 0 {
		G = n
		goto r
	}
	e = n
	goto b
F:
	if 49 < uint32(j) {
		e = n
		goto b
	}
	F = 11743376
	goto k
E:
	if 1 < uint32(j) {
		e = n
		goto b
	}
	F = 11743360
	goto k
aC:
	O = F
	au = j
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bf = Fn10596(m, O)
	b = m.M
	a = m.StepsLeft
	av = 1
	aw = bf + O + av
	ax = au - av
	if ax != 0 {
		O = aw
		au = ax
		goto aE
	}
	P = aw
	goto aD
I:
	bk = *(*int32)(unsafe.Add(b, _consts[134]))
	if bk != 0 {
		goto aF
	}
	ay = 8637728
aG:
	U = ay
	goto n
aF:
	ay = 8666661
	goto aG
J:
	aA = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[134])))
	if aA != 0 {
		goto aH
	}
	aB = 8647525
aI:
	U = aB
	goto n
aH:
	aB = aA + 8
	goto aI
s:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bm == 0 {
		f = I
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[134])))
	m.StepsLeft = a - 1
	bo = Fn10499(m, I, bn)
	b = m.M
	a = m.StepsLeft
	f = bo
	goto c
l:
	if k != 0 {
		goto aJ
	}
	T = H
aK:
	if v == 1 {
		f = T
		goto c
	}
	I = T
	goto s
N:
	if 3 < uint32(k) {
		f = o
		goto c
	}
	H = 11743696
	goto l
M:
	if k == 0 {
		I = o
		goto s
	}
	f = o
	goto c
L:
	if 49 < uint32(k) {
		f = o
		goto c
	}
	H = 11743376
	goto l
K:
	if 1 < uint32(k) {
		f = o
		goto c
	}
	H = 11743360
	goto l
aJ:
	S = H
	aC = k
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bl = Fn10596(m, S)
	b = m.M
	a = m.StepsLeft
	aD = 1
	aE = bl + S + aD
	aF = aC - aD
	if aF != 0 {
		S = aE
		aC = aF
		goto aL
	}
	T = aE
	goto aK
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = a - 1
	bs = Fn10596(m, t)
	b = m.M
	a = m.StepsLeft
	bt = 0
	*(*uint8)(unsafe.Add(b, uint32(bs+t-1))) = uint8(bt)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = t
	aG = *(*int32)(unsafe.Add(b, _consts[130]))
	if aG != 0 {
		goto aM
	}
	aH = 8686459
aN:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aH
	m.StepsLeft = a - 1
	bu = Fn880(m, c+80, 4096, 8757991, c - -64)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto S
aM:
	aH = aG
	goto aN
Q:
	aJ = aI
	goto R
}
func Fn10451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, aW, aX, j, O, o, P, Q, A, R, S, T, p, U, V int64
	var W, X, Y, Z, aY, aa, ab, ac, aZ, a0, B, ad, C, D, ae, af int64
	var ag, ah, k, l, ai, q, aj, ak, E, al, am, an, r, ao, ap, aq int64
	var ar, as, at, a1, au, av, aw, a2, a3, F, ax, G, H, ay, az, aA int64
	var aB, s, t int64
	var a4, e, aC, aD, aE, i, aF, u, c, I, v, aG, aH, aI, a5, f int32
	var J, aJ, a6, w, a7, aK, aL, aM, a8, n, K, x, aN, aO, a9, g int32
	var L, aP, ba, y, bb, aQ, aR, aS, bc, z, bd, be, aT, d, aU, aV int32
	h = 0
	a4 = m.G0
	e = a4 - 48
	m.G0 = e
	m.StepsLeft = b - 1
	aC = Fn10440(m, l0, e+44, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	aD = -1
	if aC == aD {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, _consts[135]))
	if l1 != 0 {
		goto i
	}
	i = 0
j:
	aF = 0
	u = m.G0
	c = u + -64
	m.G0 = c
	if i == aF {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch I + 2 {
	case 0:
		n = aF
		k = h
		goto c
	case 1:
		goto l
	default:
	}
	v = 28
	if 999999999 < uint32(I) {
		d = v
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(i)))
	if j < 0 {
		d = v
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	aH = u + -32
	aI = u + -4
	a5 = m.G0
	f = a5 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	if j|int64(-9223372036854775807-1) == 0 {
		goto d
	}
	if uint64(j) < 2 {
		goto e
	}
	J = 16
	aJ = f + J
	a6 = m.G0
	w = a6 - J
	m.G0 = w
	a7 = m.G0
	aK = a7 - J
	m.G0 = aK
	O = 3087900671
	o = 3671234140
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(o) {
		goto n
	}
	A = o
o:
	R = -4 - A*-1266874889709551616
	S = 4000000000
	T = base.I64_div_u_s(R, S)
	p = T
	U = R - T*S
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(p) {
		goto q
	}
	X = p
r:
	Y = X + A<<32
	*(*int64)(unsafe.Add(a, uint32(w))) = Y
	Z = 9223372036
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Z
	aL = 16
	m.G0 = aK + aL
	*(*int64)(unsafe.Add(a, uint32(aJ))) = Y
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = Z
	m.G0 = w + aL
	aY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(f)+24))
	ab = 0
	if aa == ab {
		goto s
	}
	aM = base.B2i32(uint64(aa) < uint64(ab))
t:
	if aM != 0 {
		goto d
	}
e:
	ac = 0
	m.StepsLeft = b - 1
	Fn10625(m, f, 1000000000, ac, j, ac)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = a0
	m.G0 = f + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = 0
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	C = B - ad&1
	if a8|base.B2i32(C^ad != B)|base.B2i32(C < B) != 0 {
		d = v
		goto a
	}
	D = 0
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	af = ae + base.I64_extend_i32_u(I)
	ag = C + base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(ae)))
	ah = D - ag&1
	if base.B2i32(ah^ag != D)|base.B2i32(ah < D) != 0 {
		d = v
		goto a
	}
	n = 1
	k = af
c:
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	switch K + 2 {
	case 0:
		z = n
		s = k
		t = h
		goto b
	case 1:
		goto u
	default:
	}
	x = 28
	if 999999999 < uint32(K) {
		d = x
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if l < 0 {
		d = x
		goto a
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	aO = u + -36
	a9 = m.G0
	g = a9 - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if l|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(l) < 2 {
		goto g
	}
	L = 16
	aP = g + L
	ba = m.G0
	y = ba - L
	m.G0 = y
	bb = m.G0
	aQ = bb - L
	m.G0 = aQ
	ai = 3087900671
	q = 3671234140
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(q) {
		goto w
	}
	E = q
x:
	al = -4 - E*-1266874889709551616
	am = 4000000000
	an = base.I64_div_u_s(al, am)
	r = an
	ao = al - an*am
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(r) {
		goto z
	}
	ar = r
A:
	as = ar + E<<32
	*(*int64)(unsafe.Add(a, uint32(y))) = as
	at = 9223372036
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = at
	aR = 16
	m.G0 = aQ + aR
	*(*int64)(unsafe.Add(a, uint32(aP))) = as
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = at
	m.G0 = y + aR
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	au = *(*int64)(unsafe.Add(a, uint32(g)+24))
	av = 0
	if au == av {
		goto B
	}
	aS = base.B2i32(uint64(au) < uint64(av))
C:
	if aS != 0 {
		goto f
	}
g:
	aw = 0
	m.StepsLeft = b - 1
	Fn10625(m, g, 1000000000, aw, l, aw)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	m.G0 = g + 48
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = 0
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = F - ax&1
	if bc|base.B2i32(G^ax != F)|base.B2i32(G < F) != 0 {
		d = x
		goto a
	}
	H = 0
	ay = *(*int64)(unsafe.Add(a, uint32(c)))
	az = ay + base.I64_extend_i32_u(K)
	aA = G + base.I64_extend_i32_u(base.B2i32(uint64(az) < uint64(ay)))
	aB = H - aA&1
	if base.B2i32(aB^aA != H)|base.B2i32(aB < H) != 0 {
		d = x
		goto a
	}
	z = n | 4
	s = k
	t = az
b:
	m.StepsLeft = b - 1
	bd = Fn10596(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, aC, int32(1), aE, bd, s, t, z)
	a = m.M
	b = m.StepsLeft
	aT = be & 65535
	if aT != 0 {
		d = aT
		goto a
	}
	aU = 0
D:
	m.G0 = c - -64
	aV = aU
E:
	m.G0 = e + 48
	m.StepsLeft = b
	return aV
h:
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	aV = aD
	goto E
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = N
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX
	i = e + 8
	goto j
a:
	*(*int32)(unsafe.Add(a, _consts[11])) = d
	aU = -1
	goto D
k:
	z = 10
	s = h
	t = h
	goto b
l:
	n = 2
	k = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	goto e
n:
	P = o - 1
	Q = O + 4000000000
	if uint64(Q) < 4294967296 {
		O = Q
		o = P
		goto m
	}
	A = P
	goto o
q:
	V = p - 1
	W = U + 4000000000
	if uint64(W) < 4294967296 {
		p = V
		U = W
		goto p
	}
	X = V
	goto r
s:
	aM = base.B2i32(uint64(aY) < uint64(j))
	goto t
u:
	z = n | 8
	s = k
	t = h
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	goto g
w:
	aj = q - 1
	ak = ai + 4000000000
	if uint64(ak) < 4294967296 {
		ai = ak
		q = aj
		goto v
	}
	E = aj
	goto x
z:
	ap = r - 1
	aq = ao + 4000000000
	if uint64(aq) < 4294967296 {
		r = ap
		ao = aq
		goto y
	}
	ar = ap
	goto A
B:
	aS = base.B2i32(uint64(a1) < uint64(l))
	goto C
}
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, f, H, o, I, J, h, K, i, p, L, N, n, O, P int32
	var Q, q, R, r, j, S, g, T, U, d, V, W, s, X, Y, e int32
	var Z, aa, ab, ac, ad, ae, af, ag, t, u, v, w, x, y, k, z int32
	var A, ah, ai, aj, ak, B, C, D, al, E, am, an, F, ao, c int32
	_, _, _ = V, Z, ae
	l = 0
	G = m.G0
	f = G - 32
	m.G0 = f
	if l0 == l {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
h:
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = K
k:
	if i == 0 {
		j = l
		goto c
	}
	p = -1
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch L {
	case 0, 8:
		j = l
		goto c
	default:
		c = p
	case 7:
		goto l
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return c
d:
	c = -1
	goto a
e:
	c = -1
	goto a
f:
	c = -1
	goto a
g:
	h = 0
	goto h
i:
	c = -1
	goto a
c:
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	g = m.T0[S].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if g == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ae = Fn5323(m, ad, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag != 0 {
		goto o
	}
	D = j
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn5291(m, al, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if E < 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn5291(m, an, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if F < 0 {
		c = -1
		goto a
	}
	c = E + D + F
	goto a
j:
	i = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5291(m, N, 8614380)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n < 0 {
		c = p
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P != 0 {
		goto r
	}
	r = n
s:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	j = r
	goto c
b:
	m.StepsLeft = b
	return 0
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5291(m, Q, 8761975)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if !(q < 0) {
		r = q + n
		goto s
	}
	c = -1
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = l4
	d = 0
	m.StepsLeft = b - 1
	V = Fn5494(m, d, d, d, U, d, 25, 2, 3, d, d, d, d, d, 8461360, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = -1
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l4
	e = 0
	m.StepsLeft = b - 1
	Z = Fn5494(m, e, e, e, Y, e, 25, 2, 3, e, e, e, e, e, 8461360, f+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = -1
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto u
	}
	k = x
v:
	if k <= 0 {
		goto w
	}
	if k != 1 {
		goto x
	}
	C = 0
y:
	D = C + j
	goto p
t:
	k = -1
	goto v
w:
	c = -1
	goto a
x:
	z = k - 1
	A = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aj = Fn5291(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == -1 {
		c = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto z
	}
	C = z
	goto y
q:
	c = -1
	goto a
}
func Fn10731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, c, g, u, n, v, k, w, f, i, l, o, p int32
	var x, y, z, A, B, h, d, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, q, r, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	_ = F
	e = 0
	s = m.G0
	j = s - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	t = m.G0
	c = t - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	if l0 == e {
		h = e
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		h = e
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n < 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(v+n<<2-8)))
	if k == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	i = g
	l = base.B2i32(w == 0)
c:
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	p = *(*int32)(unsafe.Add(a, _consts[137]))
	if l == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 8723595, c - -64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = f
	d = i
b:
	C = *(*int32)(unsafe.Add(a, _consts[136]))
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, D, 8723385, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn5037(m, c+92, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H != 0 {
		goto j
	}
k:
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5483(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 8723595, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, _consts[137]))
	Y = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, X, 8761975, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5483(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.G0 = j + 16
	m.StepsLeft = b
	return
f:
	f = g
	i = e
	l = e
	goto c
g:
	f = g
	i = e
	l = 1
	goto c
h:
	h = 0
	d = g
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 8723555, c+80)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = f
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, _consts[136]))
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, J, 8461360, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 8723555, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
