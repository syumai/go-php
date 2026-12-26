package p40

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p34"
	"unsafe"
)

func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, v, k, T, w, g, x, y, z, U, A, B, h, V, f int32
	var W, C, l, X, D, Y, n, Z, aa, E, o, ab, F, ac, G, ad int32
	var i, H, ae, af, ag, I, j, ah, p, ai, J, q, aj, K, L, ak int32
	var N, r, e, O, al, am, an, P, ao, ap, aq, s, ar, as, t, Q int32
	var R, at, au, d int32
	var u, av, aw, ax, ay, az, aA, aB, aC int64
	S = m.G0
	c = S - 80
	m.G0 = c
	v = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = T & 262143
	if base.B2i32(k&16384 == 0)&base.B2i32(w == 1022) != 0 {
		d = v
		goto a
	}
	g = k & (w ^ -1) & 262143
	if g != 0 {
		goto k
	}
	p = k
l:
	if p&524288 != 0 {
		goto m
	}
	if p&4194304 != 0 {
		goto n
	}
	N = l1
	r = l1 + 8
o:
	e = N
	O = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if al&8 != 0 {
		goto p
	}
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
	P = c + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if ao&1 != 0 {
		goto q
	}
	s = 0
r:
	if s == 0 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	m.StepsLeft = b - 1
	ar = Fn354(m, l0, s, l2, c+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	t = ar
t:
	switch t + 1 {
	case 0:
		goto u
	case 1:
		d = t
		goto a
	default:
	}
s:
	Q = e + 8
	if uint32(Q) < uint32(r) {
		e = Q
		goto f
	}
	if O != 0 {
		goto c
	}
v:
	d = 2
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
w:
	d = 0
	goto a
k:
	if g&32768 == 0 {
		j = g
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = u
	x = base.I32_wrap_i64(int64(uint64(u) >> 32))
	if x&256 != 0 {
		goto h
	}
	if x&4194304 != 0 {
		goto x
	}
	A = c + 72
	B = c + 80
y:
	h = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if V&1 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(W)+264))
	l = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l != X {
		goto d
	}
	D = 16
	m.StepsLeft = b - 1
	Y = Fn4695(m, f+D, l, C+D, l)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if Z&2 != 0 {
		G = n
		goto j
	}
	i = n
e:
	m.StepsLeft = b - 1
	H = Fn350(m, l0, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn351(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto h
	}
i:
	I = h + 8
	if uint32(I) < uint32(B) {
		h = I
		goto z
	}
	j = g
g:
	if j == 131072 {
		d = v
		goto a
	}
	if j != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ah
	goto l
h:
	j = g & 229375
	goto g
x:
	y = base.I32_wrap_i64(u)
	z = y + 4
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z
	B = z + U<<3
	goto y
j:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = ad
	goto e
d:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+260))
	o = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != ab {
		i = f
		goto e
	}
	F = 16
	m.StepsLeft = b - 1
	ac = Fn4695(m, f+F, o, E+F, o)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		i = f
		goto e
	}
	G = l2
	goto j
b:
	m.StepsLeft = b
	return 0
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	m.StepsLeft = b - 1
	Fn355(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	Fn355(m, l2, c+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	d = -1
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aw
	J = int32(uint32(ai)>>18) & 2
	m.StepsLeft = b - 1
	q = Fn352(m, l0, c - -64, l2, c+56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J^q == 2 {
		d = q
		goto a
	}
	if q == -1 {
		goto c
	}
	if J != 0 {
		goto v
	}
	d = 0
	goto a
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = K + 4
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L
	r = L + ak<<3
	goto o
u:
	R = e + 8
	if uint32(R) < uint32(r) {
		e = R
		O = 1
		goto f
	}
	goto c
p:
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	m.StepsLeft = b - 1
	am = Fn352(m, l0, c+48, l2, c+40)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	t = am
	goto t
q:
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	aq = Fn349(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	s = aq
	goto r
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, al, r, am, d, s, j, F, G, H, an, ao, k, ap, aq, t int32
	var I, ar, as, J, at, au, K, e, L, l, N, O, P, Q, c, av int32
	var R, S, n, T, aw, ax, U, h, o, f, V, ay, W, X, Y, g int32
	var az, aA, i, p, Z, aB, aC, aa, ab, u, ac, v, w, x, q, ad int32
	var y, z, A, B, ae, aD, af, ag, ah, aE, C, D, ai, aF, aj int32
	var ak, aG, aH, aI float32
	E = 0
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = am
	s = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = j - 9
	G = 0
	if base.B2i32(31 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&-2139095039 == G) == G {
		goto l
	}
	if j == 71 {
		goto m
	}
	t = d
	I = j
n:
	switch I - 43 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = e + K
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 255
	if base.B2i32(uint32((l-48)&N) < 10)|base.B2i32(uint32((l&223-65)&N) < 26) != 0 {
		goto d
	}
	O = l - 43
	if int32(1)<<(uint(O)%32)&21 != 0 {
		goto r
	}
	P = 0
s:
	if base.B2i32(l == 95)|P != 0 {
		goto d
	}
	Q = 1
	m.StepsLeft = b - 1
	c = Fn4986(m, Q, e+Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
u:
	if e <= 5 {
		goto v
	}
	R = 0
	A = R
	B = R
e:
	m.StepsLeft = b - 1
	ae = Fn1112(m, c, l4, r+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ae != 0 {
		goto w
	}
	af = A
x:
	ag = base.B2i32(af == 0)
	ah = B
y:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	C = ah
f:
	D = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aF != 41 {
		goto g
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + aj
	D = D - aj
	goto z
l:
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = H
	s = s + base.B2i32(j == 40)
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = J
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	at = Fn1031(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = J - at
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	ar = Fn1031(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = ar
	goto f
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if an != 77 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao != 84 {
		goto c
	}
	k = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ap - 43 {
	case 0, 2:
	default:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = k
	I = aq
	goto n
a:
	m.StepsLeft = b
	return 0
v:
	n = 0
	T = 9214528
	m.StepsLeft = b - 1
	aw = Fn986(m, 8604561, c)
	a = m.M
	b = m.StepsLeft
	if aw == n {
		i = T
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn986(m, 8419337, c)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		i = T
		goto b
	}
	ak = base.F32_convert_i32_s(int32(-1))
	U = 0
	h = U
	o = U
	f = 9194448
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto B
	}
	if h != 0 {
		i = o
		goto b
	}
	g = 9214544
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		goto D
	}
	aH = *(*float32)(unsafe.Add(a, uint32(g+8)))
	if base.F32_eq(ak, aH) != 0 {
		goto E
	}
F:
	g = g + 16
	goto C
d:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + S
	e = e + S
	goto q
r:
	P = base.B2i32(uint32(O) <= 4)
	goto s
t:
	base.MemoryCopy(m, c, K, e)
	goto u
h:
	if p == 0 {
		A = n
		B = n
		goto e
	}
	aI = *(*float32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aB
	m.StepsLeft = b - 1
	Fn979(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f32_s(aI) + Z*-3600
	ab = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(u == ab)|base.B2i32(u != ac) != 0 {
		y = u
		z = ac
		goto i
	}
	v = 8646867
	w = c + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if q == 0 {
		y = q
		z = x
		goto i
	}
	ad = 1
	if q == x {
		v = v + ad
		w = w + ad
		goto G
	}
	y = q
	z = x
i:
	if y-z != 0 {
		ag = ab
		ah = aa
		goto y
	}
	A = 1
	B = aa
	goto e
j:
	p = f
	goto h
b:
	p = i
	goto h
B:
	m.StepsLeft = b - 1
	ay = Fn986(m, c, V)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto H
	}
	X = h
	Y = o
I:
	h = X
	o = Y
	f = f + 16
	goto A
H:
	if 1&base.B2i32(h == 0) != 0 {
		goto j
	}
	aG = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(aG, ak) != 0 {
		goto j
	}
	if h != 0 {
		goto J
	}
	W = f
K:
	X = 1
	Y = W
	goto I
J:
	W = o
	goto K
D:
	i = 0
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA == n {
		i = g
		goto b
	}
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ae
	af = 1
	goto x
L:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
g:
	goto L
}
func Fn1122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, d, h, J, i, n, K, L, o, p, q, N, O, r, P int32
	var s, t, u, Q, e, v, R, g, S, w, x, T, c, U, V, y int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, z, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var A, aB, aC, aD, aE, B, C, j, D, E, aF int32
	var aG, aH, F, aI, aJ, aK, aL, aM, k, aN, aO, aP, G, aQ, aR, aS int64
	var aT, aU, aV, l, aW, aX, aY, H, aZ, a0 int64
	f = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto h
	}
	if h != 0 {
		goto i
	}
	v = f
j:
	R = m.G0
	g = R - 16
	m.G0 = g
	m.StepsLeft = b - 1
	S = Fn10417(m, g)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(g)))
	F = aH
l:
	m.G0 = g + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(F)
	w = v
m:
	m.StepsLeft = b - 1
	x = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn972(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	aI = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn954(m, c, aI)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4508(m, 9)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if w != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4514(m, y)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn733(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn733(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn733(m, l1, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn733(m, l1, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn733(m, l1, aw-1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn733(m, l1, ay-1900)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(c)))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aV = Fn958(m, aS, aT, aU, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn733(m, l1, base.I32_wrap_i64(aV))
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if l&3 == 0 {
		goto o
	}
d:
	A = 9192576
p:
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(aW)<<2))))
	m.StepsLeft = b - 1
	Fn733(m, l1, base.I32_wrap_i64(aX+a0-1))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn733(m, l1, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, E, j, 0, j, D)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		j = f
		D = f
		E = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	j = B
	D = C
	E = 9
	goto e
i:
	i = l0 + 48
	n = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch K - n {
	case 0:
		o = f
		p = n
		goto g
	default:
	case 3:
		goto r
	}
	q = 1
	m.StepsLeft = b - 1
	N = Fn696(m, i, d+12, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		B = q
		C = i
		goto f
	}
	r = 0
s:
	if h != 2 {
		e = 0
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 2 {
	case 0:
		goto t
	case 1:
		e = 1
		goto b
	default:
	}
	s = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	u = Fn693(m, t, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 2 {
		B = s
		C = t
		goto f
	}
	e = base.B2i32(u != 0)
b:
	if r == 0 {
		w = e
		goto m
	}
	v = e
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	r = p
	goto s
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	o = L
	p = 0
	goto g
t:
	e = 0
	goto b
k:
	m.StepsLeft = b - 1
	aG = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	F = aG
	goto l
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606526, 6, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8495907, 6, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8461433, 7, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398346, 7, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8484744, 6, af-1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8476891, 7, ah-1900)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aM = Fn958(m, aJ, aK, aL, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398238, 7, base.I32_wrap_i64(aM))
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if k&3 == 0 {
		goto u
	}
v:
	z = 9192576
w:
	aR = int64(*(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(aN)<<2))))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398230, 7, base.I32_wrap_i64(aO+aR-1))
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8408178, 8, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto q
u:
	aP = base.I64_rem_s(k, int64(400))
	G = 0
	aQ = base.I64_rem_s(k, int64(100))
	if base.B2i32(aP == G)|base.B2i32(aQ != G) != 0 {
		z = 9192512
		goto w
	}
	goto v
o:
	aY = base.I64_rem_s(l, int64(400))
	H = 0
	aZ = base.I64_rem_s(l, int64(100))
	if base.B2i32(aY == H)|base.B2i32(aZ != H) != 0 {
		A = 9192512
		goto p
	}
	goto d
	goto d
}
func Fn1548(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, c, aa, d, x, y, ab, z, f, ac, A, B, ad, ae, C int32
	var D, E, F, af, ag, ah, ai, aj, ak, al, g, G, am, h, e, an int32
	var l, i, ao, n, o, ap int32
	var H, I, J, K, aq, ar, p, L, N, as, q, O, P, at, r, Q int64
	var R, au, s, S, T, U, t, V, W, X, Y, j, u, v, w, av int64
	_ = aj
	k = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(x) {
		goto f
	}
	if x == 0 {
		goto c
	}
	f = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ac - 1 {
	case 0:
		goto c
	default:
	case 3:
		G = f
		goto d
	case 5:
		goto g
	}
	B = 1
	m.StepsLeft = b - 1
	ad = Fn703(m, f, c+44, c+40, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto h
	}
	C = 9
	D = B
	E = f
	F = 29
i:
	m.StepsLeft = b - 1
	Fn672(m, C, D, 0, F, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if an == 32 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8526527, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
d:
	aq = int64(*(*int32)(unsafe.Add(a, uint32(G))))
	am = m.G0
	h = am - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	e = h + 8
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	p = ar - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	L = (int64(uint64(p)>>30) ^ p) * -4658895280553007687
	N = (int64(uint64(L)>>27) ^ L) * -7723592293110705685
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	q = as - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	O = (int64(uint64(q)>>30) ^ q) * -4658895280553007687
	P = (int64(uint64(O)>>27) ^ O) * -7723592293110705685
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	r = at - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	Q = (int64(uint64(r)>>30) ^ r) * -4658895280553007687
	R = (int64(uint64(Q)>>27) ^ Q) * -7723592293110705685
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	s = au - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	S = (int64(uint64(s)>>30) ^ s) * -4658895280553007687
	T = (int64(uint64(S)>>27) ^ S) * -7723592293110705685
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(T)>>31) ^ T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = int64(uint64(R)>>31) ^ R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(P)>>31) ^ P
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(uint64(N)>>31) ^ N
	m.G0 = h + 16
	goto b
e:
	if g != 0 {
		goto j
	}
	G = c + 40
	goto d
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = al
	goto e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ag = Fn1513(m, c, 32, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto l
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if H|(I|(J|K)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	goto b
f:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		z = 0
		C = y
		D = k
		E = z
		F = z
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	g = A
	goto e
l:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aj = Fn506(m, ai, 8595663, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	l = g + 16
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 4 {
		goto n
	}
	Y = 0
	o = l
	u = Y
	w = Y
	n = o
	j = u
	v = w
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 64 {
		goto p
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	u = j + 8
	w = av<<(uint(j)%64) + v
	n = o
	j = u
	v = w
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	goto b
n:
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	t = 0
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(base.B2i32(U == t) == 0)|base.B2i32(V != t)|base.B2i32(W|X != t) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8448119, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(c+i<<3))) = v
	l = l + 8
	i = i + 1
	goto m
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, h, J, r, K, L, N, w, O, i, x, P, Q, j, d int32
	var k, R, s, S, T, U, y, V, z, W, X, t, l, A, n, B int32
	var Y, o, C, Z, aa, f, ab, ac, ad, D, p, g, ae, af, e, ag int32
	var E, ah, ai, q, aj, F, u, G, H, ak, v, al int32
	I = m.G0
	c = I - 288
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		j = l1
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	if r&65280 != 0 {
		goto h
	}
	w = r
i:
	if w&255 == 6 {
		goto j
	}
	i = c + 16
	m.StepsLeft = b - 1
	x = Fn702(m, i, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 0 {
		j = i
		d = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = i
	H = l2
k:
	m.StepsLeft = b - 1
	Fn4647(m, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = H
l:
	if v == c {
		goto m
	}
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		t = l2
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if s&65280 != 0 {
		goto n
	}
	y = s
o:
	if y&255 == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	z = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z != 0 {
		t = c
		l = z
		goto c
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = c
q:
	if j != c+16 {
		v = u
		goto l
	}
	G = j
	H = u
	goto k
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	w = N
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = c + 16
	d = O
	goto b
a:
	m.StepsLeft = b
	return
c:
	A = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1567(m, A, B, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto t
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ad
	p = f + 16
v:
	g = p - 16
	if g == D {
		goto e
	}
	if p != 16 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	q = ai
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aj&64 != 0 {
		goto y
	}
	F = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	u = t
	goto q
n:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = U
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = c
	l = V
	goto c
g:
	q = d
	goto f
w:
	m.StepsLeft = b - 1
	e = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if g != 0 {
		goto A
	}
B:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(ah)
	q = e
	goto f
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	goto g
C:
	if n != 0 {
		goto x
	}
	goto e
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = n
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto C
	}
	C = o - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d+15)))))
	if Z == Y {
		o = C
		goto D
	}
	D = n
	p = C + 17
	goto v
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d+15)))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(c+32)))))
	if ac != 0 {
		f = f - 1
		goto s
	}
	goto u
A:
	E = 16
	base.MemoryCopy(m, e+E, d+E, g)
	goto B
y:
	F = 6
	goto z
m:
	m.StepsLeft = b - 1
	Fn4647(m, v)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1574(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ae, l, C, D, af, s, ag, ah, E, F, ai, c, t, aj, G int32
	var H, ak, I, J, K, L, N, O, al, P, u, Q, R, v, g, n int32
	var S, am, o, T, an, ao, w, p, ap, aq, U, x, h, y, q, z int32
	var V, r, W, X, Y, Z, aa, ar, ab, A, i, d, e, f, as, at int32
	var au, j, av, ac, aw, k, ax, ad int32
	B = 0
	ae = m.G0
	l = ae - 256
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	F = Fn689(m, s, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F == 0 {
		I = s
		J = E
		goto k
	}
	c = F
l:
	if C == 1 {
		goto d
	}
	t = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto m
	}
	G = 2
	m.StepsLeft = b - 1
	H = Fn689(m, t, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if H != 0 {
		u = H
		goto e
	}
	I = t
	J = G
k:
	K = 9
	L = I
	N = J
	O = 4
n:
	m.StepsLeft = b - 1
	Fn672(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	m.G0 = l + 256
	m.StepsLeft = b
	return
b:
	f = e - d
	if f == i {
		goto p
	}
	if d == e {
		goto q
	}
	m.StepsLeft = b - 1
	j = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if f != 0 {
		goto r
	}
s:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+f))) = uint8(aw)
	k = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ax&64 != 0 {
		goto t
	}
	ad = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	goto o
f:
	i = ab
	d = A
	e = A
	goto b
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = ar
	d = aa
	e = n
	goto b
d:
	x = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = x + h
	q = 0
	z = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q {
		ab = h
		A = y
		goto f
	}
	V = q + x
	r = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 32 < uint32(r) {
		i = h
		d = V
		e = y
		goto b
	}
	if r&59 == 9 {
		goto h
	}
	W = 0
	X = r - 10
	if int32(1)<<(uint(X)%32)&4194311 != 0 {
		goto w
	}
	Y = W
x:
	if base.B2i32(r == W)|Y != 0 {
		goto h
	}
	i = h
	d = z
	e = y
	goto b
e:
	Q = 16
	R = u + Q
	v = c + Q
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = v + g
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if S == 1 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1567(m, R, S, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = g
	p = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto A
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l+ap))))
	if aq != 0 {
		goto B
	}
	aa = p
	goto g
m:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if P == 0 {
		goto d
	}
	u = P
	goto e
i:
	D = 1
	m.StepsLeft = b - 1
	Fn671(m, D, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		K = D
		L = B
		N = B
		O = 0
		goto n
	}
a:
	m.StepsLeft = b
	return
j:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	c = ah
	goto l
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == o {
		ab = g
		A = n
		goto f
	}
	T = v + o
	an = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if an != am {
		i = g
		d = T
		e = n
		goto b
	}
	o = o + 1
	goto C
A:
	aa = n
	goto g
B:
	U = 1
	w = w - U
	p = p + U
	goto z
h:
	Z = 1
	q = q + Z
	z = z + Z
	goto v
w:
	Y = base.B2i32(uint32(X) <= 22)
	goto x
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		k = c
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	k = c
	goto c
q:
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	k = au
	goto c
r:
	base.MemoryCopy(m, ac, d, f)
	goto s
t:
	ad = 6
	goto u
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, j, Q, s, R, S, T, A, U, k, B, V, W, l, d int32
	var n, X, t, Y, Z, aa, C, ab, D, ac, ad, u, o, E, F, v int32
	var f, p, G, ae, q, H, af, ag, w, r, ah, ai, I, aj, J, g int32
	var x, e, ak, al, am, h, an, K, ao, i, ap, L, y, N, O, aq int32
	var z, ar int32
	P = m.G0
	c = P - 288
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 6 {
		l = l1
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	if s&65280 != 0 {
		goto g
	}
	A = s
h:
	if A&255 == 6 {
		goto i
	}
	k = c + 16
	m.StepsLeft = b - 1
	B = Fn702(m, k, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		l = k
		d = B
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = k
	O = l2
j:
	m.StepsLeft = b - 1
	Fn4647(m, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = O
k:
	if z == c {
		goto l
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		u = l2
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	if t&65280 != 0 {
		goto m
	}
	C = t
n:
	if C&255 == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		u = c
		o = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = c
p:
	if l != c+16 {
		z = y
		goto k
	}
	N = l
	O = y
	goto j
g:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = T
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = c + 16
	d = U
	goto b
a:
	m.StepsLeft = b
	return
c:
	E = 16
	F = o + E
	v = d + E
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = v + f
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if G == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1567(m, F, G, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = f
	r = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto s
	}
	I = p
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = I
	x = aj
f:
	e = p - g
	if e == x {
		goto u
	}
	if g == p {
		goto v
	}
	m.StepsLeft = b - 1
	h = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	if e != 0 {
		goto w
	}
x:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ao)
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&64 != 0 {
		goto y
	}
	L = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	y = u
	goto p
m:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = aa
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	u = c
	o = ab
	goto c
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	q = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == f {
		goto B
	}
	H = q + v
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af != ae {
		g = H
		x = f
		goto f
	}
	q = q + 1
	goto A
B:
	g = p
	x = f
	goto f
C:
	J = 1
	w = w - J
	r = r + J
	goto r
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(c+32)))))
	if ai != 0 {
		goto C
	}
	I = r
	goto t
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	i = d
	goto d
v:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	i = am
	goto d
w:
	base.MemoryCopy(m, K, g, e)
	goto x
y:
	L = 6
	goto z
l:
	m.StepsLeft = b - 1
	Fn4647(m, z)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1599(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aD, aE, br, ac, bs, bt, aF, aG, bu, g, ad, bv, bw, aH, aI, bx int32
	var E, by, aJ, aK, aL, bz, F, aM, w, d, e, c, o, G, bA, H int32
	var ae, I, bB, J, af, K, bC, aN, L, ag, N, bD, aO, i, j, x int32
	var aP, bE, O, ah, bF, aQ, aR, aS, aT, ai, aU, aj, p, q, P, aV int32
	var bG, aW, aX, aY, ak, aZ, a0, a1, a2, bH, f, r, h, Q, bI, a3 int32
	var R, al, S, bJ, a4, T, am, U, bK, an, V, ao, W, bL, a5, a6 int32
	var k, l, y, a7, bM, X, ap, bN, a8, a9, ba, bb, aq, bc, ar, s int32
	var t, Y, bd, bO, be, bf, u, bP, as, at, au, bg, bh, bi, av, bj int32
	var aw, bQ, z, Z, aa, ax, bR, bk, bl, n, A, bS, bT, bU, bV, bm int32
	var ay, ab, v, B, bW, bn, bX, bY, C, D, bZ, bo, b0, bp, bq, az int32
	var aA, aB, aC, b1 int32
	aD = 0
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aE&-2 != 2 {
		goto q
	}
	ac = l0 + 48
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bs == 6 {
		goto r
	}
	aF = 1
	m.StepsLeft = a - 1
	aG = Fn689(m, ac, aF)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aG == 0 {
		bp = ac
		bq = aF
		goto j
	}
	g = aG
s:
	ad = l0 - -64
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bv == 6 {
		goto t
	}
	aH = 2
	m.StepsLeft = a - 1
	aI = Fn689(m, ad, aH)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aI == 0 {
		bp = ad
		bq = aH
		goto j
	}
	E = aI
u:
	if aE == 2 {
		F = 0
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch by - 2 {
	case 0:
		goto v
	case 1:
		F = 1
		goto d
	default:
	}
	aJ = 3
	aK = l0 + 80
	m.StepsLeft = a - 1
	aL = Fn693(m, aK, aJ)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aL != 2 {
		goto w
	}
	az = 2
	aA = aK
	aB = aJ
	aC = 9
k:
	m.StepsLeft = a - 1
	Fn672(m, aC, aB, 0, az, aA)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
q:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br == 0 {
		az = 0
		aA = aD
		aB = aD
		aC = 1
		goto k
	}
a:
	m.StepsLeft = a
	return
j:
	az = 4
	aA = bp
	aB = bq
	aC = 9
	goto k
r:
	bt = *(*int32)(unsafe.Add(b, uint32(ac)))
	g = bt
	goto s
t:
	bw = *(*int32)(unsafe.Add(b, uint32(ad)))
	E = bw
	goto u
d:
	aM = 16
	w = E + aM
	d = *(*int32)(unsafe.Add(b, uint32(g)+12))
	e = g + aM
	c = *(*int32)(unsafe.Add(b, uint32(E)+12))
	switch c {
	case 0:
		ab = e
		goto h
	case 1:
		goto x
	default:
	}
	if uint32(d) < uint32(c) {
		goto e
	}
	ak = e + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto y
	}
	bQ = m.G0
	z = bQ - 1024
	m.G0 = z
	if uint32(ak-e) <= uint32(c-1) {
		goto i
	}
	Z = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 1024 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(Z+z))) = c + 1
	Z = Z + 4
	goto z
w:
	F = base.B2i32(aL != 0)
	goto d
v:
	F = 0
	goto d
h:
	v = ab - e
	if F != 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(b, uint32(g)+12))
	C = bY - v
	m.StepsLeft = a - 1
	D = Fn4978(m, C&-8+24)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	bo = D + 16
	if C != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(b, uint32(bo+C))) = uint8(b0)
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	if ay != 0 {
		ab = ay
		goto h
	}
	goto e
x:
	o = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	G = 0
	if base.B2i32(e&3 == G)|base.B2i32(d == G) == G {
		goto E
	}
	i = e
	j = d
	x = base.B2i32(d != G)
f:
	if x == 0 {
		goto m
	}
	aP = o & 255
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aP == bE)|base.B2i32(uint32(j) < 4) == 0 {
		goto F
	}
	aU = i
	aj = j
G:
	if aj == 0 {
		goto m
	}
	p = aU
	q = aj
b:
	P = p
	aV = q
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if o&255 == bG {
		goto I
	}
	aW = 1
	aX = aV - aW
	if aX != 0 {
		P = P + aW
		aV = aX
		goto H
	}
m:
	aY = 0
J:
	ay = aY
	goto l
E:
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bA == o&255 {
		goto K
	}
	H = d - 1
	ae = 0
	I = g + 17
	if base.B2i32(I&3 == ae)|base.B2i32(H == ae) != 0 {
		i = I
		j = H
		x = base.B2i32(H != ae)
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bB == o&255 {
		p = I
		q = H
		goto b
	}
	J = d - 2
	af = 0
	K = g + 18
	if base.B2i32(K&3 == af)|base.B2i32(J == af) != 0 {
		i = K
		j = J
		x = base.B2i32(J != af)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bC == o&255 {
		p = K
		q = J
		goto b
	}
	aN = 3
	L = d - aN
	ag = 0
	N = g + 19
	if base.B2i32(N&aN == ag)|base.B2i32(L == ag) != 0 {
		i = N
		j = L
		x = base.B2i32(L != ag)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bD == o&255 {
		p = N
		q = L
		goto b
	}
	aO = d - 4
	i = g + 20
	j = aO
	x = base.B2i32(aO != 0)
	goto f
K:
	p = e
	q = d
	goto b
F:
	O = i
	ah = j
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = *(*int32)(unsafe.Add(b, uint32(O)))
	aQ = bF ^ aP*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		p = O
		q = ah
		goto b
	}
	aS = 4
	aT = O + aS
	ai = ah - aS
	if 3 < uint32(ai) {
		O = aT
		ah = ai
		goto L
	}
	aU = aT
	aj = ai
	goto G
I:
	aY = P
	goto J
y:
	aZ = c - 2
	a0 = ak - c
	a1 = 1
	a2 = c - a1
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(w+a2))))
	f = e
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a0) < uint32(f) {
		goto e
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	h = a0 + a1 - f
	Q = 0
	if base.B2i32(f&3 == Q)|base.B2i32(h == Q) == Q {
		goto N
	}
	k = f
	l = h
	y = base.B2i32(h != Q)
g:
	if y == 0 {
		goto n
	}
	a7 = r & 255
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(a7 == bM)|base.B2i32(uint32(l) < 4) == 0 {
		goto O
	}
	bc = k
	ar = l
P:
	if ar == 0 {
		goto n
	}
	s = bc
	t = ar
c:
	Y = s
	bd = t
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if r&255 == bO {
		goto R
	}
	be = 1
	bf = bd - be
	if bf != 0 {
		Y = Y + be
		bd = bf
		goto Q
	}
n:
	u = 0
S:
	if u == 0 {
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(u+a2))))
	if bP == bH {
		goto T
	}
U:
	f = u + 1
	goto M
N:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bI == r&255 {
		goto V
	}
	a3 = 1
	R = h - a3
	al = 0
	S = f + a3
	if base.B2i32(S&3 == al)|base.B2i32(R == al) != 0 {
		k = S
		l = R
		y = base.B2i32(R != al)
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bJ == r&255 {
		s = S
		t = R
		goto c
	}
	a4 = 2
	T = h - a4
	am = 0
	U = f + a4
	if base.B2i32(U&3 == am)|base.B2i32(T == am) != 0 {
		k = U
		l = T
		y = base.B2i32(T != am)
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bK == r&255 {
		s = U
		t = T
		goto c
	}
	an = 3
	V = h - an
	ao = 0
	W = f + an
	if base.B2i32(W&an == ao)|base.B2i32(V == ao) != 0 {
		k = W
		l = V
		y = base.B2i32(V != ao)
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bL == r&255 {
		s = W
		t = V
		goto c
	}
	a5 = 4
	a6 = h - a5
	k = f + a5
	l = a6
	y = base.B2i32(a6 != 0)
	goto g
V:
	s = f
	t = h
	goto c
O:
	X = k
	ap = l
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(X)))
	a8 = bN ^ a7*16843009
	a9 = -2139062144
	if (16843008-a8|a8)&a9 != a9 {
		s = X
		t = ap
		goto c
	}
	ba = 4
	bb = X + ba
	aq = ap - ba
	if 3 < uint32(aq) {
		X = bb
		ap = aq
		goto W
	}
	bc = bb
	ar = aq
	goto P
R:
	u = Y
	goto S
T:
	as = 0
	if aZ == as {
		aw = as
		goto o
	}
	at = E + 17
	au = u + 1
	bg = aZ
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if bh == bi {
		goto Y
	}
	aw = bh - bi
o:
	if aw == 0 {
		ab = u
		goto h
	}
	goto U
Y:
	av = 1
	bj = bg - av
	if bj != 0 {
		at = at + av
		au = au + av
		bg = bj
		goto X
	}
	aw = as
	goto o
Z:
	ay = bm
	goto l
p:
	m.G0 = z + 1024
	goto Z
i:
	bm = 0
	goto p
A:
	aa = c
	ax = w
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa != 0 {
		goto ab
	}
	bl = ak - c
	n = e
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bl) < uint32(n) {
		goto i
	}
	A = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == A {
		bm = n
		goto p
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(w+A))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(n+A))))
	if bS == bT {
		A = A + 1
		goto ad
	}
	if n == bl {
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	bV = *(*int32)(unsafe.Add(b, uint32(z+bU<<2)))
	n = n + bV
	goto ac
ab:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	*(*int32)(unsafe.Add(b, uint32(z+bR<<2))) = aa
	bk = 1
	aa = aa - bk
	ax = ax + bk
	goto aa
B:
	m.StepsLeft = a - 1
	B = Fn4978(m, v&-8+24)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(B)+12)) = v
	*(*int32)(unsafe.Add(b, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(B))) = 94489280513
	bn = B + 16
	if v != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	bX = 0
	*(*uint8)(unsafe.Add(b, uint32(v+bn))) = uint8(bX)
	m.StepsLeft = a
	return
ae:
	base.MemoryCopy(m, bn, e, v)
	goto af
C:
	base.MemoryCopy(m, bo, ab, C)
	goto D
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, E, bo, ag, bp, bq, br, aF, bs, F, aG, bt, bu, G, h int32
	var H, bv, ah, bw, bx, by, aH, bz, aI, bA, bB, I, w, aJ, x, d int32
	var g, e, p, J, bC, K, ai, L, bD, N, aj, O, bE, aK, P, ak int32
	var Q, bF, aL, j, k, y, aM, bG, R, al, bH, aN, aO, aP, aQ, am int32
	var aR, an, q, r, S, aS, bI, aT, aU, aV, ao, aW, aX, aY, aZ, bJ int32
	var f, s, i, T, bK, a0, U, ap, V, bL, a1, W, aq, X, bM, ar int32
	var Y, as, Z, bN, a2, a3, l, n, z, a4, bO, aa, at, bP, a5, a6 int32
	var a7, a8, au, a9, av, t, u, ab, ba, bQ, bb, bc, v, bR, aw, ax int32
	var ay, bd, be, bf, az, bg, aA, bS, A, ac, ad, aB, bT, bh, bi, o int32
	var B, bU, bV, bW, bX, bj, aC, bY, ae, aD, C, D, bZ, bk, b0, af int32
	var bl, bm, b1, aE, b2 int32
	bn = m.G0
	c = bn - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bo == 6 {
		G = l1
		h = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	if ag&65280 != 0 {
		goto r
	}
	aF = ag
s:
	if aF&255 == 6 {
		goto t
	}
	F = c + 16
	m.StepsLeft = b - 1
	aG = Fn702(m, F, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aG != 0 {
		G = F
		h = aG
		goto g
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bl = F
	bm = l2
u:
	m.StepsLeft = b - 1
	Fn4647(m, bl)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = bm
v:
	if aE == c {
		goto w
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bv == 6 {
		I = l2
		w = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	if ah&65280 != 0 {
		goto x
	}
	aH = ah
y:
	if aH&255 == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aI != 0 {
		I = c
		w = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	af = c
l:
	if G != c+16 {
		aE = af
		goto v
	}
	bl = G
	bm = af
	goto u
r:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = br
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 16
	h = bs
	goto g
a:
	m.StepsLeft = b
	return
h:
	aJ = 16
	x = w + aJ
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h + aJ
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch e {
	case 0:
		ae = g
		aD = d
		goto i
	case 1:
		goto A
	default:
	}
	if uint32(d) < uint32(e) {
		goto d
	}
	ao = g + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(e)) == 0 {
		goto B
	}
	bS = m.G0
	A = bS - 1024
	m.G0 = A
	if uint32(ao-g) <= uint32(e-1) {
		goto j
	}
	ac = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 1024 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac+A))) = e + 1
	ac = ac + 4
	goto C
x:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aH = by
	goto y
z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c
	w = bz
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	af = I
	goto l
i:
	C = g - ae + aD
	m.StepsLeft = b - 1
	D = Fn4978(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bk = D + 16
	if C != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bk))) = uint8(b0)
	af = I
	goto l
m:
	if aC == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aC
	aD = bY
	goto i
A:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	J = 0
	if base.B2i32(g&3 == J)|base.B2i32(d == J) == J {
		goto G
	}
	j = g
	k = d
	y = base.B2i32(d != J)
e:
	if y == 0 {
		goto n
	}
	aM = p & 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aM == bG)|base.B2i32(uint32(k) < 4) == 0 {
		goto H
	}
	aR = j
	an = k
I:
	if an == 0 {
		goto n
	}
	q = aR
	r = an
b:
	S = q
	aS = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p&255 == bI {
		goto K
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto J
	}
n:
	aV = 0
L:
	aC = aV
	goto m
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == p&255 {
		goto M
	}
	K = d - 1
	ai = 0
	L = h + 17
	if base.B2i32(L&3 == ai)|base.B2i32(K == ai) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ai)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == p&255 {
		q = L
		r = K
		goto b
	}
	N = d - 2
	aj = 0
	O = h + 18
	if base.B2i32(O&3 == aj)|base.B2i32(N == aj) != 0 {
		j = O
		k = N
		y = base.B2i32(N != aj)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == p&255 {
		q = O
		r = N
		goto b
	}
	aK = 3
	P = d - aK
	ak = 0
	Q = h + 19
	if base.B2i32(Q&aK == ak)|base.B2i32(P == ak) != 0 {
		j = Q
		k = P
		y = base.B2i32(P != ak)
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF == p&255 {
		q = Q
		r = P
		goto b
	}
	aL = d - 4
	j = h + 20
	k = aL
	y = base.B2i32(aL != 0)
	goto e
M:
	q = g
	r = d
	goto b
H:
	R = j
	al = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = bH ^ aM*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = al
		goto b
	}
	aP = 4
	aQ = R + aP
	am = al - aP
	if 3 < uint32(am) {
		R = aQ
		al = am
		goto N
	}
	aR = aQ
	an = am
	goto I
K:
	aV = S
	goto L
B:
	aW = e - 2
	aX = ao - e
	aY = 1
	aZ = e - aY
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	f = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(f) {
		goto d
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aX + aY - f
	T = 0
	if base.B2i32(f&3 == T)|base.B2i32(i == T) == T {
		goto P
	}
	l = f
	n = i
	z = base.B2i32(i != T)
f:
	if z == 0 {
		goto o
	}
	a4 = s & 255
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a4 == bO)|base.B2i32(uint32(n) < 4) == 0 {
		goto Q
	}
	a9 = l
	av = n
R:
	if av == 0 {
		goto o
	}
	t = a9
	u = av
c:
	ab = t
	ba = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if s&255 == bQ {
		goto T
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		ab = ab + bb
		ba = bc
		goto S
	}
o:
	v = 0
U:
	if v == 0 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+v))))
	if bR == bJ {
		goto V
	}
W:
	f = v + 1
	goto O
P:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == s&255 {
		goto X
	}
	a0 = 1
	U = i - a0
	ap = 0
	V = f + a0
	if base.B2i32(V&3 == ap)|base.B2i32(U == ap) != 0 {
		l = V
		n = U
		z = base.B2i32(U != ap)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bL == s&255 {
		t = V
		u = U
		goto c
	}
	a1 = 2
	W = i - a1
	aq = 0
	X = f + a1
	if base.B2i32(X&3 == aq)|base.B2i32(W == aq) != 0 {
		l = X
		n = W
		z = base.B2i32(W != aq)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bM == s&255 {
		t = X
		u = W
		goto c
	}
	ar = 3
	Y = i - ar
	as = 0
	Z = f + ar
	if base.B2i32(Z&ar == as)|base.B2i32(Y == as) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != as)
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN == s&255 {
		t = Z
		u = Y
		goto c
	}
	a2 = 4
	a3 = i - a2
	l = f + a2
	n = a3
	z = base.B2i32(a3 != 0)
	goto f
X:
	t = f
	u = i
	goto c
Q:
	aa = l
	at = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = bP ^ a4*16843009
	a6 = -2139062144
	if (16843008-a5|a5)&a6 != a6 {
		t = aa
		u = at
		goto c
	}
	a7 = 4
	a8 = aa + a7
	au = at - a7
	if 3 < uint32(au) {
		aa = a8
		at = au
		goto Y
	}
	a9 = a8
	av = au
	goto R
T:
	v = ab
	goto U
V:
	aw = 0
	if aW == aw {
		aA = aw
		goto p
	}
	ax = w + 17
	ay = v + 1
	bd = aW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if be == bf {
		goto aa
	}
	aA = be - bf
p:
	if aA == 0 {
		ae = v
		aD = d
		goto i
	}
	goto W
aa:
	az = 1
	bg = bd - az
	if bg != 0 {
		ax = ax + az
		ay = ay + az
		bd = bg
		goto Z
	}
	aA = aw
	goto p
ab:
	aC = bj
	goto m
q:
	m.G0 = A + 1024
	goto ab
j:
	bj = 0
	goto q
D:
	ad = e
	aB = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto ad
	}
	bi = ao - e
	o = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) < uint32(o) {
		goto j
	}
	B = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		bj = o
		goto q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bU == bV {
		B = B + 1
		goto af
	}
	if o == bi {
		goto j
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	bX = *(*int32)(unsafe.Add(a, uint32(A+bW<<2)))
	o = o + bX
	goto ae
ad:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(A+bT<<2))) = ad
	bh = 1
	ad = ad - bh
	aB = aB + bh
	goto ac
E:
	base.MemoryCopy(m, bk, ae, C)
	goto F
w:
	m.StepsLeft = b - 1
	Fn4647(m, aE)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1652(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, Q, o, R, S, C, D, T, e, p, U, E, F, G int32
	var V, q, r, s, t, W, j, u, v, H, f, g, I, X, J, Y int32
	var K, L, N, Z, aa, w, h, ab, d, c, O, ac, ad, ae, k, af int32
	var x, y, ag, ah, ai, i, l, n, P, aj int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn689(m, o, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if D != 0 {
		e = D
		goto d
	}
	q = 9
	r = o
	s = 4
	t = C
e:
	m.StepsLeft = b - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	u = e + 16
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = u + v
	f = u
	g = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(H) {
		goto k
	}
	if g == 0 {
		goto l
	}
	if j != 0 {
		goto m
	}
	w = 4
n:
	m.StepsLeft = b - 1
	h = Fn4992(m, g, w, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if h != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
q:
	j = base.B2i32(G != 0)
	goto b
r:
	j = 0
	goto b
h:
	B = 1
	m.StepsLeft = b - 1
	Fn671(m, B, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		q = B
		r = z
		s = 0
		t = z
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	p = 1
	if A == p {
		j = p
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch U - 2 {
	case 0:
		goto r
	case 1:
		j = p
		goto b
	default:
	}
	E = 2
	F = l0 - -64
	m.StepsLeft = b - 1
	G = Fn693(m, F, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if G != 2 {
		goto q
	}
	q = 9
	r = F
	s = E
	t = 2
	goto e
i:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	e = S
	goto d
k:
	I = 10
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch X - I {
	case 0:
		goto s
	default:
		L = f
		N = g
	case 3:
		J = I
		goto f
	}
t:
	f = L + 1
	g = N
	goto j
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Y == J {
		goto u
	}
	K = f
v:
	L = K
	N = g + 1
	goto t
s:
	J = 13
	goto f
u:
	K = f + 1
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
m:
	w = 6
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w*g + v
	d = h + 16
	c = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(c) < uint32(H)) {
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 10 {
	case 0, 3:
		goto x
	default:
		i = d
		l = c
		n = O
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n)
	P = 1
	d = i + P
	c = l + P
	goto w
x:
	ac = 114
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ac)
	ad = 25148
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	if j != 0 {
		goto y
	}
	k = d + 3
z:
	af = 62
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(af)
	x = k + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch y - 10 {
	case 0:
		goto A
	default:
		i = x
		l = c
		n = y
		goto c
	case 3:
		goto B
	}
y:
	ae = 12064
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ae)
	k = d + 5
	goto z
g:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(y)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = k + 2
	l = c + 1
	n = ai
	goto c
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ah == 13 {
		goto g
	}
	i = x
	l = c
	n = 10
	goto c
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ag == 10 {
		goto g
	}
	i = x
	l = c
	n = 13
	goto c
}
func Fn1664(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, f, B, C, D, E, F, G, g, H, d, I, J int32
	var K, e, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _ = af, ai
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a - 1
	n = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	m.StepsLeft = a - 1
	p = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	r = int32(*(*int8)(unsafe.Add(b, _consts[4])))
	s = int32(*(*int8)(unsafe.Add(b, _consts[5])))
	t = int32(*(*int8)(unsafe.Add(b, _consts[6])))
	u = int32(*(*int8)(unsafe.Add(b, _consts[7])))
	v = int32(*(*int8)(unsafe.Add(b, _consts[8])))
	w = int32(*(*int8)(unsafe.Add(b, _consts[9])))
	x = int32(*(*int8)(unsafe.Add(b, _consts[10])))
	y = int32(*(*int8)(unsafe.Add(b, _consts[11])))
	z = *(*int32)(unsafe.Add(b, _consts[12]))
	A = *(*int32)(unsafe.Add(b, _consts[13]))
	f = *(*int32)(unsafe.Add(b, _consts[14]))
	B = *(*int32)(unsafe.Add(b, _consts[15]))
	C = *(*int32)(unsafe.Add(b, _consts[16]))
	D = *(*int32)(unsafe.Add(b, _consts[17]))
	E = *(*int32)(unsafe.Add(b, _consts[18]))
	F = *(*int32)(unsafe.Add(b, _consts[19]))
	G = *(*int32)(unsafe.Add(b, _consts[20]))
	g = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	H = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != H {
		goto d
	}
	m.StepsLeft = a - 1
	K = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != K {
		goto f
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8411747, 13, G)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8480254, 13, F)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8509161, 15, E)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8509145, 15, D)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8411743, 17, C)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8480250, 17, B)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8496809, 13, A)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8496823, 13, z)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8434075, 15, y)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8434079, 11, x)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8451761, 13, w)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8568977, 14, v)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8451775, 13, u)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8568992, 14, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8483834, 11, s)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn721(m, l1, 8483846, 11, r)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	af = Fn4544(m, ae, 8527027, 8, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	ai = Fn4544(m, ah, 8527023, 12, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
d:
	I = int32(*(*int8)(unsafe.Add(b, uint32(d+g))))
	m.StepsLeft = a - 1
	Fn729(m, c+16, d, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = d + 1
	goto c
f:
	L = int32(*(*int8)(unsafe.Add(b, uint32(e+f))))
	m.StepsLeft = a - 1
	Fn729(m, c, e, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = e + 1
	goto e
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, c, T, u, U, v, w, x, k, V, W, y, z, X, g int32
	var l, Y, Z, A, aa, ab, B, C, D, E, F, G, H, ac, I, ad int32
	var e, ae, d, af, n, h, ag, ah, ai, aj, ak, J, K, o, i, al int32
	var am, an, ao, p, j, f, ap, aq, ar, as, L, q, N, O, at, au int32
	var r, P, Q, av, s, R int64
	t = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v-12)))
	x = *(*int32)(unsafe.Add(b, uint32(v-16)))
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	y = 1
	m.StepsLeft = a - 1
	z = Fn689(m, k, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		g = z
		goto c
	}
	E = 9
	F = k
	G = y
	H = 4
k:
	m.StepsLeft = a - 1
	Fn672(m, E, G, 0, H, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if I == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if e <= 0 {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn4978(m, e&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	n = I - 1
	if 256 <= uint32(n) {
		goto n
	}
	r = base.I64_extend_i32_u(n)
	P = int64(uint64(r)>>1) | r
	Q = int64(uint64(P)>>2) | P
	J = 16
	K = 0
	o = K
	i = K
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) <= uint32(i) {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[22]))
	if an != 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(b, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	p = ao
	j = o
	f = i
	s = av & ((int64(uint64(Q)>>4) | Q) * 72340172838076673)
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		o = j
		i = f
		goto e
	}
	R = s & 255
	if uint64(r) < uint64(R) {
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g+J+base.I32_wrap_i64(R)))))
	*(*uint8)(unsafe.Add(b, uint32(f+(d+J)))) = uint8(as)
	L = 0
	q = f + 1
	if uint32(e) <= uint32(q) {
		o = L
		i = q
		goto e
	}
	N = L
	O = q
q:
	p = p - 1
	j = N
	f = O
	s = int64(uint64(s) >> 8)
	goto o
h:
	E = D
	F = B
	G = C
	H = 0
	goto k
i:
	u = 2
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		B = t
		C = t
		D = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
c:
	l = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Y == 4 {
		goto r
	}
	A = 2
	m.StepsLeft = a - 1
	aa = Fn696(m, l, c+28, A)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	B = l
	C = A
	D = 9
	goto h
j:
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	g = W
	goto c
r:
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = Z
	goto d
l:
	m.StepsLeft = a - 1
	Fn684(m, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8680676, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e)+16)) = uint8(at)
	goto b
n:
	h = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == e {
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, 0, n)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[22]))
	if aj != 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(g+16+ah))))
	*(*uint8)(unsafe.Add(b, uint32(h+d+16))) = uint8(ak)
	h = h + 1
	goto s
p:
	if j < 50 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	aq = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a - 1
	Fn4470(m, aq, 8431303, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
t:
	N = j + 1
	O = f
	goto q
}
func Fn1782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, ai, aj, A, s, ak, c, l, B, al, am, g, an, C, D int32
	var E, ao, t, F, ap, n, aq, ar, as, e, h, i, o, at, u, G int32
	var H, I, J, K, f, v, j, L, w, au, N, O, P, av, Q, R int32
	var S, T, U, V, W, X, p, x, q, Y, aw, ax, Z, aa, r, y int32
	var ay, ab, az int32
	var aA int64
	var aB, ac, k, ad, ae, af, ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	A = 10
j:
	s = 0
	m.StepsLeft = b - 1
	Fn672(m, A, d, s, s, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	c = l0 + 48
	l = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto k
	}
	switch B - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	V = l
	W = c
	X = 1
n:
	p = V
	x = X
	q = W
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	if uint32(d) <= uint32(p) {
		r = q
		goto c
	}
	x = 0
	goto b
h:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		A = z
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if B != 7 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn1780(m, am, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8418038, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn677(m, 1, 6, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C&65280 == 0 {
		n = g
		goto d
	}
	if C&255 == 10 {
		goto r
	}
	t = g
s:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
	n = t
d:
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	m.StepsLeft = b
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = D + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ao == 0 {
		n = E
		goto d
	}
	t = E
	goto s
c:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	V = T
	W = U
	X = 0
	goto n
f:
	f = I
	v = K
	j = J
	k = ac
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	N = c + f<<4
	ad = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.F64_lt(k, ad)
	if O != 0 {
		goto w
	}
	ae = k
x:
	if O != 0 {
		goto y
	}
	P = j
z:
	ah = ae
	S = P
A:
	f = f + 1
	v = 0
	j = S
	k = ah
	goto g
B:
	I = h
	J = o
	ac = base.F64_convert_i32_s(e)
	K = 1
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	I = l
	J = c
	ac = aB
	K = 0
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = as
	h = l
	i = l0 - -64
	o = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		m.StepsLeft = b
		return
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch at - 4 {
	case 0:
	case 1:
		goto B
	default:
		T = h
		U = o
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < u {
		goto D
	}
	G = o
E:
	if u < e {
		goto F
	}
	H = u
G:
	e = H
	h = h + 1
	i = i + 16
	o = G
	goto C
D:
	G = i
	goto E
F:
	H = e
	goto G
H:
	v = 1
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	af = base.F64_convert_i32_s(av)
	Q = base.F64_lt(k, af)
	if Q != 0 {
		goto J
	}
	ag = k
K:
	if Q != 0 {
		goto L
	}
	R = j
M:
	ah = ag
	S = R
	goto A
v:
	if uint32(d) <= uint32(f) {
		r = j
		goto c
	}
	L = 4
	w = c + f<<(uint(L)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch au - L {
	case 0:
		goto I
	case 1:
		goto H
	default:
		T = f
		U = j
		goto e
	}
w:
	ae = ad
	goto x
y:
	P = N
	goto z
J:
	ag = af
	goto K
L:
	R = w
	goto M
o:
	Y = c + p<<4
	m.StepsLeft = b - 1
	aw = Fn4702(m, Y, q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto N
	}
	Z = q
O:
	aa = 1
	p = p + aa
	x = aa
	q = Z
	goto b
N:
	Z = Y
	goto O
t:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	goto u
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, d, l, n, U, e, o, V, W, X, Y, Z, aa, D, c int32
	var p, ab, k, ac, ad, f, g, ae, af, q, ag, E, r, s, t, F int32
	var G, H, u, I, v, ah, ai, aj, ak, al, am, an, J, h, w, ao int32
	var K, ap, aq, i, j, ar, as, x, at, L, y, z, A, N, O, P int32
	var B, Q, C, au, av, R int32
	var aw, ax, ay, az float64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S != 7 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	c = n
	p = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ac - 4 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
g:
	m.StepsLeft = b - 1
	aj = Fn4702(m, l1, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn677(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
n:
	h = n
	w = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K != 6 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == j {
		goto e
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if ar <= 57 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x != at {
		goto d
	}
	L = 16
	y = 0
	if x == y {
		C = y
		goto h
	}
	z = i + L
	A = j + L
	N = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O == P {
		goto x
	}
	C = O - P
h:
	if C != 0 {
		goto d
	}
	goto e
m:
	e = n
	o = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch W {
	case 0:
		goto i
	default:
	case 4:
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn4702(m, l1, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto j
	}
i:
	if V&4 != 0 {
		goto A
	}
	D = 24
B:
	e = e + D
	o = o - 1
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != aa {
		goto i
	}
	goto j
A:
	D = 16
	goto B
a:
	if ab&4 != 0 {
		goto C
	}
	J = 24
D:
	c = c + J
	p = p - 1
	goto o
E:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if am != an {
		goto a
	}
	goto b
F:
	az = *(*float64)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(az, base.F64_convert_i32_s(al)) != 0 {
		goto b
	}
	goto a
r:
	if k != 6 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == g {
		goto b
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if ae <= 57 {
		goto G
	}
H:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != ag {
		goto a
	}
	E = 16
	r = 0
	if q == r {
		v = r
		goto k
	}
	s = f + E
	t = g + E
	F = q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G == H {
		goto J
	}
	v = G - H
k:
	if v != 0 {
		goto a
	}
	goto b
q:
	switch k - 4 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto g
	}
p:
	switch k - 4 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		goto g
	}
K:
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(ay, base.F64_convert_i32_s(ad)) != 0 {
		goto a
	}
	goto b
L:
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(aw, ax) != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	ah = Fn4733(m, f, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		goto a
	}
	goto b
G:
	af = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if af < 58 {
		goto M
	}
	goto H
J:
	u = 1
	I = F - u
	if I != 0 {
		s = s + u
		t = t + u
		F = I
		goto I
	}
	v = r
	goto k
C:
	J = 16
	goto D
d:
	if ao&4 != 0 {
		goto N
	}
	R = 24
O:
	h = h + R
	w = w - 1
	goto s
t:
	if K == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ap = Fn4702(m, l1, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		goto e
	}
	goto d
P:
	m.StepsLeft = b - 1
	au = Fn4733(m, i, j)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		goto e
	}
	goto d
u:
	as = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if as < 58 {
		goto P
	}
	goto v
x:
	B = 1
	Q = N - B
	if Q != 0 {
		z = z + B
		A = A + B
		N = Q
		goto w
	}
	C = y
	goto h
N:
	R = 16
	goto O
}
func Fn1824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, af, k, E, ag, F, ah, r, G, H, ai, l, aj, ak int32
	var I, al, n, J, K, am, L, an, N, O, c, ao, P, Q, R, g int32
	var o, s, S, T, t, h, U, V, ap, e, u, aq, ar, as, W, X int32
	var Y, at, i, p, Z, au, av, aw, aa, q, f, ax, v, ay, az, aA int32
	var aB, aC, aD, d, aE, aF, j, ab, w, aG, ac, aH, ad, ae, aI, aJ int32
	var x, y, z, A, aK int32
	var aL int64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	k = l0 + 48
	E = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 7 {
		goto j
	}
	F = 1
	if C == F {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 2 {
	case 0:
		goto c
	case 1:
		l = F
		goto d
	default:
	}
	r = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	H = Fn693(m, G, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H == 2 {
		x = G
		y = E
		z = r
		A = r
		goto b
	}
	l = base.B2i32(H != 0)
d:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	m.StepsLeft = b - 1
	I = Fn4508(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = 0
	if l|base.B2i32(J&4 == K) == K {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = 1
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = at + X*(J<<(uint(Y)%32)&8^24)
	p = X - Y
	Z = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == -1 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if au&4 != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(i-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aa = aw
	q = av
	f = i - 24
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ax != 0 {
		goto o
	}
p:
	i = f
	p = p - 1
	Z = q
	goto l
b:
	m.StepsLeft = b - 1
	Fn672(m, y, z, 0, A, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	D = 1
	m.StepsLeft = b - 1
	Fn671(m, D, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		x = 0
		y = D
		z = B
		A = B
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	x = k
	y = E
	z = 1
	A = 6
	goto b
c:
	l = 0
	goto d
e:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ + (g - aI)
	goto e
k:
	m.StepsLeft = b - 1
	Fn4514(m, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = an + N<<(uint(O)%32)
	R = N
	g = P
	o = ao + P<<(uint(O)%32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Q
	S = 0 - R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	t = S + T
	if t == T {
		goto q
	}
	h = s - 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s-8))))
	if U == 10 {
		goto t
	}
	if U == 0 {
		s = h
		S = t
		goto s
	}
	e = h
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq != 0 {
		goto u
	}
	W = u
v:
	aL = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	Q = h
	R = 0 - t
	g = g + 1
	o = o + 16
	goto r
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap != 1 {
		e = h
		goto f
	}
	e = V + 8
	goto f
u:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	W = as
	goto v
m:
	aa = p
	q = Z
	f = i - 16
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto w
	}
	if l != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aC = Fn4552(m, v, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aE == 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(aF != 10)|base.B2i32(ab != 1) == 0 {
		goto y
	}
	ad = ab
	ae = j
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
h:
	goto p
w:
	m.StepsLeft = b - 1
	ay = Fn4539(m, v, q, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto g
x:
	m.StepsLeft = b - 1
	aA = Fn4550(m, v, aa, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto g
y:
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if ac&65280 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = aH
	ae = w
	goto z
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, c, H, I, J, K, q, r, am, an, ao, ap, s, t, L int32
	var aq, N, u, O, P, ar, Q, v, as, at, au, av, R, j, aw, ax int32
	var ay, az, w, aA, aB, d, x, S, k, aC, aD, aE, g, e, T, U int32
	var V, W, aF, X, f, y, z, aG, aH, Y, A, Z, aI, aa, B, ab int32
	var l, n, aJ, ac, aK, aL, ad, C, ae, D, E, aM, aN, F, G, aO int32
	var aP, h, aQ, aR, aS, af, aT, ag, aU, ah, ai, o, aV, aW, p, aX int32
	var aY, aZ, aj, a0, a1, a2, a3, a4, ak, a5, a6, a7, a8 int32
	_, _ = a2, a7
	i = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	switch l2 {
	case 0:
		goto k
	case 1:
		K = 8532187
		q = 626
		r = i
		goto l
	default:
	}
	I = 1
	J = 0
m:
	K = 8686492
	q = J
	r = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 12711576
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12711528
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	am = Fn709(m, H, K, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = 0
	t = ao + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ap {
		goto o
	}
	L = s + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = t + 16
	if aq == 7 {
		s = L
		t = N
		goto n
	}
	u = N - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O == 10 {
		goto p
	}
	Q = u
	v = O
q:
	switch v {
	case 0:
		R = 8510066
		goto g
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	av = Fn667(m, v)
	a = m.M
	b = m.StepsLeft
	j = av
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn678(m, L, 8497358, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	I = i
	J = 627
	goto m
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ax = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = aB
	x = aA
	S = i
	k = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC&4 != 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aE
	e = aD
	T = k
	U = d + 24
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V != 10 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 1 {
		goto y
	}
	X = d
z:
	f = X
A:
	if e != 0 {
		goto B
	}
	F = 1
	G = 16
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(F) < uint32(aO) {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ != 0 {
		goto E
	}
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a2 = Fn4550(m, a1, g, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	d = U
	x = x - 1
	S = e
	k = T
	goto u
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	v = ar
	goto q
g:
	j = R
	goto c
s:
	R = 8535465
	goto g
r:
	j = 8542427
	goto c
t:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = au + 16
	goto c
v:
	g = k
	e = S
	T = k + 1
	U = d + 16
	goto w
x:
	if V != 0 {
		f = d
		goto A
	}
	goto b
y:
	X = W + 8
	goto z
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a4 != 0 {
		goto H
	}
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a7 = Fn4539(m, a6, e, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
B:
	y = 1
	z = 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aG) <= uint32(y) {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(Z|aI)<<2)))
	if aa == -1 {
		goto h
	}
	B = aa + A
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == e {
		D = B
		goto i
	}
	l = B
	n = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aJ != Z) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac != aK {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn10583(m, n+16, e+16, ac)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		D = l
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad == -1 {
		goto h
	}
	C = ad + A
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != e {
		l = C
		n = ae
		goto K
	}
	D = C
i:
	E = D
L:
	if E == 0 {
		goto b
	}
	if r == 0 {
		goto M
	}
N:
	y = y + 1
	z = z + 16
	goto J
h:
	E = 0
	goto L
M:
	m.StepsLeft = b - 1
	aM = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	goto N
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aP+G)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aQ&4 != 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = ag + (aU|g)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto d
	}
	o = ai + ag
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g == aV {
		goto Q
	}
R:
	ah = o + 12
	goto P
S:
	if p == 0 {
		goto b
	}
	if r == 0 {
		goto T
	}
U:
	F = F + 1
	G = G + 16
	goto C
e:
	goto S
d:
	p = 0
	goto e
O:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aR) <= uint32(g) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = aS + g<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aT != 0 {
		p = af
		goto e
	}
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aW == 0 {
		p = o
		goto e
	}
	goto R
T:
	m.StepsLeft = b - 1
	aX = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	goto U
E:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
	goto F
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	goto I
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, c, q, al, am, an, ao, I, J, r, s, ap, aq, t, u int32
	var K, ar, L, v, N, O, as, P, w, at, au, av, aw, Q, i, ax int32
	var ay, az, aA, x, aB, aC, y, R, d, j, aD, aE, aF, g, e, S int32
	var T, U, V, aG, W, f, z, A, aH, aI, X, B, Y, aJ, Z, C int32
	var aa, k, l, aK, ab, aL, aM, ac, D, ad, E, F, aN, aO, G, H int32
	var aP, aQ, h, aR, aS, aT, ae, aU, af, aV, ag, ah, n, aW, aX, o int32
	var aY, aZ, a0, ai, a1, a2, a3, a4, a5, aj, a6, a7, a8, a9 int32
	_, _ = a3, a8
	p = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	an = Fn709(m, q, 8686492, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto c
	}
	I = 0
	if l2 != 0 {
		goto l
	}
	J = 627
m:
	r = base.B2i32(l2 != I)
	s = J
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = ap + 8
	u = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aq {
		goto p
	}
	K = u + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = t + 16
	if ar == 7 {
		t = L
		u = K
		goto o
	}
	v = L - 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N == 10 {
		goto q
	}
	P = v
	w = N
r:
	switch w {
	case 0:
		Q = 8510066
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn667(m, w)
	a = m.M
	b = m.StepsLeft
	i = aw
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn678(m, K, 8497358, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 12711576
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12711528
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	al = Fn709(m, q, 8532187, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto c
	}
	r = p
	s = 626
	goto n
a:
	m.StepsLeft = b
	return
l:
	J = I
	goto m
p:
	m.StepsLeft = b - 1
	ay = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = aB
	R = p
	d = aC
	j = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aD&4 != 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aF
	e = aE
	S = j
	T = d + 24
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U != 10 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG == 1 {
		goto z
	}
	W = d
A:
	f = W
B:
	if e != 0 {
		goto C
	}
	G = 16
	H = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(H) < uint32(aP) {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a0 != 0 {
		goto F
	}
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn4550(m, a2, g, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	y = y - 1
	R = e
	d = T
	j = S
	goto v
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	w = as
	goto r
g:
	i = Q
	goto d
t:
	Q = 8535465
	goto g
s:
	i = 8542427
	goto d
u:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = av + 16
	goto d
w:
	g = j
	e = R
	S = j + 1
	T = d + 16
	goto x
y:
	if U != 0 {
		f = d
		goto B
	}
	goto b
z:
	W = V + 8
	goto A
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a5 != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a8 = Fn4539(m, a7, e, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	z = 16
	A = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aH) <= uint32(A) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aI+z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(Y|aJ)<<2)))
	if Z == -1 {
		goto h
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == e {
		E = C
		goto i
	}
	k = C
	l = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aK != Y) != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != aL {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn10583(m, l+16, e+16, ab)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		E = k
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == -1 {
		goto h
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != e {
		k = D
		l = ad
		goto L
	}
	E = D
i:
	F = E
M:
	if F != 0 {
		goto N
	}
O:
	z = z + 16
	A = A + 1
	goto K
h:
	F = 0
	goto M
N:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	goto O
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aQ+G)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aR&4 != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = af + (aV|g)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto e
	}
	n = ah + af
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g == aW {
		goto R
	}
S:
	ag = n + 12
	goto Q
T:
	if o != 0 {
		goto U
	}
V:
	G = G + 16
	H = H + 1
	goto D
f:
	goto T
e:
	o = 0
	goto f
P:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aS) <= uint32(g) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = aT + g<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aU != 0 {
		o = ae
		goto f
	}
	goto e
R:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aX == 0 {
		o = n
		goto f
	}
	goto S
U:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto V
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + 1
	goto G
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
	goto J
}
func Fn1884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, V, c, z, W, s, t, X, u, Y, Z, A, aa, ab, ac, B int32
	var C, D, ad, i, v, ae, af, f, E, F, ag, j, ah, G, ai, aj int32
	var ak, w, al, am, H, d, x, I, k, l, an, ao, ap, n, J, K int32
	var L, aq, ar, as, at, au, av, aw, ax, N, ay, az, aA, aB, aC, aD int32
	var aE, e, aF, aG, g, O, y, aH, P, aI, Q, R, S, aJ, T, U int32
	var o, p, q, r, aK int32
	_ = aw
	h = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto h
	}
	s = l0 + 48
	t = 9
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 7 {
		goto i
	}
	u = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto j
	}
	A = 2
	m.StepsLeft = b - 1
	aa = Fn696(m, u, c+28, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	o = 0
	p = u
	q = A
	r = t
c:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, o, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		o = 0
		p = h
		q = h
		r = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	o = 6
	p = s
	q = 1
	r = t
	goto c
e:
	if z == 2 {
		i = h
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ac - 2 {
	case 0:
		goto k
	case 1:
		i = 1
		goto d
	default:
	}
	B = 3
	C = l0 + 80
	m.StepsLeft = b - 1
	D = Fn693(m, C, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D == 2 {
		o = 2
		p = C
		q = B
		r = t
		goto c
	}
	i = base.B2i32(D != 0)
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v <= 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if f < v {
		goto m
	}
	E = v
n:
	F = 1
	ag = base.I32_div_s(f-F, E)
	m.StepsLeft = b - 1
	j = Fn4509(m, ag+F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	G = 1
	m.StepsLeft = b - 1
	ai = Fn4513(m, j, G, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	am = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = 0
	d = am
	x = al
	I = H
	k = H
	l = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if an&4 != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = ao
	J = ap
	K = k
	L = d + 24
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq != 0 {
		goto t
	}
	U = l
u:
	d = L
	x = x - 1
	I = n
	k = K
	l = U
	goto q
j:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto e
k:
	i = 0
	goto d
l:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
		E = f
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	n = I
	J = k
	K = k + 1
	L = d + 16
	goto s
t:
	if l == 0 {
		goto v
	}
w:
	if i != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aD = Fn4551(m, aC, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
f:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aF == 0 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(aG != 10)|base.B2i32(O != 1) == 0 {
		goto y
	}
	Q = O
	R = g
z:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
g:
	S = l + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != aJ {
		goto A
	}
	T = 0
B:
	U = T
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[24]))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	at = Fn4508(m, as)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aw = Fn4551(m, av, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto w
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aA = Fn4550(m, N, J, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto f
C:
	m.StepsLeft = b - 1
	ay = Fn4539(m, N, n, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto f
y:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if P&65280 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = aI
	R = y
	goto z
A:
	T = S
	goto B
}
func Fn2028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, n, C, D, E, Z, h, g, aa, ab, o, ac, F, G, s int32
	var t, H, I, ad, ae, J, p, K, q, L, af, u, N, ag, v, w int32
	var x, y, z, ah, k, O, l, ai, P, aj, ak, al, i, c, am, an int32
	var ao, A, Q, ap, R, B, S, aq, ar, e, as, at, T, au, av, aw int32
	var ax, ay, az, aA, aB, aC, f, U, d, r, V, aD, W, aE, aF, aG int32
	var aH, aI, X, aJ, aK int32
	_, _ = au, aH
	j = 0
	Y = m.G0
	n = Y - 16
	m.G0 = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(C) {
		goto q
	}
	if C == 0 {
		k = j
		goto d
	}
	h = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto r
	}
	u = g
s:
	N = 1
	if u == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = 3
	w = 0
	x = h
	y = N
	z = ag + 16
j:
	m.StepsLeft = b - 1
	Fn672(m, v, y, z, w, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = O - 16
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		goto u
	}
	if k != 0 {
		goto v
	}
	i = -1
w:
	m.StepsLeft = b - 1
	c = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto x
	}
y:
	if c == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if i != -1 {
		goto z
	}
	if Q&1 == 0 {
		goto g
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	e = c
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if e == 0 {
		goto C
	}
	if e == 0 {
		r = -1
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aw&1 != 0 {
		r = 0
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto D
	}
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	switch f {
	case 0:
		U = f
		goto l
	case 1, 3, 4, 5, 7:
		goto c
	case 2:
		goto m
	case 6:
		goto E
	case 8:
		goto n
	default:
	}
	switch f - 27 {
	case 0:
		goto F
	case 1:
		goto n
	case 2, 3, 4, 5:
		goto c
	case 6:
		goto o
	default:
	}
	switch f - 41 {
	case 0:
		goto o
	case 1, 2:
		goto c
	case 3:
		goto G
	default:
	}
	switch f - 48 {
	case 0:
		goto H
	case 1, 2, 3:
		goto c
	case 4:
		goto p
	default:
	}
	if f == 20 {
		goto I
	}
	if f == 58 {
		goto p
	}
	if f == 63 {
		goto m
	}
	if f != 73 {
		goto c
	}
	d = 6
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	r = -1
h:
	if r != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	X = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O-12))) = X
	m.StepsLeft = b - 1
	Fn4504(m, X, 8, 131, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
q:
	D = 1
	E = 0
	m.StepsLeft = b - 1
	Fn671(m, E, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		v = D
		w = E
		x = j
		y = j
		z = j
		goto j
	}
a:
	m.StepsLeft = b
	return
r:
	if g == 0 {
		k = h
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if o == g {
		k = h
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ac&1 != 0 {
		goto K
	}
	J = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(p == g)
	if p == g {
		q = K
		goto i
	}
	if p != 0 {
		J = p
		goto L
	}
	q = K
i:
	L = q
M:
	if L != 0 {
		k = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	u = af
	goto s
K:
	F = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if F == 0 {
		goto N
	}
	G = F + 1
	s = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = G - 1
	H = 0
	I = base.B2i32(t != H)
	if t == H {
		q = I
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+s)))
	if ae != g {
		G = t
		s = s + 4
		goto O
	}
	q = I
	goto i
N:
	L = 0
	goto M
t:
	v = 9
	w = 18
	x = h
	y = N
	z = j
	goto j
u:
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8581602, P)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
v:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	i = al - 2
	goto w
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ao = an & 249
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	goto y
f:
	e = 0
	goto B
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&2 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto k
z:
	if Q&1 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	R = 0
	B = R
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	if (B|base.B2i32(ap == i)&base.B2i32(A != R))&S == 0 {
		B = S
		goto Q
	}
	if B&1 == 0 {
		goto A
	}
	goto g
P:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(i) <= 4 {
		goto R
	}
	T = 8481039
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	m.StepsLeft = b - 1
	au = Fn527(m, as, 0, 8558004, n)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
R:
	at = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[31])))
	T = at
	goto S
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aC = aB | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aC)
	r = 0
	goto h
l:
	d = U
	goto b
c:
	U = 1
	goto l
p:
	d = 11
	goto b
E:
	d = 10
	goto b
o:
	d = 9
	goto b
m:
	d = 8
	goto b
F:
	d = 7
	goto b
G:
	d = 5
	goto b
I:
	d = 4
	goto b
n:
	d = 3
	goto b
H:
	d = 2
	goto b
J:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = aD
U:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1995(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	aH = Fn506(m, aG, 8403126, W)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
T:
	W = 3
	goto U
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var T, e, K, L, U, V, W, X, Y, Z, aa, ab, ac, N, l, n int32
	var o, p, q, r, s, t, w, f, O, u, g, x, c, y, v, z int32
	var d, A, h, B, i, C, j, D, E, F, G, H, ad, ae, P, k int32
	var af, ag, I, Q, J, R, S int32
	T = m.G0
	e = T - 256
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = K + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = L
	if uint32(L) < uint32(K) {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = U + 1
	} else {
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = l0
	l = V
	n = W
	o = X
	p = Y
	q = Z
	r = aa
	s = ab
	t = ac
	w = int32(uint32(l1) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if w != 0 {
			f = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = N + f
				if f == 64 {
					break
				}
				R = *(*int32)(unsafe.Add(a, uint32(O)))
				S = 16711935
				*(*int32)(unsafe.Add(a, uint32(f+e))) = base.I32_rotr(R&S, int32(8)) | base.I32_rotr(R, int32(24))&S
				f = f + 4
				continue
				break
			}
			u = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if u == 192 {
					break
				}
				k = u + e
				af = *(*int32)(unsafe.Add(a, uint32(k)))
				ag = *(*int32)(unsafe.Add(a, uint32(k+36)))
				I = *(*int32)(unsafe.Add(a, uint32(k+56)))
				Q = 4
				J = *(*int32)(unsafe.Add(a, uint32(k+Q)))
				*(*int32)(unsafe.Add(a, uint32(k - -64))) = af + (ag + (base.I32_rotl(I, int32(15)) ^ base.I32_rotl(I, int32(13)) ^ int32(uint32(I)>>10))) + (base.I32_rotl(J, int32(25)) ^ base.I32_rotl(J, int32(14)) ^ int32(uint32(J)>>3))
				u = u + Q
				continue
				break
			}
			x = 0
			y = p
			z = o
			A = t
			B = s
			C = r
			D = n
			F = l
			H = q
			g = x
			c = y
			v = z
			d = A
			h = B
			i = C
			j = D
			E = F
			G = H
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 256 {
					ad = *(*int32)(unsafe.Add(a, uint32(g+e)))
					ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
					P = ad + (ae + ((v^j)&c ^ j + E + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7)))))
					x = g + 4
					y = P + G
					z = c
					A = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (h&i ^ d&(h^i)) + P
					B = d
					C = h
					D = v
					F = j
					H = i
					g = x
					c = y
					v = z
					d = A
					h = B
					i = C
					j = D
					E = F
					G = H
					continue
				}
				break
				break
			}
			N = O
			l = l + E
			n = j + n
			o = v + o
			p = c + p
			q = q + G
			r = i + r
			s = h + s
			t = d + t
			w = w - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	m.G0 = e + 256
	m.StepsLeft = b
	return
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, k, l, n, w, x, o, p, q, i, y, r, s, z, G int32
	var d, H, A, I, t, J, K, f, g, L, B, N, e, O, P, Q int32
	var R, S, T, U, V, C, W, X, Y, Z, aa, ab, ac, ad, ae, h int32
	var af, u, ag, D, ah, ai, aj, ak, E, al, j, am, an, ao, ap, aq int32
	var ar, v int32
	var as int64
	F = m.G0
	c = F - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(n == 0)|base.B2i32(n != w) != 0 {
		r = n
		s = w
		goto d
	}
	x = 1
	o = l1 + x
	p = l + x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if i == 0 {
		r = i
		s = q
		goto d
	}
	y = 1
	if i == q {
		o = o + y
		p = p + y
		goto h
	}
	r = i
	s = q
d:
	if r-s != 0 {
		goto c
	}
	z = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 38, 8581052, z)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = z
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return v
c:
	*(*int32)(unsafe.Add(a, _consts[34])) = l1
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
	t = d + 8
	m.StepsLeft = b - 1
	Fn2174(m, k, l5, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if K == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if f != 0 {
		goto i
	}
j:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(P)
	as = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	S = Fn3207(m, R, e, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if S == -1 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ac == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn4685(m, c - -64)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	E = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + E
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 78, 8592400, c+E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 0
g:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	if j != 0 {
		v = j
		goto e
	}
m:
	m.StepsLeft = b - 1
	Fn4647(m, t)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	m.StepsLeft = b - 1
	Fn78(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		v = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	goto m
i:
	base.MemoryCopy(m, B, l1, f)
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 16
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 39, 8581081, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	h = Fn3118(m, 9406108, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = u
	if D&65280 == 0 {
		j = h
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	j = h
	goto g
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, i, j, P, Q, R, S, T, k, U, V, l, W, s, X int32
	var y, z, Y, f, d, Z, aa, ab, A, h, B, ac, C, ad, ae, af int32
	var t, D, u, ag, ah, ai, aj, v, ak, al, am, an, E, F, ao, ap int32
	var G, aq, ar, as, at, au, H, av, I, aw, w, ax, ay, az, aA, g int32
	var aB, J, aC, n, K, e, o, aD, p, aE, L, q, aF, aG, aH, aI int32
	var x, aJ, N, aK, c int32
	var aL int64
	r = 0
	O = m.G0
	i = O - 16
	m.G0 = i
	if base.B2i32(l0 == r)|base.B2i32(base.B2i32(l2 == r) == base.B2i32(l3 != r)) != 0 {
		c = 2
		goto a
	}
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	if P == j {
		k = j
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	if Q == 0 {
		k = j
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	if R == 0 {
		k = j
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[40]))
	if S == 0 {
		k = j
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	k = base.B2i32(T != 0)
g:
	if k != 1 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	switch l1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
d:
	if l0 == 0 {
		goto t
	}
	C = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad != 0 {
		t = C
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		t = C
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.B2i32(af != 0)
h:
	D = t
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ak != 1 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, 9406752, v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = 20
x:
	*(*int32)(unsafe.Add(a, uint32(E+l0))) = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, 9406752, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	if l2 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if av == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	w = 3
	m.StepsLeft = b - 1
	ax = Fn2203(m, l0+16, i+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	switch l1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
e:
	c = 0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return c
n:
	c = 10
	goto a
k:
	c = 1
	goto a
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if V == 0 {
		goto d
	}
	c = 15
	goto a
F:
	c = 14
	goto a
q:
	m.StepsLeft = b - 1
	B = Fn2265(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if B != 0 {
		c = B
		goto a
	}
	goto d
s:
	f = 0
	if base.B2i32(l2 == f)|base.B2i32(l3 == f) != 0 {
		h = f
		goto f
	}
	d = l2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(d) {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch Z - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = d
		goto l
	default:
		h = f
	case 4:
		goto I
	}
f:
	if h == 0 {
		goto k
	}
	goto d
r:
	m.StepsLeft = b - 1
	z = Fn2267(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if z == 0 {
		goto d
	}
	c = z
	goto a
p:
	l = 0
	W = m.G0
	s = W - 16
	m.G0 = s
	if base.B2i32(l2 == l)|base.B2i32(l3 == l) == l {
		goto J
	}
	y = l
K:
	m.G0 = s + 16
	if y != 0 {
		goto d
	}
	goto k
J:
	m.StepsLeft = b - 1
	X = Fn2235(m, s+12, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(X == 0)
	goto K
b:
	m.StepsLeft = b
	return 0
H:
	h = 1
	goto f
l:
	d = A + 1
	goto G
I:
	if l3-d < 3 {
		h = f
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aa - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = f
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch ab - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = d + 2
		goto l
	default:
		h = f
		goto f
	}
t:
	D = 0
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ag != 1 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == ah {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, 9406752, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	E = 36
	goto x
y:
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, 9406752, F)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto j
z:
	if D != 1 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	at = Fn2213(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 1 {
		goto N
	}
	H = 0
O:
	c = H
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	goto M
N:
	H = 3
	goto O
A:
	m.StepsLeft = b - 1
	I = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if I != 0 {
		c = I
		goto a
	}
	goto B
E:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	goto e
D:
	aH = 9406752
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	x = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, aH, 16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x == 0 {
		c = w
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn2264(m, x, l2, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if N == 0 {
		goto e
	}
	c = N
	goto a
C:
	az = 9406752
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	g = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, az, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if g == 0 {
		c = w
		goto a
	}
	J = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	if base.B2i32(g == J)|base.B2i32(l2 == J)|base.B2i32(uint32(l3) <= uint32(l2)) != 0 {
		goto c
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(K)
	e = n + 12
	m.StepsLeft = b - 1
	o = Fn2236(m, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(o == K)|base.B2i32(uint32(l3) <= uint32(o)) != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2233(m, e, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn2236(m, e, o+1, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(p == 0)|base.B2i32(uint32(l3) <= uint32(p)) != 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aE != 46 {
		goto c
	}
	L = 1
	m.StepsLeft = b - 1
	Fn2233(m, e, g+L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn2236(m, e, p+L, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(q == 0)|base.B2i32(uint32(l3) <= uint32(q)) != 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aF != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2233(m, e, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn2236(m, e, q+1, l3)
	a = m.M
	b = m.StepsLeft
	if aG != l3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2233(m, e, g+3)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = n + 16
	goto e
	goto e
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, ag, c, ah, w, ai, f, aj, x, y, ak, z, g, A, al, am int32
	var B, h, an, C, D, ao, ap, q, aq, E, ar, F, G, H, i, j int32
	var k, l, as, at, au, I, av, J, d, r, s, K, t, u, L, N int32
	var aw, n, O, ax, o, P, ay, az, aA, Q, R, aB, aC, e, aD, aE int32
	var S, aF, aG, aH, aI, aJ, T, aK, aL, aM, aN, aO, aP, v, U, V int32
	var W, X, aQ, aR, aS, Y, Z, aa, ab, ac, ad, ae, af, aT, aU, aV int32
	var aW int32
	p = 0
	ag = m.G0
	c = ag - 12304
	m.G0 = c
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ah != 2 {
		goto f
	}
	f = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aj != 6 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z != 0 {
		g = z
		goto e
	}
	B = 0
h:
	h = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if an != 6 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(b, uint32(h)))
	q = ap
j:
	aq = *(*int32)(unsafe.Add(b, uint32(q)+12))
	E = q + 16
	m.StepsLeft = a - 1
	ar = Fn10596(m, E)
	b = m.M
	a = m.StepsLeft
	if aq == ar {
		goto k
	}
	F = 2
	G = h
	H = 9
l:
	i = H
	j = F
	k = G
	l = 16
d:
	m.StepsLeft = a - 1
	Fn672(m, i, j, 0, l, k)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 12304
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	at = Fn1421(m, E, c+8208)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto m
	}
	J = 16
	d = c + J
	base.MemoryCopy(m, d, c+8208, int32(4096))
	r = B + J
	m.StepsLeft = a - 1
	s = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	K = 0
	if s == K {
		goto n
	}
	t = d + s
	u = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = u + (t - 1)
	if uint32(L) < uint32(d) {
		goto p
	}
	N = u - 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aw == 47 {
		u = N
		goto o
	}
	n = N
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = n + t
	if uint32(d) <= uint32(O) {
		goto r
	}
	az = 46
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(az)
	e = 1
c:
	m.StepsLeft = a - 1
	aD = Fn1423(m, r, c+4112, d, e)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	aG = Fn3155(m, c+8208, 0, 64)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto t
	}
u:
	T = 0
	m.StepsLeft = a - 1
	Fn10345(m, T, 2, 8635155, T)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	w = 2
	m.StepsLeft = a - 1
	Fn671(m, w, w)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		i = 1
		j = p
		k = p
		l = p
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = 16
	al = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	am = Fn10596(m, g+A)
	b = m.M
	a = m.StepsLeft
	if al == am {
		B = g
		goto h
	}
	i = 9
	j = 1
	k = f
	l = A
	goto d
g:
	x = 1
	m.StepsLeft = a - 1
	y = Fn689(m, f, x)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto e
	}
	F = x
	G = f
	H = 9
	goto l
i:
	C = 2
	m.StepsLeft = a - 1
	D = Fn689(m, h, C)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if D != 0 {
		q = D
		goto j
	}
	i = 9
	j = C
	k = h
	l = 16
	goto d
m:
	I = 0
	m.StepsLeft = a - 1
	Fn10345(m, I, 2, 8392282, I)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
n:
	e = 0
	goto c
p:
	aC = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(aC)
	e = 1
	goto c
v:
	Q = s + o
	R = 1
	aB = 0
	*(*uint8)(unsafe.Add(b, uint32(d+Q+R))) = uint8(aB)
	e = Q + R
	goto c
w:
	aA = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(aA)
	e = 1
	goto c
r:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ax != 47 {
		n = n - 1
		goto q
	}
	o = n
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = o + t
	if uint32(P) < uint32(d) {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ay != 47 {
		goto v
	}
	o = o - 1
	goto x
s:
	S = 0
	m.StepsLeft = a - 1
	Fn10345(m, S, 2, 8392282, S)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
y:
	m.StepsLeft = a - 1
	aL = Fn1424(m, c+4112)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aN = Fn1424(m, c+8208)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto A
	}
	aP = m.G0
	v = aP - 16
	m.G0 = v
	m.StepsLeft = a - 1
	U = Fn10440(m, c+8208, v+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	V = -1
	if U == V {
		goto B
	}
	W = *(*int32)(unsafe.Add(b, _consts[42]))
	X = 0
	m.StepsLeft = a - 1
	aQ = Fn10596(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aR = Fn10596(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = m.Wasi_snapshot_preview1.Path_symlink(m, r, aQ, U, W, aR)
	b = m.M
	a = m.StepsLeft
	Y = aS & 65535
	if Y == X {
		Z = X
		goto C
	}
	*(*int32)(unsafe.Add(b, _consts[28])) = Y
	Z = -1
C:
	aa = Z
D:
	m.G0 = v + 16
	if aa == -1 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
t:
	m.StepsLeft = a - 1
	aI = Fn3155(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto y
	}
	goto u
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
B:
	*(*int32)(unsafe.Add(b, _consts[28])) = 44
	aa = V
	goto D
E:
	ab = *(*int32)(unsafe.Add(b, _consts[28]))
	ac = *(*int32)(unsafe.Add(b, _consts[43]))
	if ac == 0 {
		goto F
	}
	ae = ac
G:
	if uint32(ab) <= 76 {
		goto H
	}
	af = 0
I:
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(af<<1)+uint32(_consts[44]))))
	aU = *(*int32)(unsafe.Add(b, uint32(ae)+20))
	m.StepsLeft = a - 1
	aV = Fn10499(m, aT+11740984, aU)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = aV
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, c)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
F:
	ad = 29503808
	*(*int32)(unsafe.Add(b, _consts[43])) = ad
	ae = ad
	goto G
H:
	af = ab
	goto I
}
func Fn2929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, U, y, V, q, W, X, z, A, Y, B, C, D, E, Z int32
	var r, F, j, G, e, aa, s, t, h, k, l, H, ab, u, n, I int32
	var J, K, c, f, L, ac, v, N, ad, o, ae, O, P, af, ag, ah int32
	var ai, aj, ak, d, i, g, al, am, Q, an, ao, R, ap, aq, ar, as int32
	var at, au, av, p, S, aw, ax, T int32
	w = 0
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != x {
		goto f
	}
	q = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto g
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, q, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		r = A
		goto d
	}
	B = q
	C = 9
	D = z
	E = 4
h:
	m.StepsLeft = b - 1
	Fn672(m, C, D, 0, E, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	F = r + 16
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		goto i
	}
j:
	p = 0
k:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax&64 != 0 {
		goto m
	}
	T = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	m.StepsLeft = b
	return
f:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		B = w
		C = x
		D = w
		E = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	r = X
	goto d
i:
	G = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(j), float64(0.75))))
	m.StepsLeft = b - 1
	e = Fn4978(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = F + j
	t = e + 16
	h = F
	k = t
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(h) {
		d = h
		i = k
		g = l
		goto e
	}
	H = h + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ab & 63
	if u == 32 {
		goto p
	}
	n = u ^ 32
	if uint32(j) < uint32(n) {
		goto b
	}
	if u == 13 {
		goto q
	}
	I = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(n), float64(1.33))))
r:
	J = H + I
	if uint32(s) < uint32(J) {
		goto b
	}
	K = l + n
	c = h + 2
	f = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = c - 1
	if uint32(L) < uint32(J) {
		goto t
	}
	if 44 < uint32(n) {
		h = c
		k = f
		l = K
		goto o
	}
	d = c - 1
	i = f
	g = K
e:
	if uint32(g) <= uint32(i-t) {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = 2
	an = int32(uint32(al)>>4)&3 | am<<(uint(Q)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(an)
	if uint32(g) < uint32(Q) {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	R = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aq = int32(uint32(ao)>>(uint(R)%32))&15 | ap<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aq)
	if g == R {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = ar&63 | as<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(at)
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(au)
	p = e
	goto k
b:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
p:
	d = H
	i = k
	g = l
	goto e
q:
	I = 60
	goto r
t:
	if uint32(s) < uint32(c+3) {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = 4
	N = 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	o = 2
	ae = int32(uint32(ac)>>(uint(v)%32))&N | ad<<(uint(o)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	O = 1
	P = c + O
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = int32(uint32(af)>>(uint(o)%32))&15 | ag<<(uint(v)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f+O))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = ai&63 | aj<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(ak)
	c = c + v
	f = f + N
	goto s
l:
	S = 0
	m.StepsLeft = b - 1
	Fn10345(m, S, 2, 8525883, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	T = 6
	goto n
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, aL, c, Z, aa, G, l, H, n, I, ab, aM, aN, J, ac, ad int32
	var ae, K, L, aO, aP, aQ, af, u, aR, aS, aT, ag, ah, ai, aj, ak int32
	var al, aU, aV, aW, aX, N, aY, aZ, a0, f, a1, a2, d, a3, o, a4 int32
	var v, O, w, a5, x, P, y, a6, am, z, Q, A, a7, an, g, h int32
	var p, a8, B, R, a9, ao, ap, aq, ar, S, as, T, i, j, C, at int32
	var ba, au, av, q, aw, U, ax, bb, ay, az, aA, bc, aB, r, V, aC int32
	var W, D, X, Y, bd, aD, be, E, aE, bf, bg, s, aF, aG, aH, aI int32
	var aJ, F, k, bh, bi, bj, bk, aK, bl, bm, bn, e int32
	t = 0
	aL = m.G0
	c = aL - 4528
	m.G0 = c
	Z = 8682370
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa != 0 {
		goto k
	}
	ae = Z
l:
	K = ae
	L = 0
f:
	m.StepsLeft = a - 1
	aO = Fn10497(m, L)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	aQ = Fn10497(m, aP)
	b = m.M
	a = m.StepsLeft
	if aO-aQ != 0 {
		goto m
	}
	af = 7
n:
	u = l1 + af
	if l3&1 == 0 {
		goto o
	}
	N = 0
	m.StepsLeft = a - 1
	aY = Fn1429(m, u, c+432, N, N, N)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		goto p
	}
	f = c + 432
	m.StepsLeft = a - 1
	a1 = Fn1424(m, f)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		e = t
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a3 = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	o = 0
	if base.B2i32(f&3 == o)|base.B2i32(d == o) == o {
		goto q
	}
	g = f
	h = d
	p = base.B2i32(d != o)
d:
	if p == 0 {
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(47 == a8)|base.B2i32(uint32(h) < 4) == 0 {
		goto r
	}
	as = g
	T = h
s:
	if T == 0 {
		goto g
	}
	i = as
	j = T
c:
	C = i
	at = j
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 47 == ba {
		goto u
	}
	au = 1
	av = at - au
	if av != 0 {
		C = C + au
		at = av
		goto t
	}
g:
	q = 0
v:
	if q != 0 {
		goto w
	}
	aw = o
x:
	if aw != 0 {
		s = q
		goto e
	}
	if q != 0 {
		goto y
	}
	U = 0
z:
	ax = f + U
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bb = Fn10596(m, ax)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn10584(m, ax, 47, bb+1)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto B
	}
	r = ay
C:
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
	aC = r - (c + 432)
	if uint32(aC) <= uint32(r) {
		goto D
	}
	W = V
E:
	D = V
	X = r
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != W {
		goto G
	}
	aD = W
H:
	m.StepsLeft = a - 1
	be = Fn10672(m, c+432, c+288, 0)
	b = m.M
	a = m.StepsLeft
	if be != 0 {
		goto A
	}
	E = 0
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = E + X
	bf = 47
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(bf)
	if E == aD {
		s = aE
		goto e
	}
	E = E + 1
	goto I
k:
	G = l1 + 1
	l = Z
	H = 6
	n = aa
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	ab = 0
	if base.B2i32(I == ab)|base.B2i32(H == ab) != 0 {
		K = l
		L = n
		goto f
	}
	if n != I {
		goto K
	}
L:
	J = 1
	ac = l + J
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ad != 0 {
		G = G + J
		l = ac
		H = H - J
		n = ad
		goto J
	}
	ae = ac
	goto l
K:
	m.StepsLeft = a - 1
	aM = Fn10497(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aN = Fn10497(m, I)
	b = m.M
	a = m.StepsLeft
	if aM != aN {
		K = l
		L = n
		goto f
	}
	goto L
m:
	af = t
	goto n
a:
	m.G0 = c + 4528
	m.StepsLeft = a
	return e
o:
	m.StepsLeft = a - 1
	aR = Fn1424(m, u)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		e = t
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn10453(m, u)
	b = m.M
	a = m.StepsLeft
	if 0 <= aT {
		e = 1
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(b, _consts[28]))
	ai = *(*int32)(unsafe.Add(b, _consts[43]))
	if ai == ag {
		goto M
	}
	ak = ai
N:
	if uint32(ah) <= 76 {
		goto O
	}
	al = 0
P:
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(al<<1)+uint32(_consts[44]))))
	aV = *(*int32)(unsafe.Add(b, uint32(ak)+20))
	m.StepsLeft = a - 1
	aW = Fn10499(m, aU+11740984, aV)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = aW
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 26, 8461360, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		e = ag
		goto a
	}
b:
	m.StepsLeft = a
	return 0
M:
	aj = 29503808
	*(*int32)(unsafe.Add(b, _consts[43])) = aj
	ak = aj
	goto N
O:
	al = ah
	goto P
p:
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 19, 8519347, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	e = t
	goto a
e:
	aF = c + 432
	if s != 0 {
		goto Q
	}
	aG = aF
R:
	aH = aG
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn10453(m, c+432)
	b = m.M
	a = m.StepsLeft
	if aI < 0 {
		goto T
	}
U:
	F = aH
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = F + 1
	if k == aF+a3 {
		goto V
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bh != 0 {
		F = k
		goto h
	}
	bi = 47
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(F+2))))
	if bj == 0 {
		F = k
		goto h
	}
	aH = k
	goto S
q:
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if a4 == 47 {
		goto W
	}
	v = d - 1
	O = 0
	w = c + 433
	if base.B2i32(w&3 == O)|base.B2i32(v == O) != 0 {
		g = w
		h = v
		p = base.B2i32(v != O)
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a5 == 47 {
		i = w
		j = v
		goto c
	}
	x = d - 2
	P = 0
	y = c + 434
	if base.B2i32(y&3 == P)|base.B2i32(x == P) != 0 {
		g = y
		h = x
		p = base.B2i32(x != P)
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a6 == 47 {
		i = y
		j = x
		goto c
	}
	am = 3
	z = d - am
	Q = 0
	A = c + 435
	if base.B2i32(A&am == Q)|base.B2i32(z == Q) != 0 {
		g = A
		h = z
		p = base.B2i32(z != Q)
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if a7 == 47 {
		i = A
		j = z
		goto c
	}
	an = d - 4
	g = c + 436
	h = an
	p = base.B2i32(an != 0)
	goto d
W:
	i = f
	j = d
	goto c
r:
	B = g
	R = h
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	ao = a9 ^ 791621423
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		i = B
		j = R
		goto c
	}
	aq = 4
	ar = B + aq
	S = R - aq
	if 3 < uint32(S) {
		B = ar
		R = S
		goto X
	}
	as = ar
	T = S
	goto s
u:
	q = C
	goto v
w:
	aw = base.B2i32(d == 1)
	goto x
y:
	U = q - c - 431
	goto z
B:
	az = 0
	if U == 1 {
		s = az
		goto e
	}
	aA = c + 432
	m.StepsLeft = a - 1
	bc = Fn10596(m, aA)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aB = Fn10584(m, aA, 47, bc+1)
	b = m.M
	a = m.StepsLeft
	if aB == 0 {
		s = az
		goto e
	}
	r = aB
	goto C
D:
	W = aC
	goto E
Y:
	bg = 0
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(bg)
	D = D + 1
	X = Y
	goto F
G:
	Y = X - 1
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd == 47 {
		goto Y
	}
	aD = D
	goto H
Q:
	aG = s
	goto R
i:
	e = 0
	goto a
j:
	m.StepsLeft = a - 1
	bl = Fn824(m, aK, c+32, 256)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bl
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 26, 8461360, c+16)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	e = 0
	goto a
V:
	if 0 <= aI {
		goto Z
	}
	if l3&8 == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(b, _consts[28]))
	aK = bk
	goto j
aa:
	if l3&8 != 0 {
		aK = aJ
		goto j
	}
	goto i
T:
	aJ = *(*int32)(unsafe.Add(b, _consts[28]))
	if aJ != 20 {
		goto aa
	}
	goto U
Z:
	e = 1
	goto a
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, d, t, c, u, v, w, g, x, y, i, z, j, A, B int32
	var h, C, k, l, n, D, E, F, o, G, H, I, J, p, K, L int32
	var q, N, r, O, P, Q, e int32
	var R int64
	f = 0
	s = m.G0
	d = s - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 11 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if u == 65 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = F & 64
	if o == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	H = Fn597(m, d+16, c+8, l1, d+15, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	if H != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if L == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	e = f
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = -1
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	g = Fn413(m, v, l1, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l&15 != 8 {
		goto j
	}
	n = 0
k:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = f
		goto a
	}
b:
	m.StepsLeft = b
	return 0
j:
	n = l & 128
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	e = f
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto i
}
func Fn3286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, O, P, n, Q, i, w, R, o, S, x, T, p, c, U int32
	var y, q, V, z, W, e, A, X, B, Y, Z, aa, d, ab, r, s int32
	var C, ac, ad, ae, af, D, j, t, ag, ah, E, u, ai, F, aj, ak int32
	var f, G, al, k, am, an, H, ao, I, v, J, l, ap, aq, K, ar int32
	var L, as, N int32
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if uint32(O) <= uint32(g) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+96))
	n = P + g*12
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(l1) < uint32(Q) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(i) <= uint32(l1))|base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(i)) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+68))
	o = R + i*28
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if S&1 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if base.B2i32(x != 127)&base.B2i32(x != 70) != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(l2) < uint32(T+i) {
		goto a
	}
c:
	p = w & -8
	c = l0 + p
	switch w & 7 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
a:
	g = g + 1
	goto i
o:
	m.StepsLeft = b
	return
e:
	goto o
l:
	as = *(*int32)(unsafe.Add(a, _consts[45]))
	if as&-4438 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = N
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+68))
	f = ak + l1*28
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if G&254 == 54 {
		goto q
	}
r:
	f = f - 28
	goto p
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 7 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	r = ab + d*12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 4294967293 < uint32(s-1) {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if C == 255 {
		goto f
	}
	ac = C - 1
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(ac)
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d != ad {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	if ae-1 == d {
		goto u
	}
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if ah<<8 == E {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A | 256
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	B = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto v
	}
	if A&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if U<<8 == y {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	z = V - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn4531(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	af = *(*int32)(unsafe.Add(a, _consts[46]))
	D = 12
	j = d
	t = af + d*D - D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if ag != 0 {
		goto g
	}
	j = j - 1
	t = t - 12
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	goto d
g:
	goto x
y:
	if G == 54 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+16)))
	v = l0 + (p + I<<2)
	J = I + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ap&64 != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
h:
	L = J - 1
	if L != 0 {
		v = v - 4
		J = L
		goto A
	}
	goto a
q:
	al = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if al == p {
		goto y
	}
	goto r
z:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if am&64 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, q, r, H, i, j, s, t, u, v, c, w, x, e, I int32
	var J, K, L, y, N, O, P, Q, z, R, S, T, U, V, f, W int32
	var X, Y, Z, aa, A, ab, ac, d, g, ad, B, ae, af, ag, ah, l int32
	var ai, h, aj, ak, al, C, am, an, n, ao, ap, o, D, aq, ar, as int32
	var at, p, au, E, av, F, aw, ax, ay int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 12 {
		goto h
	}
	i = k
	j = q
i:
	s = j & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	c = i
	w = j
l:
	x = w & 255
	switch x - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(x) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 1
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	j = H
	goto i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		l = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn4551(m, l, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if al != 0 {
		goto r
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if D&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	goto b
j:
	d = i
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, e, 0, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	if j&255 != 10 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn3267(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if X != 2 {
		d = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	l = g
	goto g
q:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	goto s
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, g, o, p, T, e, q, r, U, s, t, u, v, w, V int32
	var W, h, x, X, y, z, Y, Z, A, aa, ab, i, ac, ad, j, ae int32
	var B, af, C, ag, ah, ai, aj, D, c, ak, al, E, am, an, ao, F int32
	var ap, aq, G, d, H, I, J, ar, k, K, as, f, at, L, au, av int32
	var l, aw, N, ax, O, ay, az, aA, n, aB, P, aC, Q, aD, aE, aF int32
	var aG int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto j
	}
	e = g
	q = o
k:
	switch q&255 - 8 {
	case 0:
		s = e
		goto d
	default:
	case 2:
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3270(m, y, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 12715888
o:
	m.StepsLeft = b - 1
	Fn3488(m, e, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto e
	}
	d = 12715888
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&65280 == 0 {
		f = d
		goto f
	}
	if H&255 == 10 {
		goto q
	}
	k = d
r:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
	f = k
f:
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + at
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(L))) = aG
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aw == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aB == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
h:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m.StepsLeft = b - 1
	E = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, D, l0+R, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	G = 0
	if base.B2i32(aq == G)|base.B2i32(E == G) != 0 {
		goto e
	}
	d = E
	goto p
s:
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i != 0 {
		D = i
		c = i
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3270(m, u, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	h = 12715888
	x = W
u:
	if x&255 != 6 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	D = X
	c = 0
	goto h
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if U != 8 {
		goto m
	}
	s = r + 8
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = T
	goto k
t:
	h = v
	x = w
	goto u
a:
	m.StepsLeft = b
	return 0
n:
	A = z
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if ar == 0 {
		f = J
		goto f
	}
	k = J
	goto r
}
func Fn3536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, j, s, t, u, v, l, d, F, G, H, I, c, J, K, L int32
	var N, O, w, P, Q, g, e, R, x, S, T, U, V, h, f, W int32
	var X, k, n, y, Y, Z, i, aa, ab, ac, ad, ae, o, af, ag, p int32
	var z, ah, ai, aj, q, ak, A, al, B, am, an, ao, ap, r, aq, C int32
	var ar, D, as, at, au, av, aw int32
	_ = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch s - 7 {
	case 0:
		g = j
		goto f
	default:
		l = s
		d = j
	case 3:
		goto i
	}
j:
	if l == 8 {
		goto k
	}
	if uint32(l) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3528(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ao&6 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 1
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
c:
	m.StepsLeft = b - 1
	f = Fn4551(m, h, 12715888)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto n
	}
	if n != 8 {
		goto o
	}
	y = l0 + k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Y != 0 {
		i = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 12715888
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ag
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(R) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	x = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		h = x
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = V
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		g = u
		goto f
	}
	l = v
	d = u
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3527(m, F, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if K != 2 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
p:
	h = e
	goto c
m:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
n:
	i = l0 + k
	goto d
o:
	if n != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
}
func Fn3544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, d, G, j, h, k, w, H, I, c, l, J, K, n, L int32
	var N, O, o, e, P, Q, i, R, x, p, y, S, T, U, V, f int32
	var q, W, X, Y, Z, aa, ab, g, ac, r, ad, ae, s, z, af, ag int32
	var ah, ai, A, aj, ak, al, t, am, B, an, C, ao, ap, aq, u, ar int32
	var D, as, E, at, au, av int32
	_ = aa
	v = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto k
	}
	if k != 8 {
		goto l
	}
	w = l0 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if H != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, h, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 12715888
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	n = Fn4668(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ar == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return av + 56
k:
	c = l0 + h
	goto d
l:
	if k != 1 {
		c = v
		goto d
	}
	c = h
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3540(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	o = K
	e = 0
	goto g
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x != 15 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ae
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if z&65280 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if W&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3539(m, q, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = f
	goto f
o:
	if x != 10 {
		f = i
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	y = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = y
		goto i
	}
	m.StepsLeft = b - 1
	Fn3520(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = y
	goto f
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, c, h, F, G, r, H, f, l, s, I, J, n, K, t int32
	var L, N, g, O, P, i, Q, R, S, T, U, u, o, V, W, v int32
	var X, w, Y, j, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, e int32
	var aj, p, ak, al, q, y, am, d, an, z, ao, A, ap, B, aq, C int32
	var D, ar int32
	var as int64
	k = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = r
	l = r
k:
	s = c + 32
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	n = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l, 1, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if U != 15 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	w = 12715888
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch Y - 12 {
	case 0:
		goto m
	default:
	case 3:
		e = w
		goto c
	}
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8425892, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = w
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aj == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = l4 + al
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if y&65280 == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 26 {
		goto o
	}
	C = d
	D = A
p:
	if D&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = G
	goto k
a:
	m.StepsLeft = b
	return
l:
	t = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, l, 1, s, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == t {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	if T == 0 {
		u = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 1 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if Z&1 == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aa == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	ab = Fn3551(m, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	goto c
h:
	if o == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ad&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn3584(m, o, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto c
i:
	m.StepsLeft = b - 1
	Fn3552(m, j, l2, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = j
	goto c
n:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ap&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	D = aq
	goto p
}
func Fn3623(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g, h, C, D, E, F, b, G, H, k, I, r, J, s, K int32
	var L, N, O, i, l, P, t, Q, n, R, S, T, U, V, j, u int32
	var W, v, X, Y, Z, o, aa, ab, ac, p, w, ad, x, ae, af, e int32
	var ag, ah, y, ai, aj, ak, q, d, al, am, an, z, ao, ap, A, aq int32
	var f int32
	var ar, as, at, au, av int64
	B = m.G0
	g = B - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	b = Fn3289(m, h, D, g+12, E+F)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= 12 {
		goto h
	}
	j = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) <= uint32(j) {
		goto i
	}
	v = j
j:
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+v*20)+11)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Z
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 10 {
		goto k
	}
l:
	f = l1 + 28
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if I == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4646(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = N
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ak
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if al == 10 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = d
c:
	f = l1 + 28
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn4464(m, 8, 8567094, y)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj + 28
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	t = l << 1
	if int32(uint32(P)>>(uint(t)%32))&192 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S != 10 {
		goto n
	}
o:
	f = l1 + 28
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if int32(uint32(V)>>(uint(t)%32))&128 == 0 {
		goto e
	}
	goto o
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if W&64 == 0 {
		goto d
	}
	v = u
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(w) <= uint32(j) {
		goto p
	}
	x = j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+x*20)+11)))
	if af&4 == 0 {
		goto e
	}
	goto l
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ad&64 == 0 {
		goto e
	}
	x = w
	goto q
m:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ap == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	goto c
r:
	m.StepsLeft = c - 1
	Fn4974(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, e, x, U, V, W, i int32
	var X, Y, c, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4978(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj&ai&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, d+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, j+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, e+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, c+16, E)
	goto j
}
func Fn3638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, x, U, V, W, i, X int32
	var Y, c, e, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4978(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai&aj&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, j+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, d+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, c+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, e+16, E)
	goto j
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, j, d, N, w, O, P, f, Q, e, q, r, R, o, x, k int32
	var S, s, t, y, z, h, p, T, U, A, i, V, W, X, Y, Z int32
	var B, aa, C, ab, ac, ad, ae, l, af, ag, ah, ai, aj, ak, n, al int32
	var am, an, ao, ap, aq, D, ar, E, as, at, g, F, au, av, aw, ax int32
	var ay, u, az, G, aA, H, aB, aC, aD, I int32
	var c, J, v, K float64
	_, _ = ah, aw
	L = m.G0
	j = L - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Q - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	default:
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	Fn3718(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if az == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aD + 28
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return I
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	goto k
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	m.StepsLeft = b - 1
	aw = Fn4553(m, av, F, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	F = g
	goto g
r:
	m.StepsLeft = b - 1
	Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	g = ao
	goto b
n:
	g = 1
	goto b
m:
	g = 0
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = n
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	m.StepsLeft = b - 1
	ah = Fn4537(m, ag, l, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	if Y != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	l = ae
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	g = W
	goto b
q:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < q {
		l = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q <= 47 {
		goto w
	}
x:
	o = e + 16
	x = j + 12
	k = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(S == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	y = r - s
	z = 10
	if base.B2i32(z < y)|base.B2i32(y == z)&base.B2i32(51 <= t) != 0 {
		i = k
		goto c
	}
	h = t - 48
	p = s + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if r == p {
		goto z
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	A = (U - 48) & 255
	if 9 < uint32(A) {
		i = k
		goto c
	}
	h = h*10 + A
	p = p + 1
	goto y
w:
	if q != 45 {
		l = e
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((R-58)&255) < 246 {
		l = e
		goto d
	}
	goto x
A:
	if i == 0 {
		l = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = V
	goto g
c:
	goto A
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T == 45 {
		goto B
	}
	if h < 0 {
		i = k
		goto c
	}
C:
	i = 1
	goto c
B:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - h
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Z == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aa - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ad
	goto s
t:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = 0
	goto h
u:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto D
	}
	K = v
E:
	n = base.I32_trunc_sat_f64_u(K)
	goto h
D:
	K = base.F64_add(base.F64_ceil(v), J)
	goto E
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, i, o, p, q, r, s, l, E, F, t, j, u, G, v int32
	var H, I, J, w, K, x, L, N, g, f, O, y, P, Q, R, S int32
	var d, T, U, V, W, X, Y, k, Z, aa, ab, z, ac, ad, A, ae int32
	var af, ag, ah, ai, aj, ak, h, al, am, an int32
	var c, B, n, C float64
	_, _ = af, al
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o - 7 {
	case 0:
		g = i
		goto d
	default:
		s = i
		l = o
	case 3:
		goto i
	}
j:
	if l == 0 {
		goto k
	}
	t = s
	j = l
l:
	switch j - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if 3 <= uint32(j) {
		goto o
	}
	if j != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return an + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(O) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		d = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	d = S
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T - 1 {
	case 0:
		goto q
	case 1:
		h = 0
		goto c
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		A = e
		goto f
	default:
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3729(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		g = q
		goto d
	}
	s = q
	l = r
	goto j
k:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
		t = 12715888
		j = F
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	w = 0
	m.StepsLeft = b - 1
	Fn4470(m, w, 8434307, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 1 {
		goto v
	}
	v = 0
w:
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+52))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, u, e+v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
v:
	v = 16
	goto w
o:
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8558634, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
p:
	d = f
	goto e
c:
	m.StepsLeft = b - 1
	al = Fn4562(m, d, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	h = aj
	goto c
f:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	af = Fn4559(m, d, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	A = 12714048
	goto f
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 == 0 {
		goto x
	}
y:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	k = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(k)) == 0 {
		goto B
	}
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
r:
	h = 1
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	h = U
	goto c
x:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
	goto y
z:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	goto g
A:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto D
	}
	C = n
E:
	k = base.I32_trunc_sat_f64_u(C)
	goto g
D:
	C = base.F64_add(base.F64_ceil(n), B)
	goto E
B:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto C
h:
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	if ad == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, c, H, I, J, l, h, K, L, N, O, P, Q, R int32
	var S, f, e, r, T, s, U, V, W, X, Y, i, Z, j, aa, ab int32
	var ac, t, ad, ae, af, ag, ah, ai, aj, n, ak, u, al, v, am, an int32
	var ao, w, ap, x, y, aq, z, o, ar, as, at, au, A, k, av, aw int32
	var B, ax, ay, p, az, C, aA, D, aB, aC, aD, E, aE, q, aF, aG int32
	var aH, d int32
	var aI, aJ int64
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto m
	}
	z = c
	o = x
n:
	switch o {
	case 0:
		A = 8510066
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn667(m, o)
	a = m.M
	b = m.StepsLeft
	k = au
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = B
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if az == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aA - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	if aD != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aE != 1 {
		d = E
		goto b
	}
	q = E
g:
	m.StepsLeft = b - 1
	aF = Fn3293(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aH
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn3746(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ak == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	v = al - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	if ao != 0 {
		goto c
	}
	if ah != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	d = l1 + 28
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn4378(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q == 0 {
		f = O
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aJ
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ae = Fn4529(m, i, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
		ag = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = ag + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r) < 2 {
		i = e
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	s = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	i = s
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = r - 1
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	if ac != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ad == 1 {
		q = t
		goto g
	}
	d = t
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ap == 1 {
		q = w
		goto g
	}
	d = w
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	o = aq
	goto n
e:
	k = A
	goto d
p:
	A = 8535465
	goto e
o:
	k = 8542427
	goto d
q:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = at + 16
	goto d
}
func Fn3747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, q, l, r, F, G, c, H, I, n, s, t, J, h, K int32
	var L, N, O, P, Q, R, S, f, e, u, T, v, U, V, W, X int32
	var Y, i, Z, j, aa, w, ab, ac, ad, x, ae, af, ag, ah, ai, aj int32
	var ak, y, al, z, A, am, B, o, an, ao, ap, aq, C, k, ar, as int32
	var at, au, D, av, p, aw, ax, ay, d int32
	var az, aA int64
	E = m.G0
	g = E - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 12715888
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 10 {
		goto m
	}
	B = c
	o = z
n:
	switch o {
	case 0:
		C = 8510066
		goto f
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aq = Fn667(m, o)
	a = m.M
	b = m.StepsLeft
	k = aq
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+12)) = -1
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if au != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if av != 1 {
		d = D
		goto b
	}
	p = D
g:
	m.StepsLeft = b - 1
	aw = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
j:
	if r != 10 {
		c = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	c = F + 8
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ai = Fn3746(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	if ak != 0 {
		goto c
	}
	if ai != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = az
	if s&65280 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	d = l1 + 28
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	goto u
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn4378(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q == 0 {
		f = O
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
i:
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	af = Fn4529(m, i, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ah + 28
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(u) < 2 {
		i = e
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	v = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	i = v
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = u - 1
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	if ad != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ae == 1 {
		p = x
		goto g
	}
	d = x
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if al == 1 {
		p = y
		goto g
	}
	d = y
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	o = am
	goto n
f:
	k = C
	goto d
p:
	C = 8535465
	goto f
o:
	k = 8542427
	goto d
q:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = ap + 16
	goto d
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, ah, c, ai, aj, ak, al, am, g, n, I, an, J, o, K int32
	var j, k, ao, L, ap, aq, N, p, O, q, h, ar, r, s, as, P int32
	var t, u, v, Q, R, S, w, T, x, y, at, U, au, av, aw, ax int32
	var ay, f, az, aA, z, A, aB, V, B, C, D, W, X, Y, E, Z int32
	var F, G, aC, aa, aD, aE, aF, aG, d, ab, ac, ad, aH, H, ae, aI int32
	var l, aJ, af, aK, i, aL, aM, aN, aO int32
	var aP int64
	_ = ak
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ai&10 != 0 {
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aj&16 == 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = am
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(n+(I|an)<<2)))
	if J == -1 {
		goto e
	}
	o = J + n
	K = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if K == c {
		q = o
		goto f
	}
	j = o
	k = K
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ao != I) != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != ap {
		goto g
	}
	m.StepsLeft = b - 1
	aq = Fn10583(m, k+16, c+16, L)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		q = j
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto e
	}
	p = N + n
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if O != c {
		j = p
		k = O
		goto p
	}
	q = p
f:
	h = q
q:
	if h == 0 {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ay != 12 {
		d = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if c == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == aB {
		goto t
	}
u:
	G = 12715888
	switch l2 - 1 {
	case 0:
		goto v
	default:
	case 2, 4:
		d = G
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	if aC&2 != 0 {
		goto w
	}
	aa = 8762000
x:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, e+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if l2 != 2 {
		d = G
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	if aE != 0 {
		d = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL))) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 12
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 32
	m.StepsLeft = b
	return aO + 28
c:
	m.StepsLeft = b - 1
	Fn4355(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
a:
	switch l2 {
	case 0, 3:
		goto y
	default:
		i = d
		goto d
	}
z:
	m.StepsLeft = b - 1
	aF = Fn4539(m, g, c, 12715888)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	i = aF
	goto d
l:
	g = 12716056
	goto o
m:
	m.StepsLeft = b - 1
	ak = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto n
	}
b:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if c == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == as {
		goto A
	}
B:
	y = 12715888
	switch l2 - 1 {
	case 0:
		goto z
	default:
	case 2, 4:
		d = y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if at&2 != 0 {
		goto C
	}
	U = 8762000
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if l2 != 2 {
		d = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	if av != 0 {
		d = y
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn4537(m, g, c, 12715888)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	i = aw
	goto d
A:
	P = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = c + P
	v = r + P
	Q = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R == S {
		goto F
	}
	x = R - S
i:
	if x == 0 {
		goto c
	}
	goto B
F:
	w = 1
	T = Q - w
	if T != 0 {
		u = u + w
		v = v + w
		Q = T
		goto E
	}
	x = t
	goto i
C:
	U = 8721191
	goto D
s:
	d = f
	goto a
t:
	V = 16
	B = 0
	if A == B {
		F = B
		goto j
	}
	C = c + V
	D = z + V
	W = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if X == Y {
		goto H
	}
	F = X - Y
j:
	if F == 0 {
		goto c
	}
	goto u
H:
	E = 1
	Z = W - E
	if Z != 0 {
		C = C + E
		D = D + E
		W = Z
		goto G
	}
	F = B
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
	goto d
w:
	aa = 8721191
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&65280 == 0 {
		l = d
		goto k
	}
	if ab&255 == 10 {
		goto I
	}
	H = d
J:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
	l = H
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(af))) = aP
	goto h
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = ac + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aH == 0 {
		l = ad
		goto k
	}
	H = ad
	goto J
}
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, u, v, I, J, h, K, L, c, N int32
	var w, O, x, j, P, Q, y, R, e, n, S, T, o, U, V, W int32
	var f, X, Y, k, Z, aa, ab, ac, ad, p, z, q, ae, af, ag, ah int32
	var A, ai, aj, ak, B, al, r, am, C, an, i, ao, s, t, ap, D int32
	var aq, ar, as int32
	var at int64
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if G == 12 {
		goto h
	}
	g = l
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I == 0 {
		goto j
	}
	h = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch N - 8 {
	case 0:
		x = g
		goto d
	default:
	case 2:
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn3488(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if al == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ao != 12 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if D&65280 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
f:
	m.StepsLeft = b - 1
	Fn4646(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	g = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn3270(m, u, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		h = 12715888
		goto k
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = y
	n = y
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	m.StepsLeft = b - 1
	o = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if o == 0 {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ad != 15 {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if O != 8 {
		goto m
	}
	x = w + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	z = K & 3
	if z == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ae&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, p, q, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	n = Q
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	f = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == f {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	if ac == 0 {
		p = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 1 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, C, d, U, V, o, f, W, p, g, X, e, D, E, Y int32
	var q, Z, aa, ab, ac, ad, r, ae, s, af, F, ag, ah, ai, aj, G int32
	var ak, h, H, al, am, I, J, an, t, j, u, K, ao, L, v, N int32
	var k, l, ap, O, aq, ar, P, w, Q, x, y, R, as, at, z, au int32
	var av, aw, i, ax, ay, n, az, aA, aB, aC, aD, A, S, B, aE, aF int32
	var aG int32
	var aH int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + T
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = V + o&-4
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if U == W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	m.StepsLeft = b - 1
	z = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 1, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD != 15 {
		A = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 28
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= p {
		goto l
	}
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto m
	}
	t = h
n:
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|ao)<<2)))
	if L == -1 {
		goto e
	}
	v = L + u
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto f
	}
	k = v
	l = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ap != K) != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != aq {
		goto g
	}
	m.StepsLeft = b - 1
	ar = Fn10583(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = k
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto e
	}
	w = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto o
	}
	x = w
f:
	y = x
p:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
l:
	g = p + d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&7296 == 0 {
		goto h
	}
	if D&128 == 0 {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae == 8 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
h:
	G = o & 3
	if G == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, g, e, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
q:
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	if E == 0 {
		goto v
	}
	q = E
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == Z {
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aa&8 == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	ad = Fn4392(m, ac, q)
	a = m.M
	b = m.StepsLeft
	r = ad
i:
	if r != 0 {
		goto h
	}
	goto r
v:
	m.StepsLeft = b - 1
	Y = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	q = Y
	goto w
x:
	r = 1
	goto i
y:
	r = 0
	goto i
s:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if F&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	goto a
t:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return 0
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if al&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = am
A:
	m.StepsLeft = b - 1
	J = Fn4533(m, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto n
z:
	I = h
	goto A
e:
	y = 0
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	S = o & 3
	if S == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aE&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, A, B, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	i = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 1, f, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if c == i {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	if aC == 0 {
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ay != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if az != 1 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(i))) = aH
	m.StepsLeft = b - 1
	Fn4974(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, l, t, u, I, h, v, J, K, c, i, w, L, x int32
	var j, N, O, y, P, e, n, Q, R, o, S, T, U, f, V, W int32
	var k, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, ag, p, ah, B int32
	var ai, C, aj, ak, al, D, am, q, an, E, ao, g, ap, r, s, aq int32
	var F, ar, as, at int32
	var au int64
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 12 {
		goto i
	}
	h = l
	v = t
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	i = l0 + J
	switch v&255 - 8 {
	case 0:
		x = h
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3488(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if am == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if F&65280 == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
g:
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return at + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	v = I
	goto j
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	y = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = y
	n = y
n:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 2, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto l
	}
	x = w + 8
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	n = O
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 2, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, T, U, w, V, f, d, W, X, Y, Z, aa, n, x, ab int32
	var ac, o, p, ad, y, q, z, i, j, ae, A, af, ag, B, r, C int32
	var s, g, ah, ai, D, aj, ak, t, al, E, am, F, an, ao, ap, aq int32
	var ar, k, as, G, at, au, H, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, J, u, aG, aH, aI, e, h, aJ, aK, K, aL, L int32
	var N, aM, O, aN, P, Q, aO, aP int32
	var v, aQ, R float64
	_, _ = Y, ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn4671(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = w
	d = w
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&10 != 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if X&16 == 0 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aa
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto q
	}
	o = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if y == -1 {
		goto e
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == d {
		s = q
		goto f
	}
	i = q
	j = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != o) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn10583(m, j+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto e
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != d {
		i = r
		j = C
		goto s
	}
	s = r
f:
	g = s
t:
	if f == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if g == 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto v
	}
	k = g
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as&1 == 0 {
		goto x
	}
	c = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av - 3 {
	case 0:
		goto c
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	e = 0
b:
	h = e ^ 1
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if aJ != 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 18 {
		goto I
	}
	if h&1 != 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aM != 1 {
		P = N
		goto j
	}
	Q = N
K:
	m.StepsLeft = b - 1
	aO = Fn3293(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b
	return aO
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = U
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	n = 12716056
	goto p
n:
	m.StepsLeft = b - 1
	Y = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ac
	goto r
e:
	g = 0
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ap
	goto i
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ar
	goto w
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G == 10 {
		goto L
	}
	H = G
M:
	h = base.B2i32(1 < uint32(H&255))
	goto i
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	H = au
	goto M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aI != 0)
	goto b
c:
	e = 1
	goto b
A:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(v, v) != 0 {
		goto N
	}
	R = v
O:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
	goto G
B:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(J) {
		goto c
	}
	u = 0
	if J == u {
		e = u
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aG == 48 {
		e = u
		goto b
	}
	goto c
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e = base.B2i32(aF != 0)
	goto b
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = base.B2i32(ay != 0)
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aw + 8
	goto y
N:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	R = aQ
	goto O
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aK
j:
	m.StepsLeft = b
	return P
P:
	if h&1 == 0 {
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aN == 1 {
		Q = O
		goto K
	}
	P = O
	goto j
I:
	if K == 34 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto R
	}
	L = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = L
	m.StepsLeft = b
	return l1 + 28
R:
	L = 3
	goto S
J:
	m.StepsLeft = b
	return l1 + 56
Q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, c, z, A, B, C, D, E, l, g, n, F, o, G, p int32
	var H, I, q, h, J, K, L, d, i, N, O, P, r, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, e, ad, s, ae, t, af int32
	var u, ag, v, w, ah, ai, j, aj, x, k int32
	_, _, _, _, _ = L, R, T, X, Z
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(z)+56))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if D == 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[52])) = l0
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h&134479872 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = c
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ac == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	s = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 26 {
		goto m
	}
	v = e
	w = t
n:
	if w&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	if ai != 0 {
		goto o
	}
	k = l1 + 28
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	g = c + 48
	n = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if F == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	q = n - 1
	if q != 0 {
		g = g + 16
		n = q
		goto p
	}
	goto j
k:
	if h&134217728 != 0 {
		goto q
	}
r:
	if h&262144 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
s:
	L = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[53])) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = O
	*(*int32)(unsafe.Add(a, _consts[54])) = i
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = P - d
	if r == 16384 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(V) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == W {
		X = 12717308
		Y = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
		*(*int32)(unsafe.Add(a, _consts[58])) = d
		Z = 12717312
		aa = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, _consts[56])) = aa + 1
		goto b
	}
f:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(Q) {
		goto f
	}
	R = 12717316
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	T = 12717320
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = U + 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if af&2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = u
	w = ag
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if aj == 149 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = j
	x = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	k = x
	goto d
}
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, g, o, p, q, z, A, B, C, D, E, r, F int32
	var G, i, d, H, I, c, h, f, J, s, K, j, t, k, u, L int32
	var N, O, e, l, P, Q, R, v, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = x, O, T, V, Z, ab
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	x = Fn718(m, n, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(p) <= uint32(q) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+60))
	r = (E+(p-q)+o)<<4 + 48
	m.StepsLeft = b - 1
	F = Fn4978(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = r
	d = F
g:
	if i != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f&255 != 8 {
		j = f
		goto c
	}
	if f&6291456 != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	j = f | 2097152
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j | 17170432
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[52])) = u
	if k&393216 == t {
		goto l
	}
	if k&131072 != 0 {
		goto m
	}
	if k&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = l0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b
	return ae + 28 | 1
a:
	m.StepsLeft = b
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	A = Fn4978(m, (z+o)<<4+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+60))
	i = D<<4 + 48
	d = A
	goto g
h:
	base.MemoryCopy(m, d, l0, i)
	goto i
j:
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	if J == 1720 {
		j = f
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[53])) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return N + 28 | 1
m:
	m.StepsLeft = b
	return 1
n:
	O = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[53])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[55])) = Q
	*(*int32)(unsafe.Add(a, _consts[54])) = l
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = R - e
	if v == 16384 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[57]))
	if v == Y {
		Z = 12717308
		aa = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
		*(*int32)(unsafe.Add(a, _consts[58])) = e
		ab = 12717312
		ac = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, _consts[56])) = ac + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(S) {
		goto d
	}
	T = 12717316
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	V = 12717320
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = W + 1
	goto b
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, c, ae, i, z, n, d, af, ag, A, ah, B, C, ai, o int32
	var D, p, j, q, r, k, E, s, F, G, aj, t, f, H, ak, al int32
	var I, am, an, J, K, L, ao, N, ap, O, P, u, Q, R, S, T int32
	var U, V, g, v, l, w, x, W, X, aq, y, h, Y, ar, as, Z int32
	var at, au, aa, ab, av, ac int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(c) < uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + av
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(ac))) = 10397548
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	z = e - c
	if uint32(z) <= uint32(e) {
		goto d
	}
	n = 0
e:
	m.StepsLeft = b - 1
	d = Fn4508(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	m.StepsLeft = b - 1
	Fn4514(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4
	C = l0 + c<<(uint(B)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = ai + o<<(uint(B)%32)
	if uint32(e) <= uint32(i) {
		goto f
	}
	if uint32(c) < uint32(i) {
		goto g
	}
	p = c
h:
	j = 0
	q = p - c
	r = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + D
	if q != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+60))
	N = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)+44))
	O = c - i
	if uint32(O) <= uint32(c) {
		goto k
	}
	P = 0
l:
	u = l0 + ao<<(uint(N)%32) + ap<<(uint(N)%32) + P<<4 + 48
	Q = p
	R = r
	S = k
m:
	T = 0
	U = e - Q
	if uint32(U) <= uint32(e) {
		goto n
	}
	V = T
o:
	g = T
	v = V
	l = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	goto c
d:
	n = z
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	u = C + 48
	Q = c
	R = o
	S = D
	goto m
g:
	p = i
	goto h
j:
	E = j + C
	s = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if s == 0 {
		goto r
	}
	F = E + 48
	if s&255 == 10 {
		goto s
	}
	t = s
	f = F
t:
	if t&65280 != 0 {
		goto u
	}
	I = t
v:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	*(*int32)(unsafe.Add(a, uint32(k+4))) = am
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	K = 1
	j = j + 16
	q = q - K
	r = r + K
	goto i
r:
	J = 1
	goto w
s:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	t = aj
	f = G + 8
	goto t
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = al
	goto v
k:
	P = O
	goto l
n:
	V = U
	goto o
q:
	w = g + S
	x = *(*int32)(unsafe.Add(a, uint32(u+g+8)))
	if x == 0 {
		goto x
	}
	W = u + g
	if x&255 == 10 {
		goto y
	}
	y = x
	h = W
z:
	if y&65280 != 0 {
		goto A
	}
	Z = y
B:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	*(*int32)(unsafe.Add(a, uint32(w+4))) = at
	aa = Z
C:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aa
	ab = 1
	g = g + 16
	v = v - ab
	l = l + ab
	goto p
x:
	aa = 1
	goto C
y:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	y = aq
	h = X + 8
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = as
	goto B
}
func Fn4218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, r, e, g, i, D, E, j, s, F, G, c, f, h, k, H int32
	var I, l, t, J, K, d, L, N, O, n, P, u, Q, v, R, S int32
	var T, U, o, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var p, ag, y, ah, z, ai, aj, ak, al, am, an, q, ao, A, ap, B int32
	var aq, ar, as, at, au int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto i
	}
	if g != 8 {
		goto j
	}
	j = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3722(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 12715888
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 != 0 {
		goto l
	}
	if h != 8 {
		goto m
	}
	l = l0 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3722(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 12715888
c:
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	if L != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 != 0 {
		goto p
	}
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if am&6 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ao == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if as == 1 {
		goto r
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return au + 28
i:
	if g == 2 {
		goto s
	}
	i = l0 + e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 10 {
		c = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	c = E + 8
	goto b
s:
	c = l0 + e
	goto b
j:
	if g != 1 {
		c = 0
		goto b
	}
	c = e
	goto b
k:
	if s != 10 {
		c = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F + 8
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if h == 2 {
		goto t
	}
	k = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 10 {
		d = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I + 8
	goto c
t:
	d = l0 + f
	goto c
m:
	if h != 1 {
		d = 0
		goto c
	}
	d = f
	goto c
n:
	if t != 10 {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	d = J + 8
	goto c
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N&6 == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if P == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, n, D, d, p, E, h, F, G, H, I, J, o, q, r int32
	var K, s, t, i, j, L, N, c, e, O, u, P, v, Q, R, S int32
	var T, U, k, w, V, x, W, X, Y, Z, l, y, aa, z, A, ab int32
	var B, f, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al int64
	_, _ = R, W
	C = m.G0
	g = C - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto f
	}
	d = g
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if p&65280 != 0 {
		goto h
	}
i:
	h = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if F&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4721(m, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if I != 5 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 4 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto b
	}
	if o&1 != 0 {
		goto l
	}
	s = l0 + 24
	t = l0 + 28
m:
	i = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if L&32 != 0 {
		i = i + 4
		goto n
	}
	N = m.G0
	c = N - 48
	m.G0 = c
	al = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	m.StepsLeft = b - 1
	e = Fn4765(m, c+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	v = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if Q&1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn4767(m, u, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	Fn4472(m, 8536701, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = -2147483648
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		f = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = l
		goto c
	}
	if y&128 != 0 {
		B = l
		goto e
	}
	A = l
p:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = A
c:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	d = l1
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4719(m, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	ae = Fn3272(m, l0, h, int32(uint32(ad)>>31))
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto q
	}
	if d != g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
l:
	q = o & -2
	r = q + 8
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	s = r
	t = r + K<<2
	goto m
e:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	f = B
	goto c
o:
	m.StepsLeft = b - 1
	R = Fn4767(m, u, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	Fn4472(m, 8536541, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		f = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = k
		goto c
	}
	if w&128 == 0 {
		A = k
		goto p
	}
	B = k
	goto e
q:
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
}
func Fn4456(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, P, c, h, i, x, d, y, Q, R, n, z, A, B, e, S int32
	var f, T, U, C, V, W, X, Y, Z, aa, ab, ac, ad, o, D, E int32
	var F, p, q, r, ae, af, j, s, ag, ah, ai, aj, G, ak, al, am int32
	var an, t, H, I, J, k, g, ao, ap, aq, ar, as, at, K, L, u int32
	var N, v, O, au, w, av, aw, ax int32
	var ay int64
	_, _, _ = Q, ac, ai
	l = 0
	P = m.G0
	c = P - 544
	m.G0 = c
	h = l
	i = l
	x = -1
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch x - 1 {
	case 0:
		J = h
		k = i
		g = d
		goto b
	case 1:
		F = h
		p = i
		q = d
		goto c
	case 2:
		B = h
		e = i
		goto d
	default:
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = y
	Q = 12716144
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	n = c + 368
	*(*int32)(unsafe.Add(a, _consts[65])) = n
	z = c + 12
	A = 0
	if 0|base.B2i32(z == A) == A {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 544
	m.StepsLeft = b
	return
a:
	at = int32(m.ExcTag)
	ay = int64(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	m.StepsLeft = b
	return
b:
	if J == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[65])) = g
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	m.StepsLeft = b - 1
	Fn4567(m, 12716304)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[66]))
	if aq != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	m.StepsLeft = b - 1
	Fn4929(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
c:
	if F == 0 {
		goto o
	}
p:
	t = c + 16
	*(*int32)(unsafe.Add(a, _consts[65])) = t
	H = c + 12
	I = 0
	if 0|base.B2i32(H == I) == I {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if B == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[65])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	m.StepsLeft = b - 1
	Fn3185(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 12716144
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	o = c + 192
	*(*int32)(unsafe.Add(a, _consts[65])) = o
	D = c + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = y
	e = R
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(S)
	f = *(*int32)(unsafe.Add(a, _consts[68]))
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn419(m, 12622576)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn419(m, 12622612)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn533(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn532(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(aa)
	goto s
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto w
x:
	F = 0
	p = e
	q = ad
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = q
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	if r != 0 {
		goto y
	}
z:
	goto p
y:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+20))
	af = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = af
	s = ae * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn4563(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn4975(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto z
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ag != 0 {
		goto C
	}
D:
	G = 24
	j = j + G
	s = s - G
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ai = Fn312(m, ah, 8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
E:
	J = 0
	k = p
	g = q
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	m.StepsLeft = b - 1
	Fn4748(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ar
	goto n
i:
	K = int32(ay)
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	N = c + 12
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(O == v)|base.B2i32(N == v) == v {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if w != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn10404(m, u, L)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au == N {
		goto I
	}
	w = 0
J:
	goto G
I:
	w = O
	goto J
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+540))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+536))
	h = L
	i = av
	x = w
	d = aw
	goto f
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, E, F, G, H, c, I, J, K, L, N, e, O, P, Q int32
	var R, S, T, U, g, V, W, n, X, Y, o, Z, p, q, h, aa int32
	var ab, ac, ad, ae, af, r, s, t, f, ag, u, ah, ai, aj, v, w int32
	var ak, x, y, z, A, i, j, B, C, D, al, d, am, an, ao int32
	_, _, _, _, _ = G, J, L, X, ae
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto h
	}
	if k&8 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + (Z|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != -1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac) < uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = r * 24
	f = s + t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = (ag | l1) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ai+u))) = t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj <= l1 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
n:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l1 << 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(z) {
		goto e
	}
	A = z << 4
	i = y - A
	j = x + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	B = 16
	i = i - B
	j = j + B
	goto o
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	J = Fn4511(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1<<4)+8)))
	if F != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) <= uint32(l) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	L = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto r
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 != 0 {
		goto t
	}
	if e == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	T = Fn4978(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
g:
	V = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - W<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
t:
	m.StepsLeft = b - 1
	P = Fn4928(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto g
u:
	m.StepsLeft = b - 1
	R = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
k:
	h = q + o
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == aa {
		goto v
	}
w:
	p = h + 12
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		goto d
	}
	goto w
l:
	v = l1 + 1
	if v < l1 {
		goto x
	}
	w = v
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	goto m
x:
	w = 2147483647
	goto y
e:
	C = 1
	D = l1 + C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al + C
	d = x + y
	goto n
}
func Fn4560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, d, v, R, w, i, x, S, j, y, k, c, e, T, l int32
	var U, n, o, p, z, A, B, q, C, r, V, g, W, X, Y, Z int32
	var aa, ab, ac, ad, D, ae, E, af, F, ag, ah, ai, aj, G, H, I int32
	var ak, f, s, al, am, J, K, an, ao, ap, t, h, aq, L, N, O int32
	var P, ar, as, at, au int32
	var av int64
	u = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	i = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = u
	y = x + (S|i)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == -1 {
		goto a
	}
	c = x + k
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != e {
		goto j
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V == 12 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+(ah|ai)<<2))) = F
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H - G
	ak = base.I32_div_u_s(k, int32(24))
	if I != ak {
		goto d
	}
	f = I
	s = H*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		f = f - 1
		s = s - 24
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(f) {
		goto r
	}
	K = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	t = ao * 12
	h = ap
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aq {
		goto u
	}
v:
	P = 12
	t = t - P
	h = h + P
	goto t
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4486(m, l1+16, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	i = w
	goto h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
b:
	j = c
	y = c + 12
	goto i
j:
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != U {
		goto b
	}
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = e + 16
	p = l1 + 16
	z = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == B {
		goto y
	}
	r = A - B
f:
	if r != 0 {
		goto b
	}
	goto k
y:
	q = 1
	C = z - q
	if C != 0 {
		o = o + q
		p = p + q
		z = C
		goto x
	}
	r = n
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad | 32
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto A
	}
e:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	goto o
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar == 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	goto a
r:
	K = J
	goto s
u:
	L = h + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(f) {
		goto B
	}
	O = f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto v
B:
	O = N
	goto C
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, t, P, aB, Q, R, e, g, aC, S, aD, u, aE, aF, h, c int32
	var f, v, T, aG, w, U, V, aH, W, X, Y, i, Z, aa, ab, aI int32
	var aJ, aK, ac, j, ad, x, ae, y, l, af, ag, ah, ai, z, A, B int32
	var aj, ak, al, C, am, n, aL, aM, aN, an, aO, ao, aP, ap, aq, o int32
	var aQ, aR, p, ar, aS, aT, D, E, aU, as, F, at, q, r, aV, au int32
	var aW, aX, av, G, aw, H, I, aY, k, s, J, aZ, K, a0, a1, L int32
	var ax, a2, ay, a3, N, az, d, aA int32
	_ = aS
	O = 0
	if l0 == l1 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&32 != 0 {
		goto m
	}
	if t&64 == 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Q == R {
		goto p
	}
	if uint32(R) < uint32(Q) {
		goto q
	}
	az = -1
r:
	d = az
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&64 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b
	return 0
m:
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8648270, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.StepsLeft = b
		return 1
	}
u:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t | 32
	goto o
b:
	d = 1
	goto a
p:
	e = O
	g = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aC) <= uint32(g) {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto x
	}
	u = S + g*24
	aE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	h = u
	c = aE
	f = aF
y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 0 {
		N = e
		goto e
	}
	if l3 != 0 {
		goto z
	}
	if c == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto B
	}
	D = ar
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(E+(aU|D)<<2)))
	if as == -1 {
		goto f
	}
	F = as + E
	at = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if at == c {
		H = F
		goto g
	}
	q = F
	r = at
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aV != D) != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != aW {
		goto h
	}
	m.StepsLeft = b - 1
	aX = Fn10583(m, r+16, c+16, au)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		H = q
		goto g
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == -1 {
		goto f
	}
	G = av + E
	aw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aw != c {
		q = G
		r = aw
		goto D
	}
	H = G
g:
	I = H
E:
	if I == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = I
	s = e
	J = aY
i:
	if J == 12 {
		goto F
	}
	K = h
G:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 12 {
		goto H
	}
	L = k
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if a2 == 0 {
		goto J
	}
	if ax == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ay = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto u
	}
	if ay != 0 {
		d = ay
		goto a
	}
	N = s
e:
	e = N
	g = g + 1
	goto v
w:
	d = 0
	goto a
x:
	h = S + g<<4
	c = 0
	f = g
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG&4 != 0 {
		goto K
	}
	Y = 24
	i = T + e*Y - Y
	Z = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = i + 24
	ab = Z + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	if aI == 0 {
		i = aa
		Z = ab
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+44)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+40)))
	ac = aa
	j = aJ
	ad = ab - 1
	x = aK
M:
	if j|c == 0 {
		goto N
	}
	y = 0
	if base.B2i32(c == y)|base.B2i32(j == y) == y {
		goto O
	}
	if c != 0 {
		goto P
	}
	ah = -1
Q:
	d = ah
	goto a
K:
	w = T + e<<4 + 8
	U = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = w + 16
	if aH == 0 {
		w = W
		U = V
		goto R
	}
	X = V - 1
	ac = W - 24
	j = 0
	ad = X
	x = X
	goto M
j:
	k = ac
	s = ad + 1
	J = v
	goto i
N:
	if x == f {
		goto j
	}
	if uint32(x) < uint32(f) {
		goto S
	}
	ae = -1
T:
	d = ae
	goto a
S:
	ae = 1
	goto T
U:
	ai = 16
	z = 0
	if l == z {
		n = z
		goto k
	}
	A = c + ai
	B = j + ai
	aj = l
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak == al {
		goto W
	}
	n = ak - al
k:
	if n != 0 {
		d = n
		goto a
	}
	goto j
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l == af {
		goto U
	}
	if uint32(af) < uint32(l) {
		goto X
	}
	ag = -1
Y:
	d = ag
	goto a
X:
	ag = 1
	goto Y
P:
	ah = 1
	goto Q
W:
	C = 1
	am = aj - C
	if am != 0 {
		A = A + C
		B = B + C
		aj = am
		goto V
	}
	n = z
	goto k
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aL&4 != 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = ao + (aP|f)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto c
	}
	o = aq + ao
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == aQ {
		goto ab
	}
ac:
	ap = o + 12
	goto aa
ad:
	if p != 0 {
		k = p
		s = e
		J = v
		goto i
	}
	goto b
d:
	goto ad
c:
	p = 0
	goto d
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = aN + f<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aO != 0 {
		p = an
		goto d
	}
	goto c
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aR == 0 {
		p = o
		goto d
	}
	goto ac
B:
	m.StepsLeft = b - 1
	aS = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aT
	goto C
f:
	I = 0
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aZ
	goto G
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	L = a1
	goto I
J:
	if ax == 0 {
		N = s
		goto e
	}
	d = -1
	goto a
q:
	az = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA & -97
	goto t
}
func Fn4630(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, o, p, D, i, E, F, d, q, G, r, s, H, I, J int32
	var K, L, N, O, P, e, Q, t, u, v, R, f, w, x, g, S int32
	var T, U, j, V, y, W, X, k, Y, z, Z, l, aa, ab, n, ac int32
	var c, ad, ae, A, B, af, ag int32
	_, _ = H, af
	C = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if J != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if K&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 100 <= O {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[79]))
	f = R
k:
	if 999999999 < uint32(f) {
		goto b
	}
	w = 999990000
	if uint32(w) <= uint32(f) {
		goto l
	}
	x = f
m:
	g = x + 10000
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(g) <= uint32(S) {
		j = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn4631(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(U) < uint32(g) {
		goto b
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, _consts[79])) = j
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(X) {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
	if l != aa {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4631(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	if n == ac {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = n + 1
	c = n
f:
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 524288
	if uint32(A) <= uint32(c) {
		goto q
	}
	B = c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae&1023 | B<<10 - 1073741824
	af = 12715376
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ag + 1
c:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	if h != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	E = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(E) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = i + 1
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	d = i
	q = F
t:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 524288
	if uint32(r) <= uint32(d) {
		goto u
	}
	s = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G&1023 | s<<10 - 1073741824
	H = 12715376
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = I + 1
	goto h
s:
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	p = 2
	D = *(*int32)(unsafe.Add(a, uint32(o+h<<(uint(p)%32))))
	*(*int32)(unsafe.Add(a, _consts[75])) = int32(uint32(D) >> (uint(p) % 32))
	d = h
	q = o
	goto t
u:
	s = d&524287 | r
	goto v
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(e) <= uint32(Q) {
		f = e
		goto k
	}
	if uint32(e) < 10002 {
		goto b
	}
	t = 10001
	u = e - 10000
	if uint32(u) <= uint32(t) {
		goto w
	}
	v = u
x:
	j = v
	goto e
w:
	v = t
	goto x
l:
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4646(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	z = 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[75])) = int32(uint32(Z) >> (uint(z) % 32))
	c = k
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[78])) = l + 1
	c = l
	goto f
q:
	B = c&524287 | A
	goto r
}
func Fn4659(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, g, A, f, B, C, D, E, k int32
	var F, G, H, I, l, J, K, L, N, O, P, Q, R, S, T, n int32
	var U, V, o, e, p, W, X, h, i, Y, q, Z int32
	var d, r, j, s float64
	var aa int64
	t = m.G0
	c = t - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch u - 3 {
	case 0:
		goto e
	case 1:
		goto b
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if q&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l, c+16, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if V != n {
		goto o
	}
	o = U
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(H != 0)
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn4660(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto q
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(d)
d:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto d
r:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	s = j
t:
	g = base.I32_trunc_sat_f64_u(s)
	goto d
s:
	s = base.F64_add(base.F64_ceil(j), r)
	goto t
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456687, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	o = 1
	goto p
l:
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5007(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, L, b, l, t, u, e, v, N, d, O, w, x, y, f, g int32
	var P, z, Q, h, A, R, B, S, C, T, U, V, n, D, E, o int32
	var i, j, F, G, W, X, Y, Z, aa, ab, p, ac, ad, ae, H, I int32
	var q, J, r, K, af, s, ag, ah, ai, aj int32
	var ak int64
	_ = U
	k = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	l = k
	t = k
	u = -1
	e = k
	v = k
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u != 1 {
		goto e
	}
	o = l
	i = t
	j = e
	F = v
f:
	if F == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[65])) = j
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	p = o & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4929(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 3
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4455(m)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 192
	m.StepsLeft = c
	return
a:
	ae = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	m.StepsLeft = c
	return
c:
	goto i
e:
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	if N != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[24])) = 2
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	x = l & w
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = c - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = g + 16
	if f != 0 {
		goto l
	}
m:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Q)
	h = *(*int32)(unsafe.Add(a, _consts[86]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	B = R - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4930(m, h)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[86])) = g
	C = base.B2i32(d == 0)
	if d != 0 {
		goto o
	}
p:
	U = 12716144
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	n = b + 16
	*(*int32)(unsafe.Add(a, _consts[65])) = n
	D = b + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.MemoryCopy(m, z, y+16, f)
	goto m
n:
	m.StepsLeft = c - 1
	Fn10608(m, h)
	a = m.M
	c = m.StepsLeft
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	m.StepsLeft = c - 1
	Fn530(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
r:
	o = C
	i = d
	j = V
	F = 0
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	G = 1
	W = o & G
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	Y = *(*int32)(unsafe.Add(a, _consts[88]))
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = c - 1
	Fn4459(m, G, X, Y, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
j:
	H = int32(ak)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 12
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(K == r)|base.B2i32(J == r) == r {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if s != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn10404(m, q, I)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == J {
		goto v
	}
	s = 0
w:
	goto t
v:
	s = K
	goto w
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l = ah
	t = ag
	u = s
	e = ai
	v = I
	goto d
}
func Fn5045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if base.B2i32(k == E) == 0 {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn10623(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn5148(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, aH, j, aI, aJ, O, P, aK, aL, aM, aN, aO, aP, aQ, aR, c int32
	var g, aS, Q, aT, aU, R, aV, aW, n, aX, t, d, e, aY, h, aZ int32
	var a0, a1, S, a2, u, v, T, w, x, a3, a4, U, a5, V, W, X int32
	var Y, y, Z, z, A, a6, a7, aa, a8, ab, ac, ad, ae, B, af, C int32
	var D, a9, ba, ag, bb, ah, ai, aj, ak, E, al, F, G, bc, bd, am int32
	var be, an, ao, ap, aq, bf, H, ar, I, J, bg, bh, as, bi, at, au int32
	var av, aw, i, ax, l, bj, k, o, p, K, bk, bl, ay, L, q, N int32
	var az, aA, aB, r, f, bm, bn, bo, bp, bq, br, aC, aD, aE, aF, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aG, bC, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aM, aP, aZ, bk, bm, br, bs, bv, by, bA, bC
	s = 0
	aH = m.G0
	j = aH - 16
	m.G0 = j
	m.StepsLeft = a - 1
	aI = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(O)+12))
	if P == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	aK = Fn5291(m, l0, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	aO = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	aP = Fn5291(m, l0, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aR == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = 0
	if c == g {
		h = g
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch aS | 32 - 99 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		h = g
	case 6:
		d = 8480431
		e = c
		goto b
	case 10:
		goto k
	case 11:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	}
c:
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aZ = Fn5260(m, l0, 2, 8716243)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if a1 != 0 {
		i = s
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if S == 0 {
		i = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(S)+36))
	if a2 != 0 {
		i = s
		goto d
	}
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	T = 8531906
	if v != T {
		goto o
	}
p:
	X = 0
q:
	Y = X
r:
	if Y == 0 {
		i = u
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	Z = 8489603
	if y != Z {
		goto s
	}
t:
	ad = 0
u:
	ae = ad
v:
	if ae == 0 {
		i = u
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	af = 8604766
	if B != af {
		goto w
	}
x:
	aj = 0
y:
	ak = aj
z:
	if ak == 0 {
		i = u
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	al = 8553823
	if E != al {
		goto A
	}
B:
	ap = 0
C:
	aq = ap
D:
	if aq != 0 {
		i = 0
		goto d
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(b, uint32(bf)+8))
	ar = 8613439
	if H != ar {
		goto E
	}
F:
	av = 0
G:
	aw = av
H:
	i = base.B2i32(aw == 0)
d:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ax != 0 {
		goto I
	}
J:
	m.StepsLeft = a - 1
	bC = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	m.G0 = j + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	aY = Fn5028(m, e+1, d)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(aY == 0)
	goto c
f:
	d = t
	e = c
	goto b
n:
	t = 8582657
	goto f
m:
	t = 8394720
	goto f
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aW&223 != 79 {
		h = g
		goto c
	}
	n = c + 2
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aX | 32 - 104 {
	case 0:
		d = 8531931
		e = n
		goto b
	default:
		h = g
		goto c
	case 10:
		goto K
	case 11:
		goto L
	case 15:
		goto M
	}
k:
	t = 8554601
	goto f
j:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aU | 32 - 101 {
	case 0:
		goto N
	default:
		h = g
		goto c
	case 4:
		d = 8593923
		e = c + 1
		goto b
	}
i:
	Q = c + 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch aT | 32 - 104 {
	case 0:
		d = 8594350
		e = Q
		goto b
	default:
		h = g
		goto c
	case 7:
	}
	d = 8427026
	e = Q
	goto b
N:
	R = c + 2
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch aV | 32 - 99 {
	case 0:
		d = 8544821
		e = R
		goto b
	default:
		h = g
		goto c
	case 3:
	}
	d = 8475321
	e = R
	goto b
M:
	d = 8480376
	e = n
	goto b
L:
	d = 8565335
	e = n
	goto b
K:
	d = 8532243
	e = n
	goto b
o:
	if v == 0 {
		goto O
	}
	w = v
	x = T
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3)+uint32(_consts[89]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[89]))))
	V = a4 - a5
	if V != 0 {
		X = V
		goto q
	}
	W = 1
	if U != 0 {
		w = w + W
		x = x + W
		goto P
	}
	goto p
O:
	Y = -1
	goto r
s:
	if y == 0 {
		goto Q
	}
	z = y
	A = Z
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[89]))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[89]))))
	ab = a7 - a8
	if ab != 0 {
		ad = ab
		goto u
	}
	ac = 1
	if aa != 0 {
		z = z + ac
		A = A + ac
		goto R
	}
	goto t
Q:
	ae = -1
	goto v
w:
	if B == 0 {
		goto S
	}
	C = B
	D = af
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[89]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+uint32(_consts[89]))))
	ah = ba - bb
	if ah != 0 {
		aj = ah
		goto y
	}
	ai = 1
	if ag != 0 {
		C = C + ai
		D = D + ai
		goto T
	}
	goto x
S:
	ak = -1
	goto z
A:
	if E == 0 {
		goto U
	}
	F = E
	G = al
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[89]))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(am)+uint32(_consts[89]))))
	an = bd - be
	if an != 0 {
		ap = an
		goto C
	}
	ao = 1
	if am != 0 {
		F = F + ao
		G = G + ao
		goto V
	}
	goto B
U:
	aq = -1
	goto D
E:
	if H == 0 {
		goto W
	}
	I = H
	J = ar
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+uint32(_consts[89]))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(as)+uint32(_consts[89]))))
	at = bh - bi
	if at != 0 {
		av = at
		goto G
	}
	au = 1
	if as != 0 {
		I = I + au
		J = J + au
		goto X
	}
	goto F
W:
	aw = -1
	goto H
I:
	l = ax
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l)+4))
	switch bj - 3 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
e:
	aG = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if aG != 0 {
		l = aG
		goto Y
	}
	goto J
aa:
	m.StepsLeft = a - 1
	bv = Fn5260(m, l0, 1, 8707933)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	by = Fn5291(m, l0, bx)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn5260(m, l0, 1, 8664704)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
Z:
	k = *(*int32)(unsafe.Add(b, uint32(l)+40))
	if k == 0 {
		goto e
	}
	if i != 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, k, -1, 5)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
ab:
	o = 0
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = k + o
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(K != 32)&(base.B2i32(K == 11)|base.B2i32(uint32((K-14)&255) < 251)) == 0 {
		goto ad
	}
	if uint32(k) < uint32(p) {
		goto ae
	}
	ay = k
af:
	L = p
	q = ay
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L
	az = q ^ -1 + L
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 1
	aB = az + aA
	r = N + aA
	f = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if 93 < uint32((f-33)&255) {
		goto ai
	}
	if f&251 != 34 {
		N = r
		az = aB
		goto ah
	}
ai:
	if uint32(q) < uint32(r-1) {
		goto aj
	}
ak:
	if uint32((f-127)&255) <= 161 {
		goto al
	}
	br = base.B2i32(f == 34)
	if f == 34 {
		goto am
	}
	aC = 5
an:
	if f == 34 {
		goto ao
	}
	aD = 8664658
ap:
	aE = aC
	aF = aD
aq:
	m.StepsLeft = a - 1
	bs = Fn5260(m, l0, aE, aF)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = r
	q = r
	goto ag
ad:
	o = o + 1
	goto ac
ae:
	m.StepsLeft = a - 1
	bk = Fn5260(m, l0, o, k)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = p
	goto af
aj:
	m.StepsLeft = a - 1
	bm = Fn5260(m, l0, aB, q)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ak
al:
	if f == 0 {
		goto e
	}
	bo = 37
	*(*uint8)(unsafe.Add(b, uint32(j)+13)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(f&15)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+15)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(f)>>4))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(b, uint32(j)+14)) = uint8(bq)
	aE = 3
	aF = j + 13
	goto aq
am:
	aC = 6
	goto an
ao:
	aD = 8664610
	goto ap
}
func Fn5333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, J, f, K, c, L, j, N, O, P, Q, k, l, R, S, T int32
	var U, n, z, o, V, A, p, g, W, d, X, q, Y, Z, aa, ab int32
	var r, s, ac, ad, ae, af, t, B, u, ag, C, e, i, D, E, F int32
	var G, ah, ai, H, aj, ak, h, al, am, an, v, I, ao, ap int32
	var w, aq, x, ar int64
	y = 0
	if l1 == y {
		goto c
	}
	if l0 != 0 {
		goto f
	}
	f = y
g:
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	c = m.T0[K].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == 0 {
		goto n
	}
	p = c
	g = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	d = m.T0[W].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if s != 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 0 {
		p = d
		g = C
		goto o
	}
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = J
	goto g
a:
	m.StepsLeft = b
	return 0
b:
	e = c
	i = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto v
	}
	F = D
w:
	e = F
	i = i + 1
	goto d
h:
	if f != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	P = Fn5022(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k == 0 {
		goto b
	}
	goto i
x:
	m.StepsLeft = b - 1
	N = Fn5506(m, f, j, -1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto y
j:
	if f != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	T = Fn5022(m, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = T
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	if n == 0 {
		goto b
	}
	goto k
z:
	m.StepsLeft = b - 1
	R = Fn5506(m, f, l, -1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = R
	goto A
l:
	m.StepsLeft = b - 1
	o = Fn5333(m, l0, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	goto m
n:
	m.StepsLeft = b
	return c
p:
	if f != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aa = Fn5022(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = aa
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if r == 0 {
		goto b
	}
	goto q
B:
	m.StepsLeft = b - 1
	Y = Fn5506(m, f, q, -1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto C
r:
	if f != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ae = Fn5022(m, s)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = ae
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	if t == 0 {
		goto b
	}
	goto s
D:
	m.StepsLeft = b - 1
	ac = Fn5506(m, f, s, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
	goto E
t:
	m.StepsLeft = b - 1
	u = Fn5333(m, l0, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	goto u
F:
	ao = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
G:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		goto H
	}
I:
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if H != 0 {
		goto J
	}
K:
	if i == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if al == e {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
M:
	am = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v != 0 {
		goto N
	}
	I = h
O:
	e = I
	i = i - base.B2i32(v == 0)
	goto d
v:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E == 0 {
		goto G
	}
	F = E
	goto w
H:
	ah = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto I
J:
	aj = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto K
e:
	goto F
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto M
N:
	I = v
	goto O
}
func Fn5364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, as, c, d, at, T, U, au, h, av, V, u, W, j, aw, v int32
	var ax, ay, X, az, aA, aB, aC, k, Y, w, Z, l, aD, x, aE, aF int32
	var aa, aG, aH, aI, aJ, n, y, z, aK, aL, aM, I, ab, A, ac, ad int32
	var o, aN, B, aO, aP, ae, aQ, aR, aS, aT, p, J, af, C, ag, ah int32
	var q, aU, D, aV, aW, ai, aX, aY, aZ, a0, r, K, L, a1, f, a2 int32
	var aj, N, ak, E, F, i, G, H, al, a3, O, am, a4, an, a5, P int32
	var Q, ao, a6, ap, s, aq, R, a7, a8, a9, ba, bb, S, bc, bd, be int32
	var t, bf, g, bg, bh, bi, ar int32
	_ = a7
	e = 0
	as = m.G0
	c = as - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	if base.B2i32(l1 == e)|base.B2i32(l2 == e)|(base.B2i32(l3 == e)|base.B2i32(l4 == e)) == e {
		goto n
	}
	ar = e
o:
	m.G0 = c + 80
	m.StepsLeft = b
	return ar
n:
	m.StepsLeft = b - 1
	d = Fn5385(m, l3, c+76)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if d == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if T == 0 {
		I = e
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if U == 0 {
		I = e
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	h = Fn5382(m, au, U, c+16, 50)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if h == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if V != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if Y == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	l = 0
	aD = m.G0
	x = aD - 16
	m.G0 = x
	if base.B2i32(w == l)|base.B2i32(d == l) != 0 {
		n = l
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aE == 0 {
		n = l
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aa = 0
	m.StepsLeft = b - 1
	aG = Fn5106(m, aF, d, Z, h, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn5107(m, w, d, Z, h, aG, x+12)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aI == aa {
		n = l
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	n = aJ
e:
	m.G0 = x + 16
	y = n
	z = base.B2i32(n != 0)
j:
	if h == c+16 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == aK {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
k:
	if y != 0 {
		K = y
		L = z
		goto l
	}
	I = z
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ab != 0 {
		goto s
	}
t:
	J = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == J {
		g = J
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(af)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 0
	aU = m.G0
	D = aU - 16
	m.G0 = D
	if base.B2i32(C == q)|base.B2i32(d == q) != 0 {
		r = q
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aV == 0 {
		r = q
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ai = 0
	m.StepsLeft = b - 1
	aX = Fn5106(m, aW, d, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn5107(m, C, d, ag, ah, aX, D+12)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aZ == ai {
		r = q
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	r = a0
f:
	m.G0 = D + 16
	if r == 0 {
		g = J
		goto a
	}
	K = r
	L = 1
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if a1 == 1 {
		g = 0
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5022(m, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	aj = f - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aj + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ak == 32 {
		aj = N
		goto u
	}
	E = N
	F = f
	i = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 32 {
		goto v
	}
	G = E
	H = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 32 {
		goto x
	}
	if H == 0 {
		E = G
		i = H
		goto m
	}
	O = G
	am = 32
y:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(am)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	E = O
	F = F + 1
	i = a4
	goto m
a:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bh = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	ar = g
	goto o
d:
	if l0 != 0 {
		goto z
	}
	t = 0
	m.StepsLeft = b - 1
	Fn5484(m, t, t, t, 23, t)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		g = t
		goto a
	}
b:
	m.StepsLeft = b
	return 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(V)+44))
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	j = 0
	aw = m.G0
	v = aw - 16
	m.G0 = v
	if base.B2i32(u == j)|base.B2i32(d == j) != 0 {
		k = j
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ax == 0 {
		k = j
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	X = 0
	m.StepsLeft = b - 1
	az = Fn5106(m, ay, d, W, h, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aA = Fn5107(m, u, d, W, h, az, v+12)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aB == X {
		k = j
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	k = aC
g:
	m.G0 = v + 16
	if k != 0 {
		y = k
		z = e
		goto j
	}
	goto q
r:
	y = 0
	z = e
	goto j
s:
	A = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	aN = m.G0
	B = aN - 16
	m.G0 = B
	if base.B2i32(A == o)|base.B2i32(d == o) != 0 {
		p = o
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aO == 0 {
		p = o
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ae = 0
	m.StepsLeft = b - 1
	aQ = Fn5106(m, aP, d, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aR = Fn5107(m, A, d, ac, ad, aQ, B+12)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aS == ae {
		p = o
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	p = aT
h:
	m.G0 = B + 16
	if p != 0 {
		K = p
		L = I
		goto l
	}
	goto t
A:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(an)
	if L == an {
		g = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a5 == 0 {
		g = f
		goto a
	}
	if l4 == f {
		goto B
	}
	if l4 == 0 {
		goto C
	}
	if f == 0 {
		goto D
	}
	P = l4
	Q = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ao != a6 {
		goto F
	}
	ap = 1
	if ao != 0 {
		P = P + ap
		Q = Q + ap
		goto E
	}
	s = 1
c:
	if s != 0 {
		g = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	a7 = Fn5330(m, l0, l2, 530, 2, l3, aq, R, R, 8737834, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	g = f
	goto a
v:
	if i == 0 {
		goto A
	}
	O = E + 1
	am = i
	goto y
x:
	al = G + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	G = al
	H = a3
	goto w
B:
	s = 1
	goto c
C:
	s = 0
	goto c
D:
	s = 0
	goto c
F:
	s = 0
	goto c
z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if a9&2 != 0 {
		goto G
	}
	S = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, S, bc, bd, 23, S)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	g = S
	goto a
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	g = 0
	goto a
}
func Fn5516(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, ax, c, L, N, l, s, t, g, O, P, h, Q, R, S, ay int32
	var T, U, V, u, d, v, az, W, X, Y, Z, aa, w, ab, n, i int32
	var o, p, aA, x, ac, ad, y, q, z, A, B, aB, aC, aD, aE, aF int32
	var aG, C, e, ae, D, af, ag, aH, aI, aJ, r, E, f, ah, F, ai int32
	var j, aj, ak, G, H, aK, al, am, an, aL, aM, ao, ap, aq, ar, as int32
	var aN, I, at, k, aO, aP int32
	var au, av, J, aw, aQ int64
	K = 0
	ax = m.G0
	c = ax - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = K
	if uint32(l1) < 2 {
		goto b
	}
	if uint32(l1) <= 63 {
		goto j
	}
	au = 0
	*(*int64)(unsafe.Add(b, uint32(c)+1048)) = au
	y = c + 1048
	av = -1
	J = base.I64_extend_i32_u(l1)
	aw = 58 - base.I64_clz(J)
	q = base.B2i32((av<<(uint(aw)%64)^av)&J != au) + base.I32_wrap_i64(int64(uint64(J)>>(uint(aw)%64)))
	z = c + 16
	A = c + 12
	B = c + 8
	m.StepsLeft = a - 1
	aB = Fn5517(m, l0, l1, y, q, z, A, B)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aD = Fn5517(m, l0, l1, y, q, z, A, B)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aF = Fn5517(m, l0, l1, y, q, z, A, B)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C < 2 {
		goto l
	}
	e = C
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 2 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if uint32(aJ) < uint32(aI) {
		k = e
		goto c
	}
o:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(b, uint32(c)+20))
	as = aq + ar
	if uint32(aq) < uint32(ar) {
		goto p
	}
f:
	m.StepsLeft = a - 1
	Fn5518(m, l0, c+16, 2, c+1048)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = as
	k = 1
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	m.StepsLeft = a - 1
	aO = Fn5517(m, l0, l1, c+1048, q, c+16, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
b:
	m.G0 = c + 1056
	m.StepsLeft = a
	return
j:
	L = 1
	if uint32(L) < uint32(l1) {
		goto q
	}
r:
	goto b
q:
	N = 4
	l = L
	s = -1
	t = N + l0 - N
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l - 1
	O = 2
	P = *(*int32)(unsafe.Add(b, uint32(l0+g<<(uint(O)%32))))
	h = *(*int32)(unsafe.Add(b, uint32(l0+l<<(uint(O)%32))))
	m.StepsLeft = a - 1
	Q = Fn5515(m, P, h)
	b = m.M
	a = m.StepsLeft
	R = 0
	if base.B2i32(Q == -2)|base.B2i32(R <= Q) == R {
		goto t
	}
u:
	ac = 1
	ad = l + ac
	if ad != l1 {
		l = ad
		s = s + ac
		t = t + 4
		goto s
	}
	goto r
t:
	S = 0
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	T = Fn5515(m, h, ay)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(T == -2)|base.B2i32(S < T) != 0 {
		i = S
		goto d
	}
	m.StepsLeft = a - 1
	U = Fn5515(m, h, P)
	b = m.M
	a = m.StepsLeft
	V = 0
	if base.B2i32(U == -2)|base.B2i32(V <= U) == V {
		goto v
	}
	u = g
	d = int32(uint32(g) >> 1)
	v = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0+d<<2)))
	m.StepsLeft = a - 1
	W = Fn5515(m, h, az)
	b = m.M
	a = m.StepsLeft
	X = 0
	if base.B2i32(W != -2)&base.B2i32(W <= X) == X {
		goto x
	}
	Z = u - d
	if uint32(Z) <= 1 {
		goto y
	}
	aa = u
	w = d
	ab = Z
z:
	u = aa
	d = int32(uint32(ab)>>1) + w
	v = w
	goto w
e:
	*(*int32)(unsafe.Add(b, uint32(l0+x<<2))) = h
	goto u
d:
	o = s
	p = t
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p+4))) = aA
	if o == -1 {
		x = i
		goto e
	}
	if uint32(i) <= uint32(o) {
		o = o - 1
		p = p - 4
		goto A
	}
	x = i
	goto e
v:
	i = g
	goto d
g:
	if uint32(g) < uint32(n) {
		x = n
		goto e
	}
	i = n
	goto d
y:
	n = d + 1
	goto g
x:
	Y = d - v
	if 2 <= uint32(Y) {
		aa = d
		w = v
		ab = Y
		goto z
	}
	n = d
	goto g
a:
	m.StepsLeft = a
	return
l:
	k = C
	goto c
B:
	k = at
	goto c
h:
	at = 1
	if at < I {
		e = I
		goto m
	}
	goto B
i:
	r = e - 1
	E = ae
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + 16 + E
	ah = 4
	F = *(*int32)(unsafe.Add(b, uint32(f-ah)))
	ai = f - 12
	j = *(*int32)(unsafe.Add(b, uint32(ai)))
	aj = F + j
	ak = f - 20
	G = *(*int32)(unsafe.Add(b, uint32(ak)))
	H = r + 1
	if uint32(ah) <= uint32(H) {
		goto D
	}
	al = 0
E:
	am = base.B2i32(uint32(G) <= uint32(aj)) | al
	if base.B2i32(am == 0)&base.B2i32(uint32(F) < uint32(j)) != 0 {
		I = H
		goto h
	}
	an = 0
	if base.B2i32(am == an)|base.B2i32(uint32(j) <= uint32(F)) == an {
		goto F
	}
	m.StepsLeft = a - 1
	Fn5518(m, l0, c+16, H, c+1048)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(ai))) = aj
G:
	ao = 1
	ap = r - ao
	if ap != ao {
		r = ap
		E = E - 8
		goto C
	}
	goto o
n:
	ae = e << 3
	D = ae + (c + 16)
	af = *(*int32)(unsafe.Add(b, uint32(D-12)))
	ag = *(*int32)(unsafe.Add(b, uint32(D-4)))
	if uint32(af) <= uint32(ag) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(b, uint32(D-20)))
	if uint32(aH) <= uint32(af+ag) {
		goto i
	}
	k = e
	goto c
D:
	aK = *(*int32)(unsafe.Add(b, uint32(f-28)))
	al = base.B2i32(uint32(aK) <= uint32(j+G))
	goto E
F:
	m.StepsLeft = a - 1
	Fn5518(m, l0, c+16, r, c+1048)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(ak))) = j + G
	aQ = *(*int64)(unsafe.Add(b, uint32(f-8)))
	*(*int64)(unsafe.Add(b, uint32(f-16))) = aQ
	goto G
p:
	if l1 != as {
		I = 2
		goto h
	}
	goto f
	goto f
}
func Fn5597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, d, L, h, N, u, O, P, v, w, x, Q, y, z, n int32
	var A, o, R, p, B, C, S, D, q, T, i, U, V, W, X, Y int32
	var E, F, Z, G, f, e, aa, ab, H, ac, c, ad, j, ae, af, ag int32
	var k, ah, ai, aj int32
	var r, I, ak, al, am, s, J, l float64
	var g int64
	t = 0
	r = float64(0)
	K = m.G0
	d = K - 48
	m.G0 = d
	if l0 == t {
		goto b
	}
	if l1 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	switch O - 1 {
	case 0, 8:
		goto j
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto k
	}
	y = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == A {
		l = r
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R <= 0 {
		l = r
		goto e
	}
	p = 0
	B = o
	C = t
	I = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(S+p)))
	if D == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn5441(m, D)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	am = Fn5528(m, q)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = am
f:
	J = base.F64_add(I, s)
	E = C + 1
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if E < Z {
		p = p + 4
		B = F
		C = E
		I = J
		goto m
	}
	l = J
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(G)+200))
	if f == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	aa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab - 1
	k = e
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, ai, n)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = Q
	goto l
n:
	ak = *(*float64)(unsafe.Add(a, _consts[93]))
	s = ak
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto p
	}
q:
	al = *(*float64)(unsafe.Add(a, _consts[93]))
	s = al
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)+132))
	V = *(*int32)(unsafe.Add(a, uint32(i)+128))
	m.StepsLeft = b - 1
	Fn5484(m, U, 0, V, 12, i+136)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
c:
	H = 0
	ac = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		k = H
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+132))
	af = *(*int32)(unsafe.Add(a, uint32(j)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ae, 0, af, 12, j+136)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = H
	goto d
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	k = c
	goto d
}
func Fn5712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, X, h, z, A, i, Y, B, n, C, o, p, q, D, E, F int32
	var G, d, j, H, I, Z, aa, ab, e, ac, J, ad, K, ae, L, af int32
	var ag, c, ah, ai, N, O, r, s, P, t, aj, u, ak, Q, al, R int32
	var am, an, ao, ap, aq, v, ar, S, as, T, at, au, av, k, U, aw int32
	var V, w, x, W, y, g int32
	var l int64
	f = 0
	X = m.G0
	h = X - 80
	m.G0 = h
	if l1 == f {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C != 0 {
		goto i
	}
	F = f
j:
	G = 0
	d = F
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if j == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H <= 0 {
		goto c
	}
	I = H - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+I<<2)))
	c = aa
l:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l1 == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ai
	O = l1
n:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if d == r {
		y = r
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if s == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d <= ap {
		k = s
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	v = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, s, d<<2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	k = v
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if uint32(d) <= 19 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if V != 0 {
		goto r
	}
f:
	y = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	g = c
b:
	m.G0 = h + 80
	m.StepsLeft = b
	return g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto g
	}
	i = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Y == 1 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if B != 0 {
		i = B
		goto s
	}
g:
	n = 0
u:
	if n == 0 {
		g = f
		goto b
	}
	G = n
	d = f
	goto k
t:
	n = i
	goto u
i:
	o = h
	p = C
	q = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= 19 {
		goto w
	}
x:
	D = q + 1
	E = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if E != 0 {
		o = o + 4
		p = E
		q = D
		goto v
	}
	F = D
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	goto x
c:
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	e = m.T0[ab].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	c = e
	goto l
a:
	m.StepsLeft = b
	return 0
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		goto z
	}
	K = 0
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae + 1
	L = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, J, K, af, 19, L)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = L
	goto b
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = ad
	goto A
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = G
	O = ah
	goto n
o:
	P = 4
	if uint32(d) <= uint32(P) {
		goto B
	}
	t = d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	aj = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	u = m.T0[aj].(func(*base.Module, int32) int32)(m, t<<2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	if u != 0 {
		k = u
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == 0 {
		goto D
	}
	R = 0
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, Q, R, an, 19, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = c
	goto b
B:
	t = P
	goto C
D:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = al
	goto E
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
		goto F
	}
	T = 0
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, S, T, au, 19, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = c
	goto b
F:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = as
	goto G
q:
	U = d << 2
	if U != 0 {
		goto H
	}
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aw
	goto d
H:
	base.MemoryCopy(m, k, h, U)
	goto I
r:
	w = V
	x = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	W = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if W != 0 {
		w = W
		x = x + 4
		goto J
	}
	goto f
	goto f
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, o, D, E, F, G, H, f, i, I, j, k, p int32
	var J, d, K, L, N, O, q, P, Q, R, S, T, g, r, s, U int32
	var V, W, X, Y, Z, t, aa, ab, ac, u, ad, ae, l, n, af, ag int32
	var ah, ai, aj, v, ak, w, al, x, am, an, ao, e, y, ap, h, aq int32
	var z, ar, as int32
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, c+12, l0, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	o = Fn5036(m, C, 8721527)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch E - 4 {
	case 0, 1:
		goto j
	default:
	case 10:
		goto k
	case 11:
		goto l
	}
c:
	f = 8721939
d:
	m.StepsLeft = b - 1
	i = Fn5036(m, o, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if j&256 != 0 {
		k = 8548443
		goto f
	}
	if j&64 != 0 {
		k = 8545851
		goto f
	}
	if j&128 == 0 {
		d = i
		goto m
	}
	k = 8546834
f:
	m.StepsLeft = b - 1
	p = Fn5036(m, i, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	d = p
m:
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch K - 4 {
	case 0, 1:
		goto n
	default:
	case 10:
		goto o
	case 11:
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn5036(m, d, 8707930)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+88))
	if Q != 0 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l4)+112))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto r
	}
s:
	if r == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	W = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn5036(m, W, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5036(m, Y, 8388869)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		u = t
		goto g
	}
	m.StepsLeft = b - 1
	ab = Fn5036(m, t, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = ab
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	if l != 0 {
		goto v
	}
	n = 0
h:
	m.StepsLeft = b - 1
	af = Fn5022(m, n)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ai = Fn5042(m, c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5036(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b - 1
	w = Fn5036(m, v, 8707931)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		e = w
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = ao
b:
	m.StepsLeft = b - 1
	y = Fn5036(m, e, 8756649)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	h = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, l1, l2, h, y, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto w
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if H&1 != 0 {
		goto c
	}
	f = 8721180
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if G&2 != 0 {
		goto c
	}
	f = 8721180
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if F&8 != 0 {
		goto c
	}
	f = 8721180
	goto d
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if O&1 == 0 {
		e = d
		goto b
	}
	goto e
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if N&2 != 0 {
		goto e
	}
	e = d
	goto b
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if L&8 != 0 {
		goto e
	}
	e = d
	goto b
q:
	m.StepsLeft = b - 1
	R = Fn5036(m, q, 8664807)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	n = T
	goto h
r:
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto s
g:
	m.StepsLeft = b - 1
	ad = Fn5036(m, u, 8695286)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = ad
	goto u
t:
	if g != 0 {
		n = g
		goto h
	}
	u = 0
	goto g
w:
	ar = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5885(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, v, w, x, y, i, z, A, p, d, B, C, D, q, g int32
	var E, r, F, j, G, H, I, J, K, L, s, t, N, k, O, l int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, n, aa, ab, u, e int32
	var ac, ad, ae, af, ag, f, o, ah, ai, aj, ak, al, am, an int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c < h {
		goto g
	}
	if c <= h {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	k = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	if k != 0 {
		goto i
	}
c:
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	l = m.T0[O].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, R, S, T, 17, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8506961, 8700044)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
g:
	m.StepsLeft = b - 1
	v = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn5036(m, v, 8589428)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn5036(m, x, 8756649)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch A - 1 {
	case 0:
		goto k
	case 1:
		p = 1818
		goto d
	default:
	}
l:
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, p, d, d, i, 8482758, d, d, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
k:
	p = 3069
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, aj, ak, al, 17, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
e:
	o = 0
	base.MemoryFill(m, f+4, o, int32(80))
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ah
	m.StepsLeft = b
	return o
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(af+ag<<2))) = l
	f = l
	goto e
i:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 0 {
		f = k
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn5036(m, W, 8589700)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5036(m, Y, 8756649)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ab - 1 {
	case 0:
		goto n
	case 1:
		u = 1818
		goto f
	default:
	}
o:
	if n == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
h:
	if c <= 0 {
		goto p
	}
	if 536870911 < uint32(c) {
		goto m
	}
	q = 1
	g = int32(uint32(c+q)>>(uint(q)%32)) + c
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = g << 2
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	j = m.T0[F].(func(*base.Module, int32, int32) int32)(m, E, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j
	if g <= c {
		goto c
	}
	s = c << 2
	t = r - s
	if t == 0 {
		goto c
	}
	base.MemoryFill(m, s+j, int32(0), t)
	goto c
p:
	g = 10
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, I, J, K, 17, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	e = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, u, e, e, n, 8482758, e, e, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
n:
	u = 3069
	goto f
}
func Fn5983(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn5978(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e < 0 {
		c = d
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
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
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 39:
		goto P
	case 40:
		goto Q
	case 41:
		goto R
	case 42:
		goto S
	case 43:
		goto T
	case 44:
		goto U
	case 45:
		goto V
	default:
		c = d
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
U:
	ab = *(*int32)(unsafe.Add(b, _consts[139]))
	c = ab
	goto a
T:
	aa = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a
	return aa
S:
	Z = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a
	return Z
R:
	Y = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a
	return Y
Q:
	X = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a
	return X
P:
	W = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a
	return W
O:
	V = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a
	return V
N:
	U = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a
	return U
M:
	T = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a
	return T
L:
	S = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a
	return S
K:
	R = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a
	return R
J:
	Q = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a
	return Q
I:
	P = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a
	return P
H:
	O = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a
	return O
G:
	N = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a
	return N
F:
	L = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a
	return L
E:
	K = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a
	return K
D:
	J = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a
	return J
C:
	I = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a
	return I
B:
	H = *(*int32)(unsafe.Add(b, _consts[120]))
	m.StepsLeft = a
	return H
A:
	G = *(*int32)(unsafe.Add(b, _consts[119]))
	m.StepsLeft = a
	return G
z:
	F = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a
	return F
y:
	E = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a
	return E
x:
	D = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a
	return D
w:
	C = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a
	return C
v:
	B = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a
	return B
u:
	A = *(*int32)(unsafe.Add(b, _consts[113]))
	m.StepsLeft = a
	return A
t:
	z = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a
	return z
s:
	y = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a
	return y
r:
	x = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a
	return x
q:
	w = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a
	return w
p:
	v = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a
	return v
o:
	u = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a
	return u
n:
	t = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a
	return t
m:
	s = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a
	return s
l:
	r = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a
	return r
k:
	q = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a
	return q
j:
	p = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a
	return p
i:
	o = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a
	return o
h:
	n = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a
	return n
g:
	l = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a
	return l
f:
	k = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a
	return k
e:
	j = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a
	return j
d:
	i = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a
	return i
c:
	h = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a
	return h
V:
	g = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a
	return g
}
func Fn6123(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, l, I, n, o, p, q, J, r, f, s, d, t int32
	var u, K, v, w, L, N, x, O, P, y, Q, R, z, S, T, A int32
	var U, V, B, W, c, C, X, g, D, Y, E, Z, F, aa, G, ab int32
	var ac int32
	var H, h int64
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i <= 0 {
		goto d
	}
	e = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	k = e - j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != j {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if p == q {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6032(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < r {
		e = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = f
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = H
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = H
	d = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if d == s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372032559808512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == t {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = K << 3
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, u, int32(0), v)
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if z != 0 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if A != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto u
	}
v:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(X != c)
	g = l0 + 72
	if g != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if D != 0 {
		goto y
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if E != 0 {
		goto A
	}
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if F != 0 {
		goto C
	}
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ab == G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5486(m, l0+384)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l+e<<2-8)))
	n = I
	goto h
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto r
s:
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn5402(m, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn5102(m, D, 2908)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn5102(m, E, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn5645(m, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, c, B, C, D, E, F, G, d, H, I, p, J, K, q int32
	var L, N, n, O, P, Q, o, e, r, k, R, S, T, s, l, t int32
	var u, v, U, V, w, W, g, i, X, Y, Z, aa, ab, f, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, y, ak, al, am, z, an, j, ao, ap int32
	var aq, ar, as int32
	_, _ = ae, ag
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l1|base.B2i32(l3 == h) == h {
		goto g
	}
	if l6 != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	m.StepsLeft = b - 1
	n = Fn4508(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	o = P
	e = Q
	r = h
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if R&4 != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = T
	l = S
	t = k
	u = e + 24
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn4671(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = w
	i = w
m:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn6281(m, l1, l4, l3, i, l7, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
o:
	if f == 0 {
		goto b
	}
	if l9 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn4550(m, n, s, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	o = o - 1
	e = u
	r = l
	k = t
	goto i
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8499656, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4648(m, j+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	goto c
h:
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	F = Fn6281(m, l1, l4, l3, l6, l7, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
w:
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
v:
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	m.StepsLeft = b - 1
	D = Fn6274(m, l2, l6, l6+16, C, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto w
x:
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
j:
	s = k
	l = r
	t = k + 1
	u = e + 16
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	i = V
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Y = Fn6274(m, l2, i, i+16, X, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto o
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ac) <= uint32(U) {
		goto D
	}
	goto q
r:
	x = 6
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn4539(m, n, l, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn774(m, j, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, k, c, l, h, r, W, s, X, e, t int32
	var u, j, Y, Z, v, w, aa, n, x, ab, y, ac, z, A, f, B int32
	var C, ad, D, ae, af, ag, E, ah, ai, aj, F, ak, al, am, G, an int32
	var H, I, ao, ap, aq, o, d, i, J, ar, K, as, g, L, at, N int32
	var au, av, aw, O, ax, ay, az, P, aA, Q, p int32
	q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if R&64 == q {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = aq
	d = l3
	i = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		p = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if J != 6 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = 0
	L = ar
n:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn6274(m, L, d, d+16, at, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	if N == 0 {
		goto g
	}
	Q = N
o:
	o = o - 1
	d = Q
	i = ao<<1&8 ^ 24 + i
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	goto j
b:
	m.StepsLeft = b
	return p
g:
	p = 0
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = V
	c = l3
	l = q
	h = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	t = W
r:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == j {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 1
	w = j + v
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = (Z<<(uint(v)%32)&8^24)*j + aa
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x == 0 {
		j = w
		goto s
	}
	if x == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4671(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y
	A = y
v:
	f = z
	B = w
	C = A
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	D = Fn6274(m, t, c, c+16, ad, C, l4, l5)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if D == 0 {
		goto g
	}
	H = D
	I = B
x:
	k = k - 1
	c = H
	l = I
	h = h + (T<<1&8 ^ 24)
	goto p
y:
	m.StepsLeft = b - 1
	s = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = s
	t = s
	goto r
q:
	if r != 0 {
		goto y
	}
	H = c
	I = l
	goto x
a:
	m.StepsLeft = b
	return 0
t:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	f = 0
	B = u
	C = Y
	goto w
u:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	z = 0
	A = ab
	goto v
z:
	m.StepsLeft = b - 1
	K = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = K
	L = K
	goto n
m:
	if J != 0 {
		goto z
	}
	Q = d
	goto o
}
func Fn6289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, S, o, T, U, w, x, V, d, p, y, z, A, W int32
	var B, C, D, E, F, G, H, X, Y, g, h, Z, aa, q, r, I int32
	var i, J, K, j, l, L, ab, ac, k, ad, c, N, s, e, O, P int32
	var ae, af, t, n, Q, R, ag int32
	f = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto f
	}
	o = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn689(m, o, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	B = o
	C = w
	D = 4
h:
	E = 9
	F = D
	G = B
	H = C
i:
	m.StepsLeft = b - 1
	Fn672(m, E, H, 0, F, G)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
	q = f
l:
	r = 0
	I = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r+d+16))))
	J = i - 33
	if uint32(J) <= 30 {
		goto n
	}
o:
	if uint32(i-91) < 4 {
		j = 1
		goto c
	}
	if uint32(i-123) < 3 {
		j = 1
		goto c
	}
	if i == 0 {
		j = 3
		goto c
	}
	j = base.B2i32(q == base.I32_extend8_s(i))
c:
	l = j + I
	L = r + 1
	if h != L {
		r = L
		I = l
		goto m
	}
	if l == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	k = Fn4981(m, 1, h, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l + h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	c = k + 16
	N = h
	s = d + 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = e - 33
	if int32(1)<<(uint(O)%32)&2046834573 != 0 {
		goto r
	}
	P = 0
s:
	if P|(base.B2i32(uint32(e-91) < 4)|base.B2i32(uint32(e-123) < 3)) == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	ae = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	n = c + 2
e:
	Q = 1
	R = N - Q
	if R != 0 {
		c = n
		N = R
		s = s + Q
		goto q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	m.StepsLeft = b
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	g = Y
	goto b
f:
	v = 1
	m.StepsLeft = b - 1
	Fn671(m, v, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		E = v
		F = f
		G = f
		H = f
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	if u == 1 {
		g = f
		goto b
	}
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto u
	}
	if y == 1 {
		g = f
		goto b
	}
	z = 2
	m.StepsLeft = b - 1
	A = Fn689(m, p, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto b
	}
	B = p
	C = z
	D = 5
	goto h
g:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	d = U
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	m.StepsLeft = b
	return
k:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	q = aa
	goto l
n:
	K = 1
	if K<<(uint(J)%32)&2046834573 != 0 {
		j = K
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
v:
	if base.I32_extend8_s(e) == q {
		goto w
	}
	t = c
x:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e)
	n = t + 1
	goto e
r:
	P = base.B2i32(uint32(O) <= 30)
	goto s
t:
	if e != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 808464476
	n = c + 4
	goto e
w:
	af = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	t = c + 1
	goto x
}
func Fn6462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, n, H, e, I, J, o, p, K, q, f, L, N, r int32
	var s, O, t, u, g, P, v, Q, R, w, S, x, T, h, y, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, z, af, ag, ah, A, ai int32
	var aj, B, ak, C, al, am, D, an, ao, ap, aq, ar, as, E, F, i int32
	var j, k, l, at int32
	_ = af
	d = 0
	G = m.G0
	c = G - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto h
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, e, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		E = e
		F = o
		goto d
	}
	q = p
j:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	m.StepsLeft = b - 1
	s = Fn689(m, f, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		E = f
		F = r
		goto d
	}
	t = s
l:
	u = 12718924
	if n == 2 {
		h = u
		goto b
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	v = 3
	m.StepsLeft = b - 1
	Q = Fn696(m, g, c+332, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto o
	}
	i = 1
	j = g
	k = v
	l = 9
e:
	m.StepsLeft = b - 1
	Fn672(m, l, k, 0, i, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	m.G0 = c + 336
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		j = d
		k = d
		l = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	i = 4
	j = E
	k = F
	l = 9
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	t = N
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[141])) = c + 48
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	U = Fn6456(m, c+328, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn6456(m, c+324, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+328))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+324))
	m.StepsLeft = b - 1
	ac = Fn6425(m, aa, ab, c+320, c+316, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	A = Fn6416(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aj&64 != 0 {
		goto s
	}
	B = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	C = Fn6416(m, ak, y)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	am = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if am&64 != 0 {
		goto u
	}
	D = 262
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	m.StepsLeft = b - 1
	an = Fn4510(m, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
c:
	m.StepsLeft = b - 1
	Fn6401(m, c+328)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+324)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+320)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+316)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[141])) = 0
	goto f
g:
	if 0 <= x {
		h = c + 332
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+332))
	x = S
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = 0
	h = u
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = w
	x = w
	goto g
p:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, _consts[142]))
	z = 0
	m.StepsLeft = b - 1
	af = Fn527(m, ae, z, 8481610, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
s:
	B = 6
	goto t
u:
	D = 6
	goto v
}
func Fn6861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, d, F, G, H, k, I, l, J, K, L, n, o, N, O int32
	var P, Q, g, R, S, p, T, U, V, W, q, h, r, i, s, t int32
	var u, j, X, v, w, x, Y, y, Z, z, aa, ab, ac, ad, ae, af int32
	var A, ag, ah, ai, aj, ak, al, B, am, C, f, an, ao, ap, aq, D int32
	var ar, as, at, au, av, e int32
	_, _ = U, Z
	E = m.G0
	c = E - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if F&1 != 0 {
		goto h
	}
	switch d - 23 {
	case 0, 1, 4:
		goto f
	case 2, 3, 5, 6, 7:
		goto c
	case 8:
		goto i
	default:
	}
	l = d - 161
	if uint32(l) <= 27 {
		goto j
	}
k:
	switch d - 2 {
	case 0:
		goto l
	case 1:
		goto c
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	o = d - 115
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8389121 == 0) != 0 {
		goto o
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if g == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn2338(m, S, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = 0
	s = h + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t == 0 {
		goto d
	}
	u = 4
	j = i - u
	X = *(*int32)(unsafe.Add(a, uint32(i+(r+h<<2)-u)))
	if X != g {
		i = j
		s = t
		goto q
	}
	v = -4 - j
	if v != 0 {
		goto r
	}
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Y - 1
d:
	e = 1
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if at == 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+144)) = 3
	e = 1
	goto e
v:
	m.StepsLeft = b - 1
	ar = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
	goto d
c:
	B = 0
	am = m.G0
	C = 48
	f = am - C
	m.G0 = f
	base.MemoryFill(m, f, B, C)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 31
	m.StepsLeft = b - 1
	an = Fn6862(m, l0, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	D = B
y:
	m.G0 = f + 48
	e = D
	goto e
h:
	if base.B2i32(d == 101)|base.B2i32(uint32(d-31) < 2) != 0 {
		goto c
	}
	if d == 181 {
		goto z
	}
	k = 1
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = k
	goto e
z:
	m.StepsLeft = b - 1
	G = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		e = G
		goto e
	}
a:
	m.StepsLeft = b
	return 0
o:
	switch d - 97 {
	case 0:
		goto A
	case 1, 2, 3:
		goto c
	case 4:
		goto B
	default:
	}
	if d == 89 {
		goto v
	}
	goto c
l:
	y = 48
	base.MemoryFill(m, c, int32(0), y)
	base.MemoryCopy(m, c, l1, y)
	m.StepsLeft = b - 1
	Z = Fn6737(m, l1)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == aa {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab == z {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae != af {
		goto D
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ah == ai {
		goto d
	}
	goto c
j:
	if int32(1)<<(uint(l)%32)&135270401 != 0 {
		goto f
	}
	goto k
i:
	m.StepsLeft = b - 1
	J = Fn6862(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
		L = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(L)
		n = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(n)
		e = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
n:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 17)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	N = Fn6915(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto b
r:
	w = r + h<<2 + j
	base.MemoryCopy(m, w, w+4, v)
	goto s
C:
	base.MemoryFill(m, c, int32(0), int32(48))
	goto g
D:
	m.StepsLeft = b - 1
	A = Fn6913(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = A
	if A != 0 {
		goto b
	}
	goto E
A:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 18)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	aj = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+144)) = 3
	D = 1
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
}
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aN, I, J, K, L, aO, j, N, O, P, k, Q, R, S, aP int32
	var l, n, T, U, aQ, V, d, W, X, aR, Y, Z, aS, aT, o, aa int32
	var aU, aV, aW, aX, ab, p, aY, aZ, q, f, r, s, ac, a0, a1, t int32
	var a2, a3, ad, u, ae, af, a4, ag, ah, a5, v, ai, aj, ak, w, al int32
	var am, an, a6, x, ao, ap, aq, ar, as, a7, y, at, au, av, z, g int32
	var a8, aw, a9, ax, A, ba, B, ay, az, bb, aA, e, aB, aC, bc, aD int32
	var aE, bd, be, h, aF, bf, bg, bh, C, bi, bj, D, i, E, F, aG int32
	var aH, bk, G, bl, bm, aI, H, aJ, aK, bn, aL, aM, bo, bp, bq int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aN&1 != 0 {
		goto o
	}
	ao = c - 179
	if int32(1)<<(uint(ao)%32)&1251 != 0 {
		goto p
	}
	ap = 0
q:
	if ap == 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = a7 + as<<2 - 4
	at = as + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	av = at - 1
	if av == au {
		A = au
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(g != 185)&base.B2i32(g != 180) == 0 {
		goto u
	}
v:
	aw = 0
	if base.B2i32(197 < uint32(g))|0 == aw {
		goto w
	}
	ax = 0
x:
	if base.B2i32(ax != 0) == 0 {
		y = y - 4
		at = av
		goto t
	}
	A = aw
e:
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	bo = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b
	return bo
h:
	aL = c - 31
	if int32(1)<<(uint(aL)%32)&1553 != 0 {
		goto y
	}
	aM = 0
z:
	if base.B2i32(c == 101)|aM != 0 {
		goto b
	}
	goto g
f:
	B = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(bb+az<<2-4)))
	e = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = e - 142
	if int32(1)<<(uint(aB)%32)&61451 != 0 {
		goto B
	}
	aC = 0
C:
	if base.B2i32(aC|(base.B2i32(e == 44)|base.B2i32(e == 113)) == 0)&base.B2i32(e != 53) != 0 {
		goto c
	}
	if B == e {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
o:
	I = c - 178
	if 11 < uint32(I) {
		goto h
	}
	J = int32(1) << (uint(I) % 32)
	if J&2371 == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = a5 + ah<<2 - 4
	ai = ah + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	ak = ai - 1
	if ak == aj {
		x = aj
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(c == am)&base.B2i32(al == 2) != 0 {
		x = w
		goto i
	}
	an = 0
	m.StepsLeft = b - 1
	a6 = Fn6886(m, am, al, 64)
	a = m.M
	b = m.StepsLeft
	if a6 == an {
		v = v - 4
		ai = ak
		goto G
	}
	x = an
i:
	if x == 0 {
		goto b
	}
	goto f
F:
	if J&132 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aO + L<<2 - 4
	N = L + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	P = N - 1
	if P == O {
		l = O
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(c == R)&base.B2i32(Q == 2) != 0 {
		l = k
		goto j
	}
	S = 0
	m.StepsLeft = b - 1
	aP = Fn6886(m, R, Q, 64)
	a = m.M
	b = m.StepsLeft
	if aP == S {
		j = j - 4
		N = P
		goto H
	}
	l = S
j:
	if l == 0 {
		goto b
	}
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+U<<2-4)))
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = d - 142
	if int32(1)<<(uint(W)%32)&61451 != 0 {
		goto J
	}
	X = 0
K:
	if base.B2i32(X|(base.B2i32(d == 44)|base.B2i32(d == 113)) == 0)&base.B2i32(d != 53) != 0 {
		goto d
	}
	if n == d {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto I
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto O
	}
	o = n
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa == aU {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ab = aX
S:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	q = p
	f = aY
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto T
	}
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = t
	u = a2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	m.StepsLeft = b
	return 1
d:
	goto N
J:
	X = base.B2i32(uint32(W) <= 15)
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aR == n {
		goto d
	}
	goto M
O:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+Z<<2-4)))
	o = aT
	goto P
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aV == 2 {
		ab = aa
		goto S
	}
	goto R
a:
	m.StepsLeft = b
	return 0
T:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+s<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if a0 != ab {
		q = r
		f = s
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a1 != 2 {
		q = r
		f = s
		goto k
	}
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u - 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+af<<2)))
	if a4 != 12719044 {
		ad = ae
		u = af
		goto V
	}
	goto X
p:
	ap = base.B2i32(uint32(ao) <= 10)
	goto q
r:
	aq = c - 35
	if base.B2i32(6 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&97 == 0) != 0 {
		goto g
	}
	goto s
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a8 == 2 {
		A = z
		goto e
	}
	goto v
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g<<5)+uint32(_consts[143])))
	ax = a9 & 64
	goto x
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto Z
	}
	h = B
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF != 185 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bg == 2 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	i = bi
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto ac
	}
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = G
	H = bl
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	m.StepsLeft = b
	return 0
c:
	goto Y
B:
	aC = base.B2i32(uint32(aB) <= 15)
	goto C
D:
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bc == B {
		goto c
	}
	goto E
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+aE<<2-4)))
	h = be
	goto aa
ab:
	if aF != 180 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bf != 2 {
		goto m
	}
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i - 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(bj+F<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if base.B2i32(aH != 185)&base.B2i32(aH != 180) != 0 {
		D = E
		i = F
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bk != 2 {
		D = E
		i = F
		goto n
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = H - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+aK<<2)))
	if bn != 12719044 {
		aI = aJ
		H = aK
		goto ae
	}
	goto ag
y:
	aM = base.B2i32(uint32(aL) <= 10)
	goto z
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, aa, e, A, B, C, f, h, D, ab, ac, l, r, E, F, G int32
	var s, H, g, I, J, K, L, n, t, u, v, N, i, O, P, Q int32
	var R, w, S, T, U, o, p, j, V, x, ad, b, ae, af, ag, ah int32
	var d, ai, aj, ak, al, W, X, am, an, ao, y, z, ap, aq, ar, as int32
	var k, at, Y, au, av, Z int32
	q = 0
	aa = m.G0
	e = aa - 16
	m.G0 = e
	A = l2 - l1
	if uint32(A) <= uint32(l2) {
		goto f
	}
	B = q
g:
	C = l1 + 6
	f = q
	h = q
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != 6 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	j = C
j:
	if uint32(l2) <= uint32(j) {
		b = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch V - 9 {
	case 0, 1, 3:
		goto k
	case 2:
		b = f
		goto a
	case 4:
		goto l
	default:
	}
	if V != 32 {
		b = f
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 1
	b = f
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ae-af <= 5 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(b&2095104 != 55296)&base.B2i32(4293853185 <= uint32(b-1114112)) == 0 {
		goto o
	}
	if uint32(b) <= 127 {
		goto p
	}
	if uint32(b) <= 2047 {
		goto q
	}
	if uint32(b) <= 65535 {
		goto r
	}
	y = 63
	z = 128
	ap = b&y | z
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ap)
	aq = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	ar = int32(uint32(b)>>6)&y | z
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ar)
	as = int32(uint32(b)>>12)&y | z
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(as)
	k = 4
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = k + at
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = av
s:
	m.G0 = e + 16
	m.StepsLeft = c
	return Z
f:
	B = A
	goto g
i:
	if h == B {
		goto t
	}
	l = l1 + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[144]))))
	if E == 255 {
		goto u
	}
	f = f<<4 | E
	h = h + 1
	goto h
t:
	D = l1 + h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	if uint32(l1) < uint32(l2) {
		b = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	Fn6730(m, ab, D, 4)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		b = f
		goto a
	}
v:
	m.StepsLeft = c
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if h != 0 {
		j = l
		goto j
	}
	if 0 <= base.I32_extend8_s(r) {
		goto w
	}
	F = e + 12
	G = 1
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	H = s + G
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(g) <= 223 {
		goto x
	}
	if uint32(g) <= 239 {
		goto y
	}
	if 244 < uint32(g) {
		goto d
	}
	if g == 244 {
		goto z
	}
	K = 191
A:
	if g == 240 {
		goto B
	}
	L = 128
C:
	n = 3
	t = K
	u = L
	v = 7
e:
	N = v & g
	i = H
	O = n
	P = t
	Q = u
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = 2097151
	if uint32(l2) <= uint32(i) {
		o = R
		p = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(uint32(w) < uint32(Q))|base.B2i32(uint32(P) < uint32(w)) != 0 {
		o = R
		p = i
		goto c
	}
	S = w&63 | N<<6
	T = 1
	U = O - T
	if U != 0 {
		N = S
		i = i + T
		O = U
		P = 191
		Q = 128
		goto D
	}
	o = S
	p = s + n + 1
c:
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	b = o
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + 1
	b = r
	goto a
d:
	o = 2097151
	p = H
	goto c
x:
	if uint32(g) < 194 {
		goto d
	}
	n = G
	t = 191
	u = 128
	v = 31
	goto e
y:
	if g == 237 {
		goto E
	}
	I = 191
F:
	if g == 224 {
		goto G
	}
	J = 128
H:
	n = 2
	t = I
	u = J
	v = 15
	goto e
E:
	I = 159
	goto F
G:
	J = 160
	goto H
z:
	K = 143
	goto A
B:
	L = 144
	goto C
l:
	x = j + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if uint32(l2) <= uint32(x) {
		b = f
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ad != 10 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 2
	b = f
	goto a
m:
	m.StepsLeft = c - 1
	ag = Fn7069(m, l0, 1024)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
	if ag != 0 {
		Z = 0
		goto s
	}
	goto n
o:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[146])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aj)
	k = 3
	goto b
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	k = 1
	goto b
q:
	ak = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ak)
	al = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	k = 2
	goto b
r:
	W = 63
	X = 128
	am = b&W | X
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(am)
	an = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	ao = int32(uint32(b)>>6)&W | X
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ao)
	k = 3
	goto b
}
func Fn7156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, ab, ac, ad, o, G, ae, af, ag, e, p, H, I, J, K int32
	var ah, k, ai, aj, g, ak, q, al, r, h, am, an, s, i, L, ao int32
	var N, d, t, u, v, w, O, ap, P, j, Q, aq, ar, R, as, at int32
	var S, au, x, y, av, aw, ax, ay, T, l, az, aA, f, aB, aC, U int32
	var n, aD, aE, V, z, W, A, B, aF, C, aG, X, aH, D, Y, aI int32
	var E, aJ, aK, aL, aM, aN, F, aO, Z int32
	aa = m.G0
	c = aa - 48
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	m.StepsLeft = b - 1
	ac = Fn709(m, ab, 8461373, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if G == 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	p = o - 12
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	J = 2
	K = base.B2i32(I == J)
	if I != J {
		k = K
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ah != 0 {
		k = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	k = 1
f:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	g = Fn5469(m, e, ai, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		goto g
	}
	if q != 0 {
		goto p
	}
q:
	r = e + 48
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if am != 0 {
		r = h
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if an == 0 {
		r = h
		goto h
	}
	N = h
r:
	d = N
s:
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == u {
		goto t
	}
	if t == 0 {
		goto u
	}
	if u == 0 {
		goto v
	}
	v = t
	w = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != ap {
		goto x
	}
	P = 1
	if O != 0 {
		v = v + P
		w = w + P
		goto w
	}
	j = 1
d:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto y
	}
z:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != 0 {
		goto A
	}
B:
	S = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d == S {
		goto C
	}
	x = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == y {
		goto E
	}
	if y != 0 {
		x = y
		goto D
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	Fn6151(m, aw, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if d == ay {
		goto F
	}
G:
	T = e + 44
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l != 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = aA
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	X = aG + 1
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = X
c:
	if g == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH == 16 {
		goto b
	}
	D = 0
	if g == D {
		E = D
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == 0 {
		E = D
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	E = aI
j:
	if E == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn5434(m, g)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Z = aO + 1
	if Z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Z
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	k = 0
	goto f
g:
	d = 0
	goto s
L:
	s = e + 48
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == 0 {
		s = i
		goto l
	}
	m.StepsLeft = b - 1
	ao = Fn5025(m, q, L)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		s = i
		goto l
	}
	N = i
	goto r
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 0 {
		goto L
	}
	goto q
t:
	j = 1
	goto d
u:
	j = 0
	goto d
v:
	j = 0
	goto d
x:
	j = 0
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto z
A:
	as = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto B
C:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = au
	goto i
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	goto G
I:
	az = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if d == az {
		goto M
	}
N:
	T = l + 24
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	goto N
J:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aB != 1 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if d == aC {
		goto O
	}
P:
	U = f + 44
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	if n != 0 {
		goto R
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aE != 1 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if V != 0 {
		f = V
		goto e
	}
m:
	z = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if W != 0 {
		f = W
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if e == A {
		goto T
	}
	if A != 0 {
		z = A
		goto S
	}
	B = 0
	m.StepsLeft = b - 1
	Fn4470(m, B, 8686027, B)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = B
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	goto P
R:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if d == aD {
		goto U
	}
V:
	U = n + 24
	goto Q
U:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 0
	goto V
T:
	f = 0
	goto e
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn7624(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5434(m, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5399(m, g)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aC, bd, x, y, z, A, aD, be, aE, e, aF, bf, r, aG, bg int32
	var s, B, C, aH, bh, aI, f, aJ, bi, aK, aL, bj, aM, bk, aN, D int32
	var E, bl, aO, F, G, bm, t, u, H, aP, bn, bo, bp, bq, aQ, I int32
	var J, br, aR, K, L, bs, v, w, N, aS, bt, bu, bv, bw, bx, by int32
	var bz, bA, O, P, Q, R, aT, bB, aU, g, S, T, U, V, aV, bC int32
	var aW, h, W, X, Y, Z, aX, bD, aY, i, aa, ab, ac, ad, aZ, bE int32
	var a0, j, bF, bG, bH, bI, ae, af, ag, ah, a1, bJ, a2, k, ai, aj int32
	var ak, al, a3, bK, a4, l, am, an, ao, ap, a5, bL, a6, n, bM, bN int32
	var aq, ar, as, at, a7, bO, a8, o, bP, bQ, bR, bS, c, au, av, aw int32
	var ax, a9, bT, ba, p, ay, az, aA, aB, bb, bU, bc, q int32
	d = 0
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if aC != bd {
		c = d
		goto a
	}
	switch aC - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 7:
		goto o
	case 4:
		goto p
	case 5, 11, 16:
		goto u
	case 6:
		goto v
	case 8, 10, 12:
		goto w
	default:
		c = d
	case 13:
		goto x
	case 17:
		goto y
	}
a:
	m.StepsLeft = a
	return c
p:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ay == az {
		goto z
	}
	if ay == 0 {
		goto A
	}
	if az == 0 {
		goto B
	}
	aA = ay
	aB = az
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if bb != bU {
		goto D
	}
	bc = 1
	if bb != 0 {
		aA = aA + bc
		aB = aB + bc
		goto C
	}
	q = 1
c:
	m.StepsLeft = a
	return base.B2i32(q != 0)
o:
	au = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if au == av {
		goto E
	}
	if au == 0 {
		goto F
	}
	if av == 0 {
		goto G
	}
	aw = au
	ax = av
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if a9 != bT {
		goto I
	}
	ba = 1
	if a9 != 0 {
		aw = aw + ba
		ax = ax + ba
		goto H
	}
	p = 1
d:
	m.StepsLeft = a
	return base.B2i32(p != 0)
q:
	m.StepsLeft = a
	return 0
w:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	bR = Fn7326(m, bP, bQ, l2)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	c = bR
	goto a
y:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aq == ar {
		goto J
	}
	if aq == 0 {
		goto K
	}
	if ar == 0 {
		goto L
	}
	as = aq
	at = ar
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if a7 != bO {
		goto N
	}
	a8 = 1
	if a7 != 0 {
		as = as + a8
		at = at + a8
		goto M
	}
	o = 1
e:
	if o == 0 {
		c = d
		goto a
	}
	goto p
u:
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	bI = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if bH != bI {
		c = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ae == af {
		goto O
	}
	if ae == 0 {
		goto P
	}
	if af == 0 {
		goto Q
	}
	ag = ae
	ah = af
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a1 != bJ {
		goto S
	}
	a2 = 1
	if a1 != 0 {
		ag = ag + a2
		ah = ah + a2
		goto R
	}
	k = 1
f:
	if k == 0 {
		c = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if ai == aj {
		goto T
	}
	if ai == 0 {
		goto U
	}
	if aj == 0 {
		goto V
	}
	ak = ai
	al = aj
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if a3 != bK {
		goto X
	}
	a4 = 1
	if a3 != 0 {
		ak = ak + a4
		al = al + a4
		goto W
	}
	l = 1
g:
	if l == 0 {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	an = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if am == an {
		goto Y
	}
	if am == 0 {
		goto Z
	}
	if an == 0 {
		goto aa
	}
	ao = am
	ap = an
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if a5 != bL {
		goto ac
	}
	a6 = 1
	if a5 != 0 {
		ao = ao + a6
		ap = ap + a6
		goto ab
	}
	n = 1
h:
	if n == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	bM = Fn7327(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	m.StepsLeft = a
	return bM
t:
	m.StepsLeft = a - 1
	bF = Fn7318(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	m.StepsLeft = a
	return bF
v:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aa == ab {
		goto ad
	}
	if aa == 0 {
		goto ae
	}
	if ab == 0 {
		goto af
	}
	ac = aa
	ad = ab
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if aZ != bE {
		goto ah
	}
	a0 = 1
	if aZ != 0 {
		ac = ac + a0
		ad = ad + a0
		goto ag
	}
	j = 1
i:
	if j == 0 {
		c = d
		goto a
	}
	goto o
x:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if O == P {
		goto ai
	}
	if O == 0 {
		goto aj
	}
	if P == 0 {
		goto ak
	}
	Q = O
	R = P
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aT != bB {
		goto am
	}
	aU = 1
	if aT != 0 {
		Q = Q + aU
		R = R + aU
		goto al
	}
	g = 1
j:
	if g == 0 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if S == T {
		goto an
	}
	if S == 0 {
		goto ao
	}
	if T == 0 {
		goto ap
	}
	U = S
	V = T
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if aV != bC {
		goto ar
	}
	aW = 1
	if aV != 0 {
		U = U + aW
		V = V + aW
		goto aq
	}
	h = 1
k:
	if h == 0 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if W == X {
		goto as
	}
	if W == 0 {
		goto at
	}
	if X == 0 {
		goto au
	}
	Y = W
	Z = X
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aX != bD {
		goto aw
	}
	aY = 1
	if aX != 0 {
		Y = Y + aY
		Z = Z + aY
		goto av
	}
	i = 1
l:
	m.StepsLeft = a
	return base.B2i32(i != 0)
s:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == y {
		goto ax
	}
	if x == 0 {
		goto ay
	}
	if y == 0 {
		goto az
	}
	z = x
	A = y
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aD != be {
		goto aB
	}
	aE = 1
	if aD != 0 {
		z = z + aE
		A = A + aE
		goto aA
	}
	e = 1
m:
	if e == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aF != 0 {
		goto aC
	}
	r = 0
aD:
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if aG != 0 {
		goto aE
	}
	s = 0
aF:
	if r == s {
		goto aG
	}
	if r == 0 {
		goto aH
	}
	if s == 0 {
		goto aI
	}
	B = r
	C = s
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aH != bh {
		goto aK
	}
	aI = 1
	if aH != 0 {
		B = B + aI
		C = C + aI
		goto aJ
	}
	f = 1
n:
	if f == 0 {
		c = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aJ != 0 {
		goto aL
	}
	aK = 0
aM:
	aL = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if aL != 0 {
		goto aN
	}
	aM = 0
aO:
	m.StepsLeft = a - 1
	bk = Fn5025(m, aK, aM)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(bk != 0) == 0 {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	D = aN
	E = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto aQ
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	F = aO
	G = 0
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto aS
	}
	if E != G {
		c = d
		goto a
	}
	t = aN
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto aU
	}
	if l2 != 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	I = aQ
	J = 0
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto aW
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	K = aR
	L = 0
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K != 0 {
		goto aY
	}
	if J != L {
		c = d
		goto a
	}
	v = aQ
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto r
	}
	w = aR
	N = 0
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 0
	if base.B2i32(w == aS)|N&1 == aS {
		goto a1
	}
	if N&1 == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(b, uint32(v)))
	v = bw
	goto aZ
ax:
	e = 1
	goto m
ay:
	e = 0
	goto m
az:
	e = 0
	goto m
aB:
	e = 0
	goto m
aC:
	bf = *(*int32)(unsafe.Add(b, uint32(aF)+12))
	r = bf
	goto aD
aE:
	bg = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	s = bg
	goto aF
aG:
	f = 1
	goto n
aH:
	f = 0
	goto n
aI:
	f = 0
	goto n
aK:
	f = 0
	goto n
aL:
	bi = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = bi
	goto aM
aN:
	bj = *(*int32)(unsafe.Add(b, uint32(aL)+8))
	aM = bj
	goto aO
aQ:
	bl = *(*int32)(unsafe.Add(b, uint32(D)+24))
	D = bl
	E = E + 1
	goto aP
aS:
	bm = *(*int32)(unsafe.Add(b, uint32(F)+24))
	F = bm
	G = G + 1
	goto aR
aU:
	u = aO
	H = 0
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 0
	if base.B2i32(u == aP)|H&1 == aP {
		goto a3
	}
	if H&1 == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(t)+24))
	t = bq
	goto aT
a3:
	m.StepsLeft = a - 1
	bn = Fn7295(m, t, u, l2)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		bp = *(*int32)(unsafe.Add(b, uint32(u)+24))
		u = bp
		H = bn
		goto a2
	}
b:
	m.StepsLeft = a
	return 0
r:
	bx = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	bz = Fn7326(m, bx, by, l2)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = a
	return bz
aW:
	br = *(*int32)(unsafe.Add(b, uint32(I)))
	I = br
	J = J + 1
	goto aV
aY:
	bs = *(*int32)(unsafe.Add(b, uint32(K)))
	K = bs
	L = L + 1
	goto aX
a1:
	m.StepsLeft = a - 1
	bt = Fn7295(m, v, w, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(b, uint32(w)))
	w = bv
	N = bt
	goto a0
ai:
	g = 1
	goto j
aj:
	g = 0
	goto j
ak:
	g = 0
	goto j
am:
	g = 0
	goto j
an:
	h = 1
	goto k
ao:
	h = 0
	goto k
ap:
	h = 0
	goto k
ar:
	h = 0
	goto k
as:
	i = 1
	goto l
at:
	i = 0
	goto l
au:
	i = 0
	goto l
aw:
	i = 0
	goto l
ad:
	j = 1
	goto i
ae:
	j = 0
	goto i
af:
	j = 0
	goto i
ah:
	j = 0
	goto i
O:
	k = 1
	goto f
P:
	k = 0
	goto f
Q:
	k = 0
	goto f
S:
	k = 0
	goto f
T:
	l = 1
	goto g
U:
	l = 0
	goto g
V:
	l = 0
	goto g
X:
	l = 0
	goto g
Y:
	n = 1
	goto h
Z:
	n = 0
	goto h
aa:
	n = 0
	goto h
ac:
	n = 0
	goto h
J:
	o = 1
	goto e
K:
	o = 0
	goto e
L:
	o = 0
	goto e
N:
	o = 0
	goto e
E:
	p = 1
	goto d
F:
	p = 0
	goto d
G:
	p = 0
	goto d
I:
	p = 0
	goto d
z:
	q = 1
	goto c
A:
	q = 0
	goto c
B:
	q = 0
	goto c
D:
	q = 0
	goto c
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, c, n, f, g, o, h, i, d, l, p, q, r, s, j int32
	k = 0
	e = l0
	c = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	f = l1
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto e
	}
	if c != g {
		j = k
		goto a
	}
	h = l0
	i = l1
	d = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.B2i32(d == 0)
	if d == 0 {
		j = l
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn7295(m, h, i, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if p == 0 {
		j = l
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+24))
	s = *(*int32)(unsafe.Add(b, uint32(h)+24))
	h = s
	i = r
	d = d - 1
	goto f
a:
	m.StepsLeft = a
	return j
c:
	n = *(*int32)(unsafe.Add(b, uint32(e)+24))
	e = n
	c = c + 1
	goto b
e:
	o = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = o
	g = g + 1
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn7381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, c, ah, ai, aj, d, q, A, ak, al, am, j, B, k, an int32
	var C, l, D, ao, ap, aq, E, ar, F, G, as, g, at, au, r, av int32
	var H, aw, ax, ay, s, I, J, K, L, az, aA, aB, h, aC, N, aD int32
	var t, u, O, P, Q, v, R, S, w, T, x, y, U, aE, V, n int32
	var W, aF, aG, X, aH, aI, aJ, aK, Y, Z, aa, aL, ab, aM, aN, ac int32
	var z, o, p, e, f, aO, aP, aQ, aR, aS, aT, aU, ad, ae, af, aV int32
	var aW, aX int32
	i = 0
	ag = m.G0
	c = ag - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	m.StepsLeft = b - 1
	ai = Fn709(m, ah, 8627868, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = d - 16
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if A == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B == 0 {
		goto g
	}
	k = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if an == 1 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if C != 0 {
		k = C
		goto l
	}
g:
	l = 0
n:
	if l == 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	E = Fn7639(m, ap, aq, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if E != 0 {
		goto q
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	g = Fn5411(m, j, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		e = G
		f = g
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av == 0 {
		e = G
		f = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if H == 0 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if aw != 2 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	I = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	J = 0
	if J < I {
		goto t
	}
	K = J
u:
	L = K
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aA = Fn6520(m, ay+8, s, L, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = 0
	p = aA
d:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = p
	e = o
	f = g
c:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn7586(m, f, l1, q)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
e:
	o = 0
	p = z
	goto d
x:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if aN&255 != 2 {
		goto y
	}
	ac = E
z:
	e = ac
	f = i
	goto c
i:
	ab = 0
	m.StepsLeft = b - 1
	Fn10345(m, ab, 2, 8418409, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	l = k
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if D == 0 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if ao != 2 {
		goto i
	}
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if F != 0 {
		goto x
	}
	e = 14
	f = i
	goto c
r:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	h = Fn5466(m, l, r+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aD == 5 {
		goto A
	}
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = 8509289
	if w == T {
		goto C
	}
	if w == 0 {
		goto D
	}
	x = w
	y = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if U != aE {
		goto F
	}
	V = 1
	if U != 0 {
		x = x + V
		y = y + V
		goto E
	}
	n = 1
f:
	if n == 0 {
		goto G
	}
H:
	if h != 0 {
		z = h
		goto e
	}
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	X = Fn5389(m, W, aF+16, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6151(m, j, X)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = W
	p = X
	goto d
s:
	L = 0
	goto v
t:
	K = I
	goto u
G:
	if h != 0 {
		goto I
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y != 0 {
		goto K
	}
	Z = 8419624
L:
	m.StepsLeft = b - 1
	aa = Fn7642(m, l, aK+16, Z)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aa != 0 {
		z = aa
		goto e
	}
	o = 14
	p = 0
	goto d
A:
	t = N + 16
	u = 8443007
	O = 5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P == Q {
		goto N
	}
	S = P - Q
O:
	if S == 0 {
		goto H
	}
	goto B
N:
	v = 1
	R = O - v
	if R != 0 {
		t = t + v
		u = u + v
		O = R
		goto M
	}
	S = 0
	goto O
C:
	n = 1
	goto f
D:
	n = 0
	goto f
F:
	n = 0
	goto f
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ != 0 {
		z = h
		goto e
	}
	goto J
K:
	Z = Y
	goto L
y:
	ac = 14
	goto z
w:
	m.StepsLeft = b - 1
	Fn5399(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if ad != 0 {
		goto P
	}
j:
	af = 10786296
Q:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, e, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae != 0 {
		af = ae
		goto Q
	}
	goto j
	goto j
}
func Fn7471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Z, c, z, aa, A, ab, n, ac, B, C, ad, D, o, E, ae int32
	var af, f, p, ag, F, G, ah, H, q, I, ai, aj, r, J, ak, al int32
	var t, K, L, am, u, v, N, O, P, w, Q, R, an, ao, S, ap int32
	var s, aq, g, ar, as, T, at, d, au, av, U, aw, x, ax, y, ay int32
	var az, aA, aB, V, aC, W, X, h, i, j, k, l, aD int32
	var aE, Y int64
	_ = az
	e = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if aa != 3 {
		goto h
	}
	n = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 6 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != 0 {
		o = D
		goto d
	}
	f = 0
j:
	p = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag != 6 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H != 0 {
		q = H
		goto e
	}
	r = 0
l:
	J = l0 + 80
	m.StepsLeft = b - 1
	ak = Fn707(m, J, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != 20 {
		goto f
	}
	u = f + 16
	v = 8518976
	N = 20
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto o
	}
	R = O - P
p:
	if R != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8632051, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, h, k, i, l, j)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
h:
	A = 3
	m.StepsLeft = b - 1
	Fn671(m, A, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		h = 1
		i = e
		j = e
		k = e
		l = e
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	h = 9
	i = 0
	j = W
	k = X
	l = 16
	goto b
d:
	E = 16
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	af = Fn10596(m, o+E)
	a = m.M
	b = m.StepsLeft
	if ae == af {
		f = o
		goto j
	}
	h = 9
	i = e
	j = n
	k = 1
	l = E
	goto b
i:
	B = 1
	m.StepsLeft = b - 1
	C = Fn689(m, n, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if C != 0 {
		o = C
		goto d
	}
	W = n
	X = B
	goto g
e:
	I = 16
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	aj = Fn10596(m, q+I)
	a = m.M
	b = m.StepsLeft
	if ai == aj {
		r = q
		goto l
	}
	h = 9
	i = 0
	j = p
	k = 2
	l = I
	goto b
k:
	F = 2
	m.StepsLeft = b - 1
	G = Fn689(m, p, F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		W = p
		X = F
		goto g
	}
	q = G
	goto e
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto q
	}
	K = 9
r:
	if t != 0 {
		goto s
	}
	L = 12
t:
	h = K
	i = t
	j = J
	k = 3
	l = L
	goto b
q:
	K = 2
	goto r
s:
	L = 0
	goto t
f:
	S = 16
	ap = *(*int32)(unsafe.Add(a, uint32(z-S)))
	s = c + 12
	aq = m.G0
	g = aq - S
	m.G0 = g
	m.StepsLeft = b - 1
	ar = Fn7448(m, r, 1, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto u
	}
	V = -1
v:
	m.G0 = g + 16
	if V == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn708(m, s)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
o:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto n
	}
	R = 0
	goto p
u:
	m.StepsLeft = b - 1
	T = Fn7447(m, z-40, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	aE = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	Y = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	if base.I32_wrap_i64(Y) == 12716880 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto y
	}
z:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	m.StepsLeft = b - 1
	az = Fn4537(m, T, r, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7472(m, ap, f, r)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = 2
	V = 0
	goto v
w:
	m.StepsLeft = b - 1
	U = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.MemoryCopy(m, U, int32(12716880), int32(156))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, _consts[147])) = 0
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
	goto B
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, L, e, h, n, N, O, P, Q, y, R, S, T, U, V, z int32
	var o, d, W, X, c, A, Y, Z, aa, ab, B, C, ac, ad, p, q int32
	var ae, D, r, E, i, j, af, F, ag, ah, G, s, H, t, f, ai int32
	var aj, ak, al, k, l, u, am, an, ao, ap, I, aq, ar, as, at, g int32
	var au, av, aw, ax, J, ay, az, v, w, K, aA, aB, aC, aD, aE, aF int32
	_, _ = ac, aD
	x = 0
	L = m.G0
	e = L - 32
	m.G0 = e
	if l1 == x {
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = x
	o = U
	d = V
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W&4 != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = X
	A = d + 24
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y == 0 {
		goto c
	}
	if c == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto p
	}
	p = C
q:
	q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q+(ae|p)<<2)))
	if D == -1 {
		goto d
	}
	r = D + q
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E == c {
		t = r
		goto e
	}
	i = r
	j = E
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(af != p) != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != ag {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn10583(m, j+16, c+16, F)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		t = i
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == -1 {
		goto d
	}
	s = G + q
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H != c {
		i = s
		j = H
		goto r
	}
	t = s
e:
	f = t
s:
	if f == 0 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 10 {
		goto u
	}
	k = f
v:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u&255 == 7 {
		goto w
	}
	if u&65280 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	I = u
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aq - 4 {
	case 0:
		goto A
	default:
	case 3:
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn4660(m, d, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = as
B:
	if base.B2i32(g == 1024)|base.B2i32(uint32(g-512) < 12)|base.B2i32(uint32(g-256) < 22) == 0 {
		goto C
	}
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch av - 4 {
	case 0:
		goto D
	default:
	case 3:
		goto g
	}
	J = 0
	m.StepsLeft = b - 1
	ay = Fn4660(m, d, J)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = J
	w = ay
i:
	K = e + 16
	m.StepsLeft = b - 1
	Fn7693(m, K, -1, v, w, 33554432, 2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	if aB != 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	aD = Fn4537(m, aC, c, K)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	z = c
	o = o - 1
	d = A
	goto k
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&255 == 7 {
		goto F
	}
	if n&65280 != 0 {
		goto G
	}
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	y = n
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y
	m.StepsLeft = b - 1
	Fn7693(m, l3, -1, 0, l2, 16777216, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
F:
	m.StepsLeft = b - 1
	N = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = N
		y = 775
		goto I
	}
a:
	m.StepsLeft = b
	return
G:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto H
E:
	m.StepsLeft = b - 1
	Fn4647(m, e+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	c = z
	A = d + 16
	goto m
n:
	m.StepsLeft = b - 1
	Fn678(m, 2, 8428483, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8428369, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	ac = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = ad
	goto q
d:
	f = 0
	goto s
t:
	if l4 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn722(m, l3, c+16, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
u:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	k = al + 8
	goto v
w:
	m.StepsLeft = b - 1
	am = Fn4533(m, l)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	I = 775
	goto z
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	goto y
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0
	w = ax
	goto i
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	w = 0
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ar
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8604387, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7810(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aj, h, q, e, r, ak, i, al, s, am, an, t, ao, ap, u, aq int32
	var ar, v, w, x, y, z, j, as, at, A, B, au, n, o, C, D int32
	var f, E, av, k, aw, F, ax, ay, G, H, az, aA, I, aB, aC, J int32
	var K, L, N, l, aD, aE, O, p, P, Q, R, c, S, aF, d, aG int32
	var T, aH, aI, U, V, aJ, aK, W, aL, aM, X, aN, aO, Y, aP, aQ int32
	var Z, aR, aS, aa, aT, aU, ab, ac, ad, ae, g, aV, af, aW, ag, ah int32
	var aX, aY, ai int32
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aj {
	case 0:
		goto b
	default:
	case 4:
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch au - 8 {
	case 0:
		goto d
	default:
		goto a
	case 8:
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	q = h & 3
	if 4 <= uint32(h) {
		goto f
	}
	y = l1
g:
	z = q
	j = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	at = as ^ -1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(at)
	A = 1
	B = z - A
	if B != 0 {
		z = B
		j = j + A
		goto h
	}
	goto a
f:
	e = l1
	r = h & -4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = -1
	al = ak ^ i
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	s = e + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	an = am ^ i
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(an)
	t = e + 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = ao ^ i
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ap)
	u = e + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ar = aq ^ i
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ar)
	v = 4
	w = e + v
	x = r - v
	if x != 0 {
		e = w
		r = x
		goto i
	}
	if q == 0 {
		goto a
	}
	y = w
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto a
	}
	P = 1
	Q = int32(uint32(p-P)>>2) + P
	R = Q & 3
	if 13 <= uint32(p) {
		goto j
	}
	ad = l1
k:
	ae = R
	g = ad
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	af = -1
	aW = aV ^ af
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aW)
	ag = 1
	ah = g + ag
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aY = aX ^ af
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aY)
	ai = ae - ag
	if ai != 0 {
		ae = ai
		g = g + 4
		goto l
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto a
	}
	o = 1
	C = int32(uint32(n-o)>>(uint(o)%32)) + o
	D = C & 3
	if 7 <= uint32(n) {
		goto m
	}
	L = l1
n:
	N = D
	l = L
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aE = aD ^ -1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aE)
	O = N - 1
	if O != 0 {
		N = O
		l = l + 2
		goto o
	}
	goto a
m:
	f = l1
	E = C & -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = -1
	aw = av ^ k
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aw)
	F = f + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ay = ax ^ k
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ay)
	G = 4
	H = f + G
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aA = az ^ k
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aA)
	I = f + 6
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aC = aB ^ k
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aC)
	J = f + 8
	K = E - G
	if K != 0 {
		f = J
		E = K
		goto p
	}
	if D == 0 {
		goto a
	}
	L = J
	goto n
j:
	c = l1
	S = Q & 2147483644
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = -1
	aG = aF ^ d
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	T = c + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aI = aH ^ d
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	U = 4
	V = c + U
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aK = aJ ^ d
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aK)
	W = c + 5
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aM = aL ^ d
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aM)
	X = c + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aO = aN ^ d
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aO)
	Y = c + 9
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aQ = aP ^ d
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aQ)
	Z = c + 12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aS = aR ^ d
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aS)
	aa = c + 13
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aU = aT ^ d
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aU)
	ab = c + 16
	ac = S - U
	if ac != 0 {
		c = ab
		S = ac
		goto q
	}
	if R == 0 {
		goto a
	}
	ad = ab
	goto k
}
func Fn7815(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, W, s, e, c, d, ah, ai, t, aj, u, v, w, X, Y, ak int32
	var Z, x, y, z, al, f, A, aa, g, B, ab, C, D, h, E, ac int32
	var am, i, F, G, H, I, J, K, an, j, ao, k, ap, l, L, ad int32
	var n, N, o, O, P, Q, R, S, p, aq, q, ar, r, T, ae, af int32
	var as, U, at, ag int32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if V == 0 {
	} else {
		W = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		if base.B2i32(W<<(uint(s)%32) <= V)|base.B2i32(base.I32_popcnt(s) != W) != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
			c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			d = e + c
			ah = *(*int32)(unsafe.Add(a, uint32(l1)))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
			t = (0 - ah*ai) & 7
			switch base.I32_ctz(s) {
			case 0:
				if c == 0 {
				} else {
					as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if int32(uint32(as)>>(uint(t)%32)) != 0 {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
					} else {
					}
					if c < 2 {
					} else {
						U = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
							if at != 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
							} else {
							}
							ag = U - 1
							if uint32(e) < uint32(ag) {
								U = ag
								continue
							}
							break
							break
						}
					}
				}
			case 1:
				if c == 0 {
				} else {
					am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					i = int32(uint32(am) >> (uint(t) % 32))
					F = int32(uint32(i) >> 6)
					G = 3
					H = int32(uint32(i)>>4) & G
					I = int32(uint32(i)>>2) & G
					J = i & G
					K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					an = base.B2i32(K < J)
					if K < J {
						j = J
					} else {
						j = K
					}
					ao = base.B2i32(uint32(j) < uint32(I))
					if uint32(j) < uint32(I) {
						k = I
					} else {
						k = j
					}
					ap = base.B2i32(uint32(k) < uint32(H))
					if uint32(k) < uint32(H) {
						l = H
					} else {
						l = k
					}
					if uint32(l) < uint32(F) {
						L = F
					} else {
						L = l
					}
					ad = 0
					if base.B2i32(ap|(ao|an) == ad)&base.B2i32(uint32(F) <= uint32(l)) == ad {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = L
					} else {
					}
					if c < 2 {
					} else {
						n = L
						N = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
							O = int32(uint32(o) >> 6)
							P = 3
							Q = int32(uint32(o)>>4) & P
							R = int32(uint32(o)>>2) & P
							S = o & P
							if n < S {
								p = S
							} else {
								p = n
							}
							aq = base.B2i32(uint32(p) < uint32(R))
							if uint32(p) < uint32(R) {
								q = R
							} else {
								q = p
							}
							ar = base.B2i32(uint32(q) < uint32(Q))
							if uint32(q) < uint32(Q) {
								r = Q
							} else {
								r = q
							}
							if uint32(r) < uint32(O) {
								T = O
							} else {
								T = r
							}
							ae = 0
							if base.B2i32(ar|(base.B2i32(uint32(n) < uint32(S))|aq) == ae)&base.B2i32(uint32(O) <= uint32(r)) == ae {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = T
							} else {
							}
							af = N - 1
							if uint32(e) < uint32(af) {
								n = T
								N = af
								continue
							}
							break
							break
						}
					}
				}
			case 2:
				if c == 0 {
				} else {
					ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					Z = int32(uint32(ak) >> (uint(t) % 32))
					x = int32(uint32(Z) >> 4)
					y = Z & 15
					z = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					al = base.B2i32(z < y)
					if z < y {
						f = y
					} else {
						f = z
					}
					if uint32(f) < uint32(x) {
						A = x
					} else {
						A = f
					}
					aa = 0
					if base.B2i32(al == aa)&base.B2i32(uint32(x) <= uint32(f)) == aa {
						*(*int32)(unsafe.Add(a, uint32(l0)+428)) = A
					} else {
					}
					if c < 2 {
					} else {
						g = A
						B = d - 1
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
							C = int32(uint32(ab) >> 4)
							D = ab & 15
							if g < D {
								h = D
							} else {
								h = g
							}
							if uint32(h) < uint32(C) {
								E = C
							} else {
								E = h
							}
							if base.B2i32(uint32(C) <= uint32(h))&base.B2i32(uint32(D) <= uint32(g)) == 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+428)) = E
							} else {
							}
							ac = B - 1
							if uint32(e) < uint32(ac) {
								g = E
								B = ac
								continue
							}
							break
							break
						}
					}
				}
			case 3:
				if c == 0 {
				} else {
					aj = *(*int32)(unsafe.Add(a, uint32(l0)+428))
					u = d
					v = aj
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						if v < w {
							*(*int32)(unsafe.Add(a, uint32(l0)+428)) = w
							X = w
						} else {
							X = v
						}
						Y = u - 1
						if uint32(e) < uint32(Y) {
							u = Y
							v = X
							continue
						}
						break
						break
					}
				}
			default:
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn7850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, I, j, p, q, k, r, J, K, d, s, L, N, t, O, P int32
	var Q, u, v, e, c, l, R, S, f, T, g, U, w, x, V, y int32
	var W, X, Y, z, A, n, Z, B, aa, ab, ac, ad, ae, h, C, i int32
	var D, af, E, ag, ah, ai, aj, ak, al, F, am, G, H, an, ao, ap int32
	var aq int32
	_ = L
	o = 0
	I = m.G0
	j = I - 1024
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l1
	if l1 != 0 {
		goto d
	}
	p = o
e:
	q = l0 + 232
	k = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if J == r {
		goto g
	}
	z = r
h:
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = j
	A = 1024
	n = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	B = 0
	if (base.B2i32(Z == B)|z)&1 == B {
		goto k
	}
l:
	m.StepsLeft = b - 1
	ad = Fn2093(m, q, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	if l1 != 0 {
		goto n
	}
	i = n - C + 1024
o:
	if h != 0 {
		goto p
	}
	if i != 0 {
		k = i
		goto f
	}
b:
	m.G0 = j + 1024
	m.StepsLeft = b
	return
d:
	p = l2
	goto e
q:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8609967)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn7791(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn7791(m, l0, 8393314)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	d = K
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto u
	}
	s = 0
	m.StepsLeft = b - 1
	L = Fn7840(m, l0, s, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn7838(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = t
	P = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if P == 1229209940 {
		d = t
		goto t
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8609967)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(u) < uint32(v) {
		goto v
	}
	e = v
w:
	if uint32(e) < uint32(d) {
		goto x
	}
	c = d
y:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if l != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	f = Fn7782(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	if c != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = f
	g = f
D:
	m.StepsLeft = b - 1
	Fn7833(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	x = 768
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if V&32 != 0 {
		goto E
	}
	y = base.B2i32(w&2048 == 0)
F:
	if y == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	X = Fn2088(m, W, g, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = Y - c
	z = base.B2i32(e == 0)
	goto h
a:
	m.StepsLeft = b
	return
v:
	e = u
	goto w
x:
	c = e
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(c) <= uint32(R) {
		g = l
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn7779(m, l0, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto A
B:
	base.MemoryFill(m, f, int32(0), c)
	goto C
E:
	y = base.B2i32(w&x != x)
	goto F
i:
	A = k
	n = 0
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if !(ab < 0) {
		ac = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(ac)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8691479
	h = -3
	goto m
n:
	i = C + n
	goto o
p:
	if h == 1 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if al == 0 {
		goto H
	}
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if l1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = D
	af = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	E = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = af | E
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ag | E
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if ah == D {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8610252)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
L:
	if i == 0 {
		goto b
	}
	if l1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8609989)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if ai == 0 {
		goto L
	}
	goto K
H:
	F = h + 7
	if uint32(F) <= 9 {
		goto M
	}
	G = 8564267
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = G
	goto I
M:
	am = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[148])))
	G = am
	goto N
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, F, t, u, G, v, H, I, w, J, K, L, d, N, e int32
	var j, O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p int32
	var Y, Z, q, aa, ab, r, x, i, y, z, A, B, C, s, f, ac int32
	var ad, ae, af, ag, ah, ai, aj, g, h, ak, al, am, D int32
	E = m.G0
	b = E - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	w = 0
	m.StepsLeft = c - 1
	J = Fn7840(m, l0, w, w)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	D = 0
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return D
d:
	m.StepsLeft = c - 1
	Fn7833(m, l0, b, 24)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto h
	}
	v = base.B2i32(t&2048 == 0)
i:
	if v == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	I = Fn2088(m, H, b, 24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
j:
	goto e
a:
	m.StepsLeft = c
	return 0
h:
	v = base.B2i32(t&u != u)
	goto i
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	d = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	e = 9
	j = L<<(uint(d)%32) | N<<(uint(e)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	k = O<<(uint(d)%32) | P<<(uint(e)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = Q<<(uint(d)%32) | R<<(uint(e)%32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = S<<(uint(d)%32) | T<<(uint(e)%32)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	o = U<<(uint(d)%32) | V<<(uint(e)%32)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	p = W<<(uint(d)%32) | X<<(uint(e)%32)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = Y<<(uint(d)%32) | Z<<(uint(e)%32)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	r = aa<<(uint(d)%32) | ab<<(uint(e)%32)
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = 16711935
	y = 8
	z = 24
	A = base.I32_rotr(x&i, y) | base.I32_rotr(x, z)&i
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = base.I32_rotr(B&i, y) | base.I32_rotr(B, z)&i
	s = 0
	if base.B2i32(l0 == s)|base.B2i32(l1 == s) == s {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = l
	D = 3
	goto g
k:
	f = 1
	ac = int32(uint32(r) >> (uint(f) % 32))
	ad = int32(uint32(q) >> (uint(f) % 32))
	ae = int32(uint32(p) >> (uint(f) % 32))
	af = int32(uint32(o) >> (uint(f) % 32))
	ag = int32(uint32(n) >> (uint(f) % 32))
	ah = int32(uint32(l) >> (uint(f) % 32))
	if uint32(j-131072) < 4294836223 {
		goto c
	}
	ai = int32(uint32(j) >> 1)
	if uint32(k-131072) < 4294836223 {
		goto c
	}
	aj = int32(uint32(k) >> 1)
	g = 131072
	h = -131073
	if base.B2i32(uint32(l-g) < uint32(h))|base.B2i32(uint32(n-g) < uint32(h))|base.B2i32(uint32(o-g) < uint32(h))|base.B2i32(uint32(p-g) < uint32(h))|base.B2i32(uint32(q-g) < uint32(h))|base.B2i32(uint32(r-g) < uint32(h)) == 0 {
		goto m
	}
c:
	m.StepsLeft = c - 1
	Fn7796(m, l0, 8560747)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	goto l
m:
	if !(A|C < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = C
		*(*int32)(unsafe.Add(a, uint32(l1)+80)) = A
		*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(aj)
		*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(ai)
		*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(ac)
		*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(ad)
		*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(ae)
		*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(af)
		*(*uint16)(unsafe.Add(a, uint32(l1)+66)) = uint16(ag)
		*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(ah)
		am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am | 524288
		goto b
	}
	m.StepsLeft = c - 1
	Fn7796(m, l0, 8420342)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var S, b, T, U, w, z, j, k, A, e, f, B, x, C, g, D int32
	var y, E, d int32
	var l, V, W int64
	var F, G, X, H, Y, I, Z, aa, ab, ac, J, K, n, o, p, q float64
	var r, L, s, N, O, P, h, i, t, u, Q, v, R float64
	S = m.G0
	b = S - 80
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = F
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = base.F64_convert_i32_s(U)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = G
	w = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		z = w + 16
		if z == 80 {
			break
		}
		j = b + 16 + w
		V = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
		W = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(b))) = W
		X = *(*float64)(unsafe.Add(a, uint32(l1)+32))
		H = *(*float64)(unsafe.Add(a, uint32(b)))
		Y = *(*float64)(unsafe.Add(a, uint32(l1)))
		I = *(*float64)(unsafe.Add(a, uint32(b)+8))
		Z = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(X, base.F64_add(base.F64_mul(H, Y), base.F64_mul(I, Z)))
		aa = *(*float64)(unsafe.Add(a, uint32(l1)+40))
		ab = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		ac = *(*float64)(unsafe.Add(a, uint32(l1)+24))
		*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(aa, base.F64_add(base.F64_mul(H, ab), base.F64_mul(I, ac)))
		w = z
		continue
		break
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+16))
	K = *(*float64)(unsafe.Add(a, uint32(b)+24))
	k = 0
	n = J
	o = J
	p = K
	q = K
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if k != 48 {
			A = b + 16 + k
			r = *(*float64)(unsafe.Add(a, uint32(A+24)))
			if base.F64_lt(q, r) != 0 {
				L = r
			} else {
				L = q
			}
			s = *(*float64)(unsafe.Add(a, uint32(A+16)))
			if base.F64_lt(n, s) != 0 {
				N = s
			} else {
				N = n
			}
			if base.F64_gt(p, r) != 0 {
				O = r
			} else {
				O = p
			}
			if base.F64_gt(o, s) != 0 {
				P = s
			} else {
				P = o
			}
			k = k + 16
			n = N
			o = P
			p = O
			q = L
			continue
		}
		break
		break
	}
	e = 0
	h = base.F64_floor(o)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		d = e
	} else {
		i = base.F64_floor(p)
		if 9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
			d = e
		} else {
			t = base.F64_sub(base.F64_ceil(n), h)
			if 9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
				d = e
			} else {
				u = base.F64_sub(base.F64_ceil(q), i)
				Q = float64(-2.147483648e+09)
				v = float64(2.147483647e+09)
				R = float64(0)
				if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(u)&9223372036854775807))|base.F64_lt(h, Q)|(base.F64_lt(i, Q)|base.F64_gt(h, v))|(base.F64_lt(t, R)|base.F64_gt(i, v)|(base.F64_lt(u, R)|base.F64_gt(t, v)))|base.F64_gt(u, v) != 0 {
					d = e
				} else {
					f = base.I32_trunc_sat_f64_s(h)
					B = 0
					x = base.I32_trunc_sat_f64_s(t)
					C = 2147483647
					if base.B2i32(f < B)&base.B2i32(f+C < x)|base.B2i32(f^C < x)&base.B2i32(B < f) != 0 {
						d = e
					} else {
						g = base.I32_trunc_sat_f64_s(i)
						D = 0
						y = base.I32_trunc_sat_f64_s(u)
						E = 2147483647
						if base.B2i32(g < D)&base.B2i32(g+E < y)|base.B2i32(g^E < y)&base.B2i32(D < g) != 0 {
							d = e
						} else {
							*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
							*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
							*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
							*(*int32)(unsafe.Add(a, uint32(l2))) = f
							d = 1
						}
					}
				}
			}
		}
	}
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn8062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, c, ac, H, ad, n, e, ae, af, o, ag, I, J, t, u int32
	var K, L, ah, ai, N, p, O, q, P, aj, v, Q, ak, w, al, am int32
	var R, an, ao, x, ap, aq, S, ar, as, y, T, at, au, av, aw, z int32
	var ax, ay, U, az, aA, f, g, h, i, j, aB, A, aC, B, aD, C int32
	var aE, D, aF, aG, k, V, aH, l, W, X, Y, r, E, aI, F, Z int32
	var s, aa, G int32
	d = 0
	ab = m.G0
	c = ab - 80
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 5 {
		goto j
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[149]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 8 {
		goto k
	}
	v = e
l:
	Q = 1
	if v == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = 0
	g = Q
	h = n
	i = ak + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, j, g, i, f, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 256 <= uint32(A) {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 256 <= uint32(B) {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 256 <= uint32(C) {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 128 <= uint32(D) {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	k = *(*int32)(unsafe.Add(a, uint32(aG-40)))
	V = 0
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	if aH == V {
		goto r
	}
	G = B<<8 + A<<16 + C + D<<24
s:
	if G < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto c
j:
	H = 5
	m.StepsLeft = b - 1
	Fn671(m, H, H)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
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
	w = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 4 {
		goto u
	}
	R = 2
	m.StepsLeft = b - 1
	an = Fn696(m, w, c+76, R)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto g
	}
	f = 0
	g = R
	h = w
	i = d
	j = 9
	goto b
k:
	if e == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if o == e {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ag&1 != 0 {
		goto v
	}
	N = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(p == e)
	if p == e {
		q = O
		goto e
	}
	if p != 0 {
		N = p
		goto w
	}
	q = O
e:
	P = q
x:
	if P != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[149]))
	v = aj
	goto l
v:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto y
	}
	J = I + 1
	t = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = J - 1
	K = 0
	L = base.B2i32(u != K)
	if u == K {
		q = L
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+288))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+t)))
	if ai != e {
		J = u
		t = t + 4
		goto z
	}
	q = L
	goto e
y:
	P = 0
	goto x
m:
	f = 18
	g = Q
	h = n
	i = d
	j = 9
	goto b
g:
	x = l0 + 80
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap == 4 {
		goto A
	}
	S = 3
	m.StepsLeft = b - 1
	ar = Fn696(m, x, c+72, S)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto h
	}
	f = 0
	g = S
	h = x
	i = d
	j = 9
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	goto g
h:
	y = l0 + 96
	T = 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == T {
		goto B
	}
	m.StepsLeft = b - 1
	av = Fn696(m, y, c+68, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto i
	}
	f = 0
	g = T
	h = y
	i = d
	j = 9
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aq
	goto h
i:
	z = l0 + 112
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax == 4 {
		goto C
	}
	U = 5
	m.StepsLeft = b - 1
	az = Fn696(m, z, c - -64, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
	f = 0
	g = U
	h = z
	i = d
	j = 9
	goto b
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = au
	goto i
C:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ay
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 127
	m.StepsLeft = b - 1
	Fn679(m, 5, 8691698, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
r:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = 0
	if W < l {
		goto D
	}
	X = W
E:
	Y = k + 3088
	r = V
	E = Y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != X {
		goto G
	}
	if l == 256 {
		aa = -1
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l + 1
	F = l
I:
	Z = F << 2
	*(*int32)(unsafe.Add(a, uint32(Y+Z))) = 0
	s = k + Z
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(s+16))) = A
	*(*int32)(unsafe.Add(a, uint32(s+2064))) = C
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151]))) = D
	aa = F
H:
	G = aa
	goto s
D:
	X = l
	goto E
G:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if aI != 0 {
		F = r
		goto I
	}
	r = r + 1
	E = E + 4
	goto F
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, N, c, r, s, O, P, Q, R, S, T, g, U, t, V, W int32
	var u, X, Y, j, v, Z, aa, f, ab, w, ac, k, ad, l, n, x int32
	var ae, o, y, z, af, ag, h, A, ah, p, d, ai, aj, ak, B, C int32
	var D, al, am, an, ao, ap, aq, e, ar, as, E, F, G, at, au, H int32
	var av, aw, I, J, ax, ay, az, aA, aB, aC, aD, i, aE, aF, K, aG int32
	var L, aH int32
	_, _, _, _, _, _, _, _ = ab, ah, an, ap, av, ay, aA, aD
	q = 0
	N = m.G0
	c = N - 4192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = q
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 8 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 4176
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 4180
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 4172
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 4188
	m.StepsLeft = b - 1
	Q = Fn709(m, s, 8510945, c+32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = *(*int32)(unsafe.Add(a, uint32(T-40)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	if U != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn10387(m, 0, c+60)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if l2 == 8 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	if E == -1 {
		goto k
	}
	G = E
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	m.StepsLeft = b - 1
	Fn8000(m, g, e, G, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
m:
	H = 0
	m.StepsLeft = b - 1
	av = Fn10558(m, e, H, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = c - -64
	m.StepsLeft = b - 1
	J = Fn10557(m, I, 4096, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aA = Fn10545(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aD = Fn10452(m, aC+16)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 4192
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 4172
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 4188
	m.StepsLeft = b - 1
	O = Fn709(m, s, 8718439, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto g
	}
	goto b
a:
	m.StepsLeft = b
	return
i:
	L = 0
	m.StepsLeft = b - 1
	Fn10345(m, L, 2, 8555457, L)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	if t != 0 {
		goto o
	}
p:
	u = 0
	m.StepsLeft = b - 1
	Fn10345(m, u, 2, 8552240, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	j = 8607238
	v = 0
	Z = int32(*(*int8)(unsafe.Add(a, _consts[157])))
	m.StepsLeft = b - 1
	aa = Fn10582(m, 8608688, Z, 4)
	a = m.M
	b = m.StepsLeft
	if aa == v {
		goto r
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	ab = base.B2i32(f == 114)
	if f == 114 {
		goto s
	}
	w = 268435456
t:
	m.StepsLeft = b - 1
	ac = Fn10587(m, j, 43)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto u
	}
	k = w
v:
	m.StepsLeft = b - 1
	ad = Fn10587(m, j, 120)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto w
	}
	l = k
x:
	if f == 114 {
		goto y
	}
	n = l | 4096
z:
	if f == 119 {
		goto A
	}
	x = n
B:
	ae = m.G0
	o = ae - 16
	m.G0 = o
	m.StepsLeft = b - 1
	y = Fn10440(m, Y, o+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	z = -1
	if y == z {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	ag = Fn10436(m, y, af, x|base.B2i32(f == 97))
	a = m.M
	b = m.StepsLeft
	h = ag
D:
	m.G0 = o + 16
	if h < 0 {
		p = v
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn10536(m, h, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		p = A
		goto e
	}
	m.StepsLeft = b - 1
	ah = Fn10426(m, h)
	a = m.M
	b = m.StepsLeft
	p = 0
e:
	d = p
E:
	if d == 0 {
		goto F
	}
	if l2 == 8 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	if B == -1 {
		goto H
	}
	D = B
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	m.StepsLeft = b - 1
	Fn8000(m, g, d, D, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
J:
	m.StepsLeft = b - 1
	an = Fn10546(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn10545(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	V = Fn1424(m, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	d = 0
	goto E
s:
	w = 67108864
	goto t
u:
	k = 335544320
	goto v
w:
	l = k | 16384
	goto x
y:
	n = l
	goto z
A:
	x = n | 32768
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[28])) = 44
	h = z
	goto D
F:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8523958, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	Fn7994(m, g, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto J
H:
	C = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = C
	D = C
	goto I
j:
	m.StepsLeft = b - 1
	Fn7994(m, g, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
k:
	F = 128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = F
	G = F
	goto l
n:
	m.StepsLeft = b - 1
	ay = Fn10341(m, I, J)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8162(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, J, c, K, v, L, g, d, N, O, h, P, w, x, s, t int32
	var y, z, Q, R, A, i, B, j, C, S, u, D, T, f, U, k int32
	var l, n, o, p, V, W, X, Y, E, Z, aa, ab, F, ac, ad, ae int32
	var G, af, ag, ah, H, ai, aj, q, ak, al, am, an, r, ao, ap, aq int32
	var ar, I, as, at, au, av, aw, ax int32
	e = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != 2 {
		goto h
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(b, _consts[149]))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 8 {
		goto i
	}
	u = d
j:
	D = 1
	if u == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(b, uint32(u)+4))
	k = 0
	l = g
	n = D
	o = T + 16
	p = 3
c:
	m.StepsLeft = a - 1
	Fn672(m, p, n, o, k, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
l:
	W = *(*int32)(unsafe.Add(b, uint32(g)))
	X = *(*int32)(unsafe.Add(b, uint32(W-40)))
	Y = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	E = Fn4501(m, Y, 8399585, 1)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8396334, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	v = 2
	m.StepsLeft = a - 1
	Fn671(m, v, v)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		k = 0
		l = e
		n = e
		o = e
		p = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if U == 7 {
		goto l
	}
	k = 6
	l = f
	n = 2
	o = e
	p = 9
	goto c
i:
	if d == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(g)))
	h = *(*int32)(unsafe.Add(b, uint32(O)+16))
	if h == d {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if P&1 != 0 {
		goto n
	}
	A = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = base.B2i32(i == d)
	if i == d {
		j = B
		goto e
	}
	if i != 0 {
		A = i
		goto o
	}
	j = B
e:
	C = j
p:
	if C != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, _consts[149]))
	u = S
	goto j
n:
	w = *(*int32)(unsafe.Add(b, uint32(h)+272))
	if w == 0 {
		goto q
	}
	x = w + 1
	s = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = x - 1
	y = 0
	z = base.B2i32(t != y)
	if t == y {
		j = z
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+s)))
	if R != d {
		x = t
		s = s + 4
		goto r
	}
	j = z
	goto e
q:
	C = 0
	goto p
k:
	k = 18
	l = g
	n = D
	o = e
	p = 9
	goto c
s:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8396355, 0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8396380, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8396314, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Z = Fn8163(m, E, 8399585, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	F = Fn4501(m, ab, 8398554, 1)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	ac = Fn8163(m, F, 8398554, c+4)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	G = Fn4501(m, ae, 8518958, 5)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	af = Fn8163(m, G, 8518958, c+8)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	H = Fn4501(m, ah, 8421415, 6)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	ai = Fn8163(m, H, 8421415, c+12)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < q {
		goto v
	}
	if 0 <= q {
		goto f
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)))
	if -2147483648-q <= am {
		goto f
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8428728, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < r {
		goto w
	}
	if 0 <= r {
		goto g
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if -2147483648-r <= aq {
		goto g
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8428656, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
v:
	ak = *(*int32)(unsafe.Add(b, uint32(c)))
	if ak <= q^2147483647 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8428693, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	I = Fn8036(m, X, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if I == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn8038(m, l1, I)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
w:
	ao = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if ao <= r^2147483647 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn679(m, 2, 8428620, 0)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn8191(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, g, h, o, i, q, j, D int32
	var E, F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T int64
	var k, r, p, s, l, t, u, v, w, x, e, y, n, z, f, A int64
	var W, X, U, Y, Z, B, C, aa int64
	V = m.G0
	c = V - 768
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = -128
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			d = *(*int64)(unsafe.Add(a, uint32(l1+g+128)))
			N = 56
			O = 65280
			P = 40
			Q = 16711680
			R = 24
			S = 4278190080
			T = 8
			*(*int64)(unsafe.Add(a, uint32(g+c+768))) = d<<(uint(N)%64) | d&O<<(uint(P)%64) | (d&Q<<(uint(R)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(R)%64))&Q | (int64(uint64(d)>>(uint(P)%64))&O | int64(uint64(d)>>(uint(N)%64))))
			g = g + 8
			continue
		}
		break
		break
	}
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 128 {
			break
		}
		aa = *(*int64)(unsafe.Add(a, uint32(c+640+h)))
		*(*int64)(unsafe.Add(a, uint32(h+c))) = aa
		h = h + 8
		continue
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o == 512 {
			break
		}
		j = o + c
		Y = *(*int64)(unsafe.Add(a, uint32(j)))
		Z = *(*int64)(unsafe.Add(a, uint32(j+72)))
		B = *(*int64)(unsafe.Add(a, uint32(j+112)))
		D = 8
		C = *(*int64)(unsafe.Add(a, uint32(j+D)))
		*(*int64)(unsafe.Add(a, uint32(j+128))) = Y + (Z + (base.I64_rotl(B, int64(45)) ^ base.I64_rotl(B, int64(3)) ^ int64(uint64(B)>>6))) + (base.I64_rotl(C, int64(63)) ^ base.I64_rotl(C, int64(56)) ^ int64(uint64(C)>>7))
		o = o + D
		continue
		break
	}
	q = 0
	r = K
	s = G
	t = F
	v = I
	x = E
	y = L
	z = J
	A = H
	i = q
	k = r
	p = s
	l = t
	u = v
	w = x
	e = y
	n = z
	f = A
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 640 {
			W = *(*int64)(unsafe.Add(a, uint32(i+c)))
			X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
			U = W + (X + (w + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + ((p^l)&f ^ l)))
			q = i + 8
			r = e
			s = f
			t = p
			v = n
			x = l
			y = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (k&n ^ e&(k^n)) + U
			z = k
			A = U + u
			i = q
			k = r
			p = s
			l = t
			u = v
			w = x
			e = y
			n = z
			f = A
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = w + E
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l + F
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f + H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u + I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k + K
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + L
	base.MemoryFill(m, c+640, int32(0), int32(128))
	m.G0 = c + 768
	m.StepsLeft = b
	return
}
func Fn8300(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, s, t, u, v, e, f, c, g, P, w, h, Q, x, R, y int64
	var i, S, z, A, d, B, C, D, E, F, G, H int64
	var k, I, l, n, J, o, p, K, L, N, q, r, O int32
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(j) {
		s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		e = -4417276706812531889
		f = 31
		c = -7046029288634856825
		g = 8796714831421723037
		w = ((((base.I64_rotl(s, int64(7))+base.I64_rotl(t, int64(1))+base.I64_rotl(u, int64(12))+base.I64_rotl(v, int64(18))^base.I64_rotl(t*e, f)*c)*c-g^base.I64_rotl(s*e, f)*c)*c-g^base.I64_rotl(u*e, f)*c)*c-g^base.I64_rotl(v*e, f)*c)*c - g
	} else {
		P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		w = P + 2870177450012600261
	}
	k = base.I32_wrap_i64(j)
	I = l1 + 40
	l = I
	h = w + j
	n = k & 31
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 8 <= uint32(n) {
			J = 8
			Q = *(*int64)(unsafe.Add(a, uint32(l)))
			x = -7046029288634856825
			l = l + J
			h = base.I64_rotl(base.I64_rotl(Q*-4417276706812531889, int64(31))*x^h, int64(27))*x - 8796714831421723037
			n = n - J
			continue
		}
		break
		break
	}
	o = I + k&24
	p = k & 7
	if 4 <= uint32(p) {
		K = 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		L = o + K
		y = base.I64_rotl(R*-7046029288634856825^h, int64(23))*-4417276706812531889 + 1609587929392839161
		N = p - K
	} else {
		L = o
		y = h
		N = p
	}
	q = L
	i = y
	r = N
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r != 0 {
			O = 1
			S = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
			q = q + O
			i = base.I64_rotl(S*2870177450012600261^i, int64(11)) * -7046029288634856825
			r = r - O
			continue
		}
		break
		break
	}
	z = (int64(uint64(i)>>33) ^ i) * -4417276706812531889
	A = (int64(uint64(z)>>29) ^ z) * 1609587929392839161
	d = int64(uint64(A)>>32) ^ A
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (int64(uint64(d)>>(uint(H)%64))&G | int64(uint64(d)>>(uint(F)%64))&E | (int64(uint64(d)>>(uint(D)%64))&C | int64(uint64(d)>>(uint(B)%64))))
	m.StepsLeft = b
	return
}
func Fn8402(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, e, N, f, O, g, P, h, Q, i, R, j int32
	var S, k, T, l, U, n, V, o, W, p, X, q, Y, r, Z, s int32
	var aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z, ah, A int32
	var ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H, ap, I int32
	var aq, ar int32
	switch l0 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4646(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	goto a
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ao == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if am == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto b
	}
	goto a
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ak == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto b
	}
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ai == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ag == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto b
	}
	goto a
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		goto b
	}
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto b
	}
	goto a
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto b
	}
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto b
	}
	goto a
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto b
	}
	goto a
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto b
	}
	goto a
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if L == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto b
	}
	goto a
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return
}
func Fn8425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, q, y, z, r, ad, s, j, k, A, B, C, D, E, F int32
	var t, ae, af, G, H, I, l, J, K, d, L, h, N, u, O, e int32
	var i, P, v, Q, R, w, S, T, U, ag, f, V, n, ah, ai, aj int32
	var ak, W, X, x, al, c, am, Y, an, ao, ap, aq, Z, aa, ar, as int32
	var ab, o, p, at int32
	ac = m.G0
	g = ac - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = 3
	z = q << (uint(y) % 32) & 24
	r = int32(uint32(z)>>(uint(y)%32)) + l1
	if uint32(r) < 165191048 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 223338299418
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8688021, g)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = base.I32_div_u_s(r*26+52, int32(19))
	s = ad + 2
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j-k) < uint32(s) {
		goto d
	}
	I = k
	l = j
e:
	J = l0
	K = l1
	d = I
	L = int32(uint32(q) >> 8)
	h = q & 252
	N = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = J
	O = 0 - K
	e = L
	i = N
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	v = O + P
	if v == P {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	R = 8
	w = e << (uint(R) % 32)
	S = Q | w
	T = u + 4
	U = i + R
	if U != 24 {
		u = T
		O = v
		e = S
		i = U
		goto g
	}
	if 73 <= uint32(h) {
		goto i
	}
	f = d
	V = h
j:
	n = 63
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(Q&n)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>6)&n)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>12)&n)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>18)&n)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ak)
	W = 4
	X = 0
	J = T
	K = 0 - v
	d = f + W
	L = X
	h = V + W
	N = X
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = 1
	C = j - A - 16
	D = int32(uint32(C) >> (uint(B) % 32))
	if uint32(s) < uint32(D) {
		goto k
	}
	E = s
l:
	F = E + C
	m.StepsLeft = b - 1
	t = Fn4995(m, A, B, F, 17)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if t == 0 {
		o = k
		p = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	G = 16
	H = t + G
	I = H + (k - af) - G
	l = H + F
	goto e
k:
	E = D
	goto l
b:
	m.StepsLeft = b
	return
h:
	x = 0
	if base.B2i32(l3 == x)|base.B2i32(i == x) == x {
		goto m
	}
	ab = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32(i)>>(uint(ab)%32))&ab | h&-4 | e<<8
	o = d
	p = l
	goto a
i:
	ag = 2573
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ag)
	f = d + 2
	V = 0
	goto j
m:
	if 73 <= uint32(h) {
		goto n
	}
	c = d
o:
	if i == 8 {
		goto p
	}
	ap = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e<<2&60)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aq)
	Z = 4
	aa = 63
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(Z)%32))&aa)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&aa)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(as)
	o = c + Z
	p = l
	goto a
n:
	al = 2573
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(al)
	c = d + 2
	goto o
p:
	am = 15677
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(am)
	Y = 4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e<<(uint(Y)%32)&48)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>2)&63)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ao)
	o = c + Y
	p = l
	goto a
}
func Fn8504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	o := m.StepsLeft
	b := m.M
	var G, k, t, H, p, a, i, q, j, u, v, r, I, f, w, J int32
	var K, c, x, l, y, z, n, A, B, C, s, D, L, N, O, P int32
	var g, h, E, F, d, e int32
	G = m.G0
	k = G - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = t + H
	a = l2
	i = t
c:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	if base.B2i32(uint32(p) <= uint32(i))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(a)) == 0 {
		goto d
	}
	v = a
	r = i
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p - r
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = k + 16
	m.StepsLeft = o
	return (v - l2) >> 2
a:
	a = d + 4
	i = e
	goto c
f:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	f = i + 2
	w = 1
	J = int32(*(*uint16)(unsafe.Add(b, uint32(I<<(uint(w)%32))+uint32(_consts[160]))))
	K = int32(*(*uint16)(unsafe.Add(b, uint32(j<<(uint(w)%32))+uint32(_consts[161]))))
	c = J + K
	if uint32(c) <= 137 {
		goto g
	}
	if uint32(c-10434) <= 281 {
		goto h
	}
	if uint32(c-1128) <= 93 {
		goto i
	}
	if 7807 < uint32(c) {
		goto j
	}
k:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[162]))))
	g = a
	h = N
b:
	if h != 0 {
		goto l
	}
	E = -1
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = E
	d = g
	e = f
	goto a
d:
	q = i + 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = base.I32_extend8_s(j)
	if 0 <= u {
		goto n
	}
	if uint32((u+95)&255) <= 62 {
		goto o
	}
	if q != p {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	v = a + 4
	r = p
	goto e
n:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	d = a
	e = q
	goto a
o:
	*(*int32)(unsafe.Add(b, uint32(a))) = j + 65216
	d = a
	e = q
	goto a
p:
	if base.B2i32(base.B2i32(j == 160)|base.B2i32(uint32(j-253) < 3) == 0)&base.B2i32(j != 128) != 0 {
		goto q
	}
	F = q
r:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	d = a
	e = F
	goto a
j:
	if uint32(c-8272) <= 375 {
		goto s
	}
	if uint32(c-10716) <= 387 {
		goto t
	}
	if 1879 < uint32(c-8836) {
		goto p
	}
	g = a
	h = c + 48508
	goto b
g:
	switch c - 31 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	switch c - 80 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if c == 60 {
		goto z
	}
	if c != 137 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	d = a
	e = f
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	d = a
	e = f
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	d = a
	e = f
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	d = a
	e = f
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	d = a
	e = f
	goto a
v:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	d = a
	e = f
	goto a
u:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	d = a
	e = f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 0
	x = k + 12
	if uint32(c-10434) <= 281 {
		goto A
	}
	C = 0
B:
	s = C
C:
	D = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if D == 0 {
		g = a
		h = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	g = a + 4
	h = s
	goto b
A:
	if base.B2i32(c != 10596)&base.B2i32(9 < uint32(c-10598)) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(x))) = 0
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[163]))))
	if 57344 < uint32(n) {
		goto E
	}
	A = n
F:
	if 61440 < uint32(n) {
		goto G
	}
	B = A
H:
	C = B
	goto B
D:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[163]))))
	if 57344 < uint32(l) {
		goto I
	}
	y = l
J:
	if 61440 < uint32(l) {
		goto K
	}
	z = y
L:
	*(*int32)(unsafe.Add(b, uint32(x))) = z
	s = 8419
	goto C
I:
	y = l | 983040
	goto J
K:
	z = l | 65536
	goto L
E:
	A = n | 983040
	goto F
G:
	B = n | 65536
	goto H
i:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[164]))))
	g = a
	h = L
	goto b
s:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[165]))))
	g = a
	h = O
	goto b
t:
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[166]))))
	g = a
	h = P
	goto b
l:
	E = h
	goto m
q:
	F = f
	goto r
}
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, d, s, t, j, u, v, f, g, h, b, k, w, x, y, z int32
	var l, n, A, c, i, B, C, D, E, F, G, o, p, H, q, I int32
	var J int32
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	j = l1 << 1
	m.StepsLeft = e - 1
	u = Fn8421(m, l2, d+12, d+8, j)
	a = m.M
	e = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	f = l0
	g = l1
	h = j - 2
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if g != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
c:
	m.G0 = d + 16
	m.StepsLeft = e
	return
b:
	m.StepsLeft = e
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b) <= 1105 {
		goto g
	}
	if uint32(b+-8192) <= 1602 {
		goto h
	}
	if uint32(b-12288) <= 981 {
		goto i
	}
	if uint32(b-19968) <= 20991 {
		goto j
	}
	l = 0
	if 254 < uint32(b-65280) {
		c = l
		goto a
	}
	n = b & 255
	if n == 4 {
		goto k
	}
	if n == 94 {
		goto l
	}
	if uint32(b-65281) <= 92 {
		goto m
	}
	if 5 < uint32(b-65504) {
		c = l
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[167]))))
	c = A
a:
	if base.B2i32(160 < uint32(c&255))&base.B2i32(41216 <= uint32(c)) == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = 8
	H = c<<(uint(p)%32) | int32(uint32(c&65280)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(H)
	q = o + 2
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
p:
	f = f + 4
	g = g - 1
	h = h - 2
	goto e
g:
	k = 0
	switch b - 324 {
	case 0, 4:
		c = k
		goto a
	case 1, 2, 3:
		goto q
	default:
	}
	if base.B2i32(b == 183)|base.B2i32(b == 593)|base.B2i32(b == 609) != 0 {
		c = k
		goto a
	}
q:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[168]))))
	c = w
	goto a
d:
	c = 0
	goto a
h:
	switch b - 8212 {
	case 0:
		goto d
	case 1:
		c = 41386
		goto a
	default:
	}
	if 4294967285 < uint32(b-8570) {
		goto d
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[169]))))
	c = x
	goto a
i:
	if b != 12539 {
		y = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[170]))))
		c = y
		goto a
	}
	c = 41380
	goto a
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[171]))))
	c = z
	goto a
k:
	c = 41447
	goto a
l:
	c = 41387
	goto a
m:
	c = b - 23392
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b) <= 127 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = B
	m.StepsLeft = e - 1
	Fn8668(m, b, 4548, l2)
	a = m.M
	e = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	m.StepsLeft = e - 1
	F = Fn8421(m, l2, d+12, d+8, h)
	a = m.M
	e = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto p
	}
	goto c
r:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(b)
	q = i + 1
	goto o
}
func Fn8604(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var U, f, V, W, X, r, e, s, c, K, Y, h, L, Z, aa, ab int32
	var t, E, F, b, i, ac, ad, ae, u, af, ag, j, ah, ai, aj, v int32
	var G, ak, N, al, am, an, H, k, ao, ap, aq, w, O, P, l, ar int32
	var as, at, x, au, av, n, aw, ax, ay, y, I, az, z, aA, aB, aC int32
	var J, aD, o, aE, aF, aG, A, Q, R, p, aH, aI, aJ, B, aK, aL int32
	var C, aM, aN, S, T, q, aO, aP, aQ, D, aR, a, aS, aT int32
	U = 0
	f = l0 + l1
	V = l0
	W = U
	X = U
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = V
	e = W
	s = X
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = r + 4
	K = s
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = c - 4
	if uint32(Y) < uint32(f) {
		goto o
	}
	a = K ^ 1
a:
	m.StepsLeft = d
	return a & 1
l:
	r = aS
	e = aT
	s = 1
	goto b
o:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(Y))))
	if K&1 != 0 {
		goto p
	}
	if h == 38 {
		goto q
	}
	aR = 0
	if uint32((h-32)&255) < 95 {
		c = c + 1
		K = aR
		goto n
	}
	a = aR
	goto a
p:
	L = c - 3
	Z = h - 65
	if uint32(Z&255) < 26 {
		t = Z
		goto c
	}
	if uint32((h-97)&255) <= 25 {
		goto r
	}
	aa = 255
	if uint32((h-48)&aa) <= 9 {
		goto s
	}
	ab = h - 43
	if 2 < uint32(ab&255) {
		t = aa
		goto c
	}
	t = int32(base.Ui32(int32(16531262)) >> (uint(ab<<3&248) % 32))
c:
	E = t & 255
	if 252 <= uint32(E) {
		goto t
	}
	b = 0
	if L == f {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(g, uint32(L))))
	ac = i - 65
	if uint32(ac&255) < 26 {
		u = ac
		goto d
	}
	if uint32((i-97)&255) <= 25 {
		goto u
	}
	ad = 255
	if uint32((i-48)&ad) <= 9 {
		goto v
	}
	ae = i - 43
	if 2 < uint32(ae&255) {
		u = ad
		goto d
	}
	u = int32(base.Ui32(int32(16531262)) >> (uint(ae<<3&248) % 32))
d:
	af = u & 255
	if 251 < uint32(af) {
		a = b
		goto a
	}
	ag = c - 2
	if ag == f {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(g, uint32(ag))))
	ah = j - 65
	if uint32(ah&255) < 26 {
		v = ah
		goto e
	}
	if uint32((j-97)&255) <= 25 {
		goto w
	}
	ai = 255
	if uint32((j-48)&ai) <= 9 {
		goto x
	}
	aj = j - 43
	if 2 < uint32(aj&255) {
		v = ai
		goto e
	}
	v = int32(base.Ui32(int32(16531262)) >> (uint(aj<<3&248) % 32))
e:
	G = v & 255
	if 251 < uint32(G) {
		a = b
		goto a
	}
	ak = af<<4 | E<<10
	N = ak | int32(uint32(G)>>2)
	al = base.B2i32(N&64512 == 56320)
	if e|al != 0 {
		goto y
	}
	am = base.B2i32(N == 38) | base.B2i32(uint32((N-127)&65535) < 65441)
z:
	if am == 0 {
		a = b
		goto a
	}
	an = c - 1
	if an == f {
		a = b
		goto a
	}
	H = (e ^ -1) & base.B2i32(53 < uint32(E)) & base.B2i32(uint32(ak) < 56320)
	k = int32(*(*uint8)(unsafe.Add(g, uint32(an))))
	ao = k - 65
	if uint32(ao&255) < 26 {
		w = ao
		goto f
	}
	if uint32((k-97)&255) <= 25 {
		goto A
	}
	ap = 255
	if uint32((k-48)&ap) <= 9 {
		goto B
	}
	aq = k - 43
	if 2 < uint32(aq&255) {
		w = ap
		goto f
	}
	w = int32(base.Ui32(int32(16531262)) >> (uint(aq<<3&248) % 32))
f:
	O = w & 255
	if 252 <= uint32(O) {
		goto C
	}
	if c == f {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	ar = l - 65
	if uint32(ar&255) < 26 {
		x = ar
		goto g
	}
	if uint32((l-97)&255) <= 25 {
		goto D
	}
	as = 255
	if uint32((l-48)&as) <= 9 {
		goto E
	}
	at = l - 43
	if 2 < uint32(at&255) {
		x = as
		goto g
	}
	x = int32(base.Ui32(int32(16531262)) >> (uint(at<<3&248) % 32))
g:
	au = x & 255
	if 251 < uint32(au) {
		a = b
		goto a
	}
	av = c + 1
	if av == f {
		a = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(g, uint32(av))))
	aw = n - 65
	if uint32(aw&255) < 26 {
		y = aw
		goto h
	}
	if uint32((n-97)&255) <= 25 {
		goto F
	}
	ax = 255
	if uint32((n-48)&ax) <= 9 {
		goto G
	}
	ay = n - 43
	if 2 < uint32(ay&255) {
		y = ax
		goto h
	}
	y = int32(base.Ui32(int32(16531262)) >> (uint(ay<<3&248) % 32))
h:
	I = y & 255
	if 251 < uint32(I) {
		a = b
		goto a
	}
	az = 65535
	z = (O<<8 | G<<14 | au<<2 | int32(uint32(I)>>4)) & az
	aA = base.B2i32(z&64512 == 56320)
	if H|aA != 0 {
		goto H
	}
	aB = base.B2i32(z == 38) | base.B2i32(uint32((z-127)&az) < 65441)
I:
	if aB == 0 {
		a = b
		goto a
	}
	aC = c + 2
	if aC == f {
		a = b
		goto a
	}
	J = (H ^ -1) & base.B2i32(55295 < uint32(z)) & base.B2i32(uint32(z) < 56320)
	aD = c + 3
	o = int32(*(*uint8)(unsafe.Add(g, uint32(aC))))
	aE = o - 65
	if uint32(aE&255) < 26 {
		A = aE
		goto i
	}
	if uint32((o-97)&255) <= 25 {
		goto J
	}
	aF = 255
	if uint32((o-48)&aF) <= 9 {
		goto K
	}
	aG = o - 43
	if 2 < uint32(aG&255) {
		A = aF
		goto i
	}
	A = int32(base.Ui32(int32(16531262)) >> (uint(aG<<3&248) % 32))
i:
	Q = A & 255
	if 252 <= uint32(Q) {
		goto L
	}
	if aD == f {
		a = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(g, uint32(c+3))))
	aH = p - 65
	if uint32(aH&255) < 26 {
		B = aH
		goto j
	}
	if uint32((p-97)&255) <= 25 {
		goto M
	}
	aI = 255
	if uint32((p-48)&aI) <= 9 {
		goto N
	}
	aJ = p - 43
	if 2 < uint32(aJ&255) {
		B = aI
		goto j
	}
	B = int32(base.Ui32(int32(16531262)) >> (uint(aJ<<3&248) % 32))
j:
	aK = B & 255
	if 251 < uint32(aK) {
		a = b
		goto a
	}
	aL = 65535
	C = (Q<<6 | I<<12 | aK) & aL
	aM = base.B2i32(C&64512 == 56320)
	if J|aM != 0 {
		goto O
	}
	aN = base.B2i32(C == 38) | base.B2i32(uint32((C-127)&aL) < 65441)
P:
	if aN == 0 {
		a = b
		goto a
	}
	aS = c + 4
	aT = (J ^ -1) & base.B2i32(55295 < uint32(C)) & base.B2i32(uint32(C) < 56320)
	goto l
r:
	t = h - 71
	goto c
s:
	t = h + 4
	goto c
t:
	F = 0
	if (e|base.B2i32(253 < uint32(E)))&1 == F {
		r = L
		e = F
		s = F
		goto b
	}
	a = F
	goto a
u:
	u = i - 71
	goto d
v:
	u = i + 4
	goto d
w:
	v = j - 71
	goto e
x:
	v = j + 4
	goto e
y:
	am = e & al
	goto z
A:
	w = k - 71
	goto f
B:
	w = k + 4
	goto f
C:
	P = 0
	if H|(base.B2i32(G&3 != P)|base.B2i32(253 < uint32(O))) == P {
		r = c
		e = P
		s = b
		goto b
	}
	a = b
	goto a
D:
	x = l - 71
	goto g
E:
	x = l + 4
	goto g
F:
	y = n - 71
	goto h
G:
	y = n + 4
	goto h
H:
	aB = H & aA
	goto I
J:
	A = o - 71
	goto i
K:
	A = o + 4
	goto i
L:
	R = 0
	if J|(base.B2i32(I&15 != R)|base.B2i32(253 < uint32(Q))) == R {
		r = aD
		e = R
		s = b
		goto b
	}
	a = b
	goto a
M:
	B = p - 71
	goto j
N:
	B = p + 4
	goto j
O:
	aN = J & aM
	goto P
q:
	S = 0
	T = c - 3
	if T == f {
		a = S
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(g, uint32(T))))
	aO = q - 65
	if uint32(aO&255) < 26 {
		D = aO
		goto k
	}
	if uint32((q-97)&255) <= 25 {
		goto Q
	}
	aP = 255
	if uint32((q-48)&aP) <= 9 {
		goto R
	}
	aQ = q - 43
	if 2 < uint32(aQ&255) {
		D = aP
		goto k
	}
	D = int32(base.Ui32(int32(16531262)) >> (uint(aQ<<3&248) % 32))
k:
	switch D&255 - 252 {
	case 0:
	default:
		aS = T
		aT = e
		goto l
	case 3:
		a = S
		goto a
	}
	V = c - 2
	W = e
	X = S
	goto m
Q:
	D = q - 71
	goto k
R:
	D = q + 4
	goto k
}
func Fn8742(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, c, q, X, r, Y, Z, x, y, aa, s, t, ab, ac, z int32
	var ad, ae, u, A, af, ag, B, C, D, ah, ai, f, E, v, F, G int32
	var H, aj, j, k, l, I, J, K, L, ak, al, g, d, am, an, ao int32
	var ap, w, aq, N, O, ar, as, at, au, h, i, P, Q, n, o, R int32
	var S, T, p, U, av, aw, V int32
	e = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967292 {
		goto i
	}
	r = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn689(m, r, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		s = y
		goto f
	}
	j = r
	k = x
	l = 4
d:
	I = j
	J = l
	K = k
	L = 9
k:
	m.StepsLeft = b - 1
	Fn672(m, L, K, 0, J, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am == -2147483648 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d|base.B2i32(ao != -2147483648) == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn8721(m, g, 4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N <= O {
		goto n
	}
o:
	m.StepsLeft = b - 1
	as = Fn8724(m, s, w)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = au
	i = as
p:
	P = 0
	if uint32(P-h) < uint32(i) {
		goto q
	}
	Q = P
r:
	if h < 0 {
		goto s
	}
	n = h
t:
	if d != 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 <= o {
		p = o
		goto e
	}
	if uint32(i) <= uint32(n) {
		goto v
	}
	R = i - n
	S = 0
	if uint32(S-o) < uint32(R) {
		goto w
	}
	T = S
x:
	p = T
e:
	m.StepsLeft = b - 1
	U = Fn8737(m, s, n, p, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	aw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aw&64 != 0 {
		goto y
	}
	V = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto c
A:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	g = al
	d = f
	goto b
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		I = e
		J = e
		K = e
		L = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
f:
	t = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto B
	}
	z = 2
	m.StepsLeft = b - 1
	ad = Fn696(m, t, c+28, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	j = t
	k = z
	l = 0
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z
	goto f
g:
	if q == 2 {
		goto C
	}
	u = l0 + 80
	A = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch af - A {
	case 0:
		B = e
		C = A
		goto h
	default:
	case 3:
		goto D
	}
	D = 3
	m.StepsLeft = b - 1
	ah = Fn696(m, u, c+24, D)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		j = u
		k = D
		l = 1
		goto d
	}
	f = 0
E:
	E = 0
	if q != 4 {
		g = E
		d = f
		goto b
	}
	v = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F == 6 {
		goto A
	}
	if F == 1 {
		g = E
		d = f
		goto b
	}
	G = 4
	m.StepsLeft = b - 1
	H = Fn689(m, v, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		g = H
		d = f
		goto b
	}
	j = v
	k = G
	l = 5
	goto d
B:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	goto g
C:
	g = e
	d = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	f = C
	goto E
D:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	B = ag
	C = 0
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 9223372034707292161
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604123, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 9223372034707292161
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604123, c+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d|base.B2i32(0 <= ar) != 0 {
		h = O
		i = N
		goto p
	}
	goto o
q:
	Q = h + i
	goto r
s:
	n = Q
	goto t
u:
	p = -1
	goto e
v:
	p = 0
	goto e
w:
	T = o + R
	goto x
y:
	V = 6
	goto z
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, r, d, N, O, h, k, s, t, u, P, Q, R, v, S, c int32
	var i, l, f, T, w, x, y, z, U, n, o, V, A, W, X, B int32
	var C, Y, Z, aa, e, g, D, j, p, E, ab, ac, ad, ae, F, G int32
	var af, H, I, J, ag, K, ah, ai, q, aj, ak int32
	L = m.G0
	r = 16
	d = L - r
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = k + r
	t = h - s
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn8421(m, l1, d+12, d+8, t*3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aa
	g = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(g) {
		q = e
		goto b
	}
	D = g + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = base.I32_extend8_s(j)
	E = 0
	if base.B2i32(p < E)|base.B2i32(p == 61) == E {
		goto h
	}
e:
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ae)
	e = e + 3
	g = D
	goto d
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	goto a
f:
	ag = 61
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(ag)
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(c+K))) = uint8(J)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(K)%32)))+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ai)
	q = c + 4
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F<<2&60)+uint32(_consts[172]))))
	H = int32(uint32(F|G<<8)>>4) & 63
	I = G
	J = af
	goto f
g:
	u = 2
	P = base.I32_div_s(t+u, int32(3))
	m.StepsLeft = b - 1
	Q = Fn8421(m, l1, d+12, d+8, P<<(uint(u)%32))
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto a
	}
	v = h - k
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = S
	i = 0
	l = -16
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = i + k
	if 3 <= l+v {
		goto k
	}
	B = f + 16
	if h == B {
		q = c
		goto b
	}
	if v-17 != i {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	H = C << 4 & 48
	I = C
	J = 61
	goto f
c:
	m.StepsLeft = b
	return
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	x = 16
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	z = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32)))+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	n = 3
	o = 63
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w&o)+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(V)
	A = T << 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w|A)>>6)&o)+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A|y<<(uint(x)%32))>>12)&o)+uint32(_consts[172]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(X)
	c = c + 4
	i = i + n
	l = l - n
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	e = e + 1
	g = D
	goto d
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[174]))))
	if ab == 0 {
		goto l
	}
	goto e
	goto e
}
func Fn8796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, am, c, h, O, an, r, ao, ap, P, Q, aq, R, s, t, ar int32
	var as, S, T, at, l, U, V, u, au, av, W, X, aw, i, v, ax int32
	var ay, Y, Z, az, w, x, y, z, aA, aB, aa, aC, aD, ab, ac, ad int32
	var d, e, f, n, aE, ae, aF, aG, o, p, af, ag, ah, ai, aH, A int32
	var B, C, aI, D, aj, ak, aJ, q, aK, E, F, aL, aM, G, H, aN int32
	var aO, aP, I, J, j, k, K, aQ, aR, L, aS, aT, N, aU, aV, al int32
	g = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-6) <= 4294967290 {
		goto i
	}
	r = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto j
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn689(m, r, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q == 0 {
		o = r
		p = P
		goto c
	}
	R = Q
k:
	s = 1
	if h == s {
		goto l
	}
	t = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 6 {
		goto m
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn689(m, t, S)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if T == 0 {
		o = t
		p = S
		goto c
	}
	l = T
n:
	U = 2
	V = 8761897
	if uint32(h) < 3 {
		d = U
		e = g
		f = V
		goto b
	}
	u = l0 + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if au == 6 {
		goto o
	}
	W = 3
	m.StepsLeft = b - 1
	X = Fn689(m, u, W)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if X == 0 {
		o = u
		p = W
		goto c
	}
	i = X
p:
	if h == 3 {
		d = U
		e = i
		f = V
		goto b
	}
	v = l0 + 96
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ax == 6 {
		goto q
	}
	Y = 4
	m.StepsLeft = b - 1
	Z = Fn689(m, v, Y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Z == 0 {
		o = v
		p = Y
		goto c
	}
	w = Z
r:
	x = w + 16
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h != 5 {
		d = y
		e = i
		f = x
		goto b
	}
	z = l0 + 112
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aA == 4 {
		goto s
	}
	aa = 5
	m.StepsLeft = b - 1
	aC = Fn696(m, z, c+12, aa)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		d = y
		e = i
		f = x
		goto b
	}
	ab = 9
	ac = z
	ad = aa
t:
	af = ab
	ag = ac
	ah = ad
	ai = 0
u:
	m.StepsLeft = b - 1
	Fn672(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if k == 0 {
		L = j
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ == 0 {
		L = j
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	L = base.B2i32(aR&223 != 81) & j
f:
	aS = *(*int32)(unsafe.Add(a, _consts[175]))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	N = Fn8783(m, R, aS, I, L, K, J, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aV&64 != 0 {
		goto v
	}
	al = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto d
g:
	aI = *(*int32)(unsafe.Add(a, _consts[176]))
	D = -52
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = D + 4
	if aj == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aJ != aI {
		D = aj
		goto x
	}
	q = ak
z:
	if q == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = 12617728
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = 12617728
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto F
	}
G:
	aO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	I = F
	J = A
	j = base.B2i32(aP&223 != 81)
	k = B
	K = C
	goto e
c:
	af = 9
	ag = o
	ah = p
	ai = 4
	goto u
b:
	if l == 0 {
		A = d
		B = e
		C = f
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn8721(m, l, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(ae == 0)|base.B2i32(n == 10887504) != 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aF == 0 {
		goto h
	}
	I = n
	J = d
	j = s
	k = e
	K = f
	goto e
i:
	O = 1
	m.StepsLeft = b - 1
	Fn671(m, O, 5)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		ab = O
		ac = g
		ad = g
		goto t
	}
a:
	m.StepsLeft = b
	return
j:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	R = ap
	goto k
l:
	A = 2
	B = g
	C = 8761897
	goto g
m:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	l = as
	goto n
o:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	i = av
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ay
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	d = y
	e = i
	f = x
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 16
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528804, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
y:
	q = 0
	goto z
A:
	I = 11569280
	J = A
	j = s
	k = B
	K = C
	goto e
C:
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if aL != aK {
		E = E + 4
		goto B
	}
	goto D
F:
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if aN != aM {
		G = G + 4
		goto E
	}
	goto G
v:
	al = 6
	goto w
}
func Fn9230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, t, D, E, F, G, H, I, J, K, g, k, L, l, N int32
	var n, O, P, Q, o, u, R, S, e, T, p, v, U, V, W, X int32
	var Y, w, Z, aa, ab, q, r, ac, d, f, ad, ae, af, i, ag, ah int32
	var h, ai, x, y, z, A, aj, ak, s, al, j, am, B int32
	_ = O
	C = m.G0
	c = C - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(t-24)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	H = Fn1917(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	J = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	m.StepsLeft = b - 1
	Fn1909(m, c+40, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn1918(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if q != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	j = al
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if am&64 != 0 {
		goto k
	}
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
m:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	g = e
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(l) < uint32(N) {
		o = l
		u = k
		goto o
	}
	n = l
p:
	m.StepsLeft = b - 1
	O = Fn5011(m, c+40, n, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = n
	u = Q
o:
	R = 58
	*(*uint8)(unsafe.Add(a, uint32(o+u+15))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if v&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1909(m, c+40, c, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
n:
	n = 1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T + 1
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	goto t
j:
	r = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+ac)+16)) = uint8(r)
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == r {
		j = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ad) <= uint32(f) {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah & -513
	s = i
e:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	j = s
	goto b
u:
	j = d
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(x) {
		goto v
	}
	y = x
w:
	z = y + 1
	if z != 0 {
		goto x
	}
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		s = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak - 1
	s = h
	goto e
v:
	y = f
	goto w
x:
	A = 16
	base.MemoryCopy(m, h+A, d+A, z)
	goto y
k:
	B = 6
	goto l
}
func Fn9785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ao, d, ap, O, aq, h, ar, as, P, Q, at, R, au, r, e int32
	var s, av, aw, S, T, ax, t, u, v, w, ay, c, x, az, U, aA int32
	var aB, aC, aD, f, V, W, aE, aF, y, z, aG, X, A, Y, i, j int32
	var aH, Z, aI, aJ, aa, B, ab, C, k, l, aK, aL, aM, aN, ac, aO int32
	var ad, aP, aQ, D, E, aR, ae, F, af, n, o, aS, ag, aT, aU, ah int32
	var G, ai, H, aj, aV, aW, aX, aY, p, I, aZ, a0, a1, ak, J, a2 int32
	var K, a3, L, a4, N, a5, al, am, an, a6, g, a7, a8, a9 int32
	_, _, _, _ = aC, aE, aP, aX
	q = 0
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto o
	}
	h = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ar - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn689(m, h, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if Q == 0 {
		goto r
	}
	R = Q
s:
	r = R
	e = 0
t:
	s = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto u
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn689(m, s, S)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if T != 0 {
		c = T
		goto d
	}
	t = 4
	u = s
	v = S
	w = 9
e:
	m.StepsLeft = b - 1
	Fn672(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn3210(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if U != 0 {
		f = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aC = Fn527(m, aB, 0, 8406213, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	O = 2
	m.StepsLeft = b - 1
	Fn671(m, O, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		t = 0
		u = q
		v = q
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
q:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	r = q
	e = au
	goto t
r:
	t = 34
	u = h
	v = P
	w = 9
	goto e
p:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	R = as
	goto s
u:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	c = aw
	goto d
f:
	V = f + 88
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto w
	}
	y = W
x:
	z = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z+(aG|y)<<2)))
	if X == -1 {
		goto g
	}
	A = X + z
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Y == c {
		C = A
		goto h
	}
	i = A
	j = Y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aH != y) != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != aI {
		goto i
	}
	m.StepsLeft = b - 1
	aJ = Fn10583(m, j+16, c+16, Z)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		C = i
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aa == -1 {
		goto g
	}
	B = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab != c {
		i = B
		j = ab
		goto y
	}
	C = B
h:
	k = C
z:
	if k != 0 {
		goto A
	}
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	m.StepsLeft = b - 1
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == 0 {
		goto B
	}
	D = ad
C:
	E = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E+(aR|D)<<2)))
	if ae == -1 {
		goto k
	}
	F = ae + E
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if af == c {
		H = F
		goto l
	}
	n = F
	o = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aS != D) != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != aT {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn10583(m, o+16, c+16, ag)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		H = n
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah == -1 {
		goto k
	}
	G = ah + E
	ai = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ai != c {
		n = G
		o = ai
		goto D
	}
	H = G
l:
	aj = H
E:
	if aj != 0 {
		p = 0
		goto c
	}
j:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aW = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	aX = Fn527(m, aW, 0, 8405992, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = az
	goto f
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4647(m, I+32)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
	ak = 262
G:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = ak
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = L
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if a4&64 != 0 {
		goto n
	}
	N = L
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a5 + 1
	al = 262
J:
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = al
	am = x - 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	g = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(x-12))) = f
	goto b
w:
	m.StepsLeft = b - 1
	aE = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aF
	goto x
g:
	k = 0
	goto z
A:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aK&4 == 0 {
		p = l
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aL != f {
		goto j
	}
	p = l
	goto c
B:
	m.StepsLeft = b - 1
	aP = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aQ
	goto C
k:
	aj = 0
	goto E
F:
	ak = 6
	goto G
n:
	al = 6
	goto J
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	K = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = K
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if a3&64 == 0 {
		N = K
		goto I
	}
	goto n
K:
	m.StepsLeft = b - 1
	Fn9786(m, an)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	goto N
}
func Fn10153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, d, B, C, D, k, E, F, l, n, G, g, H int32
	var I, h, J, K, i, L, N, j, O, P, o, Q, p, R, S, T int32
	var U, V, q, W, X, Y, e, Z, aa, r, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, s, an, ao, ap, aq, t, ar, u, v, w int32
	var f, as, at, x, au, av int32
	_ = aj
	y = m.G0
	c = y - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[24]))
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn10147(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	D = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	k = Fn10148(m, d, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if F&64 != 0 {
		goto j
	}
	l = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if G&4 == 0 {
		i = n
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, g, I, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 != 0 {
		i = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	i = g
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = 0
	m.StepsLeft = b - 1
	Fn3205(m, i, L, N, j, 2, c, j, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if P == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if T == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	if U != 0 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if V == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	e = Fn10148(m, d, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10150(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn10151(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	s = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(ao)
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if 255 < v {
		goto e
	}
	w = u + v<<2 - 4
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	x = at - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = av - 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	l = 6
	goto k
l:
	m.StepsLeft = b - 1
	q = Fn10154(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn726(m, q, 8548588, 4, 8539692)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	ac = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	m.StepsLeft = b - 1
	Fn725(m, c, 8530062, 3, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, c, 8548588, 4, 8542016)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn721(m, c, 8511524, 5, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	aj = Fn4551(m, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, f, n, x, S, y, h, T, p, z, A, B, U, C, q int32
	var V, D, W, d, o, r, X, Y, E, Z, aa, s, F, G, H, ab int32
	var I, t, ac, J, ad, K, L, i, j, k, l, ae, e, g, af, ag int32
	var ah, N, ai, aj, ak, al, am, an, u, ao, ap, aq, ar, as, at, au int32
	var O, av, aw, v, ax, P, ay, Q, az, aA, w, aB, aC, aD, aE int32
	_, _, _, _, _ = am, ao, aq, as, au
	c = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967291 {
		goto g
	}
	y = l0 + 48
	h = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != h {
		goto h
	}
	if n == 1 {
		e = c
		g = c
		goto b
	}
	p = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		d = c
		goto e
	}
	q = C
j:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = q + 16
	m.StepsLeft = b - 1
	W = Fn10596(m, D)
	a = m.M
	b = m.StepsLeft
	if V == W {
		d = D
		goto e
	}
	L = 2
k:
	i = L
	j = p
	k = 17
	l = h
d:
	m.StepsLeft = b - 1
	Fn672(m, l, i, 0, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = *(*int32)(unsafe.Add(a, _consts[179]))
	ah = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	N = Fn83(m, af, 8508221, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn10227(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto l
	}
	am = 12717888
	an = *(*int32)(unsafe.Add(a, _consts[181]))
	u = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = u
	ao = 12717876
	ap = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = u
	aq = 12717892
	ar = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = u
	as = 12717896
	at = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	au = 12717884
	O = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, _consts[185])) = 1
	av = *(*int32)(unsafe.Add(a, uint32(N)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	v = Fn5804(m, 5894, 5895, av, g, e, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = an
	*(*int32)(unsafe.Add(a, _consts[182])) = ap
	*(*int32)(unsafe.Add(a, _consts[183])) = ar
	*(*int32)(unsafe.Add(a, _consts[184])) = at
	*(*int32)(unsafe.Add(a, _consts[185])) = O
	if O == 0 {
		goto m
	}
n:
	if v == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = 0
	m.StepsLeft = b - 1
	aB = Fn719(m, l1, aA, w, w, w)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5778(m, v)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
g:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, 4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		i = c
		j = c
		k = c
		l = x
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	i = 1
	j = y
	k = 14
	l = h
	goto d
e:
	o = 0
	if uint32(n) < 3 {
		e = d
		g = o
		goto b
	}
	r = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	Z = Fn696(m, r, f+12, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	i = E
	j = r
	k = 0
	l = h
	goto d
i:
	if z == 1 {
		d = c
		goto e
	}
	A = 2
	m.StepsLeft = b - 1
	B = Fn689(m, p, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		q = B
		goto j
	}
	L = A
	goto k
f:
	if n != 4 {
		e = d
		g = o
		goto b
	}
	s = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 6 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I == 0 {
		e = d
		g = o
		goto b
	}
	t = I
s:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = t + 16
	m.StepsLeft = b - 1
	ad = Fn10596(m, J)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		e = d
		g = J
		goto b
	}
	K = 4
t:
	i = K
	j = s
	k = 17
	l = h
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto f
r:
	if F == 1 {
		e = d
		g = o
		goto b
	}
	G = 4
	m.StepsLeft = b - 1
	H = Fn689(m, s, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		t = H
		goto s
	}
	K = G
	goto t
l:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528769, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[186])) = 1
	goto n
o:
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8473812, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD-16))) = v
	goto c
}
func Fn10410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, i, T, C, U, V, D, d, c, j, E, k, F, G, p, t int32
	var ay, u, H, v, az, w, I, x, aA, W, y, J, z, aB, X, f int32
	var g, q, Y, aC, A, K, aD, Z, aa, ab, ac, L, ad, N, l, n int32
	var B, ae, aE, af, ag, ah, ai, aj, r, aF, O, ak, aG, P, s, al int32
	var aH, am, e, o, aI, aJ, aK, aL, an, ao, aM, aN, Q, ap, aq, aO int32
	var aP, ar, aQ, as, aR, aS, aT, at, aU, au, R, aV, h, av int32
	var aw, aW, aX, aY, S int64
	ax = m.G0
	i = ax - 144
	m.G0 = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = T - C
	if uint32(U) <= 23 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = D + C
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = c + 24
	if c != 0 {
		goto k
	}
l:
	av = C + j
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av
	goto f
a:
	m.G0 = i + 144
	m.StepsLeft = b
	return h
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	o = e + 9
	if c != 0 {
		goto n
	}
o:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(aI)
	if aw != 0 {
		R = G
		S = aw
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 46 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aK != 46 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aL != 0 {
		goto d
	}
	R = G
	S = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + j
	h = e
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[28])) = 48
	h = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	al = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	am = Fn10430(m, aH, P, s, aX, l0+28)
	a = m.M
	b = m.StepsLeft
	if am == al {
		av = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = am
	h = 0
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = aG
	s = V
	goto e
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(V) <= uint32(T) {
		goto q
	}
	h = 0
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = c + 10
	if uint32(ai) < uint32(aj) {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ak != 0 {
		e = ak
		goto g
	}
	h = 0
	goto a
k:
	if uint32(U) < uint32(j) {
		goto t
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	aw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	p = d + 24
	t = 0
	if base.B2i32(p&3 == t)|base.B2i32(c == t) == t {
		goto u
	}
	f = p
	g = c
	q = base.B2i32(c != t)
c:
	if q == 0 {
		goto i
	}
	Y = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(Y == aC)|base.B2i32(uint32(g) < 4) == Y {
		goto v
	}
	ad = f
	N = g
w:
	if N == 0 {
		goto i
	}
	l = ad
	n = N
b:
	B = l
	ae = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 0 == aE {
		goto y
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		B = B + af
		ae = ag
		goto x
	}
i:
	ah = 0
z:
	if ah == 0 {
		goto r
	}
	goto l
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j) <= uint32(E) {
		goto A
	}
	k = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	m.StepsLeft = b - 1
	F = Fn10610(m, D, k)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	P = F
	s = k
	goto e
A:
	P = D
	s = E
	goto e
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ay == 0 {
		goto C
	}
	u = c - 1
	H = 0
	v = d + 25
	if base.B2i32(v&3 == H)|base.B2i32(u == H) != 0 {
		f = v
		g = u
		q = base.B2i32(u != H)
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if az == 0 {
		l = v
		n = u
		goto b
	}
	w = c - 2
	I = 0
	x = d + 26
	if base.B2i32(x&3 == I)|base.B2i32(w == I) != 0 {
		f = x
		g = w
		q = base.B2i32(w != I)
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aA == 0 {
		l = x
		n = w
		goto b
	}
	W = 3
	y = c - W
	J = 0
	z = d + 27
	if base.B2i32(z&W == J)|base.B2i32(y == J) != 0 {
		f = z
		g = y
		q = base.B2i32(y != J)
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB == 0 {
		l = z
		n = y
		goto b
	}
	X = c - 4
	f = d + 28
	g = X
	q = base.B2i32(X != 0)
	goto c
C:
	l = p
	n = c
	goto b
v:
	A = f
	K = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = aD ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = A
		n = K
		goto b
	}
	ab = 4
	ac = A + ab
	L = K - ab
	if 3 < uint32(L) {
		A = ac
		K = L
		goto D
	}
	ad = ac
	N = L
	goto w
y:
	ah = B
	goto z
s:
	r = ai
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(aj) {
		r = r << 1
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	O = Fn10610(m, aF, r)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = 48
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = O
	goto g
n:
	base.MemoryCopy(m, o, p, c)
	goto o
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 1
	if an != -2 {
		goto F
	}
G:
	aN = m.G0
	Q = aN - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn10440(m, o, Q+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	aq = -1
	if ap == aq {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	aP = Fn10438(m, ap, aO, i, ao)
	a = m.M
	b = m.StepsLeft
	ar = aP
I:
	m.G0 = Q + 16
	as = ar
J:
	if as != 0 {
		goto K
	}
	aY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	at = base.I32_rotl(aT&61440-4096, int32(20))
	if uint32(at) <= 11 {
		goto L
	}
	au = 0
M:
	R = au
	S = aY
	goto h
N:
	m.StepsLeft = b - 1
	aQ = Fn10438(m, an, o, i, ao)
	a = m.M
	b = m.StepsLeft
	as = aQ
	goto J
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM != 47 {
		goto N
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[28])) = 44
	ar = aq
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	if aR == 44 {
		aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + j
		goto f
	}
	h = 0
	goto a
L:
	aU = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[187])))
	au = aU
	goto M
}
func Fn10499(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, O, b, as, f, e, q, P, h, Q, r, R, i, S, T int32
	var U, s, V, at, j, t, W, u, X, Y, v, w, Z, aa, ab, ac int32
	var x, au, y, ad, ae, z, A, B, k, af, C, D, l, ag, ah, E int32
	var ai, av, n, F, aj, G, ak, aw, al, ax, H, I, am, J, an, K int32
	var ao, o, L, ap, N, g, aq, ar int32
	_, _, _, _ = as, at, av, ax
	if l1 != 0 {
		goto d
	}
	ar = l0
e:
	m.StepsLeft = c
	return ar
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 16711935
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	as = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto f
	}
	f = base.I32_rotr(p, int32(24))&O | base.I32_rotr(p&O, int32(8))
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(e)>>2)) <= uint32(f) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 16711935
	if b == -1794895138 {
		goto h
	}
	h = base.I32_rotr(q, int32(24))&P | base.I32_rotr(q&P, int32(8))
i:
	Q = e - f<<2
	if uint32(Q) <= uint32(h) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = 16711935
	if b == -1794895138 {
		goto j
	}
	i = base.I32_rotr(r, int32(24))&R | base.I32_rotr(r&R, int32(8))
k:
	if base.B2i32(uint32(Q) <= uint32(i))|(h|i)&3 != 0 {
		goto a
	}
	S = d + h&-4
	T = f & -2
	U = S + T<<2
	s = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 16711935
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto l
	}
	j = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
m:
	if uint32(e) <= uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 16711935
	if b == -1794895138 {
		goto n
	}
	u = base.I32_rotr(t, int32(24))&W | base.I32_rotr(t&W, int32(8))
o:
	if uint32(e-j) <= uint32(u) {
		goto a
	}
	X = int32(uint32(f) >> 1)
	Y = j
	v = f
	w = X
	Z = X
	aa = u
	ab = T
	ac = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = Y + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x+aa))))
	if au != 0 {
		g = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != ad) != 0 {
		C = y
		D = ad
		goto c
	}
	ae = 1
	z = l0 + ae
	A = x + ae
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if k == 0 {
		C = k
		D = B
		goto c
	}
	af = 1
	if k == B {
		z = z + af
		A = A + af
		goto q
	}
	C = k
	D = B
c:
	l = C - D
	if l == 0 {
		goto r
	}
	if v == 1 {
		g = 0
		goto b
	}
	ax = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	H = Z
t:
	if l < 0 {
		goto u
	}
	I = v - w
v:
	am = int32(uint32(I) >> 1)
	J = H + am
	an = S + J<<3
	K = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = 16711935
	if b == -1794895138 {
		goto w
	}
	o = base.I32_rotr(K, int32(24))&ao | base.I32_rotr(K&ao, int32(8))
x:
	if uint32(e) <= uint32(o) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 16711935
	if b == -1794895138 {
		goto y
	}
	N = base.I32_rotr(L, int32(24))&ap | base.I32_rotr(L&ap, int32(8))
z:
	if uint32(N) < uint32(e-o) {
		Y = o
		v = I
		w = am
		Z = J
		aa = N
		ab = J << 1
		ac = H
		goto p
	}
a:
	g = 0
b:
	if g != 0 {
		goto A
	}
	aq = l0
B:
	ar = aq
	goto e
f:
	f = p
	goto g
h:
	h = q
	goto i
j:
	i = r
	goto k
l:
	j = s
	goto m
n:
	u = t
	goto o
r:
	ag = 2
	ah = d + int32(uint32(i)>>2)<<(uint(ag)%32) + ab<<(uint(ag)%32)
	E = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = 16711935
	av = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto C
	}
	n = base.I32_rotr(E, int32(24))&ai | base.I32_rotr(E&ai, int32(8))
D:
	if uint32(e) <= uint32(n) {
		g = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = 16711935
	if b == -1794895138 {
		goto E
	}
	G = base.I32_rotr(F, int32(24))&aj | base.I32_rotr(F&aj, int32(8))
F:
	if uint32(e-n) <= uint32(G) {
		goto a
	}
	ak = n + d
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+G))))
	if aw != 0 {
		goto G
	}
	al = ak
H:
	g = al
	goto b
C:
	n = E
	goto D
E:
	G = F
	goto F
G:
	al = 0
	goto H
s:
	H = ac
	goto t
u:
	I = w
	goto v
w:
	o = K
	goto x
y:
	N = L
	goto z
A:
	aq = g
	goto B
}
