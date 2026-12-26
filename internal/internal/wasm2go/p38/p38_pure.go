package p38

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p32"
	"unsafe"
)

func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b, o, e, f, p, q, E, F, h, r, s, G, H, t, I int32
	var u, J, K, L, N, i, j, k, l, d, v, O, P, w, x, Q int32
	var R, S, T, y, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var z, A, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var n, g, au, av, aw int32
	var ax, ay, az, aA, B, aB, aC, C int64
	_, _ = ab, aq
	D = m.G0
	b = D - 144
	m.G0 = b
	o = 24
	e = l1 + o
	f = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (p^q)&262143 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != F {
		goto e
	}
	d = 2
c:
	v = 0
	if l3&base.B2i32(d == v)|l4&base.B2i32(d == -1) == v {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	m.StepsLeft = c - 1
	W = Fn4761(m, b+24, V)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ab = Fn4767(m, aa, b+128, b+120, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if l2 == 1 {
		goto g
	}
	z = 8721557
h:
	if l2 != 0 {
		goto i
	}
	A = 8762000
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	m.StepsLeft = c - 1
	Fn4466(m, 64, 8694080, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	C = *(*int64)(unsafe.Add(a, uint32(aj)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	m.StepsLeft = c - 1
	al = Fn4761(m, b - -64, ak)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	aq = Fn4767(m, ap, b+140, b+136, 0)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if n&2 != 0 {
		goto l
	}
	if n&1 != 0 {
		goto m
	}
	if n&268435456 != 0 {
		goto n
	}
	g = 8437280
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	m.StepsLeft = c - 1
	Fn4466(m, 64, 8694129, b+32)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	r = 33554431
	if base.B2i32(p&r == h) == base.B2i32(q&r != h) {
		d = h
		goto c
	}
	s = 2
	if l2 != s {
		goto o
	}
	u = s
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	m.StepsLeft = c - 1
	L = Fn348(m, K, b+96, J, b+88)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = u
	j = L
q:
	k = 2
	if base.B2i32(i == k)&base.B2i32(j == k) != 0 {
		d = k
		goto c
	}
	l = 0
	d = l - base.B2i32(i != l)&base.B2i32(j != l)
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	m.StepsLeft = c - 1
	t = Fn348(m, H, b+112, G, b+104)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l2 == 1 {
		i = t
		j = 2
		goto q
	}
	u = t
	goto p
a:
	m.StepsLeft = c
	return 0
f:
	if d != 2 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x != 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(w)+28))
	B = *(*int64)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	m.StepsLeft = c - 1
	y = Fn348(m, S, b+80, T, b+72)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l3&base.B2i32(y == 0)|l4&base.B2i32(y == -1) != 0 {
		goto k
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q != 0 {
		goto b
	}
	goto s
g:
	z = 8721571
	goto h
i:
	A = z
	goto j
l:
	g = 8420911
	goto d
m:
	g = 8569652
	goto d
n:
	g = 8503436
	goto d
}
func Fn486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, g, ah, ai, aj, h, ak, al, am, an, c, i, o, I, ao int32
	var ap, aq, J, p, K, L, ar, N, O, as, at, au, av, aw, q, r int32
	var P, Q, R, s, S, T, ax, ay, az, aA, d, t, j, U, aB, aC int32
	var aD, V, W, u, X, aE, v, aF, aG, aH, aI, aJ, aK, aL, k, w int32
	var aM, Y, x, y, Z, z, A, B, l, aa, C, D, aN, E, ab, aO int32
	var aP, aQ, aR, aS, e, F, n, ac, aT, aU, aV, ad, ae, G, af, aW int32
	var H, aX, aY, aZ, a0, a1 int32
	_, _, _ = au, aI, a0
	f = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	m.StepsLeft = b - 1
	ai = Fn709(m, ah, 8719263, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aw != 7 {
		goto d
	}
	q = h + 16
	r = 8483349
	P = 7
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == R {
		goto j
	}
	T = Q - R
k:
	if T != 0 {
		goto d
	}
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
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	d = aA
	t = az
	j = f
	U = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aB&4 != 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = aD
	W = j
	u = aC
	X = d + 24
n:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if base.B2i32(aE == 0)|u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 0 < aF {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aI = Fn4550(m, aH, V, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	d = X
	t = t - 1
	j = W
	U = u
	goto l
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	ak = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	c = an
	i = f
	o = am
	I = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if ao&4 != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = aq
	p = ap
	K = i
	L = c + 24
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	N = 0
	if base.B2i32(ar == N)|p == N {
		goto r
	}
s:
	c = L
	i = K
	o = o - 1
	I = p
	goto o
p:
	J = i
	p = I
	K = i + 1
	L = c + 16
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	au = Fn4550(m, at, J, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
d:
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aL
	w = aK << 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto u
	}
	E = 0
v:
	if E <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aP = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aS
	F = aR
	n = f
	ac = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aT&4 != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = aV
	ae = n
	G = aU
	af = e + 24
z:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if base.B2i32(aW == 0)|G != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aX != E {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a0 = Fn4550(m, aZ, ad, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	e = af
	F = F - 1
	n = ae
	ac = G
	goto x
j:
	s = 1
	S = P - s
	if S != 0 {
		q = q + s
		r = r + s
		P = S
		goto i
	}
	T = 0
	goto k
m:
	V = j
	W = j + 1
	u = U
	X = d + 16
	goto n
c:
	ab = 16
	k = k + ab
	w = w - ab
	goto t
u:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if aM == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if x == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != Z) != 0 {
		C = y
		D = Z
		goto g
	}
	z = h + 17
	A = x + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if l == 0 {
		C = l
		D = B
		goto g
	}
	aa = 1
	if l == B {
		z = z + aa
		A = A + aa
		goto A
	}
	C = l
	D = B
g:
	if C-D != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	E = aN
	goto v
w:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8548359, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	ad = n
	ae = n + 1
	G = ac
	af = e + 16
	goto z
}
func Fn500(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, j, D, E, F, G, H, k, l, I, J, n, o, p int32
	var K, q, f, r, L, s, N, t, i, O, u, P, c, Q, R, S int32
	var d, T, v, U, V, w, W, X, Y, e, Z, x, aa, ab, ac, ad int32
	var y, ae, af, ag, ah, ai, z, aj, ak, g, al, am, an, A, ao, ap int32
	var aq, ar int32
	var as, at int64
	_, _, _, _ = S, U, ai, am
	if l0 != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == 0 {
		goto i
	}
	o = n
j:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p != 0 {
		goto k
	}
	f = o
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L == 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if N == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s
	*(*int32)(unsafe.Add(a, uint32(f))) = 12716576
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8551917, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if O == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(u == 12621836)|base.B2i32(u == 12622168) != 0 {
		goto e
	}
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if R == 12621836 {
		goto f
	}
	S = 12716568
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	as = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = as
	v = c + 32
	m.StepsLeft = b - 1
	U = Fn415(m, 12716464, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = w
	m.StepsLeft = b - 1
	W = Fn3202(m, w, v, c, 1, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ah != 0 {
		goto f
	}
	ai = 12716464
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z <= 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	g = aj + ak*(z-1)
p:
	if g != 0 {
		at = *(*int64)(unsafe.Add(a, uint32(g)))
		al = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, _consts[9])) = al
		*(*int64)(unsafe.Add(a, _consts[10])) = at
		am = 12716464
		an = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*int32)(unsafe.Add(a, _consts[11])) = an - 1
	}
f:
	m.G0 = c + 48
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn501(m, A, 1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if t == 0 {
		goto m
	}
	i = t
	goto d
h:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn497(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		o = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	if l == I {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	if l != J {
		i = l0
		goto d
	}
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if B == 12621836 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn497(m, l0, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	m.StepsLeft = b
	return
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q == 0 {
		goto b
	}
	f = q
	goto l
e:
	m.StepsLeft = b - 1
	Fn501(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4455(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if e != 0 {
		goto t
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
v:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
o:
	g = 0
	goto p
}
func Fn602(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, v, q, r, K, L, N, w, O, x, P, Q, y, s, t int32
	var z, R, S, T, k, U, V, A, W, e, X, Y, B, Z, f, aa int32
	var ab, C, ac, ad, ae, af, ag, ah, ai, aj, ak, g, al, am, D, an int32
	var h, ao, ap, E, aq, ar, as, F, i, at, au, av, G, aw, H, ax int32
	var I, J, l, ay, az, j, n, aA, aB, aC, aD, aE, aF, u, o, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, p, aO int32
	_, _, _, _ = as, aB, aI, aM
	c = l0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 256 <= uint32(d) {
		goto n
	}
	if d == 64 {
		goto o
	}
	if 128 <= uint32(d) {
		goto p
	}
	switch d - 65 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if 64 <= uint32(d) {
		goto s
	}
	if d != 3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	D = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ar != 1 {
		goto f
	}
	as = 12717248
	F = 4
	i = c + F
	at = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if at&F != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	I = H + (ax|i)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto g
	}
	l = J + H
	ay = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if i == ay {
		goto v
	}
w:
	I = l + 12
	goto u
c:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	c = aO
	goto m
f:
	p = c + 16
	goto c
k:
	m.StepsLeft = b - 1
	aM = Fn4562(m, 12717248, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = b
	return
n:
	v = 8
	q = int32(uint32(d)>>(uint(v)%32)) - 1
	r = c + 12
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		p = c + v
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn602(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		q = q - 1
		r = r + 4
		goto x
	}
a:
	m.StepsLeft = b
	return
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if N == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	x = O - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4646(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto b
	}
	s = 1
	t = c + 16
	z = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(s) {
		p = c + 12
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn602(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = s + 1
	t = t + 4
	z = T
	goto y
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn154(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	A = V - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	if uint32(d) < 68 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X&64 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aa&64 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn602(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn602(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn602(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn602(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = c + 40
	goto c
z:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aA == 6 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	u = aF
	o = aE
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aG != 0 {
		goto C
	}
l:
	u = u - 1
	o = o + (aD<<1&8 ^ 24)
	goto B
j:
	goto z
g:
	j = 0
	goto j
t:
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(au) <= uint32(i) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	G = av + i<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aw != 0 {
		j = G
		goto j
	}
	goto g
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if az == 0 {
		j = l
		goto j
	}
	goto w
A:
	m.StepsLeft = b - 1
	aB = Fn4559(m, 12717248, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aI = Fn4559(m, 12717248, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, f, G, g, Y, h, Z, aa, H, ab, I, J, K, ac, ad int32
	var L, e, i, ae, j, k, N, l, af, n, ag, ah, O, ai, P, Q int32
	var R, aj, ak, al, am, an, o, ao, p, ap, q, aq, ar, as, S, r int32
	var at, au, av, aw, s, ax, t, ay, u, az, aA, aB, v, T, aC, aD int32
	var w, aE, x, aF, y, aG, aH, aI, z, U, aJ, aK, c, aL, A, aM int32
	var B, aN, aO, aP, V, C, aQ, aR, aS, aT, D, aU, E, aV, aW, aX int32
	var W, F, aY, aZ int32
	_, _, _, _, _, _, _ = Z, ag, aq, az, aG, aN, aV
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(uint32(d) < uint32(X)) {
		m.StepsLeft = b
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = G + 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(Y) {
		I = f
		J = g
		K = G
		goto d
	}
	h = g
e:
	m.StepsLeft = b - 1
	Z = Fn5011(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = h
	K = ab
d:
	ac = 23331
	*(*uint16)(unsafe.Add(a, uint32(I+K)+16)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+d<<2)))
	e = 0
	i = L + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(e) < uint32(ae) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aF) {
		z = x
		U = w
		goto i
	}
	y = x
j:
	m.StepsLeft = b - 1
	aG = Fn5011(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	U = aI
i:
	aJ = 93
	*(*uint8)(unsafe.Add(a, uint32(z+U+15))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = z
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = aT + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(aU) {
		W = c
		F = D
		goto m
	}
	E = D
n:
	m.StepsLeft = b - 1
	aV = Fn5011(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = aX
	F = E
m:
	aY = 32
	*(*uint8)(unsafe.Add(a, uint32(W+F+15))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = F
o:
	d = d + 1
	goto b
c:
	h = 2
	goto e
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if e != 0 {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn619(m, l0, al, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if an != 0 {
		goto r
	}
s:
	e = e + 1
	i = i + 4
	goto f
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = N + 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(af) {
		P = l
		Q = k
		R = N
		goto u
	}
	n = l
v:
	m.StepsLeft = b - 1
	ag = Fn5011(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = n
	Q = O
	R = ai
u:
	aj = 8236
	*(*uint16)(unsafe.Add(a, uint32(Q+R)+16)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = P
	goto q
t:
	n = 2
	goto v
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ap) {
		S = o
		r = p
		goto x
	}
	q = p
y:
	m.StepsLeft = b - 1
	aq = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = as
	r = q
x:
	at = 40
	*(*uint8)(unsafe.Add(a, uint32(S+r+15))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = r
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn606(m, l0, av, 0, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(ay) {
		v = t
		T = s
		goto A
	}
	u = t
B:
	m.StepsLeft = b - 1
	az = Fn5011(m, l0, u, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	T = aB
A:
	aC = 41
	*(*uint8)(unsafe.Add(a, uint32(v+T+15))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = v
	goto s
w:
	q = 1
	goto y
z:
	u = 1
	goto B
h:
	y = 1
	goto j
k:
	if c == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(aM) {
		V = c
		C = A
		goto D
	}
	B = A
E:
	m.StepsLeft = b - 1
	aN = Fn5011(m, l0, B, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aP
	C = B
D:
	aQ = 10
	*(*uint8)(unsafe.Add(a, uint32(V+C+15))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = C
	m.StepsLeft = b - 1
	Fn611(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto o
C:
	B = 1
	goto E
l:
	E = 1
	goto n
}
func Fn875(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, q, Z, c, C, r, aa, ab, ac, ad, d, D, E, F, ae, i int32
	var af, l, s, ag, G, H, t, n, j, u, I, f, v, ah, J, K int32
	var ai, L, w, N, O, aj, g, h, e, x, P, Q, ak, y, al, R int32
	var z, S, am, an, T, o, U, V, ao, ap, A int32
	var B, W, X, p, Y int64
	k = l0
	q = l4
	Z = m.G0
	c = Z - 32
	m.G0 = c
	C = 318
	if C <= l3 {
		goto d
	}
	r = l3
e:
	if k == 70 {
		goto f
	}
	m.StepsLeft = a - 1
	ac = Fn876(m, l1, r+1, c+28, l5, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	d = ac
h:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((D|32-97)&255) <= 25 {
		goto i
	}
	if k == 70 {
		goto j
	}
	*(*uint8)(unsafe.Add(b, uint32(l6))) = uint8(D)
	N = d + 1
	O = 0
	if l2|base.B2i32(O < l3) == O {
		goto k
	}
	aj = 46
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(aj)
	g = l6 + 2
	h = N
a:
	e = g
	x = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if P != 0 {
		goto m
	}
	if k == 70 {
		A = e
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(k)
	ak = *(*int32)(unsafe.Add(b, uint32(c)+28))
	y = ak - 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y
	if y != 0 {
		goto n
	}
	ap = 12331
	*(*uint16)(unsafe.Add(b, uint32(e)+1)) = uint16(ap)
	A = e + 3
c:
	*(*int32)(unsafe.Add(b, uint32(l7))) = A - l6
o:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return l6
d:
	r = C
	goto e
f:
	m.StepsLeft = a - 1
	aa = Fn876(m, l1, r, c+28, l5, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		d = aa
		goto h
	}
g:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	E = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l7))) = E
	F = E + 1
	if F != 0 {
		goto p
	}
q:
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(ae)
	goto o
p:
	base.MemoryCopy(m, l6, d, F)
	goto q
j:
	i = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if i <= 0 {
		goto r
	}
	H = i - 319
	if uint32(H) <= uint32(i) {
		goto s
	}
	t = 0
t:
	n = l6
	j = d
	u = i - t
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = u - 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = I
	if u <= 0 {
		goto v
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(ai)
	L = 1
	n = n + L
	j = j + L
	u = I
	goto u
b:
	g = w
	h = d
	goto a
w:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 1
	w = l
	goto b
r:
	if base.F64_eq(l1, float64(0)) != 0 {
		goto x
	}
y:
	af = 48
	*(*uint8)(unsafe.Add(b, uint32(l6))) = uint8(af)
	if 0 < l3 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(q)
	w = l6 + 2
	goto b
x:
	if l3 <= 0 {
		g = l6
		h = d
		goto a
	}
	goto y
z:
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(q)
	l = l6 + 2
	s = i
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto w
	}
	ag = 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(ag)
	G = 1
	l = l + G
	s = s + G
	goto B
A:
	w = l6 + 1
	goto b
s:
	t = H
	goto t
v:
	f = n
	v = t
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < v {
		goto D
	}
	K = 0
	if base.B2i32(l2 == K)&base.B2i32(l3 <= K) != 0 {
		g = f
		h = j
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(q)
	g = f + 1
	h = j
	goto a
D:
	ah = 48
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ah)
	J = 1
	f = f + J
	v = v - J
	goto C
k:
	g = l6 + 1
	h = N
	goto a
m:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(P)
	Q = 1
	e = e + Q
	x = x + Q
	goto l
n:
	B = base.I64_extend_i32_s(y)
	W = 63
	X = B >> (uint(W) % 64)
	al = base.I32_wrap_i64(int64(uint64(B) >> (uint(W) % 64)))
	*(*uint8)(unsafe.Add(b, uint32(c+11))) = uint8(al)
	p = B ^ X - X
	R = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = R - 1
	S = z + (c + 28)
	Y = base.I64_div_u_s(p, int64(10))
	am = base.I32_wrap_i64(Y*246+p) + 48
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(am)
	if 9 < uint64(p) {
		p = Y
		R = z
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(c+12))) = 0 - z
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	if an != 0 {
		goto F
	}
	T = 43
G:
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(T)
	o = 2
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U - 1
	V = e + o
	if U == 0 {
		A = V
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(S+o-2))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(ao)
	o = o + 1
	goto H
F:
	T = 45
	goto G
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c, G, ap, o, H, I, aq, ar, p, q, J, K, as, at, L int32
	var r, N, au, s, h, av, t, O, aw, ax, P, ay, az, aA, aB, u int32
	var Q, aC, aD, aE, R, g, S, aF, v, aG, aH, T, U, aI, aJ, aK int32
	var aL, aM, V, e, aN, w, aO, x, W, aP, y, z, X, aQ, A, f int32
	var k, B, aR, i, aS, aT, aU, C, D, Y, Z, aa, E, ab, ac, aV int32
	var aW, aX, ad, ae, aY, aZ, a0, d, a1, j, af, ag, a2, F, a3, a4 int32
	var ah, a5, a6, l int32
	var ai, a7, aj, ak, al, am, an, a8, a9, n, ba, bb int64
	_, _, _ = az, aS, a4
	ao = m.G0
	c = ao - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto j
	}
k:
	if l3 != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	p = 8400623
n:
	if l2 != 0 {
		goto o
	}
	q = 3
p:
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if J != 0 {
		goto q
	}
	K = 9192484
r:
	m.StepsLeft = b - 1
	as = Fn1033(m, p, q, c+28, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = q
	r = p
	N = as
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	m.StepsLeft = b - 1
	Fn1125(m, c+28)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(l5&1 == s)|base.B2i32(h == s) == s {
		goto t
	}
	u = h
u:
	if u == 0 {
		goto e
	}
	Q = u
v:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aC == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn973(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	l = R
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
j:
	m.StepsLeft = b - 1
	Fn973(m, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	if l2 != 0 {
		goto w
	}
	o = 8762000
x:
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	if H != 0 {
		goto y
	}
	I = 9192484
z:
	m.StepsLeft = b - 1
	aq = Fn1048(m, l3, o, c+28, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = l2
	r = o
	N = aq
	goto s
w:
	o = l1
	goto x
y:
	I = H
	goto z
m:
	p = l1
	goto n
o:
	q = l2
	goto p
q:
	K = J
	goto r
e:
	if l4 != 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if T != 0 {
		x = T
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if U != 0 {
		x = U
		goto d
	}
	l = 0
	goto c
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if av == 0 {
		Q = h
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	O = int32(*(*int8)(unsafe.Add(a, uint32(t)+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	if O != 0 {
		goto B
	}
	P = 32
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(P)
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	az = Fn527(m, ay, 0, 8460148, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = aB
	goto u
B:
	P = O
	goto C
b:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
	B = c + 32
	aR = m.G0
	i = aR - 16
	m.G0 = i
	if B != 0 {
		goto D
	}
E:
	m.G0 = i + 16
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn954(m, f, a9)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a8
	if l3|base.B2i32(L != 3) != 0 {
		goto f
	}
	C = r
	D = 8400623
	Y = 3
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == aa {
		goto G
	}
	ac = Z - aa
H:
	if ac != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn973(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
I:
	l = 1
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aJ
	*(*uint32)(unsafe.Add(a, uint32(e)+56)) = uint32(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aL
	f = e
	k = w
	goto b
g:
	*(*uint32)(unsafe.Add(a, uint32(A)+56)) = uint32(aj)
	f = A
	k = 0
	goto b
K:
	a7 = *(*int64)(unsafe.Add(a, uint32(g-16)))
	m.StepsLeft = b - 1
	X = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+216)) = 1
	A = X
	aj = a7
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = z
	f = y
	k = z
	goto b
d:
	m.StepsLeft = b - 1
	W = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+216)) = 3
	y = W
	z = x
	goto h
L:
	aO = *(*int32)(unsafe.Add(a, uint32(g-16)))
	x = aO
	goto d
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(g-4)))
	ai = *(*int64)(unsafe.Add(a, uint32(g-16)))
	aK = *(*int32)(unsafe.Add(a, uint32(g-8)))
	m.StepsLeft = b - 1
	aL = Fn4987(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	e = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = V
	w = 0
	switch V - 1 {
	case 0:
		A = e
		aj = ai
		goto g
	case 1:
		goto J
	case 2:
		y = e
		z = w
		goto h
	default:
		f = e
		k = w
		goto b
	}
A:
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	S = g - 20
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	switch aF - 1 {
	case 0:
		goto K
	case 1:
		goto M
	case 2:
		goto L
	default:
	}
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8462539, v)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = v
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	aS = Fn10427(m, 0, 1000, i+8)
	a = m.M
	b = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	am = 1000000000
	an = base.I64_div_u_s(al, am)
	*(*int64)(unsafe.Add(a, uint32(B))) = an
	aT = base.I32_div_u_s(base.I32_wrap_i64(al-an*am), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(aT)
	goto E
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 2
	if l5&ad != 0 {
		goto N
	}
	ae = ad
O:
	m.StepsLeft = b - 1
	Fn1053(m, aX, f, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn970(m, aZ, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	n = *(*int64)(unsafe.Add(a, uint32(d)+176))
	af = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch a2 - 1 {
	case 0, 1:
		goto P
	case 2:
		goto Q
	default:
	}
	m.StepsLeft = b - 1
	Fn952(m, d, n)
	a = m.M
	b = m.StepsLeft
i:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	m.G0 = j + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+196)) = 0
	m.StepsLeft = b - 1
	Fn973(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto I
G:
	E = 1
	ab = Y - E
	if ab != 0 {
		C = C + E
		D = D + E
		Y = ab
		goto F
	}
	ac = 0
	goto H
N:
	ae = 3
	goto O
Q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	a4 = Fn949(m, n, a3, j+12, F, F)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn952(m, d, ba+bb)
	a = m.M
	b = m.StepsLeft
	goto i
P:
	m.StepsLeft = b - 1
	Fn952(m, d, base.I64_extend_i32_s(af*3600)+(n+base.I64_extend_i32_s(ag)))
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn1237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, k, f, aG, F, G, u, v, H, I, aH, aI, J, l int32
	var K, n, L, aJ, N, O, P, Q, aK, aL, R, aM, aN, aO, aP, aQ int32
	var S, g, T, U, V, o, h, aR, W, X, w, x, Y, Z, aS, aT int32
	var aa, p, ab, q, ac, aU, ad, ae, af, aV, ag, aW, aX, ah, aY, aZ int32
	var a0, ai, i, aj, ak, al, r, j, a1, am, an, y, z, ao, ap, a2 int32
	var a3, aq, s, ar, t, as, a4, at, au, av, a5, aw, a6, a7, ax, a8 int32
	var a9, ba, ay, A, d, bb, B, bc, bd, be, az, bf, bg, bh, bi, C int32
	var bj, aA, aB, aC, aD, aE, aF, c int32
	m.StepsLeft = b - 1
	e = Fn4501(m, l1, 8409814, 5)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 8 {
		goto h
	}
	S = D
i:
	if S != 1 {
		goto b
	}
j:
	m.StepsLeft = b - 1
	g = Fn4501(m, l1, 8574407, 3)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 8 {
		goto k
	}
	ai = T
l:
	if ai != 1 {
		goto b
	}
m:
	m.StepsLeft = b - 1
	i = Fn4501(m, l1, 8414415, 7)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 8 {
		goto n
	}
	ay = aj
o:
	if ay != 1 {
		goto b
	}
p:
	m.StepsLeft = b - 1
	A = Fn4501(m, l1, 8512017, 8)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto b
	}
	d = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bb != 8 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	if bc != bd {
		c = d
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B-8))))
	if be != 1 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az != 0 {
		goto q
	}
g:
	bg = *(*int32)(unsafe.Add(a, uint32(B-16)))
	m.StepsLeft = b - 1
	bh = Fn978(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bh
	m.StepsLeft = b - 1
	C = Fn4501(m, l1, 8451868, 11)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		c = d
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bj != 4 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA
	m.StepsLeft = b - 1
	aB = Fn4501(m, l1, 8540985, 18)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		c = d
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if aC&254 != 2 {
		c = d
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(aC == 3))
	m.StepsLeft = b - 1
	aD = Fn4501(m, l1, 8541004, 16)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		c = d
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if aE&254 != 2 {
		c = d
		goto a
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(aE == 3))
	c = aF
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if k != f {
		goto r
	}
	N = E
s:
	O = N - 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		c = 0
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto t
	}
	R = P
u:
	m.StepsLeft = b - 1
	aM = Fn975(m, R)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	goto j
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	S = aQ
	goto i
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aG&1 != 0 {
		goto w
	}
	J = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == f)
	if l == f {
		n = K
		goto d
	}
	if l != 0 {
		J = l
		goto x
	}
	n = K
d:
	L = n
y:
	if L == 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	N = aJ
	goto s
w:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto z
	}
	G = F + 1
	u = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = G - 1
	H = 0
	I = base.B2i32(v != H)
	if v == H {
		n = I
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+u)))
	if aI != f {
		G = v
		u = u + 4
		goto A
	}
	n = I
	goto d
z:
	L = 0
	goto y
t:
	m.StepsLeft = b - 1
	Fn973(m, Q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(O)))
		R = aL
		goto u
	}
c:
	m.StepsLeft = b
	return 0
k:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(V)+16))
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	if o != h {
		goto B
	}
	ad = V
C:
	ae = ad - 8
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		c = U
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aV == 0 {
		c = U
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto D
	}
	ah = af
E:
	m.StepsLeft = b - 1
	aY = Fn975(m, ah)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	goto m
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ai = a0
	goto l
B:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aR&1 != 0 {
		goto G
	}
	aa = o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == h)
	if p == h {
		q = ab
		goto e
	}
	if p != 0 {
		aa = p
		goto H
	}
	q = ab
e:
	ac = q
I:
	if ac == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aU
	goto C
G:
	W = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if W == 0 {
		goto J
	}
	X = W + 1
	w = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = X - 1
	Y = 0
	Z = base.B2i32(x != Y)
	if x == Y {
		q = Z
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+288))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+w)))
	if aT != h {
		X = x
		w = w + 4
		goto K
	}
	q = Z
	goto e
J:
	ac = 0
	goto I
D:
	m.StepsLeft = b - 1
	Fn973(m, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = aX
	goto E
n:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(al)+16))
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	if r != j {
		goto L
	}
	at = al
M:
	au = at - 8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		c = ak
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a5 == 0 {
		c = ak
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		goto N
	}
	ax = av
O:
	m.StepsLeft = b - 1
	a8 = Fn975(m, ax)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto p
P:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ay = ba
	goto o
L:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a1&1 != 0 {
		goto Q
	}
	aq = r
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(s == j)
	if s == j {
		t = ar
		goto f
	}
	if s != 0 {
		aq = s
		goto R
	}
	t = ar
f:
	as = t
S:
	if as == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	at = a4
	goto M
Q:
	am = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if am == 0 {
		goto T
	}
	an = am + 1
	y = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = an - 1
	ao = 0
	ap = base.B2i32(z != ao)
	if z == ao {
		t = ap
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+y)))
	if a3 != j {
		an = z
		y = y + 4
		goto U
	}
	t = ap
	goto f
T:
	as = 0
	goto S
N:
	m.StepsLeft = b - 1
	Fn973(m, aw)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = a7
	goto O
q:
	m.StepsLeft = b - 1
	Fn977(m, az)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn1473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var o, D, p, E, q, j, F, r, G, s, t, u, v, H, g int32
	var I, k, c, d, w, a, x, f, y, z, h, A, l, B, C, i float64
	var n int64
	o = 1
	D = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if D != o {
		goto d
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if F == 5 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	k = Fn699(m, j, r)
	e = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_eq(k, k) != 0 {
		c = k
		goto c
	}
	s = r
	t = j
	u = 9
	v = 20
f:
	m.StepsLeft = b - 1
	Fn672(m, u, s, 0, v, t)
	e = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	n = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if 1072693248 <= uint32(g) {
		goto g
	}
	if uint32(g) <= 1071644671 {
		goto h
	}
	w = float64(1)
	a = base.F64_mul(base.F64_sub(w, base.F64_abs(c)), float64(0.5))
	x = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), w))
	f = base.F64_sqrt(a)
	if 1072640819 <= uint32(g) {
		goto i
	}
	z = float64(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	A = base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(f, h))
	l = base.F64_add(base.F64_sub(base.F64_sub(z, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(f, f), x), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(A, A)))), z)
j:
	if n < 0 {
		goto k
	}
	B = l
l:
	C = B
m:
	i = C
a:
	*(*float64)(unsafe.Add(e, uint32(l1))) = i
	m.StepsLeft = b
	return
d:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	e = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	I = *(*float64)(unsafe.Add(e, uint32(j)))
	c = I
	goto c
g:
	if base.I32_wrap_i64(n)|(g-1072693248) == 0 {
		i = base.F64_add(base.F64_mul(c, float64(1.5707963267948966)), float64(7.52316384526264e-37))
		goto a
	}
	i = base.F64_div(float64(0), base.F64_sub(c, c))
	goto a
h:
	if uint32(g+-1048576) < 1044381696 {
		C = c
		goto m
	}
	d = base.F64_mul(c, c)
	i = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), c)
	goto a
i:
	y = base.F64_add(base.F64_mul(f, x), f)
	l = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(y, y), float64(-6.123233995736766e-17)))
	goto j
k:
	B = base.F64_neg(l)
	goto l
}
func Fn1611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cD, o, bg, cE, aF, cF, cG, bh, bi, cH, J, aG, cI, cJ, bj int32
	var bk, cK, K, cL, aH, cM, bl, bm, cN, cO, cP, S, cQ, aI, aJ, bn int32
	var cR, aK, aL, aM, c, p, f, bo, bp, bq, d, L, br, e, cS, bs int32
	var T, aN, U, cT, bt, V, aO, W, cU, aP, X, aQ, Y, cV, bu, bv int32
	var q, r, N, bw, cW, Z, aR, cX, bx, by, bz, bA, aS, bB, aT, y int32
	var z, aa, bC, cY, bD, bE, j, bF, g, ab, cZ, bG, ac, aU, ad, c0 int32
	var bH, ae, aV, af, c1, aW, ag, aX, ah, c2, bI, bJ, s, t, O, bK int32
	var c3, ai, aY, c4, bL, bM, bN, bO, aZ, bP, a0, A, B, aj, bQ, c5 int32
	var bR, bS, bT, C, bU, bV, a1, a2, bW, bX, c6, c7, k, h, i, bY int32
	var ak, bZ, c8, c9, da, db, al, l, am, dc, an, a3, ao, dd, ap, a4 int32
	var aq, de, b0, ar, a5, as, df, b1, u, v, P, b2, dg, at, a6, dh int32
	var b3, b4, b5, b6, a7, b7, a8, D, E, au, b8, di, b9, ca, cb, F int32
	var av, n, aw, dj, ax, a9, ay, dk, az, ba, aA, dl, cc, aB, bb, aC int32
	var dm, cd, w, x, Q, ce, dn, aD, bc, do, cf, cg, ch, ci, bd, cj int32
	var be, G, H, aE, ck, dp, cl, cm, cn, I, co, cp, cq, bf, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, dq, cB, cC int32
	R = 0
	cD = m.G0
	o = cD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bg&-2 != 2 {
		goto v
	}
	aF = l0 + 48
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cF == 6 {
		goto w
	}
	bh = 1
	m.StepsLeft = b - 1
	bi = Fn689(m, aF, bh)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if bi == 0 {
		cs = aF
		ct = bh
		goto l
	}
	J = bi
x:
	aG = l0 - -64
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cI == 6 {
		goto y
	}
	bj = 2
	m.StepsLeft = b - 1
	bk = Fn689(m, aG, bj)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if bk == 0 {
		cs = aG
		ct = bj
		goto l
	}
	K = bk
z:
	if bg == 2 {
		goto A
	}
	aH = l0 + 80
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cM == 4 {
		goto B
	}
	bm = 3
	m.StepsLeft = b - 1
	cN = Fn696(m, aH, o+12, bm)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		cu = aH
		cv = bm
		cw = 0
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = cP
C:
	if S < 0 {
		goto D
	}
	aJ = S
E:
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(aJ) <= uint32(bn) {
		aK = aJ
		aL = bn
		goto n
	}
F:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691262, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
j:
	m.G0 = o + 16
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn672(m, cA, cz, 0, cy, cx)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto j
v:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE == 0 {
		cx = R
		cy = R
		cz = R
		cA = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
m:
	cx = cu
	cy = cw
	cz = cv
	cA = 9
	goto o
l:
	cu = cs
	cv = ct
	cw = 4
	goto m
w:
	cG = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = cG
	goto x
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	K = cJ
	goto z
n:
	aM = J + 16
	c = aM + aK
	p = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if p == 0 {
		cr = c
		goto p
	}
	f = aL - aK
	if uint32(f) < uint32(p) {
		goto k
	}
	bo = K + 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[25]))))
	d = base.I32_extend8_s(bq)
	L = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[26]))))
	e = base.I32_extend8_s(br)
	if base.B2i32(c&3 == L)|base.B2i32(f == L) == L {
		goto G
	}
	q = c
	r = f
	N = base.B2i32(f != L)
f:
	if N == 0 {
		goto q
	}
	bw = e & 255
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(bw == cW)|base.B2i32(uint32(r) < 4) == 0 {
		goto H
	}
	bB = q
	aT = r
I:
	if aT == 0 {
		goto q
	}
	y = bB
	z = aT
b:
	aa = y
	bC = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if e&255 == cY {
		goto K
	}
	bD = 1
	bE = bC - bD
	if bE != 0 {
		aa = aa + bD
		bC = bE
		goto J
	}
q:
	j = 0
L:
	if bq != br {
		goto M
	}
	C = L
N:
	if uint32(j) < uint32(C) {
		goto O
	}
	bU = C
P:
	if j != 0 {
		goto Q
	}
	bV = C
R:
	if C != 0 {
		goto S
	}
	a1 = j
T:
	if p == 1 {
		bf = a1
		goto r
	}
	a2 = aL + aM - p
	bW = p - 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bo+bW))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[26]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[25]))))
	k = a1
	h = j
	i = C
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(k == 0)|base.B2i32(uint32(a2) < uint32(k)) != 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bW))))
	if base.B2i32(bY != c6)&base.B2i32(bY != c7) == 0 {
		goto V
	}
W:
	if k == h {
		goto X
	}
	F = h
Y:
	if k == i {
		goto Z
	}
	I = i
aa:
	if uint32(F) < uint32(I) {
		goto ab
	}
	co = I
ac:
	if F != 0 {
		goto ad
	}
	cp = I
ae:
	if I != 0 {
		goto af
	}
	cq = F
ag:
	k = cq
	h = F
	i = I
	goto U
A:
	cL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aK = 0
	aL = cL
	goto n
B:
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl
	S = bl
	goto C
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aI = cQ + S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	if aI < 0 {
		goto F
	}
	aJ = aI
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cr - aM
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
G:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cS == e&255 {
		goto ah
	}
	bs = 1
	T = f - bs
	aN = 0
	U = c + bs
	if base.B2i32(U&3 == aN)|base.B2i32(T == aN) != 0 {
		q = U
		r = T
		N = base.B2i32(T != aN)
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cT == e&255 {
		y = U
		z = T
		goto b
	}
	bt = 2
	V = f - bt
	aO = 0
	W = c + bt
	if base.B2i32(W&3 == aO)|base.B2i32(V == aO) != 0 {
		q = W
		r = V
		N = base.B2i32(V != aO)
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cU == e&255 {
		y = W
		z = V
		goto b
	}
	aP = 3
	X = f - aP
	aQ = 0
	Y = c + aP
	if base.B2i32(Y&aP == aQ)|base.B2i32(X == aQ) != 0 {
		q = Y
		r = X
		N = base.B2i32(X != aQ)
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cV == e&255 {
		y = Y
		z = X
		goto b
	}
	bu = 4
	bv = f - bu
	q = c + bu
	r = bv
	N = base.B2i32(bv != 0)
	goto f
ah:
	y = c
	z = f
	goto b
H:
	Z = q
	aR = r
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	bx = cX ^ bw*16843009
	by = -2139062144
	if (16843008-bx|bx)&by != by {
		y = Z
		z = aR
		goto b
	}
	bz = 4
	bA = Z + bz
	aS = aR - bz
	if 3 < uint32(aS) {
		Z = bA
		aR = aS
		goto ai
	}
	bB = bA
	aT = aS
	goto I
K:
	j = aa
	goto L
M:
	if j != 0 {
		goto aj
	}
	bF = f
ak:
	if p == 1 {
		goto al
	}
	g = f
am:
	ab = 0
	if base.B2i32(c&3 == ab)|base.B2i32(g == ab) == ab {
		goto an
	}
	s = c
	t = g
	O = base.B2i32(g != ab)
g:
	if O == 0 {
		goto s
	}
	bK = d & 255
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(bK == c3)|base.B2i32(uint32(t) < 4) == 0 {
		goto ao
	}
	bP = s
	a0 = t
ap:
	if a0 == 0 {
		goto s
	}
	A = bP
	B = a0
c:
	aj = A
	bQ = B
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d&255 == c5 {
		goto ar
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		aj = aj + bR
		bQ = bS
		goto aq
	}
s:
	bT = 0
as:
	C = bT
	goto N
aj:
	bF = j - c
	goto ak
al:
	g = bF
	goto am
an:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cZ == d&255 {
		goto at
	}
	bG = 1
	ac = g - bG
	aU = 0
	ad = c + bG
	if base.B2i32(ad&3 == aU)|base.B2i32(ac == aU) != 0 {
		s = ad
		t = ac
		O = base.B2i32(ac != aU)
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c0 == d&255 {
		A = ad
		B = ac
		goto c
	}
	bH = 2
	ae = g - bH
	aV = 0
	af = c + bH
	if base.B2i32(af&3 == aV)|base.B2i32(ae == aV) != 0 {
		s = af
		t = ae
		O = base.B2i32(ae != aV)
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c1 == d&255 {
		A = af
		B = ae
		goto c
	}
	aW = 3
	ag = g - aW
	aX = 0
	ah = c + aW
	if base.B2i32(ah&aW == aX)|base.B2i32(ag == aX) != 0 {
		s = ah
		t = ag
		O = base.B2i32(ag != aX)
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if c2 == d&255 {
		A = ah
		B = ag
		goto c
	}
	bI = 4
	bJ = g - bI
	s = c + bI
	t = bJ
	O = base.B2i32(bJ != 0)
	goto g
at:
	A = c
	B = g
	goto c
ao:
	ai = s
	aY = t
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = c4 ^ bK*16843009
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		A = ai
		B = aY
		goto c
	}
	bN = 4
	bO = ai + bN
	aZ = aY - bN
	if 3 < uint32(aZ) {
		ai = bO
		aY = aZ
		goto au
	}
	bP = bO
	a0 = aZ
	goto ap
ar:
	bT = aj
	goto as
O:
	bU = j
	goto P
Q:
	bV = bU
	goto R
S:
	a1 = bV
	goto T
r:
	if bf != 0 {
		cr = bf
		goto p
	}
	goto k
V:
	ak = 17
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = ak + K
	if uint32(p+K+15) <= uint32(bZ) {
		bf = k
		goto r
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[26]))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ak+k-16))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[26]))))
	if c9 == db {
		ak = ak + 1
		goto av
	}
	goto W
X:
	al = h + 1
	l = a2 - h
	am = 0
	if base.B2i32(al&3 == am)|base.B2i32(l == am) == am {
		goto aw
	}
	u = al
	v = l
	P = base.B2i32(l != am)
h:
	if P == 0 {
		goto t
	}
	b2 = e & 255
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(b2 == dg)|base.B2i32(uint32(v) < 4) == 0 {
		goto ax
	}
	b7 = u
	a8 = v
ay:
	if a8 == 0 {
		goto t
	}
	D = b7
	E = a8
d:
	au = D
	b8 = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if e&255 == di {
		goto aA
	}
	b9 = 1
	ca = b8 - b9
	if ca != 0 {
		au = au + b9
		b8 = ca
		goto az
	}
t:
	cb = 0
aB:
	F = cb
	goto Y
aw:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dc == e&255 {
		goto aC
	}
	an = l - 1
	a3 = 0
	ao = h + 2
	if base.B2i32(ao&3 == a3)|base.B2i32(an == a3) != 0 {
		u = ao
		v = an
		P = base.B2i32(an != a3)
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dd == e&255 {
		D = ao
		E = an
		goto d
	}
	ap = l - 2
	a4 = 0
	cB = 3
	aq = h + cB
	if base.B2i32(aq&cB == a4)|base.B2i32(ap == a4) != 0 {
		u = aq
		v = ap
		P = base.B2i32(ap != a4)
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if de == e&255 {
		D = aq
		E = ap
		goto d
	}
	b0 = 3
	ar = l - b0
	a5 = 0
	as = h + 4
	if base.B2i32(as&b0 == a5)|base.B2i32(ar == a5) != 0 {
		u = as
		v = ar
		P = base.B2i32(ar != a5)
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if df == e&255 {
		D = as
		E = ar
		goto d
	}
	b1 = l - 4
	u = h + 5
	v = b1
	P = base.B2i32(b1 != 0)
	goto h
aC:
	D = al
	E = l
	goto d
ax:
	at = u
	a6 = v
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	b3 = dh ^ b2*16843009
	b4 = -2139062144
	if (16843008-b3|b3)&b4 != b4 {
		D = at
		E = a6
		goto d
	}
	b5 = 4
	b6 = at + b5
	a7 = a6 - b5
	if 3 < uint32(a7) {
		at = b6
		a6 = a7
		goto aD
	}
	b7 = b6
	a8 = a7
	goto ay
aA:
	cb = au
	goto aB
Z:
	av = i + 1
	n = a2 - i
	aw = 0
	if base.B2i32(av&3 == aw)|base.B2i32(n == aw) == aw {
		goto aE
	}
	w = av
	x = n
	Q = base.B2i32(n != aw)
i:
	if Q == 0 {
		goto u
	}
	ce = d & 255
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(ce == dn)|base.B2i32(uint32(x) < 4) == 0 {
		goto aF
	}
	cj = w
	be = x
aG:
	if be == 0 {
		goto u
	}
	G = cj
	H = be
e:
	aE = G
	ck = H
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if d&255 == dp {
		goto aI
	}
	cl = 1
	cm = ck - cl
	if cm != 0 {
		aE = aE + cl
		ck = cm
		goto aH
	}
u:
	cn = 0
aJ:
	I = cn
	goto aa
aE:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dj == d&255 {
		goto aK
	}
	ax = n - 1
	a9 = 0
	ay = i + 2
	if base.B2i32(ay&3 == a9)|base.B2i32(ax == a9) != 0 {
		w = ay
		x = ax
		Q = base.B2i32(ax != a9)
		goto i
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dk == d&255 {
		G = ay
		H = ax
		goto e
	}
	az = n - 2
	ba = 0
	cC = 3
	aA = i + cC
	if base.B2i32(aA&cC == ba)|base.B2i32(az == ba) != 0 {
		w = aA
		x = az
		Q = base.B2i32(az != ba)
		goto i
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dl == d&255 {
		G = aA
		H = az
		goto e
	}
	cc = 3
	aB = n - cc
	bb = 0
	aC = i + 4
	if base.B2i32(aC&cc == bb)|base.B2i32(aB == bb) != 0 {
		w = aC
		x = aB
		Q = base.B2i32(aB != bb)
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dm == d&255 {
		G = aC
		H = aB
		goto e
	}
	cd = n - 4
	w = i + 5
	x = cd
	Q = base.B2i32(cd != 0)
	goto i
aK:
	G = av
	H = n
	goto e
aF:
	aD = w
	bc = x
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	cf = do ^ ce*16843009
	cg = -2139062144
	if (16843008-cf|cf)&cg != cg {
		G = aD
		H = bc
		goto e
	}
	ch = 4
	ci = aD + ch
	bd = bc - ch
	if 3 < uint32(bd) {
		aD = ci
		bc = bd
		goto aL
	}
	cj = ci
	be = bd
	goto aG
aI:
	cn = aE
	goto aJ
ab:
	co = F
	goto ac
ad:
	cp = co
	goto ae
af:
	cq = cp
	goto ag
}
func Fn1615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, g, n, x, Z, o, aa, ab, y, z, ac, j, A, B, p int32
	var ad, ae, C, af, ag, q, ah, ai, D, E, aj, r, ak, c, k, e int32
	var al, d, h, am, F, s, t, an, G, u, H, f, ao, I, J, l int32
	var i, K, v, L, N, ap, aq, O, P, Q, R, S, T, U, V, W int32
	var X, ar int32
	w = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 76
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto f
	}
	o = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto g
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn689(m, o, y)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z == 0 {
		P = o
		Q = y
		goto d
	}
	j = z
h:
	A = 2
	B = 8761897
	if n == 1 {
		c = A
		k = B
		goto c
	}
	p = l0 - -64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 4 {
		goto i
	}
	C = 2
	m.StepsLeft = b - 1
	af = Fn696(m, p, g+12, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	R = 9
	S = p
	T = C
j:
	U = R
	V = S
	W = T
	X = 0
k:
	m.StepsLeft = b - 1
	Fn672(m, U, W, 0, X, V)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		R = x
		S = w
		T = w
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	U = 9
	V = P
	W = Q
	X = 4
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	j = ab
	goto h
c:
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e <= 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(d) < uint32(e) {
		goto m
	}
	G = base.I32_div_u_s(d, e)
	u = G * e
	H = G + base.B2i32(d != u)
	m.StepsLeft = b - 1
	f = Fn4992(m, H, c, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H*c + d
	I = 16
	J = j + I
	l = J
	i = f + I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(J+d-e+1) {
		goto o
	}
	if d != u {
		goto p
	}
	N = i
q:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&64 != 0 {
		goto r
	}
	O = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto b
e:
	if n != 3 {
		c = A
		k = B
		goto c
	}
	q = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 6 {
		goto t
	}
	D = 3
	m.StepsLeft = b - 1
	E = Fn689(m, q, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if E == 0 {
		P = q
		Q = D
		goto d
	}
	r = E
u:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = ak
	k = r + 16
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	goto e
t:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ai
	goto u
l:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	h = Fn4992(m, d, 1, c&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = d + c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	s = h + 16
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if t != 0 {
		goto v
	}
w:
	if c != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(s+F))) = uint8(an)
	goto b
v:
	base.MemoryCopy(m, s, j+16, t)
	goto w
x:
	base.MemoryCopy(m, s+t, k, c)
	goto y
o:
	if e != 0 {
		goto z
	}
A:
	K = e + i
	if c != 0 {
		goto B
	}
C:
	l = l + e
	i = c + K
	goto n
z:
	base.MemoryCopy(m, i, l, e)
	goto A
B:
	base.MemoryCopy(m, K, k, c)
	goto C
p:
	v = d - u
	if v != 0 {
		goto D
	}
E:
	L = v + i
	if c != 0 {
		goto F
	}
G:
	N = L + c
	goto q
D:
	base.MemoryCopy(m, i, l, v)
	goto E
F:
	base.MemoryCopy(m, L, k, c)
	goto G
r:
	O = 6
	goto s
}
func Fn1779(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn1780(m, am, 0)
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
	O = base.F64_gt(k, ad)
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
	if u < e {
		goto D
	}
	G = o
E:
	if e < u {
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
	Q = base.F64_gt(k, af)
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
	if aw < 0 {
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
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aP, V, ap, F, aq, W, ar, X, aQ, Y, as, d, t, e, j, l int32
	var u, i, v, n, w, g, x, b, y, f, z, h, A, o, B, at int32
	var p, au, C, av, Z, aw, ax, ay, r, aR, G, az, aA, aa, aS, ab int32
	var aB, ac, aC, aT, q, s, D, aU, H, aD, aE, I, ad, J, aF, aG int32
	var aV, aH, ae, aI, aJ, aW, af, ag, ah, ai, aj, ak, aK, K, al, am int32
	var an, ao, aL, k, aM, aN, aO, L, N, O, P, Q, R, E, S, T int32
	var U int32
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = l2
	ap = l3
	F = l4
	aq = aP
	W = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if ar != 0 {
		goto q
	}
	if F != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return 2
q:
	m.StepsLeft = c - 1
	X = Fn1376(m, ar)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	as = *(*int32)(unsafe.Add(a, uint32(X)+16))
	t = Y + as
	j = Y
	u = V
	v = ap
	w = F
	x = Y
	y = aq
	z = 0
	A = X
	B = as + W
	d = t
	e = j
	l = u
	i = v
	n = w
	g = x
	b = y
	f = z
	h = A
	o = B
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) <= uint32(e) {
		k = f
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch at {
	case 0:
		goto u
	case 1:
		goto d
	case 2:
		ay = e
		goto e
	case 3:
		G = e
		goto f
	case 4:
		aa = e
		goto g
	case 5:
		goto v
	case 6:
		I = e
		ad = g
		J = f
		goto h
	case 7:
		ae = e
		aI = g
		aJ = f
		goto i
	case 8:
		goto w
	case 9:
		goto x
	default:
		goto b
	}
t:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 9
	t = L
	j = N
	u = O
	v = P
	w = Q
	x = R
	y = E
	z = S
	A = T
	B = U
	d = t
	e = j
	l = u
	i = v
	n = w
	g = x
	b = y
	f = z
	h = A
	o = B
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h != aM {
		goto y
	}
z:
	V = l
	ap = i
	F = n
	aq = b
	W = o
	goto p
x:
	ao = d - e
	aL = 0
	if base.B2i32(ao == aL)|base.B2i32(e == g) == aL {
		goto A
	}
B:
	k = ao + f
	goto a
w:
	j = d
	e = j
	goto b
j:
	if aK&255 != 10 {
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		E = K
		S = al
		T = am
		U = an
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	t = af
	j = ag + 1
	u = ah
	v = ai
	w = aj
	x = ak
	y = K
	z = al
	A = am
	B = an
	d = t
	e = j
	l = u
	i = v
	n = w
	g = x
	b = y
	f = z
	h = A
	o = B
	goto b
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = d
	ag = ae
	ah = l
	ai = i
	aj = n
	ak = aI
	aK = aW
	K = b
	al = aJ
	am = h
	an = o
	goto j
C:
	if q != g {
		goto D
	}
	aH = s
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = aH - D
	k = D + f
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	k = aD
	goto a
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aF != 13 {
		af = d
		ag = I
		ah = l
		ai = i
		aj = n
		ak = ad
		aK = aF
		K = b
		al = J
		am = h
		an = o
		goto j
	}
	aG = I + 1
	if aG != d {
		ae = aG
		aI = ad
		aJ = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	k = J
	goto a
k:
	D = d - q
	if uint32(D) < uint32(s) {
		goto C
	}
	if q != g {
		goto G
	}
	H = s
H:
	aD = H + f
	aE = q + H
	if aE == d {
		goto F
	}
	I = aE
	ad = g + H
	J = aD
	goto h
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	q = e
	s = aT
	goto k
l:
	if aB&255 != 10 {
		L = d
		N = ab
		O = l
		P = i
		Q = n
		R = g
		E = b
		S = f
		T = h
		U = o
		goto c
	}
	ac = ab + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC == 0 {
		goto I
	}
	if d != ac {
		q = ac
		s = aC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	k = f
	goto a
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aa
	aB = aS
	goto l
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if az != 13 {
		ab = G
		aB = az
		goto l
	}
	aA = G + 1
	if aA != d {
		aa = aA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	k = f
	goto a
e:
	r = ay
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) <= uint32(r) {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch aR - 10 {
	case 0, 3:
		goto m
	default:
	}
	r = r + 1
	goto J
d:
	p = e
	au = base.B2i32(at == 0)
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) <= uint32(p) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	av = (C - 48) & 255
	if uint32(av) <= 9 {
		Z = av
		goto o
	}
	if uint32((C-65)&255) <= 5 {
		goto L
	}
	if 5 < uint32((C-97)&255) {
		goto M
	}
	Z = C - 87
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 268435456 <= uint32(aw) {
		L = d
		N = p
		O = l
		P = i
		Q = n
		R = g
		E = b
		S = f
		T = h
		U = o
		goto c
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = aw<<4 + Z
	p = p + ax
	au = 0
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto d
n:
	if d == p {
		k = f
		goto a
	}
	ay = p
	goto e
M:
	if au != 0 {
		L = d
		N = p
		O = l
		P = i
		Q = n
		R = g
		E = b
		S = f
		T = h
		U = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	goto n
L:
	Z = C - 55
	goto o
N:
	if d == r {
		k = f
		goto a
	}
	G = r
	goto f
m:
	goto N
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	j = ac
	e = j
	goto b
G:
	if s != 0 {
		goto O
	}
P:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aU
	goto H
O:
	base.MemoryCopy(m, g, q, s)
	goto P
D:
	if D != 0 {
		goto Q
	}
R:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = aV
	goto E
Q:
	base.MemoryCopy(m, g, q, D)
	goto R
A:
	base.MemoryCopy(m, g, e, ao)
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN != 0 {
		goto S
	}
	aO = i
T:
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	goto z
S:
	aO = aN
	goto T
r:
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	goto s
}
func Fn1990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ac, k, c, F, h, ad, G, ae, af, H, I, ag, ah, ai, aj int32
	var o, ak, J, p, K, g, al, am, i, q, x, an, ao, L, N, O int32
	var ap, P, aq, ar, as, r, at, au, Q, av, aw, ax, ay, az, aA, R int32
	var S, aB, s, T, f, U, d, y, z, A, e, V, W, l, B, aC int32
	var aD, X, aE, C, aF, aG, aH, aI, aJ, aK, aL, t, aM, aN, D, aO int32
	var Y, aP, u, aQ, aR, aS, aT, aU, Z, v, aV, aW, E, aa, aX, w int32
	var j int32
	var aY, ab int64
	_, _ = aJ, aT
	n = 0
	ac = m.G0
	k = ac - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if h == n {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= ae {
		goto o
	}
	H = h << 3
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ag&2 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ai = Fn4979(m, I, H)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	o = ai
q:
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	J = o
	p = ak
s:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	g = k + 8
	al = *(*int32)(unsafe.Add(a, uint32(p)+20))
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = am
	q = K
	x = al
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if an&4 != 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = q
	N = ao
	O = i + 24
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if aq == 1 {
		ar = *(*int32)(unsafe.Add(a, uint32(g)))
		as = *(*int32)(unsafe.Add(a, uint32(g)+4))
		r = 3
		*(*int32)(unsafe.Add(a, uint32(ar+as<<(uint(r)%32)))) = N
		at = *(*int32)(unsafe.Add(a, uint32(g)))
		au = *(*int32)(unsafe.Add(a, uint32(g)+4))
		Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
		av = Q<<10&12288 | Q&r
		*(*uint16)(unsafe.Add(a, uint32(at+au<<(uint(r)%32))+4)) = uint16(av)
		aw = *(*int32)(unsafe.Add(a, uint32(g)))
		ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
		ay = 0
		*(*uint16)(unsafe.Add(a, uint32(aw+ax<<(uint(r)%32))+6)) = uint16(ay)
		az = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = az + 1
	}
x:
	i = O
	q = L
	x = x - 1
	goto t
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
n:
	if l3 == 0 {
		j = n
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	if aY <= 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	G = Fn10419(m, l3)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto A
	}
B:
	j = n
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad <= 0 {
		j = n
		goto b
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[27])) = G
	goto B
h:
	j = -1
	goto b
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = af
	p = F
	goto s
p:
	m.StepsLeft = b - 1
	ah = Fn10610(m, I, H)
	a = m.M
	b = m.StepsLeft
	o = ah
	goto q
d:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto h
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l3 == 0 {
		s = -1
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 2147481 < ab {
		s = 2147483647
		goto e
	}
	R = base.I32_wrap_i64(ab) * 1000
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S <= 0 {
		s = R
		goto e
	}
	aB = base.I32_div_u_s(S+999999, int32(1000000))
	s = aB + R
e:
	m.StepsLeft = b - 1
	T = Fn10412(m, aA, h, s)
	a = m.M
	b = m.StepsLeft
	if T < 0 {
		goto C
	}
	y = 0
	if T == y {
		j = y
		goto b
	}
	z = 6
	A = 0
	e = y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(A < h)&base.B2i32(e < l2) == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aL + z
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		w = e
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	D = t - 6
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Y = Fn4575(m, aN, aO)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = aP
G:
	if u == 0 {
		w = e
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if aQ&64 != 0 {
		goto H
	}
	Z = 4
	v = l1 + e<<(uint(Z)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aW
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	aa = 12
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = int32(uint32(E)>>10)&aa | E&3 | int32(uint32(E)>>(uint(aa)%32))&Z
	aX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aX
	w = e + 1
f:
	z = z + 8
	A = A + 1
	e = w
	goto D
v:
	L = q + 1
	N = q
	O = i + 16
	goto w
C:
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	switch f {
	case 0:
		U = f
		goto i
	case 1, 3, 4, 5, 7:
		goto c
	case 2:
		goto j
	case 6:
		goto I
	case 8:
		goto k
	default:
	}
	switch f - 27 {
	case 0:
		goto J
	case 1:
		goto k
	case 2, 3, 4, 5:
		goto c
	case 6:
		goto l
	default:
	}
	switch f - 41 {
	case 0:
		goto l
	case 1, 2:
		goto c
	case 3:
		goto K
	default:
	}
	switch f - 48 {
	case 0:
		goto L
	case 1, 2, 3:
		goto c
	case 4:
		goto m
	default:
	}
	if f == 20 {
		goto M
	}
	if f == 58 {
		goto m
	}
	if f == 63 {
		goto j
	}
	if f != 73 {
		goto c
	}
	d = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto h
i:
	d = U
	goto a
c:
	U = 1
	goto i
m:
	d = 11
	goto a
I:
	d = 10
	goto a
l:
	d = 9
	goto a
j:
	d = 8
	goto a
J:
	d = 7
	goto a
K:
	d = 5
	goto a
M:
	d = 4
	goto a
k:
	d = 3
	goto a
L:
	d = 2
	goto a
E:
	V = 0
	if V < e {
		goto N
	}
	W = V
O:
	l = l1
	B = W
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		j = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	X = Fn4575(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	C = aE
R:
	if C == 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aF&32 == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aG == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	aJ = Fn1984(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
g:
	l = l + 16
	B = B - 1
	goto P
N:
	W = e
	goto O
Q:
	C = 0
	goto R
F:
	u = 0
	goto G
H:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	aT = Fn1984(m, aR, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	w = e
	goto f
}
func Fn2063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, an, g, p, h, ao, t, D, u, ap, v, E, w, aq, L, x int32
	var F, y, ar, N, i, j, q, O, as, z, G, at, P, Q, R, S int32
	var H, T, I, l, n, A, U, au, V, W, X, av, Y, B, aw, ax int32
	var ay, az, C, aA, J, aB, aC, aD, Z, aE, k, aF, aa, aG, aH, aI int32
	var aJ, d, aK, ab, e, aL, aM, ac, ad, r, K, ae, af, ag, aN, aO int32
	var ah, ai, s, aP, aQ, aR, aj, aS, o, aT, aU, aV, ak, aW, aX, al int32
	var aY, aZ, a0, am, a1, a2, a3, a4, f int32
	c = 0
	an = m.G0
	g = an - 32
	m.G0 = g
	p = l0 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(p&3 == c)|base.B2i32(h == c) == c {
		goto l
	}
	i = p
	j = h
	q = base.B2i32(h != c)
e:
	if q == 0 {
		goto g
	}
	O = 0
	as = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(O == as)|base.B2i32(uint32(j) < 4) == O {
		goto m
	}
	T = i
	I = j
n:
	if I == 0 {
		goto g
	}
	l = T
	n = I
c:
	A = l
	U = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if 0 == au {
		goto p
	}
	V = 1
	W = U - V
	if W != 0 {
		A = A + V
		U = W
		goto o
	}
g:
	X = 0
q:
	if X != 0 {
		goto r
	}
	Y = 12
	if l1 == 0 {
		J = Y
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn4501(m, l1, 8405021, 4)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		J = Y
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(B)+8)))
	if aw == 4 {
		goto s
	}
	m.StepsLeft = a - 1
	ay = Fn4660(m, B, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = ay
t:
	if 4294967267 < uint32(C-32) {
		J = C
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = C
	m.StepsLeft = a - 1
	Fn4474(m, 8604501, g+16)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = c
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return f
l:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ao == 0 {
		goto u
	}
	t = h - 1
	D = 0
	u = l0 + 17
	if base.B2i32(u&3 == D)|base.B2i32(t == D) != 0 {
		i = u
		j = t
		q = base.B2i32(t != D)
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ap == 0 {
		l = u
		n = t
		goto c
	}
	v = h - 2
	E = 0
	w = l0 + 18
	if base.B2i32(w&3 == E)|base.B2i32(v == E) != 0 {
		i = w
		j = v
		q = base.B2i32(v != E)
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aq == 0 {
		l = w
		n = v
		goto c
	}
	L = 3
	x = h - L
	F = 0
	y = l0 + 19
	if base.B2i32(y&L == F)|base.B2i32(x == F) != 0 {
		i = y
		j = x
		q = base.B2i32(x != F)
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ar == 0 {
		l = y
		n = x
		goto c
	}
	N = h - 4
	i = l0 + 20
	j = N
	q = base.B2i32(N != 0)
	goto e
u:
	l = p
	n = h
	goto c
m:
	z = i
	G = j
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(z)))
	P = at ^ 0
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		l = z
		n = G
		goto c
	}
	R = 4
	S = z + R
	H = G - R
	if 3 < uint32(H) {
		z = S
		G = H
		goto v
	}
	T = S
	I = H
	goto n
p:
	X = A
	goto q
r:
	m.StepsLeft = a - 1
	Fn4474(m, 8470202, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		f = c
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(g))) = J
	m.StepsLeft = a - 1
	aB = Fn880(m, g+22, 10, 8708030, g)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aD = Fn4501(m, l1, 8419858, 4)
	b = m.M
	a = m.StepsLeft
	if aD == 0 {
		goto h
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn10345(m, Z, 2, 8580110, Z)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	k = Fn4955(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 73014444032
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	aa = k + 16
	m.StepsLeft = a - 1
	aG = Fn1513(m, aa, 17, 1)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto w
	}
	m.StepsLeft = a - 1
	d = Fn4955(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 94489280512
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	ab = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if ab < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn908(m, aa, ab)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 22 <= uint32(aM) {
		goto x
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if aZ&64 != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(e)))
	am = a0 - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = am
	if am != 0 {
		goto d
	}
y:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4474(m, 8409516, 0)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = c
	goto b
s:
	ax = *(*int32)(unsafe.Add(b, uint32(B)))
	C = ax
	goto t
w:
	m.StepsLeft = a - 1
	Fn4474(m, 8419839, 0)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = c
	goto b
x:
	ac = 16
	ad = d + ac
	r = ac
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 38 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ag&64 != 0 {
		goto i
	}
	if ag&128 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+38)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(ad+ai))) = uint8(ah)
	m.StepsLeft = a - 1
	s = Fn4498(m, g+22, aB, ad, ai)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if aQ&64 != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(b, uint32(d)))
	aj = aR - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = aj
	if aj != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
j:
	m.StepsLeft = a - 1
	o = Fn2060(m, p, s+16)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(s)+4)))
	if aU&64 != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(b, uint32(s)))
	ak = aV - 1
	*(*int32)(unsafe.Add(b, uint32(s))) = ak
	if ak != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4930(m, s)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	if o == 0 {
		f = c
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if 12 < uint32(aX) {
		goto C
	}
	al = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if al&64 != 0 {
		f = c
		goto b
	}
	if al&128 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = c
	goto b
A:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r+e))))
	if K != 43 {
		goto E
	}
	af = 46
F:
	*(*uint8)(unsafe.Add(b, uint32(r+d))) = uint8(af)
	r = r + 1
	goto z
E:
	if K != 61 {
		af = K
		goto F
	}
	ae = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ae&64 != 0 {
		goto d
	}
	if ae&128 == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
B:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto i
C:
	f = o
	goto b
D:
	m.StepsLeft = a - 1
	Fn10608(m, o)
	b = m.M
	a = m.StepsLeft
	f = c
	goto b
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, p, q, r, k, G, s, H, I, t, f, b, h, l, J, K int32
	var u, v, L, w, x, N, i, n, O, P, y, Q, z, R, c, S int32
	var g, o, A, T, B, C, D, U, d, E, F int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	b = f & 255
	if 0 <= f {
		E = b
		goto f
	}
	if uint32(f) <= 4294967263 {
		goto h
	}
	if uint32(f) <= 4294967279 {
		goto i
	}
	if 4294967284 < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 7
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == i {
		goto j
	}
	switch b - 240 {
	case 0:
		goto k
	default:
		c = 3
	case 4:
		goto l
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = S
	o = c
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(l2) <= uint32(g) {
		goto n
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -64 <= A {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A&63 | T<<6
	B = 1
	C = g + B
	D = o - B
	if D != 0 {
		g = C
		o = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = e
	return U
d:
	m.StepsLeft = e
	return 2097151
a:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(F)
	goto d
f:
	m.StepsLeft = e
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	E = 3145727
	goto f
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q == p {
		c = j
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(k) < uint32(q) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(G) < uint32(k) {
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + s
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k&63 | I<<6
	c = j - s
	goto c
h:
	if uint32(f) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 31
	c = 1
	goto c
e:
	c = 2
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 15
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == h {
		goto p
	}
	if b != 237 {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -97 < w {
		goto a
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + x
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w&31 | N<<6
	c = x
	goto c
p:
	l = 2
	if b == 237 {
		K = 40832
		*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(K)
		d = l
		goto b
	}
	if b != 224 {
		d = l
		goto b
	}
	J = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(J)
	d = l
	goto b
q:
	if b != 224 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((u - -64)&255) < 224 {
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | L<<6
	c = v
	goto c
j:
	n = 3
	switch b - 240 {
	case 0:
		goto r
	default:
		d = n
		goto b
	case 4:
	}
	P = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(P)
	d = n
	goto b
r:
	O = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(O)
	d = n
	goto b
l:
	z = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -113 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z&15 | R<<6
	goto e
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((y - -64)&255) < 208 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y&63 | Q<<6
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = o
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto a
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, u, v, i, j, b, e, f, k, w, x, y, l, n, o int32
	var z, A, B, C, D, p, E, F, q, G, H, I, J, r, d, K int32
	var L, N, s, t, O, P int32
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if h == g {
		goto g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(v)
	i = g
	j = 1
h:
	b = h
	e = j
	f = i
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch x {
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
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(s) {
		goto q
	}
	e = 0
	f = s
	goto e
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = u
	j = 0
	goto h
b:
	m.StepsLeft = c
	return 2097151
r:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(t)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	goto b
i:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = w
	e = k
	goto e
d:
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch r - 36 {
	case 0:
		goto s
	default:
		goto d
	case 4:
		goto t
	}
o:
	switch b - 36 {
	case 0, 4:
		goto u
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H - 1
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	goto b
n:
	if b == 27 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b-33)&255) {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	q = b + F*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	G = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[28])))
	m.StepsLeft = c
	return G
m:
	if b == 27 {
		goto w
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(E)
	if 93 < uint32((b-33)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	goto a
l:
	if b == 27 {
		goto x
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(D)
	if 63 <= uint32((b-33)&255) {
		goto y
	}
	p = b + 65344
z:
	m.StepsLeft = c
	return p
k:
	if b != 27 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
j:
	if b == 27 {
		goto B
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(y)
	l = 2097151
	if 254 <= uint32((b-16)&255) {
		goto C
	}
	n = b
D:
	if base.I32_extend8_s(b) < 0 {
		goto E
	}
	o = n
F:
	m.StepsLeft = c
	return o
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
C:
	n = l
	goto D
E:
	o = l
	goto F
f:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	goto b
G:
	if base.I32_extend8_s(b) < 0 {
		goto f
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(B)
	m.StepsLeft = c
	return b
H:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(A)
	m.StepsLeft = c
	return 165
A:
	if uint32(b-14) < 2 {
		goto f
	}
	if b == 92 {
		goto H
	}
	if b != 126 {
		goto G
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(z)
	m.StepsLeft = c
	return 8254
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
y:
	p = 2097151
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto b
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if L != 0 {
		goto b
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(N)
	goto a
I:
	if b != 66 {
		goto d
	}
	d = 0
	goto c
s:
	if b&253 == 64 {
		d = 3
		goto c
	}
	goto d
t:
	switch b - 73 {
	case 0:
	case 1:
		goto J
	default:
		goto I
	}
	d = 2
	goto c
J:
	d = 1
	goto c
q:
	m.StepsLeft = c
	return 3145727
}
func Fn2832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, g, l, D, n, E, j, F, o, p, G, q, H, h, r int32
	var s, I, t, u, v, w, x, y, J, z, c, k, K, d, L, A int32
	var N, e, f, O, B, P int32
	i = 0
	C = m.G0
	g = C + -64
	m.G0 = g
	l = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != l {
		goto f
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q != 0 {
		h = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, 12))
	z = 0
	c = H
h:
	k = z + 16
	if 256 <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 52
	m.StepsLeft = b - 1
	e = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = f + 16
	if e != 0 {
		goto j
	}
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
c:
	m.G0 = g - -64
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, v, w, 0, y, x)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, n, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		v = l
		w = i
		x = i
		y = i
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	v = 9
	w = t
	x = j
	y = u
	goto d
b:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	I = Fn10596(m, h+r)
	a = m.M
	b = m.StepsLeft
	if s == I {
		z = h
		c = s
		goto h
	}
	t = 1
	u = r
	goto e
g:
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, j, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto b
	}
	t = o
	u = 16
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 255
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8438792, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+A))) = uint8(N)
	goto c
l:
	base.MemoryCopy(m, A, k, c)
	goto m
j:
	base.MemoryCopy(m, B, k, e)
	goto k
}
func Fn2888(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, c, i, T, s, U, V, l, W, X, Y, Z, t, u, v int32
	var w, x, aa, y, ab, n, ac, ad, ae, af, z, A, B, ag, o, C int32
	var ah, ai, D, E, F, aj, ak, G, p, q, al, am, H, an, ao, I int32
	var J, K, L, d, e, f, g, ap, h, N, r, aq, ar, as, at, O int32
	var P, au, j, Q, av, aw, ax, ay, az, aA, aB, aC, aD, R, aE int32
	k = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto m
	}
	s = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 9 {
		goto n
	}
o:
	t = 1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if u != 0 {
		goto p
	}
	v = 9
q:
	if u != 0 {
		goto r
	}
	w = 14
s:
	d = s
	e = v
	f = t
	g = w
b:
	m.StepsLeft = b - 1
	Fn672(m, e, f, 0, g, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	if O != 0 {
		j = O
		goto f
	}
	m.StepsLeft = b - 1
	P = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	j = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn3139(m, y, Q, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 <= av {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3051(m, j)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8507789, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	r = N
	goto e
c:
	if G == 0 {
		r = h
		goto e
	}
	N = h
	goto h
m:
	m.StepsLeft = b - 1
	Fn671(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = k
		e = 1
		f = k
		g = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	x = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 9 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if z != 0 {
		goto w
	}
	A = 9
x:
	if z != 0 {
		goto y
	}
	B = 14
z:
	d = x
	e = A
	f = 2
	g = B
	goto b
n:
	V = *(*int32)(unsafe.Add(a, _consts[30]))
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == Y {
		goto i
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	v = t
	goto q
r:
	w = 0
	goto s
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == 2 {
		goto A
	}
	o = l0 + 80
	C = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ah - C {
	case 0:
		D = 0
		E = C
		goto k
	default:
	case 3:
		goto B
	}
	F = 3
	m.StepsLeft = b - 1
	aj = Fn696(m, o, c+12, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto C
	}
	G = 0
D:
	p = 0
	if uint32(i) < 4 {
		h = p
		goto c
	}
	q = l0 + 96
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if al == 4 {
		goto E
	}
	H = 4
	m.StepsLeft = b - 1
	an = Fn696(m, q, c+8, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto l
	}
	d = q
	e = 9
	f = H
	g = 0
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ad == ae {
		goto j
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
w:
	A = 1
	goto x
y:
	B = 0
	goto z
A:
	N = 0
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	G = E
	goto D
B:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	D = ai
	E = 0
	goto k
C:
	d = o
	e = 9
	f = F
	g = 1
	goto b
l:
	I = 5
	if i != I {
		h = p
		goto c
	}
	J = l0 + 112
	K = 9
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L == K {
		goto F
	}
	if L == 1 {
		h = p
		goto c
	}
	d = J
	e = K
	f = I
	g = 15
	goto b
E:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	goto l
F:
	h = J
	goto c
t:
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	as = Fn85(m, r, 8403716, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aB = Fn3146(m, y, ag, aA, c+4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	R = 4
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	m.StepsLeft = b - 1
	Fn3051(m, j)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
G:
	R = 2
	goto H
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, e, t, al, D, am, an, u, ao, ap, aq, ar, E, F, G int32
	var H, v, h, as, at, I, J, au, K, L, w, av, N, O, aw, ax int32
	var l, n, o, p, ay, az, q, x, y, z, i, P, Q, aA, R, S int32
	var T, aB, U, V, A, W, X, aC, Y, Z, aa, aD, ab, ac, ad, aE int32
	var ae, af, B, r, ag, ah, aF, c, aG, f, aH, aI, aJ, aK, ai, aL int32
	var s, aM, aN, d, aO, g, aP, aQ, aR, aS, aj, aT, j, aU, C, aV int32
	var aW, aX int32
	k = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(t-5) <= 4294967292 {
		goto l
	}
	D = l1 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if am == 9 {
		goto m
	}
n:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if F != 0 {
		goto o
	}
	G = 9
p:
	if F != 0 {
		goto q
	}
	H = 14
r:
	l = G
	n = D
	o = E
	p = H
c:
	m.StepsLeft = b - 1
	Fn672(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	ag = K + 16
	ah = 0
	if B&1 == ah {
		s = ah
		goto e
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	c = Fn1381(m, ag, r, aF&1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	f = h + 8
	if l0 != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	s = c
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aM&2 != 0 {
		goto w
	}
	if s == 0 {
		goto x
	}
	j = s
f:
	aU = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	C = Fn82(m, j, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = C
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	goto b
g:
	i = h + 66
	P = 114
	m.StepsLeft = b - 1
	Q = Fn10588(m, i, P)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == P {
		goto y
	}
	R = 0
z:
	if R == 0 {
		goto A
	}
B:
	V = y | 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	A = V
C:
	W = 119
	m.StepsLeft = b - 1
	X = Fn10588(m, i, W)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aC == W {
		goto D
	}
	Y = 0
E:
	if Y != 0 {
		goto h
	}
	Z = 43
	m.StepsLeft = b - 1
	aa = Fn10588(m, i, Z)
	a = m.M
	b = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aD == Z {
		goto F
	}
	ab = 0
G:
	if ab != 0 {
		goto h
	}
	ac = 97
	m.StepsLeft = b - 1
	ad = Fn10588(m, i, ac)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == ac {
		goto H
	}
	ae = 0
I:
	if ae == 0 {
		B = A
		r = z
		goto d
	}
h:
	af = A | 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	B = af
	r = z
	goto d
i:
	if t == 4 {
		goto J
	}
	x = 0
K:
	if q&3 != 0 {
		B = q
		r = x
		goto d
	}
	y = q
	z = x
	goto g
L:
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = az
	goto i
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		l = 1
		n = k
		o = k
		p = k
		goto c
	}
a:
	m.StepsLeft = b
	return
j:
	v = l1 - -64
	h = *(*int32)(unsafe.Add(a, uint32(u)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if as == 6 {
		goto M
	}
	I = 2
	m.StepsLeft = b - 1
	J = Fn689(m, v, I)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto k
	}
	l = 9
	n = v
	o = I
	p = 4
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[30]))
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if an == ao {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ap == aq {
		goto j
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto n
o:
	G = E
	goto p
q:
	H = 0
	goto r
k:
	if t == 2 {
		goto N
	}
	w = l1 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if av == 4 {
		goto O
	}
	O = 3
	m.StepsLeft = b - 1
	aw = Fn696(m, w, e+12, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto L
	}
	l = 9
	n = w
	o = O
	p = 0
	goto c
M:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	K = at
	goto k
N:
	L = 0
	y = L
	z = L
	goto g
O:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	q = N
	goto i
J:
	x = l1 + 96
	goto K
y:
	R = Q
	goto z
A:
	S = 43
	m.StepsLeft = b - 1
	T = Fn10588(m, i, S)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aB == S {
		goto P
	}
	U = 0
Q:
	if U == 0 {
		A = y
		goto C
	}
	goto B
P:
	U = T
	goto Q
D:
	Y = X
	goto E
F:
	ab = aa
	goto G
H:
	ae = ad
	goto I
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
t:
	m.StepsLeft = b - 1
	aH = Fn1386(m, f, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		s = c
		goto e
	}
	m.StepsLeft = b - 1
	Fn1389(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = c
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
w:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	m.StepsLeft = b - 1
	d = Fn1381(m, ag, r, aN&1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto R
	}
	g = h + 24
	if l0 != 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	j = d
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
S:
	m.StepsLeft = b - 1
	aP = Fn1386(m, g, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		j = d
		goto f
	}
	m.StepsLeft = b - 1
	Fn1389(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = d
	goto U
}
func Fn2920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, c, o, U, u, V, W, p, X, Y, Z, aa, v, w, x int32
	var y, q, d, ab, z, A, B, ac, j, r, ad, ae, C, D, E, af int32
	var ag, k, F, G, H, ah, s, ai, aj, ak, al, am, I, J, K, e int32
	var f, g, h, an, l, n, ao, ap, L, N, O, P, aq, ar, Q, as int32
	var at, au, t, av, aw, R, S, ax, ay, az, aA, aB, aC int32
	i = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-5) <= 4294967292 {
		goto l
	}
	u = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 9 {
		goto m
	}
n:
	v = 1
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if w != 0 {
		goto o
	}
	x = 9
p:
	if w != 0 {
		goto q
	}
	y = 14
r:
	e = x
	f = y
	g = u
	h = v
c:
	m.StepsLeft = b - 1
	Fn672(m, e, h, 0, f, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if n == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if N == 0 {
		goto f
	}
	O = 8508648
	P = 8571410
	aq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	ar = Fn10596(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn4501(m, aq, O, ar)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	at = Fn10596(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn4501(m, as, P, at)
	a = m.M
	b = m.StepsLeft
	t = au
u:
	if t != 0 {
		goto v
	}
f:
	m.StepsLeft = b - 1
	Fn3053(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8485094, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		e = 1
		f = i
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	q = 1
	d = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ab - 2 {
	case 0:
		goto w
	case 1:
		j = q
		goto h
	default:
	}
	z = 2
	A = l0 - -64
	m.StepsLeft = b - 1
	B = Fn693(m, A, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B == 2 {
		goto x
	}
	j = base.B2i32(B != 0)
h:
	if o == 2 {
		goto y
	}
	r = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ad - 1 {
	case 0:
		C = 0
		D = q
		goto i
	default:
	case 3:
		goto z
	}
	E = 3
	m.StepsLeft = b - 1
	af = Fn696(m, r, c+12, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto A
	}
	k = 0
B:
	F = 0
	if o != 4 {
		l = F
		n = k
		goto d
	}
	G = l0 + 96
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if H != 9 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ah != ai {
		goto D
	}
E:
	al = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l = al
	n = k
	goto d
m:
	W = *(*int32)(unsafe.Add(a, _consts[30]))
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Y == Z {
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	x = v
	goto p
q:
	y = 0
	goto r
w:
	j = 0
	goto h
x:
	e = 9
	f = z
	g = A
	h = 2
	goto c
y:
	l = 0
	n = q
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	k = D
	goto B
z:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	C = ae
	D = 0
	goto i
A:
	e = 9
	f = 1
	g = r
	h = E
	goto c
j:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if I != 0 {
		goto F
	}
	J = 9
G:
	if I != 0 {
		goto H
	}
	K = 15
I:
	e = J
	f = K
	g = G
	h = 4
	goto c
C:
	if H != 1 {
		goto j
	}
	l = F
	n = k
	goto d
J:
	m.StepsLeft = b - 1
	Fn678(m, 4, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
D:
	aj = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aj != ak {
		goto J
	}
	goto E
F:
	J = 1
	goto G
H:
	K = 0
	goto I
e:
	m.StepsLeft = b - 1
	aA = Fn816(m, d, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	switch aA + 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	m.StepsLeft = b - 1
	ax = Fn815(m, d, S, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3053(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = ap
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	S = R
	goto k
t:
	t = 0
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2971(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ar, A, as, j, at, au, B, C, av, D, E, F, G, aw, e int32
	var ax, ay, az, H, aA, I, aB, J, d, k, K, f, aC, aD, aE, aF int32
	var g, aG, L, aH, N, h, i, O, P, aI, aJ, Q, aK, l, c, aL int32
	var aM, n, o, R, S, T, p, U, V, q, r, W, X, Y, s, Z int32
	var aa, t, u, ab, ac, ad, v, ae, af, w, x, ag, ah, ai, y, aj int32
	var ak, aN, aO, aP, al, aQ, am, aR, aS, aT, aU, an, aV, aW, aX, aY int32
	var ao, aZ, ap, a0, a1, a2, a3, aq, a4 int32
	z = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto k
	}
	j = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto l
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn689(m, j, B)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if C != 0 {
		e = C
		goto g
	}
	D = j
	E = 9
	F = B
	G = 4
m:
	m.StepsLeft = b - 1
	Fn672(m, E, F, 0, G, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if 6 < uint32(ax) {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	H = Fn4503(m, az, e)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	aB = *(*int32)(unsafe.Add(a, _consts[35]))
	if I != 0 {
		goto p
	}
	J = aB
q:
	d = J
r:
	if d == 0 {
		goto s
	}
	k = 6
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		N = k
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch f {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if K&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	L = g + 16
	if f != 0 {
		goto w
	}
x:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(L+f))) = uint8(aH)
	h = 262
	i = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	O = h
y:
	P = l0 - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	Q = Fn4671(m, P)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = Q
	c = Q
A:
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch aM - 9 {
	case 0:
		goto B
	default:
	case 6:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	}
b:
	m.StepsLeft = b - 1
	aW = Fn319(m, e, l, 16)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto F
	}
G:
	if c == 0 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a2&64 != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
k:
	A = 2
	m.StepsLeft = b - 1
	Fn671(m, A, A)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		D = z
		E = 1
		F = z
		G = 0
		goto m
	}
a:
	m.StepsLeft = b
	return
l:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	e = au
	goto g
n:
	m.StepsLeft = b - 1
	Fn678(m, 2, 8509669, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	d = 0
	goto r
p:
	J = I
	goto q
s:
	O = 2
	goto y
h:
	h = N
	i = d
	goto d
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[37])))
	h = k
	i = aE
	goto d
t:
	aC = *(*int32)(unsafe.Add(a, _consts[35]))
	h = k
	i = aC
	goto d
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
	N = 262
	goto h
w:
	base.MemoryCopy(m, L, d+16, f)
	goto x
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	l = aJ
	c = 0
	goto A
c:
	m.StepsLeft = b - 1
	aN = Fn1424(m, l+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aP == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	am = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	if c == 0 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aT&64 != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	an = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
C:
	w = e + 16
	x = 8519205
	ag = 15
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ah == ai {
		goto I
	}
	ak = ah - ai
J:
	if ak != 0 {
		goto b
	}
	goto c
E:
	t = e + 16
	u = 8392077
	ab = 18
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac == ad {
		goto L
	}
	af = ac - ad
M:
	if af != 0 {
		goto b
	}
	goto c
D:
	q = e + 16
	r = 8519187
	W = 17
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X == Y {
		goto O
	}
	aa = X - Y
P:
	if aa == 0 {
		goto c
	}
	goto b
B:
	n = e + 16
	o = 8551056
	R = 9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S == T {
		goto R
	}
	V = S - T
S:
	if V == 0 {
		goto c
	}
	goto b
R:
	p = 1
	U = R - p
	if U != 0 {
		n = n + p
		o = o + p
		R = U
		goto Q
	}
	V = 0
	goto S
O:
	s = 1
	Z = W - s
	if Z != 0 {
		q = q + s
		r = r + s
		W = Z
		goto N
	}
	aa = 0
	goto P
L:
	v = 1
	ae = ab - v
	if ae != 0 {
		t = t + v
		u = u + v
		ab = ae
		goto K
	}
	af = 0
	goto M
I:
	y = 1
	aj = ag - y
	if aj != 0 {
		w = w + y
		x = x + y
		ag = aj
		goto H
	}
	ak = 0
	goto J
F:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aY == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto G
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, i, l, s, t, u, d, n, f, J, v, o, w, K, L, N int32
	var O, x, P, Q, R, S, T, g, U, V, W, X, Y, y, Z, aa int32
	var ab, p, ac, ad, z, ae, c, j, af, ag, ah, ai, aj, A, B, ak int32
	var e, al, am, an, C, ao, D, ap, aq, E, ar, k, as, at, au, F int32
	var h, av, aw, ax, G, ay, az, q, aA, aB, r, H, aC, aD, aE, aF int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if l == 7 {
		goto i
	}
	if l == 10 {
		goto j
	}
	d = i
	n = l
k:
	switch n - 6 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if uint32(n) <= 2 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 1
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(af) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ai&64 != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aj - 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = l0 + A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ak != 0 {
		k = B
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = an
p:
	m.StepsLeft = b - 1
	Fn3270(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 12715888
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&64 != 0 {
		k = D
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		k = D
		goto e
	}
	m.StepsLeft = b - 1
	Fn4565(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
i:
	c = i
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		c = t
		goto c
	}
	d = t
	n = u
	goto k
f:
	m.StepsLeft = b - 1
	Fn3458(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn3270(m, v, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 12715888
	goto f
l:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if w == 0 {
		goto q
	}
	if w != 10 {
		p = o
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K + 8
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	if l != 10 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if P == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Q = Fn3267(m, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	g = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if V != 2 {
		c = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if at == 10 {
		goto r
	}
	F = k
s:
	m.StepsLeft = b - 1
	h = Fn4551(m, as, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ax != 0 {
		goto u
	}
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aB
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if H&65280 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	goto b
o:
	C = A
	goto p
r:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	F = au + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
u:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ay + 1
	goto v
}
func Fn3532(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, l, v, w, L, n, j, x, y, z, o, d, N, O, c, P int32
	var Q, R, S, T, A, U, V, g, e, W, B, X, Y, Z, aa, h int32
	var f, ab, ac, k, p, C, ad, ae, i, af, ag, ah, ai, aj, q, ak int32
	var al, r, D, am, an, ao, s, ap, E, aq, F, ar, as, at, au, t int32
	var av, G, aw, H, ax, ay, az, aA, aB, u, aC, I, aD, J, aE, aF int32
	var aG int32
	_ = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + K
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v == 12 {
		goto j
	}
	n = v
	j = l
k:
	switch n&255 - 7 {
	case 0:
		g = j
		goto f
	default:
		o = n
		d = j
	case 3:
		goto l
	}
m:
	if o&255 == 8 {
		goto n
	}
	if uint32(o&255) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3528(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 1
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 56
j:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	n = L
	j = w
	goto k
c:
	m.StepsLeft = b - 1
	f = Fn4551(m, h, 12715888)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto q
	}
	if p != 8 {
		goto r
	}
	C = l0 + k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ad != 0 {
		i = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = 12715888
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + al
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if D&65280 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ap == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aq - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(W) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	B = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		h = B
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z - 1
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		g = y
		goto f
	}
	o = z
	d = y
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3527(m, N, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Q != 2 {
		h = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	A = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
s:
	h = e
	goto c
p:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	i = l0 + k
	goto d
r:
	if p != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, v, w, x, y, o, d, L, z, N, A, O, P, Q, c int32
	var R, S, T, U, V, B, W, X, Y, g, e, Z, C, aa, ab, ac int32
	var ad, h, ae, j, af, k, p, D, ag, ah, f, ai, q, E, aj, ak int32
	var l, al, am, an, ao, n, ap, r, aq, ar, s, F, as, at, au, t int32
	var av, G, aw, H, ax, ay, az, aA, u, aB, I, aC, J, aD, aE, aF int32
	var aG, aH int32
	_ = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch v - 7 {
	case 0:
		g = i
		goto f
	default:
		o = v
		d = i
	case 3:
		goto j
	}
k:
	if o == 8 {
		goto l
	}
	if uint32(o) <= 2 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3528(m, d, X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aB == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+8)) = 1
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 56
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3529(m, h, ae, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto n
	}
	if p != 8 {
		goto o
	}
	D = l0 + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 0 {
		f = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 12715888
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ai != 10 {
		l = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	E = q + 8
	aj = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aj == 0 {
		l = E
		goto h
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = E
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ar
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if F&65280 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Z) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		h = C
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac - 1
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ad
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		g = x
		goto f
	}
	o = y
	d = x
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if N == 1 {
		goto r
	}
	A = 0
s:
	m.StepsLeft = b - 1
	Fn3527(m, L, z+A, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
r:
	A = 16
	goto s
a:
	m.StepsLeft = b
	return 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if S != 2 {
		h = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	B = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
t:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto u
q:
	h = e
	goto c
n:
	f = l0 + k
	goto d
o:
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
h:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = l
	goto p
}
func Fn3547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, J, d, K, L, h, i, l, x, N, O, c, j, y, z, P int32
	var A, n, Q, R, S, T, o, U, V, W, p, e, X, Y, k, Z int32
	var B, q, C, aa, ab, ac, ad, f, r, ae, af, ag, ah, ai, aj, g int32
	var ak, s, al, am, t, D, an, ao, ap, aq, E, ar, as, at, u, au int32
	var F, av, G, aw, ax, ay, v, az, H, aA, I, aB, aC, aD int32
	_ = ai
	w = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 != 0 {
		goto m
	}
	if l != 8 {
		goto n
	}
	x = l0 + i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if N != 0 {
		c = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 12715888
d:
	j = l0 + K
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch y - 8 {
	case 0:
		A = h
		goto h
	case 1:
		goto e
	case 2:
		goto o
	default:
	}
	if y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3488(m, h, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if as&6 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if au == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	G = av - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if az == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aD + 56
m:
	c = l0 + i
	goto d
n:
	if l != 1 {
		c = w
		goto d
	}
	c = i
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3540(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	o = Fn4668(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		p = o
		e = o
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 6 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	p = R
	e = 0
	goto j
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if P != 8 {
		goto e
	}
	A = z + 8
	goto h
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 15 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 1
	goto c
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + am
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if D&65280 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ae&33554431 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3539(m, r, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = f
	goto g
r:
	if B != 10 {
		f = k
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = q + 8
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		f = C
		goto k
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = C
	goto g
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = f
	goto g
}
func Fn3548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, d, J, w, x, K, L, g, i, j, l, y, N, O, c int32
	var z, A, P, B, n, Q, R, S, T, o, U, V, W, p, e, X int32
	var Y, k, Z, C, q, D, aa, ab, ac, ad, f, r, ae, af, ag, ah int32
	var ai, aj, h, ak, s, al, am, t, E, an, ao, ap, aq, F, ar, as int32
	var at, u, au, G, av, H, aw, ax, ay int32
	_ = ai
	v = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if K == v {
		goto l
	}
	g = x
m:
	i = l0 + J
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 != 0 {
		goto n
	}
	if l != 8 {
		goto o
	}
	y = l0 + j
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if N != 0 {
		c = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 12715888
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch z - 8 {
	case 0:
		B = i
		goto h
	case 1:
		goto e
	case 2:
		goto p
	default:
	}
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3488(m, i, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if as&6 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if au == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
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
	m.G0 = d + 16
	m.StepsLeft = b
	return ay + 56
l:
	m.StepsLeft = b - 1
	Fn3270(m, w, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		g = 12715888
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	c = l0 + j
	goto d
o:
	if l != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
i:
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3540(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	o = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		p = o
		e = o
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 6 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	p = R
	e = 0
	goto i
p:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if P != 8 {
		goto e
	}
	B = A + 8
	goto h
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 15 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 1
	goto c
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + am
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if E&65280 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ae&33554431 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3539(m, r, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = f
	goto g
s:
	if C != 10 {
		f = k
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	D = q + 8
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		f = D
		goto j
	}
	m.StepsLeft = b - 1
	Fn3520(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = D
	goto g
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = f
	goto g
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, c, I, s, J, t, i, K, L, u, N, g, o, v, O int32
	var P, p, Q, w, R, S, h, T, U, j, V, W, X, Y, Z, x int32
	var k, aa, ab, y, ac, ad, e, z, ae, l, af, ag, ah, ai, aj, ak int32
	var al, am, A, an, ao, f, ap, q, aq, ar, r, B, as, d, at, C int32
	var au, D, av, E, aw, F, G, ax int32
	var ay int64
	n = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch I - 8 {
	case 0:
		t = l0
		goto f
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3488(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = n
c:
	z = 12715888
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch ae - 12 {
	case 0:
		goto m
	default:
	case 3:
		f = z
		goto d
	}
	A = 0
	m.StepsLeft = b - 1
	Fn4470(m, A, 8425892, A)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = z
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ap == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ar
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if B&65280 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	C = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 26 {
		goto o
	}
	F = d
	G = D
p:
	if G&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	u = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = u
	o = u
r:
	v = c + 32
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	p = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, 1, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z != 15 {
		x = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		e = k
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		e = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		e = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = k
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if J != 8 {
		goto l
	}
	t = s + 8
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	o = L
	goto r
a:
	m.StepsLeft = b
	return
s:
	w = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	h = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, o, 1, v, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h == w {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if Y == 0 {
		x = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
	m.StepsLeft = b - 1
	Fn4974(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if af&1 == 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag == 10 {
		goto i
	}
	m.StepsLeft = b - 1
	ah = Fn3551(m, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ah
	goto d
i:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aj&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn3584(m, e, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto d
j:
	m.StepsLeft = b - 1
	Fn3552(m, l, l2, c+12)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = l
	goto d
n:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if av&2 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = E
	G = aw
	goto p
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, aD, aE, aF, aG, aH, i, aI, O, aJ, P, x, Q, j, R, y int32
	var aK, z, c, A, S, B, T, aL, g, aM, aN, aO, aP, aQ, aR, l int32
	var aS, aT, U, aU, V, W, aV, X, aW, d, aX, n, aY, Y, Z, C int32
	var D, aa, ab, aZ, a0, ac, o, ad, p, ae, q, a1, a2, af, a3, ag int32
	var ah, a4, ai, a5, e, a6, r, a7, aj, ak, E, F, al, am, a8, a9 int32
	var an, s, ao, t, ap, G, k, ba, bb, bc, bd, h, H, be, bf, I int32
	var bg, bh, bi, J, f, bj, u, bk, aq, ar, K, L, as, at, bl, bm int32
	var au, v, av, w, aw, bn, ax, bo, ay, az, aA, bp, N, bq, br, bs int32
	var bt, bu, bv, bw, bx, aB int32
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aD) < uint32(aC) {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(aG)>>(uint(aI)%32))&1 == 0 {
		goto s
	}
	m.StepsLeft = b
	return l1 + 28
r:
	m.StepsLeft = b - 1
	aE = Fn3664(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		m.StepsLeft = b
		return aE
	}
b:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = aJ + P*20
	Q = x - 12
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j&33554431 == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if R == 10 {
		goto t
	}
	z = R
	c = i
	A = 0
u:
	if int32(uint32(j)>>(uint(z)%32))&1 != 0 {
		goto a
	}
	if base.B2i32(j&29360128 == 0)|base.B2i32(z&255 != 8) != 0 {
		goto c
	}
	S = x - 16
	if j&4194304 != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a1&32 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ai = Fn3216(m, q, 388)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if ai == 0 {
		goto c
	}
	e = ai
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if r == e {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a7&1 != 0 {
		goto x
	}
	an = r
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = base.B2i32(s == e)
	if s == e {
		t = ao
		goto e
	}
	if s != 0 {
		an = s
		goto y
	}
	t = ao
e:
	ap = t
z:
	if ap != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(Q)))
	if G&4096 != 0 {
		goto A
	}
B:
	if G&32768 == 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bc != 8 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	h = bd
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if be == 8 {
		goto D
	}
	if H != 0 {
		J = H
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I != 0 {
		goto E
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = bi
	goto C
m:
	m.StepsLeft = b
	return aB
a:
	aB = l1 + 28
	goto m
t:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = aK
	c = y + 8
	A = y
	goto u
g:
	m.StepsLeft = b - 1
	Fn3227(m, O, x-20, P, i)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = bx
	goto m
G:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	bu = Fn3241(m, B, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto a
	}
	goto g
v:
	B = *(*int32)(unsafe.Add(a, uint32(S)))
	if j&524288 != 0 {
		goto G
	}
	T = B + 4
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	g = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T+aL<<3) <= uint32(g) {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aM&8 != 0 {
		goto I
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aS&32 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	X = Fn3216(m, l, 388)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if X == 0 {
		goto h
	}
	d = X
n:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if n == d {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aY&1 != 0 {
		goto K
	}
	ac = n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(o == d)
	if o == d {
		p = ad
		goto i
	}
	if o != 0 {
		ac = o
		goto L
	}
	p = ad
i:
	ae = p
M:
	if ae != 0 {
		goto a
	}
h:
	g = g + 8
	goto H
I:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m.StepsLeft = b - 1
	aQ = Fn3241(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		goto h
	}
	goto a
J:
	aT = *(*int32)(unsafe.Add(a, _consts[39]))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(int32(uint32(U-1)>>2)) < uint32(aT) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	W = Fn3209(m, l, 0, 128)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if W != 0 {
		d = W
		goto n
	}
	goto h
N:
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	V = *(*int32)(unsafe.Add(a, uint32(aU+U)))
	if V != 0 {
		d = V
		goto n
	}
	goto O
K:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if Y == 0 {
		goto P
	}
	Z = Y + 1
	C = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = Z - 1
	aa = 0
	ab = base.B2i32(D != aa)
	if D == aa {
		p = ab
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+288))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+C)))
	if a0 != d {
		Z = D
		C = C + 4
		goto Q
	}
	p = ab
	goto i
P:
	ae = 0
	goto M
w:
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(af-1)>>2)) < uint32(a2) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	ah = Fn3209(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if ah != 0 {
		e = ah
		goto k
	}
	goto c
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[40]))
	ag = *(*int32)(unsafe.Add(a, uint32(a3+af)))
	if ag != 0 {
		e = ag
		goto k
	}
	goto S
x:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if aj == 0 {
		goto T
	}
	ak = aj + 1
	E = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ak - 1
	al = 0
	am = base.B2i32(F != al)
	if F == al {
		t = am
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+E)))
	if a9 != e {
		ak = F
		E = E + 4
		goto U
	}
	t = am
	goto e
T:
	ap = 0
	goto z
A:
	k = 0
	m.StepsLeft = b - 1
	ba = Fn769(m, c, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba != 0 {
		goto a
	}
	goto B
d:
	if A != 0 {
		goto V
	}
o:
	ax = 0
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if ay == ax {
		N = ax
		goto p
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if aA == az {
		N = az
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	N = int32(uint32(bp) >> 31)
p:
	m.StepsLeft = b - 1
	bq = Fn3229(m, G, c, N, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq != 0 {
		goto a
	}
	goto g
q:
	if f == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if u == f {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bk&1 != 0 {
		goto W
	}
	au = u
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(v == f)
	if v == f {
		w = av
		goto j
	}
	if v != 0 {
		au = v
		goto X
	}
	w = av
j:
	aw = w
Y:
	if aw != 0 {
		goto a
	}
	goto d
l:
	f = 0
	goto q
Z:
	f = J
	goto q
f:
	goto Z
D:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = bf
	goto f
E:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg != 1 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bh != 0 {
		J = 0
		goto f
	}
	goto F
W:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if aq == 0 {
		goto aa
	}
	ar = aq + 1
	K = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ar - 1
	as = 0
	at = base.B2i32(L != as)
	if L == as {
		w = at
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+288))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+K)))
	if bm != f {
		ar = L
		K = K + 4
		goto ab
	}
	w = at
	goto j
aa:
	aw = 0
	goto Y
V:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if bn != 0 {
		goto g
	}
	goto o
	goto o
}
func Fn3711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, A, h, B, C, D, E, n, r, F, i, G, s, H int32
	var t, I, c, f, J, K, L, j, o, N, O, P, Q, R, u, S int32
	var T, U, V, W, k, X, Y, Z, aa, ab, ac, v, ad, w, ae, af int32
	var x, ag, ah, ai, aj, ak, g, al, am, an, ao, ap int32
	var aq int64
	var d, y, p, z float64
	_, _ = aj, an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = e
	r = l
j:
	if r&255 == 10 {
		goto k
	}
	i = n
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		c = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	c = i
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch J - 1 {
	case 0:
		goto m
	case 1:
		g = 0
		goto b
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		x = f
		goto e
	default:
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	Fn3718(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	c = e
	goto d
h:
	if l == 10 {
		goto r
	}
	if l == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	h = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	c = e
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto t
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	n = 12715888
	r = E
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	i = F + 8
	goto l
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn4553(m, am, g, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aj = Fn4537(m, ah, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g = aa
	goto b
p:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto u
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto v
	}
	k = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) != 0 {
		g = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = k
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		x = 12714048
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U
n:
	g = 1
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto b
w:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto x
u:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	goto f
v:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	z = p
z:
	k = base.I32_trunc_sat_f64_u(z)
	goto f
y:
	z = base.F64_add(base.F64_ceil(p), y)
	goto z
}
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, g, af, ag, q, ah, c, j, ai, e, aj, ak, z, al, am int32
	var r, s, an, A, t, B, o, p, ao, C, ap, aq, D, u, E, v int32
	var F, w, ar, as, G, at, au, H, av, I, aw, ax, ay, d, x, J int32
	var az, aA, aB, aC, K, aD, aE, L, aF, aG, N, O, aH, aI, aJ, P int32
	var aK, Q, aL, k, aM, aN, aO, R, S, T, aP, aQ, U, aR, V, W int32
	var aS, aT, h, y, X, aU, aV, aW, Y, aX, aY, Z, aZ, a0, aa, l int32
	var a1, a2, a3, a4, ab, a5, a6, ac, a7, a8, a9, ba, bb, f, bc, bd int32
	var ad, be, n int32
	_, _, _ = ak, al, a1
	i = 0
	ae = m.G0
	g = ae - 48
	m.G0 = g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if af == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	q = Fn4668(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q == 0 {
		n = i
		goto d
	}
	c = q
	j = q
k:
	switch base.I32_ctz(l1) - 1 {
	case 0, 2:
		goto l
	case 1, 3:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	ac = Fn4475(m, 8564362)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, 2)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = a9
b:
	if j == 0 {
		n = f
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bc&64 != 0 {
		n = f
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = f
d:
	m.G0 = g + 48
	m.StepsLeft = b
	return n
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ag
	j = i
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = c + 16
	m.StepsLeft = b - 1
	aR = Fn10596(m, U)
	a = m.M
	b = m.StepsLeft
	if aQ != aR {
		goto n
	}
	aT = m.G0
	h = aT - 48
	m.G0 = h
	y = h + 8
	X = 0
	base.MemoryFill(m, y, X, int32(40))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&64 == X {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Y = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, y, l1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aY == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if Z == 0 {
		goto q
	}
	aa = Z
	l = i
r:
	m.StepsLeft = b - 1
	a1 = Fn4549(m, 12716100, aa)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn555(m, h+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.G0 = h + 48
	f = Y
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	e = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at != 0 {
		f = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = c + 16
	m.StepsLeft = b - 1
	av = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	if au != av {
		goto t
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		d = c
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	d = c
f:
	x = g + 8
	J = 0
	base.MemoryFill(m, x, J, int32(40))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 == J {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = d
	m.StepsLeft = b - 1
	aB = Fn549(m, x)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto w
	}
	P = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK != 0 {
		k = P
		goto e
	}
	if l1 == 4 {
		goto x
	}
	Q = 2
y:
	m.StepsLeft = b - 1
	Fn4457(m, Q, c+16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = P
e:
	m.StepsLeft = b - 1
	Fn555(m, g+8)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		f = k
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		f = k
		goto b
	}
	S = d
	T = k
z:
	m.StepsLeft = b - 1
	Fn4930(m, S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = T
	goto b
s:
	ak = 12716100
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 0 {
		goto A
	}
	r = z
B:
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, uint32(s+(an|r)<<2)))
	if A == -1 {
		goto g
	}
	t = A + s
	B = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if B == e {
		v = t
		goto h
	}
	o = t
	p = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(ao != r) != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != ap {
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn10583(m, p+16, e+16, C)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		v = o
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D == -1 {
		goto g
	}
	u = D + s
	E = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if E != e {
		o = u
		p = E
		goto C
	}
	v = u
h:
	F = v
D:
	if F == 0 {
		d = e
		goto f
	}
	w = -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		f = w
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		S = e
		T = w
		goto z
	}
	f = w
	goto b
A:
	m.StepsLeft = b - 1
	al = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = am
	goto B
g:
	F = 0
	goto D
t:
	if l1 == 4 {
		goto E
	}
	I = 2
F:
	m.StepsLeft = b - 1
	Fn4457(m, I, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = i
	goto b
E:
	I = 1
	goto F
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	goto v
w:
	K = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if K != 0 {
		goto G
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	L = d
J:
	m.StepsLeft = b - 1
	aF = Fn4549(m, 12716100, L)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto K
	}
	N = 8
	if l1 == 4 {
		goto L
	}
	O = N
M:
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g+N, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = aI
	goto e
G:
	L = K
	goto J
H:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
	goto I
K:
	k = -1
	goto e
L:
	O = 2
	goto M
x:
	Q = 1
	goto y
n:
	V = 2
	if l1 == V {
		goto N
	}
	W = V
O:
	m.StepsLeft = b - 1
	Fn4457(m, W, U)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = i
	goto b
N:
	W = 1
	goto O
o:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	goto p
q:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = c
	aa = c
	l = c
	goto r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
	goto Q
}
func Fn3796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, p, X, q, Y, k, Z, E, aa, F, d, ab, f, ac, r int32
	var g, ad, e, G, H, ae, s, af, ag, ah, ai, aj, t, ak, u, al int32
	var I, am, an, ao, ap, J, aq, h, K, ar, as, L, N, at, v, j int32
	var w, O, au, P, x, Q, l, n, av, R, aw, ax, S, y, T, z int32
	var A, U, ay, az, B, aA, aB, aC, i, aD, aE, o, aF, aG, aH, aI int32
	var aJ, C, V, D, aK, aL, aM, aN int32
	var aO int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + W
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch Z - 8 {
	case 0:
		F = k
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3488(m, k, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = X + p&-4
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab == ac {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	m.StepsLeft = b - 1
	B = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, U, 1, f)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if B == 0 {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aJ != 15 {
		C = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aa != 8 {
		goto l
	}
	F = E + 8
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto o
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(K) {
		goto p
	}
	v = h
q:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = *(*int32)(unsafe.Add(a, uint32(w+(O|au)<<2)))
	if P == -1 {
		goto f
	}
	x = P + w
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == j {
		z = x
		goto g
	}
	l = x
	n = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(av != O) != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R != aw {
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn10583(m, n+16, j+16, R)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		z = l
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if S == -1 {
		goto f
	}
	y = S + w
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T != j {
		l = y
		n = T
		goto r
	}
	z = y
g:
	A = z
s:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
o:
	g = d + r
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&7296 == 0 {
		goto i
	}
	if G&128 == 0 {
		goto t
	}
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ak == 8 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
i:
	J = p & 3
	if J == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, g, e, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
t:
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	if H == 0 {
		goto y
	}
	s = H
z:
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == af {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ag&8 == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn4392(m, ai, s)
	a = m.M
	b = m.StepsLeft
	t = aj
j:
	if t != 0 {
		goto i
	}
	goto u
y:
	m.StepsLeft = b - 1
	ae = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	s = ae
	goto z
A:
	t = 1
	goto j
B:
	t = 0
	goto j
v:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if I&65280 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	goto a
w:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto x
	}
b:
	m.StepsLeft = b
	return 0
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K - 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = as
D:
	m.StepsLeft = b - 1
	N = Fn4533(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	v = N
	goto q
C:
	L = h
	goto D
f:
	A = 0
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	V = p & 3
	if V == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aK&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3269(m, c, C, D, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
n:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	i = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, U, 1, f, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if c == i {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI == 0 {
		C = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
E:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aE != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF != 1 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(i))) = aO
	m.StepsLeft = b - 1
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, k, ag, B, C, ah, s, ai, D, E, aj, ak, al, am, an int32
	var F, d, ao, j, t, G, ap, H, u, I, l, n, aq, J, ar, as int32
	var K, v, L, w, N, o, at, au, av, O, aw, P, ax, Q, R, p int32
	var ay, az, x, aA, aB, aC, f, S, aD, y, T, aE, aF, h, U, V int32
	var aG, W, aH, c, aI, aJ, aK, X, Y, z, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, e, i, aW, aX, Z, aa, aY, ab, aZ, q, r int32
	var a0, a1, ac, a2, ad int32
	var A, a3, ae float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch ag - 7 {
	case 0:
		F = k
		goto k
	default:
		s = k
	case 3:
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai == 1 {
		goto s
	}
	D = 0
t:
	E = g + D
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aj&1 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	am = Fn3968(m, s, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	i = am
g:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	if aW == 0 {
		goto v
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX
d:
	m.StepsLeft = b
	return l1 + 56
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac != 0 {
		goto x
	}
	ad = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = ad
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	a0 = Fn3293(m, l0, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	m.StepsLeft = b
	return a0
f:
	m.StepsLeft = b
	return q
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z != 18 {
		goto z
	}
	if i != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aY == 1 {
		r = aa
		goto e
	}
	q = aa
	goto f
k:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ao - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	m.StepsLeft = b - 1
	aA = Fn3966(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC != 0 {
		goto w
	}
	f = aA
m:
	S = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aD&S == 0 {
		goto C
	}
	if f == 0 {
		i = S
		goto g
	}
	c = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aI - 3 {
	case 0:
		goto c
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	default:
	}
L:
	e = 0
a:
	i = e ^ 1
	goto g
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if ah == 7 {
		F = C
		goto k
	}
	s = C
	goto r
s:
	D = 16
	goto t
u:
	m.StepsLeft = b - 1
	ak = Fn3967(m, s, E, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		i = ak
		goto g
	}
b:
	m.StepsLeft = b
	return 0
A:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at&4 != 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = P + (ax|o)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto h
	}
	p = R + P
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == ay {
		goto O
	}
P:
	Q = p + 12
	goto N
B:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|ap)<<2)))
	if H == -1 {
		goto n
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto o
	}
	l = u
	n = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aq != G) != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != ar {
		goto p
	}
	m.StepsLeft = b - 1
	as = Fn10583(m, n+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		w = l
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if K == -1 {
		goto n
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		l = v
		n = L
		goto Q
	}
	w = v
o:
	N = w
R:
	f = N
	goto m
n:
	N = 0
	goto R
S:
	f = x
	goto m
i:
	goto S
h:
	x = 0
	goto i
M:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(au) <= uint32(o) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = av + o<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aw != 0 {
		x = O
		goto i
	}
	goto h
O:
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az == 0 {
		x = p
		goto i
	}
	goto P
C:
	y = 0
	if f == y {
		h = y
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(T) < 2 {
		h = y
		goto j
	}
	if T != 10 {
		h = 1
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	h = base.B2i32(aF != 1)
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U != 18 {
		goto T
	}
	if h != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aG != 1 {
		q = V
		goto f
	}
	r = V
	goto e
U:
	if h == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aH == 1 {
		r = W
		goto e
	}
	q = W
	goto f
T:
	if U == 34 {
		goto U
	}
	ac = h
	goto l
V:
	e = 1
	goto a
c:
	goto V
K:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aV + 8
	goto D
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	e = base.B2i32(aU != 0)
	goto a
I:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if aQ == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	e = aR
	goto a
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	e = base.B2i32(aN != 0)
	goto a
G:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 1 < uint32(Y) {
		goto c
	}
	z = 0
	if Y == z {
		e = z
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if aL == 48 {
		e = z
		goto a
	}
	goto c
F:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(A, A) != 0 {
		goto W
	}
	ae = A
X:
	if base.F64_ne(ae, float64(0)) != 0 {
		goto c
	}
	goto L
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aJ != 0)
	goto a
W:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(c)))
	ae = a3
	goto X
Y:
	if i == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aZ == 1 {
		r = ab
		goto e
	}
	q = ab
	goto f
z:
	if Z == 34 {
		goto Y
	}
	ac = i
	goto l
x:
	ad = 3
	goto y
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, c, P, Q, R, u, d, v, w, S, k, x, y, l, T int32
	var U, f, n, V, o, W, z, X, A, Y, Z, aa, i, ab, B, ac int32
	var ad, ae, g, af, C, ag, ah, ai, D, p, aj, ak, E, al, am, q int32
	var j, an, F, ao, G, H, I, r, ap, s, aq, ar, as, at, au, av int32
	var aw, ax, ay, t, az, J, aA, K, aB, aC, e, L, aD, aE, N int32
	h = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Q = Fn769(m, l0+P, h, h, h, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	m.StepsLeft = b - 1
	Fn4472(m, 8460750, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4930(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if az == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aA - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = aE
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return N
c:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = l1 + 28
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = s + r
	e = s
	L = f
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&4194304 != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = 35652360
	n = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if W == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa != 0 {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 2 {
		q = D
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if p&1 != 0 {
		goto m
	}
	E = p
n:
	if E != 0 {
		q = 2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = am
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = j + an + 3
	if q != 1 {
		goto o
	}
	I = F
p:
	r = I << 4
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(r) <= uint32(ap-s) {
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
	L = f | 262144
	goto c
j:
	w = d - 48
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != 0 {
		goto q
	}
	x = 37748736
r:
	if k != 0 {
		goto s
	}
	y = u
t:
	f = v&8388608 | x
	n = y
	goto d
q:
	x = 37749512
	goto r
s:
	y = k
	goto t
k:
	f = 33554432
	n = u
	goto d
l:
	if f&4194304 != 0 {
		goto u
	}
	if f&2097152 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	i = d - 48
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ab - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d-44)))
	if ad&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn4369(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	E = ak
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(j) {
		goto x
	}
	H = j
y:
	I = ao + F - H
	goto p
x:
	H = G
	goto y
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, E, F, G, H, I, J, f, p, K, L, N, d, q, O, P int32
	var h, Q, r, R, s, S, T, e, U, V, t, W, i, X, u, Y int32
	var v, Z, aa, g, j, ab, w, ac, ad, k, ae, x, af, y, ag, ah int32
	var ai, l, n, aj, z, ak, al, o, am, A, an, B, ao, ap, aq, C int32
	var ar, as, at, D int32
	var au, av int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if E&2 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if L&16 != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 10 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ai
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if z&65280 != 0 {
		goto i
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = c - 1
	Fn4646(m, ao)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aq != 4 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C <= ar {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
f:
	m.StepsLeft = c - 1
	F = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = c
		return F
	}
a:
	m.StepsLeft = c
	return 0
g:
	if p == 12 {
		goto m
	}
	d = f
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O == 1 {
		goto o
	}
	if q != 10 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn4646(m, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	d = N
	goto n
p:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = e
	goto r
o:
	if q == 10 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if r&65280 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto e
h:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if w&65280 != 0 {
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ae == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4646(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	goto t
i:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	goto l
}
func Fn4223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, ae, af, j, D, ag, ah, ai, E, F, aj, c, G, ak, al int32
	var r, s, am, H, t, I, k, l, an, J, ao, ap, K, u, L, v int32
	var w, aq, ar, as, at, x, au, av, aw, ax, ay, N, d, n, az, O int32
	var aA, aB, aC, P, Q, R, y, aD, z, aE, aF, f, S, aG, o, T int32
	var aH, aI, U, aJ, V, A, W, aK, aL, X, g, aM, h, aN, Y, aO int32
	var aP, aQ, Z, aa, ab, B, aR, i, C, aS, p, q, aT, aU, ac int32
	_ = ak
	ad = m.G0
	e = ad - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	j = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = j + 88
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto i
	}
	r = G
j:
	s = *(*int32)(unsafe.Add(a, uint32(F)+16))
	am = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(s+(am|r)<<2)))
	if H == -1 {
		goto c
	}
	t = H + s
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if I == c {
		v = t
		goto d
	}
	k = t
	l = I
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(an != r) != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != ao {
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, l+16, c+16, J)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		v = k
		goto d
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto c
	}
	u = K + s
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L != c {
		k = u
		l = L
		goto k
	}
	v = u
d:
	w = v
l:
	if w == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if au&4 != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if N == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(N+E<<2)))
	if d == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	O = n + az + 3
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB != 1 {
		goto o
	}
	R = O
p:
	y = R << 4
	aD = *(*int32)(unsafe.Add(a, _consts[50]))
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aD-z) < uint32(y) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = z + y
	f = z
	S = 776
r:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aG != 2 {
		q = f
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	T = o & 1
	if T != 0 {
		goto s
	}
	U = o
t:
	if U != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	A = V
	W = V & 1
v:
	if W != 0 {
		goto w
	}
	X = A
x:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = X
	q = f
g:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	ac = l1 + 28
y:
	m.G0 = e + 32
	m.StepsLeft = b
	return ac
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = aU
	goto y
h:
	D = 0
	m.StepsLeft = b - 1
	Fn4470(m, D, 8414602, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	ak = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = al
	goto j
c:
	w = 0
	goto l
m:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620817, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
n:
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620776, e+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax&6 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	g = Fn4423(m, x, E, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Y = h + aN + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aP != 1 {
		goto z
	}
	ab = Y
A:
	B = ab << 4
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aR-i) < uint32(B) {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = i + B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 776
	p = i
C:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	q = p
	goto g
o:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) < uint32(n) {
		goto D
	}
	Q = n
E:
	R = aC + O - Q
	goto p
D:
	Q = P
	goto E
q:
	m.StepsLeft = b - 1
	aE = Fn3225(m, y)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
	S = 262920
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, _consts[40]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+o)))
	U = aI
	goto t
u:
	A = o
	W = T
	goto v
w:
	aK = *(*int32)(unsafe.Add(a, _consts[40]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+A)))
	X = aL
	goto x
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(Z) < uint32(h) {
		goto F
	}
	aa = h
G:
	ab = aQ + Y - aa
	goto A
F:
	aa = Z
	goto G
B:
	m.StepsLeft = b - 1
	C = Fn3225(m, B)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 262920
	p = C
	goto C
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, g, h, l, n, o, E, i, p, F, e, G, H, I, J int32
	var j, K, L, q, N, r, O, s, P, Q, R, S, t, d, u, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, v, w, af, ag, ah int32
	var x, ai, aj, ak, al, am, an, ao, y, ap, z, aq, ar, A, as, at int32
	var au, av, aw, B, ax, ay, az, f int32
	var k, aA, C float64
	D = m.G0
	c = D - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if h != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4413(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	f = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
f:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 0
	m.StepsLeft = b - 1
	Fn3205(m, ap, l0, y, l3, 1, c+16, z, z)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ar - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	if A == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if at&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aw != 0 {
		f = l3
		goto d
	}
	B = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	if ax != 0 {
		f = B
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8397413, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = B
	goto d
b:
	m.StepsLeft = b - 1
	Fn4647(m, l3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ao
	goto f
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = ah - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if x == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 12715888
	goto d
n:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(k, k) != 0 {
		goto o
	}
	C = k
p:
	if base.F64_ne(C, float64(0)) != 0 {
		goto b
	}
	goto c
q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 1 < uint32(w) {
		goto b
	}
	if w == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if af == 48 {
		goto c
	}
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if ac == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn4686(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	goto b
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		goto c
	}
	goto b
j:
	if l1 == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&65280 == 0 {
		e = l1
		goto h
	}
	if l&255 == 10 {
		goto u
	}
	i = l1
v:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	e = i
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = J
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
	if l2 != 3 {
		y = j
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = 0
	m.StepsLeft = b - 1
	Fn3205(m, L, l0, j, l3, 1, c+16, q, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if r != 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if s == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	j = g
	goto w
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = n + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if E == 0 {
		e = o
		goto h
	}
	i = o
	goto v
a:
	m.StepsLeft = b
	return 0
z:
	t = r
	d = l3
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch t&255 - 3 {
	case 0:
		goto b
	case 1:
		goto B
	case 2:
		goto n
	case 3:
		goto q
	case 4:
		goto C
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto D
	default:
		goto c
	}
x:
	goto z
y:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		goto c
	}
	goto b
C:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if V != 0 {
		goto b
	}
	goto c
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	t = T
	d = u + 8
	goto A
o:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)))
	C = aA
	goto p
m:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
l:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, d, s, t, k, u, h, Y, Z, v, w, x, aa, l, e, ab int32
	var y, z, ac, ad, n, i, ae, A, B, C, D, af, ag, E, ah, ai int32
	var F, aj, G, H, o, I, p, c, ak, al, J, am, K, L, N, an int32
	var q, f, ao, ap, O, P, aq, ar, as, j, r, at, Q, R, S, T int32
	var au, av, U, aw, ax, V, W, g int32
	var ay, az int64
	X = m.G0
	d = X - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&4 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = F + (aj|l1)<<2
	H = G
	o = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = -1
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if p == I {
		g = I
		goto a
	}
	c = p + F
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != l1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if al != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = J
i:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am - K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = L - K
	an = base.I32_div_u_s(p, int32(24))
	if N != an {
		goto b
	}
	q = L*24 - 40
	f = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+q))))
	if ap == 0 {
		q = q - 24
		f = f - 1
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(O) < uint32(f) {
		goto l
	}
	P = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[51]))
	as = *(*int32)(unsafe.Add(a, _consts[52]))
	j = as
	r = ar * 12
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == at {
		goto o
	}
p:
	T = 12
	j = j + T
	r = r - T
	goto n
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
q:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	g = W
	goto a
f:
	t = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(l1) {
		g = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = u + l1<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Y == 0 {
		g = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z - v
	w = k - v
	x = 24
	aa = base.I32_div_u_s(l1*x, x)
	if w != aa {
		goto c
	}
	l = k<<4 + u - 24
	e = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto s
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 0 {
		l = l - 16
		e = e - 1
		goto r
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(y) < uint32(e) {
		goto t
	}
	z = e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	if s&16711680 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	n = ac * 12
	i = ad
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == ae {
		goto w
	}
x:
	D = 12
	n = n - D
	i = i + D
	goto v
c:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if af == 0 {
		goto q
	}
	ay = *(*int64)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	g = E
	goto a
t:
	z = y
	goto u
w:
	A = i + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < uint32(e) {
		goto y
	}
	C = e
z:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto x
y:
	C = B
	goto z
e:
	m.StepsLeft = b
	return 0
d:
	H = c + 12
	o = c
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	goto i
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au != 0 {
		goto A
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	g = V
	goto a
l:
	P = O
	goto m
o:
	Q = j + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(R) < uint32(f) {
		goto B
	}
	S = f
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	goto p
B:
	S = R
	goto C
A:
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	g = U
	goto a
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, c, t, u, v, k, w, l, I, J, g, K, L, N, O int32
	var x, n, h, o, P, e, Q, R, S, p, d, T, U, V, W, X int32
	var Y, y, Z, aa, z, ab, f, i, j, A, ac, ad, B, ae, q, af int32
	var ag, C, D, r, ah, ai, E, aj, ak, al, F, am, an, ao, ap, aq int32
	var ar, as, at, G, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD int64
	_, _, _ = N, am, av
	s = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l1 + 12
	v = -1
	k = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + 1
	if t == w {
		g = s
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		v = w
		k = k + 4
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if I != 526 {
		g = s
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = base.B2i32(J != 0)
e:
	if t == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if K != 1 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if L != 6 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4751(m, l2+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	x = 0
	n = x
	h = x
	o = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(P) {
		goto l
	}
	if n&1 == 0 {
		goto m
	}
	if l0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4843(m, l2)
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
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8407466, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8447118, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8600191, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto q
	}
r:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if R == 258 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto u
	}
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if X != 1 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if Y == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1
f:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aa == 129 {
		goto y
	}
	f = d
	i = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(j-512) {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ae
	i = i | base.B2i32(j == 513)
	goto z
g:
	n = G
	h = h + 1
	o = o + 4
	goto k
q:
	if g == 0 {
		G = n
		goto g
	}
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8416077, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8432542, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto t
u:
	if p == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn4814(m, c, p)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8432484, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto C
v:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8432484, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
h:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if af != 0 {
		goto D
	}
	D = 98
E:
	m.StepsLeft = b - 1
	r = Fn4776(m, c+24, D&255, l2, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if ai == 98 {
		goto F
	}
G:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 1 {
		goto H
	}
I:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if al != 0 {
		goto J
	}
K:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ao == 129 {
		goto L
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if ar != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4848(m, d, c+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	G = 1
	goto g
y:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if z == 2 {
		goto p
	}
	if l3 == z {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8697771, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if q == 0 {
		goto o
	}
	goto h
N:
	q = B
	goto d
A:
	if j != 257 {
		goto O
	}
	A = 1
	if i&A != 0 {
		B = A
		goto P
	}
Q:
	m.StepsLeft = b - 1
	ac = Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	ad = Fn4835(m, f)
	a = m.M
	b = m.StepsLeft
	B = ad ^ 1
P:
	goto N
O:
	if base.B2i32(j == 517)&i == 0 {
		goto Q
	}
	q = 1
	goto d
R:
	q = 0
	goto d
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ag == 8 {
		goto S
	}
	C = -101
T:
	D = C
	goto E
S:
	C = 84
	goto T
F:
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(E)
	goto G
H:
	m.StepsLeft = b - 1
	Fn4893(m, r, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto I
J:
	F = c + 24
	m.StepsLeft = b - 1
	am = Fn4776(m, F, 140, F, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto K
L:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	m.StepsLeft = b - 1
	Fn4847(m, 0, d, c+24, ap, l4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
M:
	m.StepsLeft = b - 1
	Fn4817(m, d, c+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
n:
	switch l4 {
	case 0, 3:
		goto U
	default:
	}
V:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto c
U:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if au != 4 {
		goto V
	}
	m.StepsLeft = b - 1
	av = Fn4831(m, l0, 31, l2, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, t, e, u, I, v, w, f, h, i, j, x, y, J, k, l int32
	var n, z, K, o, A, L, g, p, N, O, B, P, C, Q, R, S int32
	var T, c, D, E, U, q, F, V, W, d, X, Y, Z, aa, ab, ac int32
	var r, G, s, ad, ae, af, ag, ah int32
	var ai float64
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = H + l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	e = l1 + 368
	if l3 == 1 {
		goto f
	}
	v = l2 & 31
	w = 5
	f = int32(uint32(l2) >> (uint(w) % 32))
	h = l2 + l3
	i = h - 1
	j = int32(uint32(i) >> (uint(w) % 32))
	if f != j {
		goto g
	}
	A = e + f<<2
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	g = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = L & (g<<(uint(v)%32)&int32(uint32(g)>>(uint(i^g)%32)) ^ g)
	p = h
c:
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2)+432)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == N {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if base.B2i32(l1 == O)|base.B2i32(t != 511) == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	u = e + int32(uint32(l2)>>3)&536870908
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I & base.I32_rotl(int32(-2), l2)
	p = l2 + 1
	goto c
g:
	x = f << 2
	y = e + x
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	k = -1
	*(*int32)(unsafe.Add(a, uint32(y))) = J & int32(int64(k<<(uint(v)%32))^int64(k))
	l = f ^ k + j
	n = l1 + x + 372
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		z = e + j<<2
		K = *(*int32)(unsafe.Add(a, uint32(z)))
		o = -1
		*(*int32)(unsafe.Add(a, uint32(z))) = K & (int32(uint32(o)>>(uint(i^o)%32)) ^ o)
		p = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	l = l - 1
	n = n + 4
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	goto i
a:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if P != l1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if Q != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = C
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	c = T - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(D+c), base.F64_add(ai, float64(0.1))) == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = D + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	F = 16711935
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(q, int32(24))&F | base.I32_rotr(q&F, int32(8)) ^ (V ^ (l1 + 12))
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto k
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = W - 2097152
	d = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if d == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(Y) <= uint32(Z) {
		goto q
	}
e:
	m.StepsLeft = b - 1
	Fn4932(m, l0, l1, 2097152)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b
	return
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if c != E {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if U < 4 {
		goto d
	}
	goto n
q:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = ab ^ (ac ^ (d + 12))
	G = 16711935
	s = base.I32_rotr(r&G, int32(8)) | base.I32_rotr(r, int32(24))&G
	if s&2097151 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ae ^ (l1 + 12) ^ r
	af = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn4932(m, l0, af, 2097152)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto o
p:
	if c == E {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+204))
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = X + 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	goto e
b:
	m.StepsLeft = b
	return
}
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, K, L, N, O, P, d, o, Q, R, p, h, S, i, w int32
	var j, x, T, y, k, z, l, U, A, B, q, C, V, r, W, X int32
	var Y, D, Z, aa, s, t, ab, ac, ad, ae, c, af, ag, ah, ai, aj int32
	var ak, E, al, g, u, am, F, G, H, I, n, J, v, an, ao int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K != l3 {
		goto e
	}
	if l3 == 3 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L != 0 {
		goto f
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	ad = Fn5421(m, ac, l1, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
j:
	if c == 0 {
		goto k
	}
	if f == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ag - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if E != 0 {
		g = E
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = al
c:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 3 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F == 0 {
		goto d
	}
	G = 65535
	H = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if uint32(G) <= uint32(H) {
		goto q
	}
	I = H
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(I)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2 + 1
	n = c
s:
	if l3 != 3 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if J == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if uint32(v) <= 65534 {
		goto t
	}
	an = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+56)) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if ao&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = v
b:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if d != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 1, 8412850)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	if l3 != 3 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	O = Fn5205(m, l0, N, l1, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		c = O
		goto j
	}
a:
	m.StepsLeft = b
	return
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if R&8 != 0 {
		goto x
	}
	p = 10000000
y:
	if l2 <= p {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 114, 8643895)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < o {
		goto w
	}
	goto v
B:
	i = l2 + h
	if i < o {
		goto C
	}
	if 1073741823 < uint32(i) {
		goto D
	}
	w = i << 1
E:
	if uint32(i) < 21 {
		goto F
	}
	j = w
G:
	x = f + 44
	if x != d {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	r = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	if h != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	s = r
M:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = j
	t = s
N:
	if l2 != 0 {
		goto O
	}
P:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	n = f
	goto s
x:
	p = 1000000000
	goto y
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if h <= p-l2 {
		goto B
	}
	goto A
C:
	t = d
	goto N
D:
	w = 2147483647
	goto E
F:
	j = 40
	goto G
g:
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	D = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if D != 0 {
		s = D
		goto M
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return
H:
	if o != h+1 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	y = -1
	if d == 0 {
		q = y
		goto h
	}
	k = T
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		q = y
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if z != 0 {
		goto R
	}
S:
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if B != 0 {
		k = B
		goto Q
	}
	q = 0
h:
	C = q
T:
	if C == 0 {
		goto g
	}
	goto I
R:
	l = z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(l+20) {
		goto V
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(U) < uint32(d)) {
		C = 1
		goto T
	}
V:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 0 {
		l = A
		goto U
	}
	goto S
J:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
K:
	base.MemoryCopy(m, r, d, h)
	goto L
O:
	base.MemoryCopy(m, t+h, l1, l2)
	goto P
k:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	goto d
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	g = ak
	goto c
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	g = ai
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	goto p
q:
	I = G
	goto r
t:
	*(*uint16)(unsafe.Add(a, uint32(n)+56)) = uint16(v)
	m.StepsLeft = b
	return
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, a5, d, x, Z, a6, aa, l, a7, r, ab, i, s, a8, ac, ad int32
	var y, z, a9, ba, ae, bb, af, ag, ah, ai, A, aj, B, C, bc, bd int32
	var ak, be, al, am, an, ao, D, ap, E, F, bf, bg, aq, bh, ar, as int32
	var at, au, bi, bj, av, t, aw, ax, ay, j, g, bk, az, bl, bm, bn int32
	var bo, aA, bp, aB, h, bq, G, aC, H, I, aD, br, aE, u, bs, v int32
	var aF, J, K, aG, bt, aH, w, aI, bu, aJ, bv, bw, bx, by, bz, n int32
	var bA, bB, aK, bC, bD, bE, bF, bG, bH, bI, o, aL, L, N, O, bJ int32
	var aM, aN, P, aO, aP, e, aQ, Q, R, S, bK, aR, aS, T, aT, aU int32
	var aV, U, V, W, bL, aW, aX, X, aY, aZ, p, a0, k, Y, a1, a2 int32
	var bM, bN, bO, bP, a3, a4, bQ, f, c int32
	q = 0
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = q
	x = 1
	if l2 == q {
		c = x
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = Z
	if l0|l1 == Z {
		c = x
		goto a
	}
	if l1 != 0 {
		goto n
	}
o:
	if l0 != 0 {
		l = l0
		goto h
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if aa != 0 {
		l = aa
		goto h
	}
	ax = 0
	ay = 1
p:
	j = l1
	g = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = *(*int32)(unsafe.Add(b, uint32(j)+4))
	az = bk - 1
	if az != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if aB == 0 {
		p = g
		goto e
	}
	h = aB
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if bq == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)+8))
	aC = 8543029
	if G == aC {
		goto t
	}
	if G == 0 {
		goto u
	}
	H = G
	I = aC
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aD != br {
		goto w
	}
	aE = 1
	if aD != 0 {
		H = H + aE
		I = I + aE
		goto v
	}
	u = 1
f:
	if u == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(b, uint32(h)+36))
	v = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if v == 8568525 {
		goto j
	}
	aF = 8568525
	if v == aF {
		goto x
	}
	if v == 0 {
		goto y
	}
	J = v
	K = aF
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aG != bt {
		goto A
	}
	aH = 1
	if aG != 0 {
		J = J + aH
		K = K + aH
		goto z
	}
	w = 1
g:
	if w != 0 {
		goto j
	}
i:
	aI = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if aI != 0 {
		h = aI
		goto s
	}
	p = g
e:
	a0 = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if a0 != 0 {
		j = a0
		g = p
		goto q
	}
	k = p
B:
	if ay != 0 {
		f = k
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(ax)+72))
	if Y == 0 {
		f = k
		goto c
	}
	if k != 0 {
		goto C
	}
	a3 = Y
D:
	m.StepsLeft = a - 1
	a4 = Fn5022(m, a3)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if a4 != 0 {
		f = a4
		goto c
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
n:
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if a6 == 18 {
		c = x
		goto a
	}
	goto o
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	c = 0
	goto a
C:
	m.StepsLeft = a - 1
	a2 = Fn5169(m, k, Y, d+8)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[bN].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if a2 != 0 {
		c = a2
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = bP
	goto c
E:
	a1 = *(*int32)(unsafe.Add(b, uint32(l)+72))
	if a1 != 0 {
		a3 = a1
		goto D
	}
	f = q
	goto c
h:
	a7 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if a7 == 13 {
		goto F
	}
	if l1 == 0 {
		goto E
	}
	ax = l
	ay = 0
	goto p
F:
	r = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if ab == r {
		c = r
		goto a
	}
	i = ab
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if s == 0 {
		c = r
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if a8 != 1 {
		t = 24
		goto d
	}
	ac = 12
	ad = 8509412
	if s != ad {
		goto H
	}
I:
	ah = 0
J:
	ai = ah
K:
	if ai == 0 {
		t = ac
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aj = 8602613
	if A != aj {
		goto L
	}
M:
	an = 0
N:
	ao = an
O:
	if ao == 0 {
		t = ac
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ap = 8543029
	if D != ap {
		goto P
	}
Q:
	at = 0
R:
	au = at
S:
	if au != 0 {
		t = 24
		goto d
	}
	m.StepsLeft = a - 1
	bi = Fn5454(m, i, 8531906, 0, d+12)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi < 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if av != 0 {
		f = av
		goto c
	}
	c = 1
	goto a
U:
	c = r
	goto a
d:
	aw = *(*int32)(unsafe.Add(b, uint32(t+i)))
	if aw != 0 {
		i = aw
		goto G
	}
	goto U
H:
	if s == 0 {
		goto V
	}
	y = s
	z = ad
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[56]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[56]))))
	af = ba - bb
	if af != 0 {
		ah = af
		goto J
	}
	ag = 1
	if ae != 0 {
		y = y + ag
		z = z + ag
		goto W
	}
	goto I
V:
	ai = -1
	goto K
L:
	if A == 0 {
		goto X
	}
	B = A
	C = aj
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc)+uint32(_consts[56]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[56]))))
	al = bd - be
	if al != 0 {
		an = al
		goto N
	}
	am = 1
	if ak != 0 {
		B = B + am
		C = C + am
		goto Y
	}
	goto M
X:
	ao = -1
	goto O
P:
	if D == 0 {
		goto Z
	}
	E = D
	F = ap
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+uint32(_consts[56]))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aq)+uint32(_consts[56]))))
	ar = bg - bh
	if ar != 0 {
		at = ar
		goto R
	}
	as = 1
	if aq != 0 {
		E = E + as
		F = F + as
		goto aa
	}
	goto Q
Z:
	au = -1
	goto S
b:
	m.StepsLeft = a
	return 0
T:
	c = -1
	goto a
r:
	if az != 16 {
		p = g
		goto e
	}
	bl = *(*int32)(unsafe.Add(b, uint32(j)+64))
	if bl == 0 {
		k = g
		goto B
	}
	bm = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(b, uint32(j)+64))
	m.StepsLeft = a - 1
	aA = Fn5022(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if aA != 0 {
		f = aA
		goto c
	}
	c = -1
	goto a
ab:
	bu = *(*int32)(unsafe.Add(b, uint32(h)+4))
	aJ = bu - 2
	if aJ != 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	bv = Fn5441(m, h)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	n = bv
ad:
	if n != 0 {
		goto ae
	}
af:
	bA = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[bA].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = -1
	goto a
j:
	goto ab
t:
	u = 1
	goto f
u:
	u = 0
	goto f
w:
	u = 0
	goto f
x:
	w = 1
	goto g
y:
	w = 0
	goto g
A:
	w = 0
	goto g
ae:
	if g != 0 {
		goto ag
	}
	o = n
ah:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = o
	aL = 8682348
	if base.B2i32(o == aL)|0 != 0 {
		goto k
	}
	if o == 0 {
		goto ai
	}
	L = o
	N = aL
	O = 6
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	aN = bJ - aM
	if aN != 0 {
		aO = aN
		goto ak
	}
	if O == 0 {
		goto k
	}
	P = 1
	if aM != 0 {
		L = L + P
		N = N + P
		O = O - P
		goto aj
	}
k:
	aO = 0
ak:
	aP = aO
al:
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if aP == 0 {
		f = e
		goto c
	}
	aQ = 8682356
	if base.B2i32(e == aQ)|0 != 0 {
		goto l
	}
	if e == 0 {
		goto am
	}
	Q = e
	R = aQ
	S = 5
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aS = bK - aR
	if aS != 0 {
		aT = aS
		goto ao
	}
	if S == 0 {
		goto l
	}
	T = 1
	if aR != 0 {
		Q = Q + T
		R = R + T
		S = S - T
		goto an
	}
l:
	aT = 0
ao:
	aU = aT
ap:
	if aU == 0 {
		f = e
		goto c
	}
	aV = 8664836
	if base.B2i32(e == aV)|0 != 0 {
		goto m
	}
	if e == 0 {
		goto aq
	}
	U = e
	V = aV
	W = 3
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aX = bL - aW
	if aX != 0 {
		aY = aX
		goto as
	}
	if W == 0 {
		goto m
	}
	X = 1
	if aW != 0 {
		U = U + X
		V = V + X
		W = W - X
		goto ar
	}
m:
	aY = 0
as:
	aZ = aY
at:
	if aZ == 0 {
		f = e
		goto c
	}
	p = e
	goto e
au:
	bx = *(*int32)(unsafe.Add(b, uint32(h)+48))
	m.StepsLeft = a - 1
	by = Fn5022(m, bx)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	n = by
	goto ad
ac:
	if aJ == 14 {
		goto au
	}
	goto af
ag:
	m.StepsLeft = a - 1
	aK = Fn5169(m, g, n, d+8)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(b, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[bE].(func(*base.Module, int32))(m, bD)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[bG].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if aK != 0 {
		c = aK
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(d)+8))
	o = bI
	goto ah
ai:
	aP = -1
	goto al
am:
	aU = -1
	goto ap
aq:
	aZ = -1
	goto at
}
func Fn5467(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, as, at, c, f, i, g, o, B, p, C, au, P, Q, R, S int32
	var T, D, av, U, E, aw, V, ax, F, W, X, ay, Y, Z, aa, G int32
	var H, I, az, ab, d, h, e, j, q, J, r, K, aA, ac, ad, ae int32
	var af, ag, L, aB, ah, N, aC, ai, aD, O, aj, ak, aE, s, t, u int32
	var v, w, x, al, am, y, an, ao, aF, ap, k, aq, l, ar, aG, z int32
	var A, aH, aI int32
	n = 0
	if l1 == n {
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if as != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if at != l0 {
		goto b
	}
	c = l1
	f = n
	i = n
	g = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o == 0 {
		goto e
	}
	B = 0
	if g <= B {
		R = B
		S = o
		goto f
	}
	p = i
	C = B
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(p)))
	if o == au {
		goto q
	}
	Q = C + 1
	if g != Q {
		p = p + 8
		C = Q
		goto p
	}
	T = o
r:
	m.StepsLeft = a - 1
	D = Fn5439(m, l1, T)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	if g < f {
		goto s
	}
	if f <= 0 {
		goto t
	}
	if 268435455 < uint32(f) {
		goto c
	}
	U = 1
	E = int32(uint32(f+U)>>(uint(U)%32)) + f
u:
	aw = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	V = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, E<<3)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	F = V
	W = E
v:
	X = F + g<<3
	*(*int32)(unsafe.Add(b, uint32(X)+4)) = D
	ay = *(*int32)(unsafe.Add(b, uint32(c)+36))
	*(*int32)(unsafe.Add(b, uint32(X))) = ay
	Y = F
	Z = W
	aa = g + 1
w:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = D
	G = Y
	H = Z
	I = aa
x:
	az = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if az != 1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if ab == 0 {
		goto g
	}
	d = H
	h = G
	e = I
	j = ab
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+36))
	if q == 0 {
		v = d
		w = h
		x = e
		goto h
	}
	J = 0
	if e <= J {
		ae = J
		af = q
		goto i
	}
	r = h
	K = J
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(r)))
	if q == aA {
		goto A
	}
	ad = K + 1
	if e != ad {
		r = r + 8
		K = ad
		goto z
	}
	ag = q
B:
	m.StepsLeft = a - 1
	L = Fn5439(m, l1, ag)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L == 0 {
		s = d
		t = h
		u = e
		goto d
	}
	if e < d {
		goto C
	}
	if d <= 0 {
		goto D
	}
	if 268435455 < uint32(d) {
		s = d
		t = h
		u = e
		goto d
	}
	ah = 1
	N = int32(uint32(d+ah)>>(uint(ah)%32)) + d
E:
	aC = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	ai = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, N<<3)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ai != 0 {
		O = ai
		aj = N
		goto j
	}
	s = d
	t = h
	u = e
d:
	*(*int32)(unsafe.Add(b, uint32(j)+36)) = L
	v = s
	w = t
	x = u
h:
	al = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if al != 0 {
		d = v
		h = w
		e = x
		j = al
		goto y
	}
	am = v
	y = w
	an = x
F:
	ao = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ao != 0 {
		goto G
	}
H:
	if l1 == c {
		goto k
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if ap != 0 {
		A = ap
		goto l
	}
	k = c
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == k {
		goto J
	}
	aq = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if aq != 0 {
		goto K
	}
	l = k
L:
	if l1 != l {
		goto M
	}
m:
	aG = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if aG != 0 {
		k = l
		goto I
	}
	z = 0
n:
	if z == l1 {
		goto k
	}
	A = z
l:
	if A != 0 {
		c = A
		f = am
		i = y
		g = an
		goto o
	}
k:
	if y == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[aH].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	G = i
	H = f
	I = g
	goto x
f:
	if R != g {
		goto e
	}
	T = S
	goto r
q:
	P = *(*int32)(unsafe.Add(b, uint32(p+4)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = P
	R = C
	S = P
	goto f
c:
	Y = i
	Z = f
	aa = g
	goto w
a:
	m.StepsLeft = a
	return
s:
	F = i
	W = f
	goto v
t:
	E = 10
	goto u
g:
	am = H
	y = G
	an = I
	goto F
i:
	if ae != e {
		v = d
		w = h
		x = e
		goto h
	}
	ag = af
	goto B
A:
	ac = *(*int32)(unsafe.Add(b, uint32(r+4)))
	*(*int32)(unsafe.Add(b, uint32(j)+36)) = ac
	ae = K
	af = ac
	goto i
j:
	ak = O + e<<3
	*(*int32)(unsafe.Add(b, uint32(ak)+4)) = L
	aE = *(*int32)(unsafe.Add(b, uint32(j)+36))
	*(*int32)(unsafe.Add(b, uint32(ak))) = aE
	s = aj
	t = O
	u = e + 1
	goto d
C:
	O = h
	aj = d
	goto j
D:
	N = 10
	goto E
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aF != 5 {
		A = ao
		goto l
	}
	goto H
J:
	z = k
	goto n
K:
	l = aq
	goto L
M:
	ar = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if ar != 0 {
		z = ar
		goto n
	}
	goto m
	goto m
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var de, x, bJ, df, aU, dg, d, dh, c, K, Q, hl, hm, bK, bL, hn int32
	var ho, di, aD, hp, dj, dk, bM, hq, bN, dl, hr, hs, dm, dn, aV, aW int32
	var aX, k, aY, ad, aZ, a0, ht, do, aE, hu, dp, dq, bO, hv, bP, dr int32
	var hw, aF, ae, au, bQ, ds, dt, a1, hx, du, dv, bR, dw, bS, C, hy int32
	var hz, bT, bU, hA, hB, p, q, hC, hD, a2, dx, a3, dy, dz, dA, y int32
	var dB, dC, a4, dD, dE, dF, dG, af, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, bV, dQ, dR, hE, hF, hG, hH, hI, hJ, hK, dS, dT, bW, av, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, bX, d3, d4, hL, hM, hN, hO, hP int32
	var hQ, hR, d5, d6, bY, R, S, bZ, b0, d7, hS, hT, hU, hV, b1, b2 int32
	var hW, hX, d8, b3, ag, D, a5, d9, a6, ea, eb, h, e, L, T, hY int32
	var hZ, b4, b5, h0, h1, ec, aG, h2, ed, ee, b6, h3, b7, ef, h4, h5 int32
	var eg, eh, a7, a8, a9, l, ba, ah, bb, bc, h6, ei, aH, h7, ej, ek int32
	var b8, h8, b9, el, h9, aI, ai, aw, ca, em, en, bd, ia, eo, ep, cb int32
	var eq, cc, E, ib, ic, cd, ce, id, ie, r, s, ig, ih, be, er, bf int32
	var es, et, eu, z, ev, ew, bg, ex, ey, ez, eA, aj, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, cf, eK, eL, ii, ij, ik, il, im, in, io, eM int32
	var eN, cg, ax, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ch, eX, eY, ip int32
	var iq, ir, is, it, iu, iv, eZ, e0, ci, U, V, cj, ck, e1, iw, ix int32
	var iy, iz, cl, cm, iA, iB, e2, cn, ak, F, e3, bh, co, i, f, N int32
	var W, iC, iD, cp, cq, iE, iF, e4, aJ, iG, e5, e6, cr, iH, cs, e7 int32
	var iI, iJ, e8, e9, bi, bj, bk, n, bl, al, bm, bn, iK, fa, aK, iL int32
	var fb, fc, ct, iM, cu, fd, iN, aL, am, ay, cv, fe, ff, bo, iO, fg int32
	var fh, cw, fi, cx, G, iP, iQ, cy, cz, iR, iS, t, u, iT, iU, bp int32
	var fj, bq, fk, fl, fm, A, fn, fo, br, fp, fq, fr, fs, an, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, cA, fC, fD, iV, iW, iX, iY, iZ, i0 int32
	var i1, fE, fF, cB, az, fG, fH, fI, fJ, fK, fL, fM, fN, fO, cC, fP int32
	var fQ, i2, i3, i4, i5, i6, i7, i8, fR, fS, cD, X, Y, cE, cF, fT int32
	var i9, ja, jb, jc, cG, cH, jd, je, fU, cI, ao, H, fV, bs, cJ, j int32
	var g, O, Z, jf, jg, cK, cL, jh, ji, fW, aM, jj, fX, fY, cM, jk int32
	var cN, fZ, jl, jm, f0, f1, bt, bu, bv, o, bw, ap, bx, by, jn, f2 int32
	var aN, jo, f3, f4, cO, jp, cP, f5, jq, aO, aq, aA, cQ, f6, f7, bz int32
	var jr, f8, f9, cR, ga, cS, I, js, jt, cT, cU, ju, jv, v, w, jw int32
	var jx, bA, gb, bB, gc, gd, ge, B, gf, gg, bC, gh, gi, gj, gk, ar int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, cV, gv, gw, jy, jz, jA, jB int32
	var jC, jD, jE, gx, gy, cW, aB, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var cX, gI, gJ, jF, jG, jH, jI, jJ, jK, jL, gK, gL, cY, aa, ab, cZ int32
	var c0, gM, jM, jN, jO, jP, c1, c2, jQ, jR, gN, c3, as, J, gO, at int32
	var c4, bD, bE, gP, c5, jS, jT, gQ, gR, gS, aP, P, aQ, aC, gT, bF int32
	var c6, c7, aR, gU, gV, aS, gW, gX, gY, jU, gZ, g0, g1, c8, ac, c9 int32
	var jV, g2, g3, g4, g5, g6, da, g7, bG, aT, bH, bI, jW, db, g8, g9 int32
	var jX, dc, ha, jY, hb, jZ, j0, j1, hc, hd, he, j2, j3, hf, hg, j4 int32
	var j5, j6, hh, dd, hi, hj, hk int32
	de = 1
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	bJ = l1 - x
	if bJ == de {
		P = de
		goto H
	}
	df = l1 - 2
	if uint32(df) <= uint32(x) {
		goto as
	}
	a5 = l1 - 1
	d9 = 2
	a6 = x + d9
	ea = x << (uint(d9) % 32)
	eb = l0 + ea
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	e = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	L = 0
	if h == L {
		goto at
	}
	if e == 0 {
		goto au
	}
	if h == e {
		goto av
	}
	T = 1
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch hY - T {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2, 3, 6, 7:
		goto ay
	default:
		l = h
		ba = L
		ah = L
		bb = T
	case 17:
		ak = T
		goto e
	}
I:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(bc) {
		aI = L
		goto y
	}
	if int32(1)<<(uint(bc)%32)&408 == 0 {
		goto az
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ei != 0 {
		goto aA
	}
	ek = e
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	if b8 == 0 {
		aI = e
		goto y
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if h8 != 1 {
		aI = e
		goto y
	}
	b9 = b8
	el = 2
aC:
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	if 0 <= h9 {
		aI = e
		goto y
	}
	ai = b9
	aw = el
	ca = e
X:
	if ai == l {
		goto aD
	}
	if base.B2i32(aw != 3)|base.B2i32(uint32(ah) < 2) != 0 {
		goto Y
	}
	ep = l
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	if cb == 0 {
		goto Y
	}
	if cb != ai {
		ep = cb
		goto aE
	}
q:
	F = 1
a:
	e3 = 0
	if base.B2i32(F == -2)|base.B2i32(e3 <= F) == e3 {
		goto aF
	}
	if a6 == a5 {
		aP = a6
		goto C
	}
	bs = x<<2 + l0 + 8
	cJ = x
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	O = 0
	if j == O {
		goto aH
	}
	if g == 0 {
		goto aI
	}
	if j == g {
		goto aJ
	}
	Z = 1
	jf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch jf - Z {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2, 3, 6, 7:
		goto aM
	default:
		o = j
		bw = O
		ap = O
		bx = Z
	case 17:
		as = Z
		goto f
	}
J:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 18 < uint32(by) {
		aO = O
		goto z
	}
	if int32(1)<<(uint(by)%32)&408 == 0 {
		goto aN
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if f2 != 0 {
		goto aO
	}
	f4 = g
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	if cO == 0 {
		aO = g
		goto z
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if jp != 1 {
		aO = g
		goto z
	}
	cP = cO
	f5 = 2
aQ:
	jq = *(*int32)(unsafe.Add(a, uint32(cP)+40))
	if 0 <= jq {
		aO = g
		goto z
	}
	aq = cP
	aA = f5
	cQ = g
Z:
	if aq == o {
		goto aR
	}
	if base.B2i32(aA != 3)|base.B2i32(uint32(ap) < 2) != 0 {
		goto aa
	}
	f9 = o
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if cR == 0 {
		goto aa
	}
	if cR != aq {
		f9 = cR
		goto aS
	}
r:
	J = 1
b:
	if base.B2i32(J != -2)&base.B2i32(J < 0) != 0 {
		goto aT
	}
	gO = cJ + 1
	if l1-3 != gO {
		bs = bs + 4
		cJ = gO
		goto aG
	}
	aP = a5
C:
	P = aP - x
H:
	if uint32(l3) < uint32(bJ) {
		goto aU
	}
	aQ = bJ
aV:
	if uint32(aQ) <= uint32(P) {
		goto aW
	}
	aC = l0 + x<<2
	if uint32(P) < uint32(aQ) {
		goto aX
	}
aY:
	jX = *(*int32)(unsafe.Add(a, uint32(l6)))
	dc = aQ
	ha = jX
aZ:
	jY = *(*int32)(unsafe.Add(a, uint32(l5)))
	hb = 3
	*(*int32)(unsafe.Add(a, uint32(l4+jY<<(uint(hb)%32)))) = ha
	jZ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4+jZ<<(uint(hb)%32))+4)) = dc
	j0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = j0 + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	hc = j1 + dc
	*(*int32)(unsafe.Add(a, uint32(l6))) = hc
	if l1 == hc {
		goto a0
	}
	hk = 1
a1:
	m.StepsLeft = b
	return hk
as:
	aU = 2
	dg = l0 + df<<(uint(aU)%32)
	d = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l0 + l1<<(uint(aU)%32) - 4
	c = *(*int32)(unsafe.Add(a, uint32(dh)))
	K = 0
	if d == K {
		goto a2
	}
	if c == 0 {
		goto a3
	}
	if d == c {
		goto a4
	}
	Q = 1
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch hl - Q {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2, 3, 6, 7:
		goto a7
	default:
		k = d
		aY = K
		ad = K
		aZ = Q
	case 17:
		ag = Q
		goto g
	}
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(a0) {
		aF = K
		goto A
	}
	if int32(1)<<(uint(a0)%32)&408 == 0 {
		goto a8
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if do != 0 {
		goto a9
	}
	dq = c
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if bO == 0 {
		aF = c
		goto A
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hv != 1 {
		aF = c
		goto A
	}
	bP = bO
	dr = 2
bb:
	hw = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	if 0 <= hw {
		aF = c
		goto A
	}
	ae = bP
	au = dr
	bQ = c
ab:
	if ae == k {
		goto bc
	}
	if base.B2i32(au != 3)|base.B2i32(uint32(ad) < 2) != 0 {
		goto ac
	}
	dv = k
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if bR == 0 {
		goto ac
	}
	if bR != ae {
		dv = bR
		goto bd
	}
s:
	D = 1
c:
	if base.B2i32(D == -2)|base.B2i32(0 <= D) != 0 {
		P = aU
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = d
	*(*int32)(unsafe.Add(a, uint32(dg))) = c
	P = aU
	goto H
a2:
	D = -2
	goto c
a3:
	D = -2
	goto c
a4:
	D = 0
	goto c
h:
	D = -1
	goto c
g:
	D = ag
	goto c
i:
	hC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if hC == q {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if hD == q {
		goto h
	}
	a2 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dx != 0 {
		goto be
	}
	y = a2
	dB = p
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dC != 0 {
		goto bg
	}
	dG = q
	af = a2
bh:
	if dG != dB {
		goto bi
	}
	if af <= y {
		bW = q
		av = af
		goto ad
	}
	dH = (af - y) & 7
	if dH == 0 {
		goto bj
	}
	dI = af
	dJ = q
	dK = dH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 1
	dM = dI - dL
	dN = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	dO = dK - dL
	if dO != 0 {
		dI = dM
		dJ = dN
		dK = dO
		goto bk
	}
	dP = dM
	bV = dN
bl:
	if 4294967288 < uint32(y-af) {
		bW = bV
		av = y
		goto ad
	}
	dQ = dP
	dR = bV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	dT = dQ - 8
	if y < dT {
		dQ = dT
		dR = dS
		goto bm
	}
	bW = dS
	av = y
ad:
	if y <= av {
		bY = p
		goto ae
	}
	dU = (y - av) & 7
	if dU == 0 {
		goto bn
	}
	dV = y
	dW = p
	dX = dU
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	dZ = dV - dY
	d0 = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	d1 = dX - dY
	if d1 != 0 {
		dV = dZ
		dW = d0
		dX = d1
		goto bo
	}
	d2 = dZ
	bX = d0
bp:
	if 4294967288 < uint32(av-y) {
		bY = bX
		goto ae
	}
	d3 = d2
	d4 = bX
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+20))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(hR)+20))
	d6 = d3 - 8
	if av < d6 {
		d3 = d6
		d4 = d5
		goto bq
	}
	bY = d5
ae:
	R = bY
	S = bW
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if bZ == b0 {
		goto bs
	}
	if bZ == 0 {
		goto bt
	}
	if b0 != 0 {
		R = b0
		S = bZ
		goto br
	}
	D = -2
	goto c
L:
	p = c
	q = d
	goto i
D:
	k = aV
	aY = d
	ad = aW
	aZ = aX
	goto K
af:
	aV = dm
	aW = dn
	aX = 0
	goto D
a6:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dm = hs
	dn = 1
	goto af
a7:
	di = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if di != 0 {
		goto bu
	}
	dk = d
bv:
	bM = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if bM == 0 {
		goto bw
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if hq != 1 {
		goto bx
	}
	bN = bM
	dl = 2
by:
	hr = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	if hr < 0 {
		dm = bN
		dn = dl
		goto af
	}
	aV = d
	aW = 0
	aX = Q
	goto D
a5:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hm != 1 {
		k = d
		aY = K
		ad = K
		aZ = Q
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= bK {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bL {
		goto L
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hn != ho {
		goto L
	}
	if bL < bK {
		goto s
	}
	if !(bL <= bK) {
		goto h
	}
	k = d
	aY = 0
	ad = K
	aZ = Q
	goto K
bu:
	aD = di
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hp == 1 {
		bN = aD
		dl = 3
		goto by
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if dj != 0 {
		aD = dj
		goto bz
	}
	dk = aD
	goto bv
bw:
	aV = d
	aW = K
	aX = Q
	goto D
bx:
	aV = d
	aW = K
	aX = Q
	goto D
M:
	hy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hy != 1 {
		p = C
		q = k
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hz != 1 {
		p = C
		q = k
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= bT {
		p = C
		q = k
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if 0 <= bU {
		p = C
		q = k
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if hA != hB {
		p = C
		q = k
		goto i
	}
	if bU < bT {
		goto s
	}
	if bU <= bT {
		p = C
		q = k
		goto i
	}
	goto h
A:
	if aZ != 0 {
		C = c
		goto M
	}
	ae = c
	au = 0
	bQ = aF
	goto ab
a8:
	if a0 == 2 {
		ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ae = ht
		au = 1
		bQ = c
		goto ab
	}
	if a0 != 18 {
		aF = K
		goto A
	}
	goto s
a9:
	aE = do
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hu == 1 {
		bP = aE
		dr = 3
		goto bb
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if dp != 0 {
		aE = dp
		goto bA
	}
	dq = aE
	goto ba
bc:
	if au == ad {
		goto bB
	}
	if ad < au {
		goto bC
	}
	du = -1
bD:
	D = du
	goto c
bB:
	ds = bQ
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	if a1 == 0 {
		ag = dt
		goto g
	}
	if a1 == aY {
		goto s
	}
	hx = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if hx != 1 {
		ds = a1
		goto bE
	}
	ag = dt
	goto g
bC:
	du = 1
	goto bD
ac:
	if base.B2i32(ad != 3)|base.B2i32(au < 2) != 0 {
		C = ae
		goto M
	}
	dw = ae
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if bS == 0 {
		C = ae
		goto M
	}
	if bS != k {
		dw = bS
		goto bF
	}
	ag = -1
	goto g
be:
	a3 = dx
	dy = a2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == q {
		ag = 1
		goto g
	}
	dz = dy + 1
	dA = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if dA != 0 {
		a3 = dA
		dy = dz
		goto bG
	}
	y = dz
	dB = a3
	goto bf
bg:
	a4 = dC
	dD = a2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == a4 {
		goto h
	}
	dE = dD + 1
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if dF != 0 {
		a4 = dF
		dD = dE
		goto bH
	}
	dG = a4
	af = dE
	goto bh
bi:
	D = -2
	goto c
bj:
	dP = af
	bV = q
	goto bl
bn:
	d2 = y
	bX = p
	goto bp
bs:
	d7 = 1
	hS = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == hS {
		ag = d7
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if hT == S {
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hU != 1 {
		goto t
	}
	hV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hV != 1 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= b1 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= b2 {
		goto t
	}
	hW = *(*int32)(unsafe.Add(a, uint32(S)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if hW != hX {
		goto t
	}
	if b2 < b1 {
		goto s
	}
	if b2 <= b1 {
		goto t
	}
	goto h
bt:
	D = -2
	goto c
t:
	d8 = S
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d8)+24))
	if b3 == 0 {
		goto h
	}
	if R != b3 {
		d8 = b3
		goto bI
	}
	ag = d7
	goto g
N:
	if uint32(at-1) <= uint32(x) {
		aP = at
		goto C
	}
	c4 = 2
	bD = l0 + x<<(uint(c4)%32)
	bE = at<<(uint(c4)%32) + l0 - 4
	gP = x
	c5 = at - c4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bD)))
	jT = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = jT
	*(*int32)(unsafe.Add(a, uint32(bE))) = jS
	gQ = 4
	gR = 1
	gS = gP + gR
	if uint32(gS) < uint32(c5) {
		bD = bD + gQ
		bE = bE - gQ
		gP = gS
		c5 = c5 - gR
		goto bJ
	}
	aP = at
	goto C
bK:
	at = co + 2
	goto N
at:
	F = -2
	goto a
au:
	F = -2
	goto a
av:
	F = 0
	goto a
j:
	F = -1
	goto a
e:
	F = ak
	goto a
k:
	ig = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ig == s {
		goto q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ih == s {
		goto j
	}
	be = 0
	er = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if er != 0 {
		goto bL
	}
	z = be
	ev = r
bM:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ew != 0 {
		goto bN
	}
	eA = s
	aj = be
bO:
	if eA != ev {
		goto bP
	}
	if aj <= z {
		cg = s
		ax = aj
		goto ag
	}
	eB = (aj - z) & 7
	if eB == 0 {
		goto bQ
	}
	eC = aj
	eD = s
	eE = eB
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 1
	eG = eC - eF
	eH = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	eI = eE - eF
	if eI != 0 {
		eC = eG
		eD = eH
		eE = eI
		goto bR
	}
	eJ = eG
	cf = eH
bS:
	if 4294967288 < uint32(z-aj) {
		cg = cf
		ax = z
		goto ag
	}
	eK = eJ
	eL = cf
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	in = *(*int32)(unsafe.Add(a, uint32(im)+20))
	io = *(*int32)(unsafe.Add(a, uint32(in)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(io)+20))
	eN = eK - 8
	if z < eN {
		eK = eN
		eL = eM
		goto bT
	}
	cg = eM
	ax = z
ag:
	if z <= ax {
		ci = r
		goto ah
	}
	eO = (z - ax) & 7
	if eO == 0 {
		goto bU
	}
	eP = z
	eQ = r
	eR = eO
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	eT = eP - eS
	eU = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	eV = eR - eS
	if eV != 0 {
		eP = eT
		eQ = eU
		eR = eV
		goto bV
	}
	eW = eT
	ch = eU
bW:
	if 4294967288 < uint32(ax-z) {
		ci = ch
		goto ah
	}
	eX = eW
	eY = ch
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+20))
	it = *(*int32)(unsafe.Add(a, uint32(is)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(iv)+20))
	e0 = eX - 8
	if ax < e0 {
		eX = e0
		eY = eZ
		goto bX
	}
	ci = eZ
ah:
	U = ci
	V = cg
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if cj == ck {
		goto bZ
	}
	if cj == 0 {
		goto b0
	}
	if ck != 0 {
		U = ck
		V = cj
		goto bY
	}
	F = -2
	goto a
O:
	r = e
	s = h
	goto k
E:
	l = a7
	ba = h
	ah = a8
	bb = a9
	goto I
ai:
	a7 = eg
	a8 = eh
	a9 = 0
	goto E
ax:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eg = h5
	eh = 1
	goto ai
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ec != 0 {
		goto b1
	}
	ee = h
b2:
	b6 = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	if b6 == 0 {
		goto b3
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if h3 != 1 {
		goto b4
	}
	b7 = b6
	ef = 2
b5:
	h4 = *(*int32)(unsafe.Add(a, uint32(b7)+40))
	if h4 < 0 {
		eg = b7
		eh = ef
		goto ai
	}
	a7 = h
	a8 = 0
	a9 = T
	goto E
aw:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hZ != 1 {
		l = h
		ba = L
		ah = L
		bb = T
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= b4 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= b5 {
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if h0 != h1 {
		goto O
	}
	if b5 < b4 {
		goto q
	}
	if !(b5 <= b4) {
		goto j
	}
	l = h
	ba = 0
	ah = L
	bb = T
	goto I
b1:
	aG = ec
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if h2 == 1 {
		b7 = aG
		ef = 3
		goto b5
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if ed != 0 {
		aG = ed
		goto b6
	}
	ee = aG
	goto b2
b3:
	a7 = h
	a8 = L
	a9 = T
	goto E
b4:
	a7 = h
	a8 = L
	a9 = T
	goto E
P:
	ib = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ib != 1 {
		r = E
		s = l
		goto k
	}
	ic = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ic != 1 {
		r = E
		s = l
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= cd {
		r = E
		s = l
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if 0 <= ce {
		r = E
		s = l
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ie = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if id != ie {
		r = E
		s = l
		goto k
	}
	if ce < cd {
		goto q
	}
	if ce <= cd {
		r = E
		s = l
		goto k
	}
	goto j
y:
	if bb != 0 {
		E = e
		goto P
	}
	ai = e
	aw = 0
	ca = aI
	goto X
az:
	if bc == 2 {
		h6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ai = h6
		aw = 1
		ca = e
		goto X
	}
	if bc != 18 {
		aI = L
		goto y
	}
	goto q
aA:
	aH = ei
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if h7 == 1 {
		b9 = aH
		el = 3
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if ej != 0 {
		aH = ej
		goto b7
	}
	ek = aH
	goto aB
aD:
	if aw == ah {
		goto b8
	}
	if ah < aw {
		goto b9
	}
	eo = -1
ca:
	F = eo
	goto a
b8:
	em = ca
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = -1
	bd = *(*int32)(unsafe.Add(a, uint32(em)+28))
	if bd == 0 {
		ak = en
		goto e
	}
	if bd == ba {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if ia != 1 {
		em = bd
		goto cb
	}
	ak = en
	goto e
b9:
	eo = 1
	goto ca
Y:
	if base.B2i32(ah != 3)|base.B2i32(aw < 2) != 0 {
		E = ai
		goto P
	}
	eq = ai
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	if cc == 0 {
		E = ai
		goto P
	}
	if cc != l {
		eq = cc
		goto cc
	}
	ak = -1
	goto e
bL:
	bf = er
	es = be
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == s {
		ak = 1
		goto e
	}
	et = es + 1
	eu = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if eu != 0 {
		bf = eu
		es = et
		goto cd
	}
	z = et
	ev = bf
	goto bM
bN:
	bg = ew
	ex = be
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == bg {
		goto j
	}
	ey = ex + 1
	ez = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if ez != 0 {
		bg = ez
		ex = ey
		goto ce
	}
	eA = bg
	aj = ey
	goto bO
bP:
	F = -2
	goto a
bQ:
	eJ = aj
	cf = s
	goto bS
bU:
	eW = z
	ch = r
	goto bW
bZ:
	e1 = 1
	iw = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if V == iw {
		ak = e1
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if ix == V {
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iy != 1 {
		goto u
	}
	iz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if iz != 1 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cl {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if 0 <= cm {
		goto u
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if iA != iB {
		goto u
	}
	if cm < cl {
		goto q
	}
	if cm <= cl {
		goto u
	}
	goto j
b0:
	F = -2
	goto a
u:
	e2 = V
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e2)+24))
	if cn == 0 {
		goto j
	}
	if U != cn {
		e2 = cn
		goto cf
	}
	ak = e1
	goto e
aF:
	if a6 == a5 {
		at = a6
		goto N
	}
	bh = l0 + ea + 8
	co = x
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	N = 0
	if i == N {
		goto ch
	}
	if f == 0 {
		goto ci
	}
	if i == f {
		goto cj
	}
	W = 1
	iC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch iC - W {
	case 0:
		goto ck
	case 1:
		goto cl
	case 2, 3, 6, 7:
		goto cm
	default:
		n = i
		bl = N
		al = N
		bm = W
	case 17:
		ao = W
		goto l
	}
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(bn) {
		aL = N
		goto B
	}
	if int32(1)<<(uint(bn)%32)&408 == 0 {
		goto cn
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fa != 0 {
		goto co
	}
	fc = f
cp:
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	if ct == 0 {
		aL = f
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if iM != 1 {
		aL = f
		goto B
	}
	cu = ct
	fd = 2
cq:
	iN = *(*int32)(unsafe.Add(a, uint32(cu)+40))
	if 0 <= iN {
		aL = f
		goto B
	}
	am = cu
	ay = fd
	cv = f
aj:
	if am == n {
		goto cr
	}
	if base.B2i32(ay != 3)|base.B2i32(uint32(al) < 2) != 0 {
		goto ak
	}
	fh = n
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if cw == 0 {
		goto ak
	}
	if cw != am {
		fh = cw
		goto cs
	}
v:
	H = 1
d:
	if base.B2i32(H == -2)|base.B2i32(0 <= H) != 0 {
		goto bK
	}
	fV = co + 1
	if l1-3 != fV {
		bh = bh + 4
		co = fV
		goto cg
	}
	at = a5
	goto N
ch:
	H = -2
	goto d
ci:
	H = -2
	goto d
cj:
	H = 0
	goto d
m:
	H = -1
	goto d
l:
	H = ao
	goto d
n:
	iT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if iT == u {
		goto v
	}
	iU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if iU == u {
		goto m
	}
	bp = 0
	fj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fj != 0 {
		goto ct
	}
	A = bp
	fn = t
cu:
	fo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fo != 0 {
		goto cv
	}
	fs = u
	an = bp
cw:
	if fs != fn {
		goto cx
	}
	if an <= A {
		cB = u
		az = an
		goto al
	}
	ft = (an - A) & 7
	if ft == 0 {
		goto cy
	}
	fu = an
	fv = u
	fw = ft
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	fy = fu - fx
	fz = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	fA = fw - fx
	if fA != 0 {
		fu = fy
		fv = fz
		fw = fA
		goto cz
	}
	fB = fy
	cA = fz
cA:
	if 4294967288 < uint32(A-an) {
		cB = cA
		az = A
		goto al
	}
	fC = fB
	fD = cA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(fD)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(i1)+20))
	fF = fC - 8
	if A < fF {
		fC = fF
		fD = fE
		goto cB
	}
	cB = fE
	az = A
al:
	if A <= az {
		cD = t
		goto am
	}
	fG = (A - az) & 7
	if fG == 0 {
		goto cC
	}
	fH = A
	fI = t
	fJ = fG
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	fL = fH - fK
	fM = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	fN = fJ - fK
	if fN != 0 {
		fH = fL
		fI = fM
		fJ = fN
		goto cD
	}
	fO = fL
	cC = fM
cE:
	if 4294967288 < uint32(az-A) {
		cD = cC
		goto am
	}
	fP = fO
	fQ = cC
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(fQ)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+20))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(i8)+20))
	fS = fP - 8
	if az < fS {
		fP = fS
		fQ = fR
		goto cF
	}
	cD = fR
am:
	X = cD
	Y = cB
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if cE == cF {
		goto cH
	}
	if cE == 0 {
		goto cI
	}
	if cF != 0 {
		X = cF
		Y = cE
		goto cG
	}
	H = -2
	goto d
R:
	t = f
	u = i
	goto n
F:
	n = bi
	bl = i
	al = bj
	bm = bk
	goto Q
an:
	bi = e8
	bj = e9
	bk = 0
	goto F
cl:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e8 = iJ
	e9 = 1
	goto an
cm:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if e4 != 0 {
		goto cJ
	}
	e6 = i
cK:
	cr = *(*int32)(unsafe.Add(a, uint32(e6)+20))
	if cr == 0 {
		goto cL
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if iH != 1 {
		goto cM
	}
	cs = cr
	e7 = 2
cN:
	iI = *(*int32)(unsafe.Add(a, uint32(cs)+40))
	if iI < 0 {
		e8 = cs
		e9 = e7
		goto an
	}
	bi = i
	bj = 0
	bk = W
	goto F
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if iD != 1 {
		n = i
		bl = N
		al = N
		bm = W
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cp {
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= cq {
		goto R
	}
	iE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if iE != iF {
		goto R
	}
	if cq < cp {
		goto v
	}
	if !(cq <= cp) {
		goto m
	}
	n = i
	bl = 0
	al = N
	bm = W
	goto Q
cJ:
	aJ = e4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if iG == 1 {
		cs = aJ
		e7 = 3
		goto cN
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if e5 != 0 {
		aJ = e5
		goto cO
	}
	e6 = aJ
	goto cK
cL:
	bi = i
	bj = N
	bk = W
	goto F
cM:
	bi = i
	bj = N
	bk = W
	goto F
S:
	iP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if iP != 1 {
		t = G
		u = n
		goto n
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if iQ != 1 {
		t = G
		u = n
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cy {
		t = G
		u = n
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if 0 <= cz {
		t = G
		u = n
		goto n
	}
	iR = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if iR != iS {
		t = G
		u = n
		goto n
	}
	if cz < cy {
		goto v
	}
	if cz <= cy {
		t = G
		u = n
		goto n
	}
	goto m
B:
	if bm != 0 {
		G = f
		goto S
	}
	am = f
	ay = 0
	cv = aL
	goto aj
cn:
	if bn == 2 {
		iK = *(*int32)(unsafe.Add(a, uint32(f)+20))
		am = iK
		ay = 1
		cv = f
		goto aj
	}
	if bn != 18 {
		aL = N
		goto B
	}
	goto v
co:
	aK = fa
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if iL == 1 {
		cu = aK
		fd = 3
		goto cq
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if fb != 0 {
		aK = fb
		goto cP
	}
	fc = aK
	goto cp
cr:
	if ay == al {
		goto cQ
	}
	if al < ay {
		goto cR
	}
	fg = -1
cS:
	H = fg
	goto d
cQ:
	fe = cv
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = -1
	bo = *(*int32)(unsafe.Add(a, uint32(fe)+28))
	if bo == 0 {
		ao = ff
		goto l
	}
	if bo == bl {
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if iO != 1 {
		fe = bo
		goto cT
	}
	ao = ff
	goto l
cR:
	fg = 1
	goto cS
ak:
	if base.B2i32(al != 3)|base.B2i32(ay < 2) != 0 {
		G = am
		goto S
	}
	fi = am
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	if cx == 0 {
		G = am
		goto S
	}
	if cx != n {
		fi = cx
		goto cU
	}
	ao = -1
	goto l
ct:
	bq = fj
	fk = bp
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == u {
		ao = 1
		goto l
	}
	fl = fk + 1
	fm = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if fm != 0 {
		bq = fm
		fk = fl
		goto cV
	}
	A = fl
	fn = bq
	goto cu
cv:
	br = fo
	fp = bp
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == br {
		goto m
	}
	fq = fp + 1
	fr = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if fr != 0 {
		br = fr
		fp = fq
		goto cW
	}
	fs = br
	an = fq
	goto cw
cx:
	H = -2
	goto d
cy:
	fB = an
	cA = u
	goto cA
cC:
	fO = A
	cC = t
	goto cE
cH:
	fT = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if Y == i9 {
		ao = fT
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if ja == Y {
		goto m
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if jb != 1 {
		goto w
	}
	jc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if jc != 1 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if 0 <= cG {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if 0 <= cH {
		goto w
	}
	jd = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	je = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if jd != je {
		goto w
	}
	if cH < cG {
		goto v
	}
	if cH <= cG {
		goto w
	}
	goto m
cI:
	H = -2
	goto d
w:
	fU = Y
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fU)+24))
	if cI == 0 {
		goto m
	}
	if X != cI {
		fU = cI
		goto cX
	}
	ao = fT
	goto l
aT:
	aP = cJ + 2
	goto C
aH:
	J = -2
	goto b
aI:
	J = -2
	goto b
aJ:
	J = 0
	goto b
o:
	J = -1
	goto b
f:
	J = as
	goto b
p:
	jw = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if jw == w {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if jx == w {
		goto o
	}
	bA = 0
	gb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if gb != 0 {
		goto cY
	}
	B = bA
	gf = v
cZ:
	gg = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if gg != 0 {
		goto c0
	}
	gk = w
	ar = bA
c1:
	if gk != gf {
		goto c2
	}
	if ar <= B {
		cW = w
		aB = ar
		goto ao
	}
	gl = (ar - B) & 7
	if gl == 0 {
		goto c3
	}
	gm = ar
	gn = w
	gp = gl
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = 1
	gr = gm - gq
	gs = *(*int32)(unsafe.Add(a, uint32(gn)+20))
	gt = gp - gq
	if gt != 0 {
		gm = gr
		gn = gs
		gp = gt
		goto c4
	}
	gu = gr
	cV = gs
c5:
	if 4294967288 < uint32(B-ar) {
		cW = cV
		aB = B
		goto ao
	}
	gv = gu
	gw = cV
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(gw)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+20))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(jE)+20))
	gy = gv - 8
	if B < gy {
		gv = gy
		gw = gx
		goto c6
	}
	cW = gx
	aB = B
ao:
	if B <= aB {
		cY = v
		goto ap
	}
	gz = (B - aB) & 7
	if gz == 0 {
		goto c7
	}
	gA = B
	gB = v
	gC = gz
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = 1
	gE = gA - gD
	gF = *(*int32)(unsafe.Add(a, uint32(gB)+20))
	gG = gC - gD
	if gG != 0 {
		gA = gE
		gB = gF
		gC = gG
		goto c8
	}
	gH = gE
	cX = gF
c9:
	if 4294967288 < uint32(aB-B) {
		cY = cX
		goto ap
	}
	gI = gH
	gJ = cX
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+20))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(jL)+20))
	gL = gI - 8
	if aB < gL {
		gI = gL
		gJ = gK
		goto da
	}
	cY = gK
ap:
	aa = cY
	ab = cW
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if cZ == c0 {
		goto dc
	}
	if cZ == 0 {
		goto dd
	}
	if c0 != 0 {
		aa = c0
		ab = cZ
		goto db
	}
	J = -2
	goto b
T:
	v = g
	w = j
	goto p
G:
	o = bt
	bw = j
	ap = bu
	bx = bv
	goto J
aq:
	bt = f0
	bu = f1
	bv = 0
	goto G
aL:
	jm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f0 = jm
	f1 = 1
	goto aq
aM:
	fW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if fW != 0 {
		goto de
	}
	fY = j
df:
	cM = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	if cM == 0 {
		goto dg
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if jk != 1 {
		goto dh
	}
	cN = cM
	fZ = 2
di:
	jl = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	if jl < 0 {
		f0 = cN
		f1 = fZ
		goto aq
	}
	bt = j
	bu = 0
	bv = Z
	goto G
aK:
	jg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jg != 1 {
		o = j
		bw = O
		ap = O
		bx = Z
		goto J
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cK {
		goto T
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= cL {
		goto T
	}
	jh = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if jh != ji {
		goto T
	}
	if cL < cK {
		goto r
	}
	if !(cL <= cK) {
		goto o
	}
	o = j
	bw = 0
	ap = O
	bx = Z
	goto J
de:
	aM = fW
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if jj == 1 {
		cN = aM
		fZ = 3
		goto di
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	if fX != 0 {
		aM = fX
		goto dj
	}
	fY = aM
	goto df
dg:
	bt = j
	bu = O
	bv = Z
	goto G
dh:
	bt = j
	bu = O
	bv = Z
	goto G
U:
	js = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if js != 1 {
		v = I
		w = o
		goto p
	}
	jt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if jt != 1 {
		v = I
		w = o
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= cT {
		v = I
		w = o
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if 0 <= cU {
		v = I
		w = o
		goto p
	}
	ju = *(*int32)(unsafe.Add(a, uint32(o)+32))
	jv = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if ju != jv {
		v = I
		w = o
		goto p
	}
	if cU < cT {
		goto r
	}
	if cU <= cT {
		v = I
		w = o
		goto p
	}
	goto o
z:
	if bx != 0 {
		I = g
		goto U
	}
	aq = g
	aA = 0
	cQ = aO
	goto Z
aN:
	if by == 2 {
		jn = *(*int32)(unsafe.Add(a, uint32(g)+20))
		aq = jn
		aA = 1
		cQ = g
		goto Z
	}
	if by != 18 {
		aO = O
		goto z
	}
	goto r
aO:
	aN = f2
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if jo == 1 {
		cP = aN
		f5 = 3
		goto aQ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if f3 != 0 {
		aN = f3
		goto dk
	}
	f4 = aN
	goto aP
aR:
	if aA == ap {
		goto dl
	}
	if ap < aA {
		goto dm
	}
	f8 = -1
dn:
	J = f8
	goto b
dl:
	f6 = cQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = -1
	bz = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	if bz == 0 {
		as = f7
		goto f
	}
	if bz == bw {
		goto r
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if jr != 1 {
		f6 = bz
		goto do
	}
	as = f7
	goto f
dm:
	f8 = 1
	goto dn
aa:
	if base.B2i32(ap != 3)|base.B2i32(aA < 2) != 0 {
		I = aq
		goto U
	}
	ga = aq
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	if cS == 0 {
		I = aq
		goto U
	}
	if cS != o {
		ga = cS
		goto dp
	}
	as = -1
	goto f
cY:
	bB = gb
	gc = bA
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == w {
		as = 1
		goto f
	}
	gd = gc + 1
	ge = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if ge != 0 {
		bB = ge
		gc = gd
		goto dq
	}
	B = gd
	gf = bB
	goto cZ
c0:
	bC = gg
	gh = bA
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == bC {
		goto o
	}
	gi = gh + 1
	gj = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if gj != 0 {
		bC = gj
		gh = gi
		goto dr
	}
	gk = bC
	ar = gi
	goto c1
c2:
	J = -2
	goto b
c3:
	gu = ar
	cV = w
	goto c5
c7:
	gH = B
	cX = v
	goto c9
dc:
	gM = 1
	jM = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if ab == jM {
		as = gM
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if jN == ab {
		goto o
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if jO != 1 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if jP != 1 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if 0 <= c1 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if 0 <= c2 {
		goto x
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if jQ != jR {
		goto x
	}
	if c2 < c1 {
		goto r
	}
	if c2 <= c1 {
		goto x
	}
	goto o
dd:
	J = -2
	goto b
x:
	gN = ab
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	if c3 == 0 {
		goto o
	}
	if aa != c3 {
		gN = c3
		goto ds
	}
	as = gM
	goto f
aU:
	aQ = l3
	goto aV
aW:
	dc = P
	ha = x
	goto aZ
aX:
	gT = 2
	bF = P
	c6 = P - gT
	c7 = P<<(uint(gT)%32) + aC - 4
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bF - 1
	gU = 2
	gV = *(*int32)(unsafe.Add(a, uint32(aC+aR<<(uint(gU)%32))))
	aS = *(*int32)(unsafe.Add(a, uint32(aC+bF<<(uint(gU)%32))))
	m.StepsLeft = b - 1
	gW = Fn5515(m, gV, aS)
	a = m.M
	b = m.StepsLeft
	gX = 0
	if base.B2i32(gW == -2)|base.B2i32(gX <= gW) == gX {
		goto du
	}
dv:
	g8 = 1
	g9 = bF + g8
	if g9 != aQ {
		bF = g9
		c6 = c6 + g8
		c7 = c7 + 4
		goto dt
	}
	goto aY
du:
	gY = 0
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	gZ = Fn5515(m, aS, jU)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(gZ == -2)|base.B2i32(gY < gZ) != 0 {
		aT = gY
		goto V
	}
	m.StepsLeft = b - 1
	g0 = Fn5515(m, aS, gV)
	a = m.M
	b = m.StepsLeft
	g1 = 0
	if base.B2i32(g0 == -2)|base.B2i32(g1 <= g0) == g1 {
		goto dw
	}
	c8 = aR
	ac = int32(uint32(aR) >> 1)
	c9 = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aC+ac<<2)))
	m.StepsLeft = b - 1
	g2 = Fn5515(m, aS, jV)
	a = m.M
	b = m.StepsLeft
	g3 = 0
	if base.B2i32(g2 != -2)&base.B2i32(g2 <= g3) == g3 {
		goto dy
	}
	g5 = c8 - ac
	if uint32(g5) <= 1 {
		goto dz
	}
	g6 = c8
	da = ac
	g7 = g5
dA:
	c8 = g6
	ac = int32(uint32(g7)>>1) + da
	c9 = da
	goto dx
W:
	*(*int32)(unsafe.Add(a, uint32(aC+db<<2))) = aS
	goto dv
V:
	bH = c6
	bI = c7
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = jW
	if bH == -1 {
		db = aT
		goto W
	}
	if uint32(aT) <= uint32(bH) {
		bH = bH - 1
		bI = bI - 4
		goto dB
	}
	db = aT
	goto W
dw:
	aT = aR
	goto V
ar:
	if uint32(aR) < uint32(bG) {
		db = bG
		goto W
	}
	aT = bG
	goto V
dz:
	bG = ac + 1
	goto ar
dy:
	g4 = ac - c9
	if 2 <= uint32(g4) {
		g6 = ac
		da = c9
		g7 = g4
		goto dA
	}
	bG = ac
	goto ar
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 2 <= uint32(hd) {
		goto dC
	}
dD:
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hi == 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn10608(m, hi)
	a = m.M
	b = m.StepsLeft
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hj
	hk = hj
	goto a1
dC:
	he = hd
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5518(m, l0, l4, he, l2)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto dG
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	hf = l4 + j3<<3
	hg = hf - 12
	j4 = *(*int32)(unsafe.Add(a, uint32(hg)))
	j5 = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = j4 + j5
	j6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	hh = 1
	dd = j6 - hh
	*(*int32)(unsafe.Add(a, uint32(l5))) = dd
	if uint32(hh) < uint32(dd) {
		he = dd
		goto dF
	}
	goto dD
dG:
	m.StepsLeft = b
	return 0
dE:
	m.StepsLeft = b
	return 0
}
func Fn5588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ac, e, ad, v, ae, B, af, C, ag, ah, i, D, E, F, G int32
	var H, w, ai, I, J, x, K, aj, y, z, L, ak, al, am, f, N int32
	var O, P, an, Q, R, ao, p, ap, q, j, S, A, T, U, V, aq int32
	var d, W, k, X, ar, Y, g, as, at, Z, au, av, l, r, aw, ax int32
	var ay, aa, n, o, az, aA, ab, aB, c, aC, aD, aE, s, aF, aG, aH int32
	var t, aI, aJ, aK, aL, aM int32
	var h int64
	u = 0
	ac = m.G0
	e = ac - 32
	m.G0 = e
	if l0 == u {
		goto c
	}
	if l1 != 2 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v <= 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 0 {
		goto l
	}
m:
	C = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = v
	H = C
	w = ag
n:
	ai = *(*int32)(unsafe.Add(a, uint32(w+G<<2-8)))
	I = ai
	J = w
	x = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	K = J + x<<2
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	y = x
	z = aj
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		f = y
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak == 4 {
		f = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = am
h:
	if f <= 0 {
		goto q
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != N {
		goto r
	}
	Q = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = P + O<<2
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	p = ao
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	j = *(*int32)(unsafe.Add(a, uint32(z)+24))
	S = 0
	if base.B2i32(q == S)|base.B2i32(j == S) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	if A <= 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if T == 0 {
		goto e
	}
	U = 0
	if U < A {
		goto v
	}
	V = U
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d = q
	W = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W&255 != aq {
		goto i
	}
	if d == j {
		goto y
	}
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	if X != ar {
		goto i
	}
	if k == V-1 {
		goto A
	}
	if X != 0 {
		k = k + 1
		goto z
	}
	g = d
b:
	if g == 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	au = Fn5021(m, Z, g-Z)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
C:
	if l == 0 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(aa)+200))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	az = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA - 1
	t = o
g:
	m.StepsLeft = b - 1
	Fn5525(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aJ, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aL, z)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, e+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
E:
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= 0 {
		y = i
		z = u
		goto p
	}
	D = 1
	E = i - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == D {
		I = u
		J = F
		x = 0
		goto o
	}
	G = i
	H = E
	w = F
	goto n
l:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 4 {
		goto E
	}
	goto m
q:
	p = 0
	goto t
r:
	an = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	Q = an
	goto s
e:
	g = 0
	goto b
u:
	g = q
	goto b
v:
	V = A
	goto w
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Y != 0 {
		d = d + 1
		W = Y
		goto x
	}
	goto e
y:
	g = d
	goto b
A:
	g = d
	goto b
B:
	m.StepsLeft = b - 1
	as = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+132))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aw, 0, ax, 12, r+136)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	ab = 0
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	c = m.T0[aB].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		t = ab
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aF, 0, aG, 12, s+136)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = ab
	goto g
F:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	t = c
	goto g
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ah, e, ai, v, aj, B, ak, C, al, am, i, D, E, F, G int32
	var H, w, an, I, J, x, K, ao, y, o, L, ap, aq, ar, f, N int32
	var O, P, as, Q, R, at, z, au, p, j, S, A, T, U, V, av int32
	var d, W, k, X, aw, Y, g, Z, aa, ab, ac, ad, ae, q, ax, r int32
	var ay, az, aA, af, l, n, aB, aC, ag, aD, c, aE, aF, aG, s, aH int32
	var aI, aJ, t, aK, aL, aM, aN, aO int32
	var h int64
	u = 0
	ah = m.G0
	e = ah - 32
	m.G0 = e
	if l0 == u {
		goto c
	}
	if l1 != 2 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v <= 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 0 {
		goto l
	}
m:
	C = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = v
	H = C
	w = al
n:
	an = *(*int32)(unsafe.Add(a, uint32(w+G<<2-8)))
	I = an
	J = w
	x = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	K = J + x<<2
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	y = x
	o = ao
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		f = y
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap == 4 {
		f = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = ar
h:
	if f <= 0 {
		goto q
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != N {
		goto r
	}
	Q = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = P + O<<2
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	z = at
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(z)+24))
	j = *(*int32)(unsafe.Add(a, uint32(o)+24))
	S = 0
	if base.B2i32(p == S)|base.B2i32(j == S) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	if A <= 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto e
	}
	U = 0
	if U < A {
		goto v
	}
	V = U
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d = p
	W = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W&255 != av {
		goto i
	}
	if d == j {
		goto y
	}
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	if X != aw {
		goto i
	}
	if k == V-1 {
		goto A
	}
	if X != 0 {
		k = k + 1
		goto z
	}
	g = d
b:
	if g != 0 {
		goto B
	}
	ae = 8762000
C:
	m.StepsLeft = b - 1
	q = Fn5022(m, ae)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 4
	aB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC - 1
	t = n
g:
	m.StepsLeft = b - 1
	Fn5525(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aL, z)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aN, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, e+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
E:
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i <= 0 {
		y = i
		o = u
		goto p
	}
	D = 1
	E = i - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == D {
		I = u
		J = F
		x = 0
		goto o
	}
	G = i
	H = E
	w = F
	goto n
l:
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak != 4 {
		goto E
	}
	goto m
q:
	z = 0
	goto t
r:
	as = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	Q = as
	goto s
e:
	g = 0
	goto b
u:
	g = p
	goto b
v:
	V = A
	goto w
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Y != 0 {
		d = d + 1
		W = Y
		goto x
	}
	goto e
y:
	g = d
	goto b
A:
	g = d
	goto b
B:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if Z == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aa = Fn10596(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 0
	if ab < aa {
		goto G
	}
	ac = ab
H:
	ad = ac
I:
	ae = ad + g
	goto C
F:
	ad = 0
	goto I
G:
	ac = aa
	goto H
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+132))
	az = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ay, 0, az, 12, r+136)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
f:
	ag = 0
	aD = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	c = m.T0[aD].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c != 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		t = ag
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aH, 0, aI, 12, s+136)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = ag
	goto g
J:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	t = c
	goto g
}
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, o, p, q, r, s, t, b, u, h, g, i, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, j, R, k, S, l, n, T, U, V, f int32
	_ = U
	e = 0
	if base.B2i32(l2 == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o != -554844497 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if s != 0 {
		f = e
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = d - 1
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 152)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if b == 0 {
		f = e
		goto a
	}
	h = 0
	base.MemoryFill(m, b+12, h, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b))) = -599541215
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	g = b + 20
	if c == h {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B != 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D != 0 {
		goto v
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if F != 0 {
		goto z
	}
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if H != 0 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if I != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J != 0 {
		goto H
	}
I:
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if K != 0 {
		goto J
	}
K:
	L = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if N != 0 {
		goto N
	}
O:
	O = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if O != 0 {
		goto P
	}
Q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if P != 0 {
		goto R
	}
S:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if Q != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3010
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 0 {
		goto V
	}
d:
	k = 3010
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3012
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 3013
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3014
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3015
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = S
	n = b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	m.StepsLeft = d - 1
	U = Fn5884(m, l0)
	a = m.M
	d = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	f = b
a:
	m.StepsLeft = d
	return f
c:
	m.StepsLeft = d
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 2984
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2985
	i = 2986
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2987
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2988
	l = l0
	n = l0
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2989
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2990
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2991
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2992
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2993
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2994
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2995
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2996
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2997
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2998
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2999
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3000
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3001
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3002
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3003
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 3004
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3005
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 3006
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3007
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 3008
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 3009
	goto U
V:
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j != R {
		k = 3011
		goto W
	}
	goto d
	goto d
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, L, c, N, O, v, P, w, Q, k, x, R, S, h, d, y int32
	var o, T, U, V, W, X, Y, Z, p, q, e, l, i, z, A, B int32
	var C, aa, ab, ac, ad, ae, r, f, af, ag, s, D, ah, ai, aj, ak int32
	var al, am, E, an, ao, ap, aq, ar, as, n, at, F, au, av, aw, t int32
	var G, ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH, I, aI, J int32
	var aJ, aK, aL, K, aM, u, g, aN, aO, aP, aQ int32
	j = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	Fn5832(m, c+8, l0, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	v = Fn5036(m, O, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	w = Fn5036(m, v, 8686401)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = w
	k = l2 + l3
	if 0 < k {
		goto h
	}
	m.StepsLeft = a - 1
	K = Fn5036(m, w, 8761975)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = K
	u = K
d:
	g = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, 1871, g, g, u, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[aP].(func(*base.Module, int32))(m, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	if k == 1 {
		goto i
	}
	x = 8724019
j:
	m.StepsLeft = a - 1
	R = Fn5022(m, x)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = R
	h = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l4+h<<2)))
	if d == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if y == 110 {
		goto l
	}
	p = d
	q = y
m:
	if q&255 == 42 {
		goto n
	}
	e = p
	l = q
c:
	i = 0
	z = l
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z & 255
	B = 0
	if base.B2i32(A == B)|base.B2i32(A == 124) == B {
		goto p
	}
	m.StepsLeft = a - 1
	ab = Fn5034(m, 0, e, i)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = i + e
	f = ab
q:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if af == 0 {
		goto r
	}
	s = r + 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if l3 != 0 {
		goto s
	}
	if D != 42 {
		goto e
	}
t:
	m.StepsLeft = a - 1
	ak = Fn5022(m, 8388867)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = ak
u:
	at = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	F = Fn5036(m, at, n)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if n == 0 {
		t = F
		goto f
	}
	av = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = F
f:
	m.StepsLeft = a - 1
	G = Fn5036(m, t, f)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = G
	if f != 0 {
		goto v
	}
g:
	if k-1 <= h {
		goto b
	}
	m.StepsLeft = a - 1
	aA = Fn5036(m, G, 8723887)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aA
b:
	H = h + 1
	if H != k {
		h = H
		goto k
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	aD = Fn5036(m, aC, 8756362)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aD
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	aG = Fn5042(m, c+12)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn5036(m, aF, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = I
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if J == 0 {
		u = I
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[aJ].(func(*base.Module, int32))(m, J)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	aL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = aL
	goto d
i:
	x = 8724003
	goto j
n:
	m.StepsLeft = a - 1
	ad = Fn5022(m, 8686645)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = p + 1
	f = ad
	goto q
l:
	o = 110
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if T != 111 {
		e = d
		l = o
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if U != 116 {
		e = d
		l = o
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if V != 32 {
		e = d
		l = o
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	X = Fn5036(m, W, 8472503)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	p = d + 4
	q = Z
	goto m
p:
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i+e+C))))
	i = i + C
	z = aa
	goto o
r:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = ag
	goto f
e:
	m.StepsLeft = a - 1
	am = Fn10596(m, s)
	b = m.M
	a = m.StepsLeft
	if h < l2 {
		goto w
	}
	E = 8664826
x:
	m.StepsLeft = a - 1
	an = Fn5022(m, E)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn5034(m, an, s, am)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ar = Fn5036(m, ap, 8388869)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = ar
	goto u
y:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ah != 42 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	if D == 42 {
		goto y
	}
	goto e
w:
	E = 8389038
	goto x
v:
	ay = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[ay].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6039(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var g, H, f, s, t, u, c, v, k, w, I, J, x, K, y, L int32
	var N, O, l, z, P, h, A, i, n, Q, R, o, S, B, T, U int32
	var C, D, V, E, j, W, X, Y, Z, aa, e, ab, F, p, G, a int32
	var q, ac, ad, r int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av int64
	g = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		r = g
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	t = 16
	u = m.G0
	c = u + -64
	m.G0 = c
	v = 115
	k = f + 12
	if k == 0 {
		e = v
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = w
	if l1 == w {
		e = v
		goto c
	}
	if (int32(uint32(s)>>7)&t|int32(uint32(s)>>21)&8^t)&32 != 0 {
		goto i
	}
	i = l1
	n = g
j:
	Q = *(*int32)(unsafe.Add(b, _consts[57]))
	if Q != 0 {
		goto k
	}
	m.StepsLeft = d - 1
	B = Fn5269(m, i, 0, u+-56)
	b = m.M
	d = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if B != 0 {
		j = B
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = U
l:
	m.StepsLeft = d - 1
	D = Fn6036(m, C, i)
	b = m.M
	d = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = D
	if D != 0 {
		goto m
	}
	E = 2
n:
	j = E
e:
	if n == 0 {
		e = j
		goto c
	}
	W = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = d - 1
	m.T0[W].(func(*base.Module, int32))(m, n)
	b = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = j
c:
	m.G0 = c - -64
	switch e - 1524 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		p = 2
		goto g
	default:
	}
	if e == 0 {
		goto p
	}
	if e != 1500 {
		goto f
	}
o:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if ab != 0 {
		goto q
	}
	F = 1
r:
	p = F
g:
	switch e - 1 {
	case 0:
		goto s
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		G = 8536861
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 35, 36:
		goto K
	case 37:
		goto L
	case 38:
		goto M
	case 42:
		goto N
	case 43:
		goto O
	case 45:
		goto P
	case 47:
		goto Q
	case 48:
		goto R
	case 49:
		goto S
	case 50:
		goto T
	case 51:
		goto U
	case 53:
		goto V
	case 54:
		goto W
	case 55:
		goto X
	case 56:
		goto Y
	case 58:
		goto Z
	case 59:
		goto aa
	case 60:
		goto ab
	case 61:
		goto ac
	case 63:
		goto ad
	case 66:
		goto ae
	case 68:
		goto af
	case 69:
		goto ag
	case 70:
		goto ah
	case 72:
		goto ai
	case 73:
		goto aj
	case 74:
		goto ak
	case 77:
		goto al
	case 78:
		goto am
	case 79:
		goto an
	case 80:
		goto ao
	case 81:
		goto ap
	case 82:
		goto aq
	case 83:
		goto ar
	case 84:
		goto as
	case 85:
		goto at
	case 87:
		goto au
	case 88:
		goto av
	case 91:
		goto aw
	case 94:
		goto ax
	case 95:
		goto ay
	case 109:
		goto az
	case 113:
		goto aA
	case 114:
		goto h
	case 115:
		goto aB
	case 116:
		goto aC
	case 117:
		goto aD
	default:
	}
	switch e - 1500 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	case 8:
		goto aM
	case 9:
		goto aN
	case 10:
		goto aO
	case 11:
		goto aP
	case 12:
		goto aQ
	case 13:
		goto aR
	case 14:
		goto aS
	case 15:
		goto h
	case 16:
		goto aT
	case 17:
		goto aU
	case 18:
		goto aV
	case 19:
		goto aW
	case 20:
		goto aX
	case 21:
		goto aY
	case 22:
		goto aZ
	case 23:
		goto a0
	case 24:
		goto a1
	case 25:
		goto a2
	case 26:
		goto a3
	case 27:
		goto a4
	case 28:
		goto a5
	case 29:
		goto a6
	case 30:
		goto a7
	case 31:
		goto a8
	case 32:
		goto a9
	case 33:
		goto ba
	case 34:
		goto bb
	case 35:
		goto bc
	case 36:
		goto bd
	case 37:
		goto be
	case 38:
		goto bf
	case 39:
		goto bg
	case 40:
		goto bh
	case 41:
		goto bi
	case 42:
		goto bj
	case 43:
		goto bk
	case 44:
		goto bl
	case 45:
		goto bm
	case 46:
		goto bn
	case 47:
		goto bo
	case 48:
		goto bp
	case 49:
		goto bq
	case 50:
		goto br
	case 51:
		goto bs
	case 52:
		goto bt
	case 53:
		goto bu
	case 54:
		goto bv
	case 55:
		goto bw
	case 56:
		goto bx
	case 57:
		goto by
	default:
	}
t:
	G = 8561202
w:
	a = G
a:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(f))) = l1
	q = 0
	m.StepsLeft = d - 1
	Fn6015(m, l0, 8, e, p, l1, q, q, q, 8735943, f)
	b = m.M
	d = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	r = g
d:
	m.G0 = f + 16
	m.StepsLeft = d
	return r
bz:
	Y = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = d - 1
	m.T0[Y].(func(*base.Module, int32))(m, l)
	b = m.M
	d = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, _consts[58])) = aa
	aq = *(*int64)(unsafe.Add(b, uint32(c)+48))
	*(*int64)(unsafe.Add(b, _consts[59])) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(c)+40))
	*(*int64)(unsafe.Add(b, _consts[60])) = ar
	as = *(*int64)(unsafe.Add(b, uint32(c)+32))
	*(*int64)(unsafe.Add(b, _consts[61])) = as
	at = *(*int64)(unsafe.Add(b, uint32(c)+24))
	*(*int64)(unsafe.Add(b, _consts[62])) = at
	au = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, _consts[63])) = au
	av = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, _consts[64])) = av
	e = z
	goto c
i:
	m.StepsLeft = d - 1
	I = Fn5293(m, l1)
	b = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto bA
	}
	h = g
bB:
	if h != 0 {
		goto bC
	}
	A = l1
bD:
	i = A
	n = h
	goto j
b:
	m.StepsLeft = d
	return 0
bA:
	ae = *(*int64)(unsafe.Add(b, _consts[64]))
	x = 0
	*(*int32)(unsafe.Add(b, _consts[65])) = x
	K = *(*int32)(unsafe.Add(b, _consts[58]))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = K
	af = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[61]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = ah
	ai = *(*int64)(unsafe.Add(b, _consts[62]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = aj
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = ae
	m.StepsLeft = d - 1
	y = Fn5643(m, x, l1)
	b = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if y == 0 {
		goto bE
	}
	l = y
bF:
	z = *(*int32)(unsafe.Add(b, _consts[65]))
	if z != 0 {
		goto bz
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, _consts[58])) = P
	ak = *(*int64)(unsafe.Add(b, uint32(c)+48))
	*(*int64)(unsafe.Add(b, _consts[59])) = ak
	al = *(*int64)(unsafe.Add(b, uint32(c)+40))
	*(*int64)(unsafe.Add(b, _consts[60])) = al
	am = *(*int64)(unsafe.Add(b, uint32(c)+32))
	*(*int64)(unsafe.Add(b, _consts[61])) = am
	an = *(*int64)(unsafe.Add(b, uint32(c)+24))
	*(*int64)(unsafe.Add(b, _consts[62])) = an
	ao = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, _consts[63])) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, _consts[64])) = ap
	h = l
	goto bB
bE:
	m.StepsLeft = d - 1
	N = Fn5644(m, l1)
	b = m.M
	d = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = N
	goto bF
bC:
	A = h
	goto bD
k:
	R = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = d - 1
	o = m.T0[R].(func(*base.Module, int32, int32) int32)(m, i, 0)
	b = m.M
	d = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = o
	if o != 0 {
		C = o
		goto l
	}
	j = 1524
	goto e
m:
	E = 0
	goto n
p:
	ad = *(*int32)(unsafe.Add(b, uint32(f)+12))
	r = ad
	goto d
f:
	p = 3
	goto g
q:
	F = 2
	goto r
by:
	a = 8509094
	goto a
bx:
	a = 8395357
	goto a
bw:
	a = 8541695
	goto a
bv:
	a = 8541710
	goto a
bu:
	a = 8513568
	goto a
bt:
	a = 8587074
	goto a
bs:
	a = 8582616
	goto a
br:
	a = 8423195
	goto a
bq:
	a = 8466188
	goto a
bp:
	a = 8510071
	goto a
bo:
	a = 8404284
	goto a
bn:
	a = 8466202
	goto a
bm:
	a = 8466161
	goto a
bl:
	a = 8465729
	goto a
bk:
	a = 8390632
	goto a
bj:
	a = 8514525
	goto a
bi:
	a = 8404418
	goto a
bh:
	a = 8435876
	goto a
bg:
	a = 8514844
	goto a
bf:
	a = 8506699
	goto a
be:
	a = 8560064
	goto a
bd:
	a = 8549817
	goto a
bc:
	a = 8578995
	goto a
bb:
	a = 8435398
	goto a
ba:
	a = 8491011
	goto a
a9:
	a = 8580056
	goto a
a8:
	a = 8389756
	goto a
a7:
	a = 8392452
	goto a
a6:
	a = 8581155
	goto a
a5:
	a = 8568055
	goto a
a4:
	a = 8569219
	goto a
a3:
	a = 8558029
	goto a
a2:
	a = 8465648
	goto a
a1:
	a = 8392282
	goto a
a0:
	a = 8568079
	goto a
aZ:
	a = 8506626
	goto a
aY:
	a = 8523187
	goto a
aX:
	a = 8518534
	goto a
aW:
	a = 8444569
	goto a
aV:
	a = 8450232
	goto a
aU:
	a = 8392578
	goto a
aT:
	a = 8465629
	goto a
aS:
	a = 8510521
	goto a
aR:
	a = 8435376
	goto a
aQ:
	a = 8560187
	goto a
aP:
	a = 8435474
	goto a
aO:
	a = 8431040
	goto a
aN:
	a = 8465987
	goto a
aM:
	a = 8596379
	goto a
aL:
	a = 8448591
	goto a
aK:
	a = 8593569
	goto a
aJ:
	a = 8391779
	goto a
aI:
	a = 8561251
	goto a
aH:
	a = 8462345
	goto a
aG:
	a = 8557857
	goto a
aF:
	a = 8594437
	goto a
aE:
	a = 8466413
	goto a
z:
	a = 8470357
	goto a
H:
	a = 8529055
	goto a
aC:
	a = 8390663
	goto a
aB:
	a = 8451822
	goto a
h:
	a = 8415225
	goto a
aA:
	a = 8596455
	goto a
ao:
	a = 8528733
	goto a
az:
	a = 8523205
	goto a
ay:
	a = 8494748
	goto a
at:
	a = 8514176
	goto a
as:
	a = 8596998
	goto a
v:
	a = 8415494
	goto a
u:
	a = 8389776
	goto a
al:
	a = 8704950
	goto a
am:
	a = 8553600
	goto a
I:
	a = 8718239
	goto a
J:
	a = 8707803
	goto a
ak:
	a = 8707440
	goto a
aj:
	a = 8572085
	goto a
ab:
	a = 8582693
	goto a
E:
	a = 8707457
	goto a
ap:
	a = 8550141
	goto a
Y:
	a = 8582332
	goto a
X:
	a = 8589205
	goto a
Z:
	a = 8588367
	goto a
ax:
	a = 8581964
	goto a
aa:
	a = 8422340
	goto a
aD:
	a = 8422480
	goto a
aq:
	a = 8582257
	goto a
ai:
	a = 8707427
	goto a
D:
	a = 8422419
	goto a
W:
	a = 8582411
	goto a
V:
	a = 8582449
	goto a
af:
	a = 8582294
	goto a
U:
	a = 8582371
	goto a
T:
	a = 8491178
	goto a
ae:
	a = 8491138
	goto a
S:
	a = 8491096
	goto a
aw:
	a = 8577371
	goto a
ar:
	a = 8589123
	goto a
R:
	a = 8491580
	goto a
Q:
	a = 8544582
	goto a
ad:
	a = 8553812
	goto a
P:
	a = 8553188
	goto a
an:
	a = 8690984
	goto a
ah:
	a = 8524269
	goto a
ag:
	a = 8524420
	goto a
ac:
	a = 8412874
	goto a
O:
	a = 8582514
	goto a
N:
	a = 8582484
	goto a
L:
	a = 8447071
	goto a
M:
	a = 8582590
	goto a
au:
	a = 8422377
	goto a
K:
	a = 8582561
	goto a
av:
	a = 8478844
	goto a
G:
	a = 8707482
	goto a
F:
	a = 8553465
	goto a
C:
	a = 8522376
	goto a
B:
	a = 8522346
	goto a
A:
	a = 8415439
	goto a
s:
	a = 8466106
	goto a
y:
	a = 8537388
	goto a
x:
	a = 8536896
	goto a
}
func Fn6062(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, h, aj, o, ak, al, am, an, ao, ap, u, v, w, G, k, H int32
	var l, I, J, K, aq, ar, L, as, x, at, N, e, au, y, O, av int32
	var p, P, z, i, Q, aw, R, ax, ay, c, az, S, T, A, B, aA int32
	var aB, q, U, V, aC, aD, f, C, D, W, j, X, aE, Y, aF, aG int32
	var Z, d, aH, aa, ab, E, F, aI, aJ, r, ac, ad, aK, aL, g, n int32
	var ae, aM, af, s, aN, aO, aP, aQ, aR, ag, ah, aS, aT, t int32
	_ = an
	ai = m.G0
	h = ai - 16
	m.G0 = h
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	if ak&64 != 0 {
		u = o
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+20))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if 249 < al-am {
		u = o
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = ap
j:
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(base.B2i32(uint32((w&223-65)&255) < 26)|base.B2i32(w == 95) == 0)&base.B2i32(w != 58) != 0 {
		goto k
	}
	if aj&8 != 0 {
		goto n
	}
	G = 50000
o:
	k = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = 255
	if base.B2i32(uint32((l-48)&I) < 10)|base.B2i32(uint32((l&223-65)&I) < 26) != 0 {
		goto l
	}
	J = l - 45
	if int32(1)<<(uint(J)%32)&8195 != 0 {
		goto q
	}
	K = 0
r:
	if base.B2i32(l == 95)|K != 0 {
		goto l
	}
	if l == 0 {
		goto k
	}
	if 0 <= base.I32_extend8_s(l) {
		goto s
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	e = Fn6024(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = int32(uint32(N)>>17) & 1
	if y == 0 {
		goto t
	}
	switch e - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto u
	default:
	}
	if e == 32 {
		goto f
	}
u:
	if e <= 255 {
		goto v
	}
	m.StepsLeft = b - 1
	av = Fn5047(m, e, 10401492)
	a = m.M
	b = m.StepsLeft
	if av|base.B2i32(e == 12295)|(base.B2i32(uint32(e-19968) < 20902)|base.B2i32(uint32(e-12321) < 9)) != 0 {
		p = 1
		goto g
	}
f:
	p = 0
g:
	P = p
w:
	if P == 0 {
		t = 0
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aw == 10 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ay + 1
y:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z + Q
	m.StepsLeft = b - 1
	c = Fn6024(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if y == 0 {
		goto z
	}
	switch c - 47 {
	case 0, 15:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto A
	default:
	}
	if c == 32 {
		goto d
	}
A:
	if c <= 255 {
		goto B
	}
	B = 1
	m.StepsLeft = b - 1
	aA = Fn5047(m, c, 10401492)
	a = m.M
	b = m.StepsLeft
	if aA|base.B2i32(c == 12295)|(base.B2i32(uint32(c-19968) < 20902)|base.B2i32(uint32(c-12321) < 9)) != 0 {
		f = B
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn5047(m, c, 10401976)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		f = B
		goto b
	}
	q = B
C:
	U = c - 45
	if int32(1)<<(uint(U)%32)&8195 != 0 {
		goto D
	}
	V = 0
E:
	if base.B2i32(c == 95)|V != 0 {
		f = q
		goto b
	}
	if 256 <= c {
		goto F
	}
	if c == 183 {
		f = q
		goto b
	}
d:
	f = 0
b:
	if f != 0 {
		goto G
	}
	n = z
H:
	if N&524288 != 0 {
		goto I
	}
	ae = 50000
J:
	if ae < n {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if s-aN < n {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ != 10 {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	if aR != 13 {
		goto m
	}
	ag = n ^ -1
M:
	m.StepsLeft = b - 1
	ah = Fn5506(m, aP, ag+s, n)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ah != 0 {
		t = ah
		goto h
	}
N:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	t = 0
h:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
n:
	G = 10000000
	goto o
s:
	if uint32(G) < uint32(k) {
		goto O
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	L = Fn5506(m, ar, v, k)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = H
	at = *(*int32)(unsafe.Add(a, uint32(x)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = at + k
	if L == 0 {
		goto N
	}
	t = L
	goto h
l:
	k = k + 1
	goto p
q:
	K = base.B2i32(uint32(J) <= 13)
	goto r
O:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 110, 8554277)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
t:
	switch e - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto P
	default:
	}
	if e == 32 {
		goto f
	}
P:
	O = 1
	if base.B2i32(e == 58)|base.B2i32(uint32(e&-33-65) < 26)|(base.B2i32(e == 95)|base.B2i32(uint32(e-65536) < 917504))|(base.B2i32(uint32(e-65008) < 526)|base.B2i32(uint32(e-63744) < 1232)|(base.B2i32(uint32(e-12289) < 43007)|base.B2i32(uint32(e-11264) < 1008)))|(base.B2i32(e&-2 == 8204)|base.B2i32(uint32(e-8304) < 288)|(base.B2i32(uint32(e-895) < 7297)|base.B2i32(uint32(e-880) < 14))|(base.B2i32(uint32(e-248) < 520)|base.B2i32(uint32(e-192) < 23))) != 0 {
		p = O
		goto g
	}
	if 31 <= uint32(e-216) {
		goto f
	}
	p = O
	goto g
v:
	if base.B2i32(uint32(e-192) < 23)|base.B2i32(uint32(e&-33-65) < 26)|(base.B2i32(uint32(e-216) < 31)|base.B2i32(247 < e)) != 0 {
		p = 1
		goto g
	}
	P = base.B2i32(e == 95) | base.B2i32(e == 58)
	goto w
x:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ax + R
	goto y
z:
	switch c - 47 {
	case 0, 15:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto Q
	default:
	}
	if c == 32 {
		goto d
	}
Q:
	S = 1
	T = 2
	if base.B2i32(uint32(c-48) < 11)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(c == 95)|base.B2i32(uint32(c-45) < uint32(T)))|(base.B2i32(c == 183)|base.B2i32(uint32(c-65536) < 917504)|(base.B2i32(uint32(c-65008) < 526)|base.B2i32(uint32(c-63744) < 1232)))|(base.B2i32(uint32(c-12289) < 43007)|base.B2i32(uint32(c-11264) < 1008)|(base.B2i32(uint32(c-8304) < 288)|base.B2i32(uint32(c-8255) < uint32(T)))|(base.B2i32(c&-2 == 8204)|base.B2i32(uint32(c-895) < 7297)|(base.B2i32(uint32(c-248) < 646)|base.B2i32(uint32(c-192) < 23)))) != 0 {
		f = S
		goto b
	}
	if 31 <= uint32(c-216) {
		goto d
	}
	f = S
	goto b
B:
	A = 1
	if base.B2i32(uint32(c-192) < 23)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(uint32(c-48) < 10)|base.B2i32(247 < c)) != 0 {
		f = A
		goto b
	}
	if 31 <= uint32(c-216) {
		q = A
		goto C
	}
	f = A
	goto b
D:
	V = base.B2i32(uint32(U) <= 13)
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn5047(m, c, 10401900)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		f = q
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn5047(m, c, 10402040)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		f = q
		goto b
	}
	goto d
G:
	C = z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C <= D^2147483647 {
		goto S
	}
	W = 0
T:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aE == 10 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aG + 1
V:
	Z = C + W
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D + X
	m.StepsLeft = b - 1
	d = Fn6024(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if y == 0 {
		goto W
	}
	switch d - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto X
	default:
	}
	if d == 32 {
		goto e
	}
X:
	if d <= 255 {
		goto Y
	}
	F = 1
	m.StepsLeft = b - 1
	aI = Fn5047(m, d, 10401492)
	a = m.M
	b = m.StepsLeft
	if aI|base.B2i32(d == 12295)|(base.B2i32(uint32(d-19968) < 20902)|base.B2i32(uint32(d-12321) < 9)) != 0 {
		g = F
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn5047(m, d, 10401976)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		g = F
		goto c
	}
	r = F
Z:
	ac = d - 45
	if int32(1)<<(uint(ac)%32)&8195 != 0 {
		goto aa
	}
	ad = 0
ab:
	if base.B2i32(d == 95)|ad != 0 {
		g = r
		goto c
	}
	if 256 <= d {
		goto ac
	}
	if d == 183 {
		g = r
		goto c
	}
e:
	g = 0
c:
	if g != 0 {
		C = Z
		goto R
	}
	n = Z
	goto H
S:
	W = D
	goto T
U:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aF + Y
	goto V
W:
	switch d - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto ad
	default:
	}
	if d == 32 {
		goto e
	}
ad:
	aa = 1
	ab = 2
	if base.B2i32(uint32(d-48) < 11)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < uint32(ab)))|(base.B2i32(d == 183)|base.B2i32(uint32(d-65536) < 917504)|(base.B2i32(uint32(d-65008) < 526)|base.B2i32(uint32(d-63744) < 1232)))|(base.B2i32(uint32(d-12289) < 43007)|base.B2i32(uint32(d-11264) < 1008)|(base.B2i32(uint32(d-8304) < 288)|base.B2i32(uint32(d-8255) < uint32(ab)))|(base.B2i32(d&-2 == 8204)|base.B2i32(uint32(d-895) < 7297)|(base.B2i32(uint32(d-248) < 646)|base.B2i32(uint32(d-192) < 23)))) != 0 {
		g = aa
		goto c
	}
	if 31 <= uint32(d-216) {
		goto e
	}
	g = aa
	goto c
Y:
	E = 1
	if base.B2i32(uint32(d-192) < 23)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(uint32(d-48) < 10)|base.B2i32(247 < d)) != 0 {
		g = E
		goto c
	}
	if 31 <= uint32(d-216) {
		r = E
		goto Z
	}
	g = E
	goto c
aa:
	ad = base.B2i32(uint32(ac) <= 13)
	goto ab
ac:
	m.StepsLeft = b - 1
	aK = Fn5047(m, d, 10401900)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		g = r
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn5047(m, d, 10402040)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		g = r
		goto c
	}
	goto e
I:
	ae = 10000000
	goto J
K:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 110, 8554277)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto i
L:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 1, 8473327)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto i
m:
	ag = 0 - n
	goto M
}
func Fn6406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, n, o, B, C, g, O, h, c, au, D, P, Q, av int32
	var aw, R, S, E, ax, ay, T, d, U, az, e, V, aA, F, G, H int32
	var p, I, q, r, s, W, X, Y, Z, aa, t, ab, ac, J, ad, u int32
	var ae, af, ag, ah, ai, i, v, K, w, x, aB, aC, y, aD, aj, z int32
	var ak, al, am, L, j, an, aE, A, aF, ao, ap, aq, aG, N, aH, ar int32
	var as, at int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(l) {
		f = k
	} else {
		f = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) < uint32(o) {
		B = n
	} else {
		B = o
	}
	C = f + B
	if uint32(o) < uint32(n) {
		g = n
	} else {
		g = o
	}
	O = g + 1
	if uint32(l) < uint32(k) {
		h = k
	} else {
		h = l
	}
	m.StepsLeft = b - 1
	c = Fn6400(m, O, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		m.StepsLeft = b
		return 0
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = D + h + g
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = 1
	S = Q + (av + aw) - R
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = E + (ax + ay) - R
	if f != E {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			U = d + T
			if d == f-E {
				break
			}
			az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
			*(*uint8)(unsafe.Add(a, uint32(D+(h+g)+d))) = uint8(az)
			d = d - 1
			continue
			break
		}
		F = d + P
		G = S
		H = U
	} else {
		e = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			V = e + S
			if e != f-Q {
				aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
				*(*uint8)(unsafe.Add(a, uint32(e+(D+(h+g))))) = uint8(aA)
				e = e - 1
				continue
			}
			break
			break
		}
		F = e + P
		G = V
		H = T
	}
	if uint32(C) < 4 {
		ae = F
		af = 0
		ag = 0
		ah = G
		ai = H
	} else {
		p = F
		I = 0
		q = 4
		r = G
		s = H
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(q) <= uint32(C) {
				W = 3
				X = *(*int32)(unsafe.Add(a, uint32(s-W)))
				Y = 16711935
				if I != 0 {
					Z = -151587081
				} else {
					Z = -151587082
				}
				aa = *(*int32)(unsafe.Add(a, uint32(r-3)))
				t = 16711935
				ab = 8
				ac = 24
				J = base.I32_rotr(X&Y, int32(8)) | base.I32_rotr(X, int32(24))&Y + Z + (base.I32_rotr(aa&t, ab) | base.I32_rotr(aa, ac)&t)
				ad = int32(uint32(J)>>7)&16843009*-246 + J
				*(*int32)(unsafe.Add(a, uint32(p-W))) = base.I32_rotr(ad&t, ab) | base.I32_rotr(ad, ac)&t
				u = 4
				p = p - u
				I = base.B2i32(0 <= J)
				q = q + u
				r = r - u
				s = s - u
				continue
			}
			break
			break
		}
		ae = p
		af = I
		ag = q - 4
		ah = r
		ai = s
	}
	i = ae
	v = af
	K = C - ag
	w = ah
	x = ai
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if K != 0 {
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
			y = aB + (aC + v)
			aD = base.B2i32(9 < base.I32_extend8_s(y))
			if 9 < base.I32_extend8_s(y) {
				aj = y - 10
			} else {
				aj = y
			}
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aj)
			z = 1
			i = i - z
			v = aD
			K = K - z
			w = w - z
			x = x - z
			continue
		}
		break
		break
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak == al {
		ap = v
		aq = i
	} else {
		if uint32(ak) < uint32(al) {
			am = w
		} else {
			am = x
		}
		L = v
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			an = i + j
			if uint32(j+(O-B)) < 2 {
				ap = L
				aq = an
				break
			}
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(am+j))))
			A = aE + L
			aF = base.B2i32(9 < base.I32_extend8_s(A))
			if 9 < base.I32_extend8_s(A) {
				ao = A - 10
			} else {
				ao = A
			}
			*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
			L = aF
			j = j - 1
			continue
			break
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ap)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = aG
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		if aH != 0 {
			break
		}
		ar = *(*int32)(unsafe.Add(a, uint32(c)))
		if uint32(ar) < 2 {
			break
		}
		as = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = ar - as
		at = N + as
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
		N = at
		continue
		break
	}
	m.StepsLeft = b
	return c
}
func Fn6463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, c, n, L, e, N, O, o, p, P, q, f, Q, R, r int32
	var s, S, t, g, T, U, u, v, V, w, x, h, W, y, X, Y int32
	var z, Z, A, aa, i, B, j, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, C, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, k, l, D, E, F, G, H, I, J, aE int32
	_ = av
	d = 0
	K = m.G0
	c = K - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, e, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		k = e
		l = o
		goto c
	}
	q = p
i:
	f = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto j
	}
	r = 2
	m.StepsLeft = b - 1
	s = Fn689(m, f, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		k = f
		l = r
		goto c
	}
	t = s
k:
	g = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 6 {
		goto l
	}
	u = 3
	m.StepsLeft = b - 1
	v = Fn689(m, g, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if v == 0 {
		k = g
		l = u
		goto c
	}
	w = v
m:
	x = 12718924
	if n == 3 {
		i = x
		goto d
	}
	h = l0 + 96
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch W - 1 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	y = 4
	m.StepsLeft = b - 1
	X = Fn696(m, h, c+300, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto p
	}
	D = h
	E = y
	F = 1
q:
	G = F
	H = D
	I = E
	J = 9
r:
	m.StepsLeft = b - 1
	Fn672(m, J, I, 0, G, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.G0 = c + 304
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		G = 0
		H = d
		I = d
		J = 1
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	D = k
	E = l
	F = 4
	goto q
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	q = O
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	w = U
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[66])) = c + 16
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c+284))) = j
	m.StepsLeft = b - 1
	ac = Fn6456(m, c+296, q)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto s
	}
	m.StepsLeft = b - 1
	af = Fn6456(m, c+292, t)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto t
	}
	m.StepsLeft = b - 1
	ai = Fn6456(m, c+288, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+296))
	am = *(*int32)(unsafe.Add(a, uint32(c)+292))
	an = *(*int32)(unsafe.Add(a, uint32(c)+288))
	m.StepsLeft = b - 1
	ao = Fn6428(m, al, am, an, c+284, B)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	ay = Fn6416(m, ax, B)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
b:
	m.StepsLeft = b - 1
	Fn6401(m, c+296)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+292)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+288)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+284)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	goto e
f:
	if 0 <= A {
		i = c + 300
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 4, 8604362, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+300))
	A = Z
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 0
	i = x
	goto d
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = z
	A = z
	goto f
s:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
z:
	au = *(*int32)(unsafe.Add(a, _consts[68]))
	C = 0
	m.StepsLeft = b - 1
	av = Fn527(m, au, C, 8481595, C)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, u, v, w, x, j, y, z, A, k, B, C, D, l, E int32
	var F, h, G, H, I, J, K, n, L, N, O, o, P, Q, i, R int32
	var S, T, U, V, W, p, X, Y, Z, aa, g, q, r, d, ab, ac int32
	var ad, ae, af, ag, ah, ai, s, e, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, t, aw, ax int32
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(f) {
		goto d
	}
	if int32(1)<<(uint(f)%32)&13824 != 0 {
		goto e
	}
	if f != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if u != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, v, w, 14)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = y | 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if z&16 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if B&1 != 0 {
		goto l
	}
	l = k
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	if h == 0 {
		goto n
	}
	base.MemoryFill(m, h, int32(0), int32(48))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
b:
	m.StepsLeft = b
	return l2
o:
	base.MemoryFill(m, i, int32(0), int32(48))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	m.StepsLeft = b
	return c + 1
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if T&16 == 0 {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	p = Fn6732(m, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	g = c + 6
	if uint32(l2) < uint32(g) {
		goto s
	}
	r = 6
	d = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != r {
		goto u
	}
v:
	if uint32(r) <= uint32(d) {
		goto w
	}
	s = 6
	e = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != s {
		goto y
	}
g:
	if base.B2i32(uint32(s) <= uint32(e)) == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = g
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 10614440
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3436
	m.StepsLeft = b
	return g
z:
	if f != 62 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J&16 == 0 {
		goto A
	}
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if L&1 != 0 {
		goto C
	}
	o = n
D:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if i != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
e:
	c = c + 1
	goto i
d:
	if f != 32 {
		goto z
	}
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = D
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
A:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = O
	goto D
p:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6734(m, ar, p, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, au, c, 19)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+44))
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = aw | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	m.StepsLeft = b
	return c
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch q - 80 {
	case 0:
		goto h
	case 1, 2:
		goto c
	case 3:
		goto E
	default:
	}
	switch q - 112 {
	case 0:
		goto h
	default:
		goto c
	case 3:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3434
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8634823
	m.StepsLeft = b
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3433
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8647269
	m.StepsLeft = b
	return c
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[70]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[70]))))
	if ac == ae {
		d = d + 1
		goto t
	}
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+28))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 10614080
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3435
	m.StepsLeft = b
	return g
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[70]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[70]))))
	if ak == am {
		e = e + 1
		goto x
	}
	goto g
	goto g
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, g, t, u, v, w, x, y, z, A, h, B, C, D, i int32
	var E, F, d, G, H, I, j, J, K, L, N, O, k, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, l, ag int32
	var ah, ai, n, aj, ak, e, al, am, an, ao, ap, aq, ar, as, o, at int32
	var au, av, aw, ax, ay, az, aA, p, aB, aC, aD, q, aE, aF, f, aG int32
	var aH, aI, r, aJ, aK, aL, aM, aN int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[72])))
	if s != 255 {
		goto d
	}
	if c != 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if S != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn6743(m, l0, 8680981, 2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != Y {
		goto f
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	Fn6730(m, an, ap, 11)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3450
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != t {
		goto h
	}
	j = g
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(J))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = P | 1
	m.StepsLeft = b
	return l1
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if z&16 == 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if B&1 != 0 {
		goto l
	}
	i = h
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = I
	goto i
j:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = D
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3453
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ar, l1, 20)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != at {
		goto o
	}
	r = o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	m.StepsLeft = b
	return l1
e:
	if c != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3447
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, Q, l1, 25)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1 + 1
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if ag&1 != 0 {
		goto s
	}
	n = l
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto u
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	goto g
q:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = ai
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if az&16 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+44)))
	if aB&1 != 0 {
		goto x
	}
	q = p
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto z
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = aI
	goto p
v:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = aD
	goto y
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, y, z, A, B, c, e, C, D, E, F, G, f, H, I int32
	var l, J, h, K, n, L, N, O, P, o, Q, R, S, T, U, V int32
	var W, g, X, Y, p, Z, i, aa, q, ab, ac, ad, r, ae, af, s int32
	var ag, ah, ai, t, aj, ak, j, al, am, an, ao, u, ap, v, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, w, d, aB, aC, aD, aE int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(k)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
	m.StepsLeft = b - 1
	az = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto i
	}
	w = c
j:
	d = w
b:
	m.StepsLeft = b
	return d
c:
	c = c + 1
	goto g
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	Fn6730(m, aB, aD, 43)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
f:
	if e != 96 {
		goto c
	}
	goto d
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch e - 32 {
	case 0:
		goto k
	case 1, 3, 4, 5:
		goto c
	case 2, 7:
		goto d
	case 6:
		goto l
	default:
	}
	switch e - 60 {
	case 0, 1:
		goto d
	case 2:
		goto m
	default:
	}
	if 13 < uint32(e) {
		goto f
	}
	if e == 0 {
		goto n
	}
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto f
	}
k:
	m.StepsLeft = b - 1
	C = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = l2
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(G)+28))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = H - I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	h = Fn2358(m, J, l+1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	if h == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	O = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(N+O))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3462
	m.StepsLeft = b
	return c + 1
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ao == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	at = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	av = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		d = l2
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ax, c, 45)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	m.StepsLeft = b - 1
	S = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		d = l2
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(W)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = X - Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	i = Fn2358(m, Z, p+1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	if i == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if q != 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+24))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ad))) = uint8(r)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == r {
		goto v
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+44)))
	if ag&1 != 0 {
		goto x
	}
	t = s
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	j = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if j == 0 {
		goto z
	}
	base.MemoryFill(m, j, int32(0), int32(48))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	m.StepsLeft = b
	return c + 1
l:
	o = c + 1
	m.StepsLeft = b - 1
	Q = Fn6744(m, l0, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3459
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3478
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, h, L, n)
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, i, ab, q)
	goto u
v:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = ai
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aq != 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ar, u, 16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
A:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	goto B
i:
	w = l2
	goto j
}
func Fn6809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, w, x, p, y, z, A, B, e, h, C, D, E, F, b, c int32
	var q, G, H, I, J, g, K, L, N, O, j, r, k, f, P, Q int32
	var s, t, R, S, T, l, n, U, V, W, X, o, Y, Z, aa, ab int32
	var ac, i, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = w + x
	if uint32(v) < uint32(p+4) {
		goto f
	}
	e = p
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h == 0 {
		goto h
	}
	if 1114111 < uint32(h) {
		goto i
	}
	if h&2095104 == 55296 {
		goto j
	}
	if uint32(h-64976) <= 31 {
		goto k
	}
	b = h
l:
	c = 2
	q = 0
	if base.B2i32(base.B2i32(uint32(b-65534) < uint32(c))|base.B2i32(uint32(b-131070) < uint32(c))|(base.B2i32(uint32(b-196606) < uint32(c))|base.B2i32(uint32(b-262142) < uint32(c)))|(base.B2i32(uint32(b-327678) < uint32(c))|base.B2i32(uint32(b-393214) < uint32(c))|(base.B2i32(uint32(b-458750) < uint32(c))|base.B2i32(uint32(b-524286) < uint32(c))))|(base.B2i32(uint32(b-589822) < uint32(c))|base.B2i32(uint32(b-655358) < uint32(c))|(base.B2i32(uint32(b-720894) < uint32(c))|base.B2i32(uint32(b-786430) < uint32(c)))|(base.B2i32(uint32(b-851966) < uint32(c))|base.B2i32(uint32(b-917502) < uint32(c))|(base.B2i32(uint32(b-983038) < uint32(c))|base.B2i32(uint32(b-1114110) < uint32(c))))) == q)&base.B2i32(1 < uint32(b-1048574)) == q {
		goto m
	}
	g = b
n:
	if uint32(g) <= 31 {
		goto o
	}
	if 32 < uint32(g-127) {
		j = g
		goto p
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = d - 1
	Fn6730(m, K, L, 7)
	a = m.M
	d = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = O
p:
	if 159 < uint32(j) {
		f = j
		goto d
	}
	r = j
r:
	k = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = k
	if 127 < uint32(k) {
		f = k
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	i = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + e
	u = l1
s:
	m.StepsLeft = d
	return u
f:
	m.StepsLeft = d - 1
	y = Fn6748(m, l0, 4)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		u = l2
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = A + B
	goto g
a:
	m.StepsLeft = d
	return 0
e:
	i = 3
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = d - 1
	Fn6730(m, Y, Z, o)
	a = m.M
	d = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ac)
	goto e
h:
	o = 38
	goto c
i:
	o = 5
	goto c
j:
	o = 39
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = d - 1
	Fn6730(m, C, D, 35)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = F
	goto l
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = d - 1
	Fn6730(m, G, H, 35)
	a = m.M
	d = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = J
	goto n
d:
	if uint32(f) <= 2047 {
		goto t
	}
	if uint32(f) <= 65535 {
		goto u
	}
	if 2097151 < uint32(f) {
		i = 0
		goto b
	}
	l = 63
	n = 128
	U = f&l | n
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(U)
	V = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	W = int32(uint32(f)>>6)&l | n
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(W)
	X = int32(uint32(f)>>12)&l | n
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(X)
	i = 4
	goto b
o:
	if base.B2i32(int32(1)<<(uint(g)%32)&5632 == 0)|base.B2i32(12 < uint32(g)) != 0 {
		goto q
	}
	r = g
	goto r
t:
	P = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(P)
	Q = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	i = 2
	goto b
u:
	s = 63
	t = 128
	R = f&s | t
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(R)
	S = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(S)
	T = int32(uint32(f)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(T)
	goto e
}
func Fn6937(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, S, c, T, r, U, s, V, t, W, u, X, v, Y, w int32
	var Z, x, aa, y, ab, k, ac, h, i, l, q, ad, ae, af, d, ag int32
	var n, z, ah, A, ai, B, aj, C, ak, D, al, E, am, F, an, G int32
	var ao, H, ap, I, J, aq, f, K, ar, as, L, g, o, at, au, av int32
	var j, N, aw, ax, O, ay, az, aA int32
	var P, Q, R int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if p == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az != 0 {
		goto i
	}
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	e = Fn2324(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	if e == 0 {
		j = 3
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn2324(m, 1, 148)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if c == 0 {
		l = 3
		goto f
	}
	m.StepsLeft = b - 1
	r = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	m.StepsLeft = b - 1
	s = Fn2355(m, r, 1024)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		i = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	t = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	m.StepsLeft = b - 1
	u = Fn2342(m, t, 4096, 48)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u != 0 {
		i = u
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	m.StepsLeft = b - 1
	w = Fn2342(m, v, 4096, 40)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	m.StepsLeft = b - 1
	y = Fn2362(m, x, 16, 8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y != 0 {
		i = y
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn2322(m, 16384)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	if k == 0 {
		l = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = P
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3509
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 3420
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k + 16384
	i = h
c:
	l = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+120)) = af | 16
	m.StepsLeft = b - 1
	d = Fn2324(m, 1, 68)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		o = 3
		goto g
	}
	if n == 0 {
		o = 9
		goto g
	}
	m.StepsLeft = b - 1
	z = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	m.StepsLeft = b - 1
	A = Fn2334(m, z, 128)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn2333(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	m.StepsLeft = b - 1
	C = Fn2334(m, B, 128)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		g = C
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	m.StepsLeft = b - 1
	E = Fn2362(m, D, 64, 4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	m.StepsLeft = b - 1
	G = Fn2362(m, F, 16, 8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn2326(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	I = 16
	m.StepsLeft = b - 1
	J = Fn2362(m, H, I, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J != 0 {
		g = J
		goto b
	}
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if K != 0 {
		f = K
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ar + 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 1
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3538
	as = 256
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(as)
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 3539
	g = L
b:
	o = g
g:
	if o != 0 {
		goto m
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	j = 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if j != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+120))
	*(*int32)(unsafe.Add(a, uint32(O)+120)) = ay | 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	ad = Fn6842(m, q)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	j = l
	goto d
m:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	au = Fn6901(m, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	j = o
	goto d
n:
	m.StepsLeft = b - 1
	aw = Fn6928(m, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aw
	m.StepsLeft = b
	return j
i:
	m.StepsLeft = b - 1
	Fn6927(m, p)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, o, h, d, i, l, H, p, aa, ab, ac, ad, y, z, I int32
	var J, K, L, k, q, ae, af, ag, ah, N, O, n, P, g, c, e int32
	var j, f, Q, r, R, s, A, S, t, u, B, C, D, ai, aj, v int32
	var E, F, T, U, V, W, X, w, Y, ak, G int32
	x = 0
	Z = m.G0
	o = Z - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	h = l2
	d = l1
	i = l1
	l = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 37 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if p != 37 {
		goto j
	}
	y = d - i + 1
	z = h
d:
	I = z
	J = d + 2
	K = y + l
	L = d + 1
k:
	h = I
	d = L + 1
	i = J
	l = K
	goto h
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return G
c:
	if k == -1 {
		G = x
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn2364(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if q != 0 {
		goto l
	}
	n = 0
m:
	if n == 0 {
		G = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	g = k + P
	c = P
	e = l1
	j = l2
	f = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 37 {
		goto o
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if r != 37 {
		goto p
	}
	v = e - f + 1
	if uint32(g-c) < uint32(v) {
		goto a
	}
	if v != 0 {
		goto q
	}
r:
	E = j
	F = c + v
f:
	T = F
	U = E
	V = e + 2
	W = e + 1
s:
	c = T
	e = W + 1
	j = U
	f = V
	goto n
t:
	k = d - i + l
	goto c
u:
	k = -1
	goto c
i:
	if H == 0 {
		goto t
	}
	I = h
	J = i
	K = l
	L = d
	goto k
j:
	if p == 83 {
		ac = *(*int32)(unsafe.Add(a, uint32(h)))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		y = ad + (d - i)
		z = h + 4
		goto d
	}
	if p == 115 {
		aa = *(*int32)(unsafe.Add(a, uint32(h)))
		m.StepsLeft = b - 1
		ab = Fn10596(m, aa)
		a = m.M
		b = m.StepsLeft
		y = ab + (d - i)
		z = h + 4
		goto d
	}
	if p != 0 {
		goto u
	}
	k = d - i + l + 1
	goto c
e:
	m.StepsLeft = b
	return 0
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ag = Fn2567(m, q, af, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	if ag == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 3
	O = q
w:
	n = O
	goto m
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N - 1
x:
	O = 0
	goto w
a:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	G = n
	goto b
g:
	if w != 0 {
		goto y
	}
z:
	Y = c + w
	if 0 < g-Y {
		goto A
	}
B:
	goto a
C:
	X = e - f
	if uint32(g-c) < uint32(X) {
		goto a
	}
	w = X
	goto g
o:
	if Q == 0 {
		goto C
	}
	T = c
	U = j
	V = f
	W = e
	goto s
p:
	if r != 83 {
		goto D
	}
	u = e - f
	if uint32(g-c) < uint32(u) {
		goto a
	}
	if u != 0 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = c + u
	if uint32(g-D) < uint32(C) {
		goto a
	}
	if C != 0 {
		goto G
	}
H:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	E = j + 4
	F = D + aj
	goto f
D:
	if r != 115 {
		goto I
	}
	s = e - f
	if uint32(g-c) < uint32(s) {
		goto a
	}
	if s != 0 {
		goto J
	}
K:
	A = c + s
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	t = Fn10596(m, S)
	a = m.M
	b = m.StepsLeft
	if uint32(g-A) < uint32(t) {
		goto a
	}
	if t != 0 {
		goto L
	}
M:
	E = j + 4
	F = t + A
	goto f
I:
	if r != 0 {
		goto a
	}
	R = e - f + 1
	if uint32(R) <= uint32(g-c) {
		w = R
		goto g
	}
	goto a
J:
	base.MemoryCopy(m, c, f, s)
	goto K
L:
	base.MemoryCopy(m, A, S, t)
	goto M
E:
	base.MemoryCopy(m, c, f, u)
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, D, ai, C)
	goto H
q:
	base.MemoryCopy(m, c, f, v)
	goto r
y:
	base.MemoryCopy(m, c, f, w)
	goto z
A:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ak)
	goto B
}
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, S, n, v, i, T, U, V, W, X, Y, w, Z, x int32
	var aa, d, ab, ac, ad, j, ae, y, o, af, ag, ah, ai, aj, p, k int32
	var ak, q, al, am, an, ao, ap, z, c, aq, r, A, ar, as, B, s int32
	var C, at, au, av, D, aw, ax, ay, az, E, aA, t, F, G, H, I int32
	var f, aB, g, J, K, L, aC, N, O, aD, aE, h, aF, aG, P, aH int32
	var aI, aJ, l, aK, u int32
	_, _ = aC, aD
	Q = m.G0
	e = Q - 4112
	m.G0 = e
	if l0 != 0 {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
m:
	i = 10786296
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if l1 == 1 {
		goto o
	}
	if l3 < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn6037(m, k, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn6044(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	z = 0
r:
	c = z
s:
	if c == 0 {
		goto d
	}
	if l5 != 0 {
		goto t
	}
u:
	if l1 == 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	if e == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	ar = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(ar+1) {
		goto w
	}
	m.StepsLeft = b - 1
	as = Fn10590(m, e, r)
	a = m.M
	b = m.StepsLeft
	B = as
x:
	s = B
f:
	if s == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if C != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	av = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	D = av + e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if aw != 47 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	ay = Fn5172(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ay
e:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 3644
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3645
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto C
	}
D:
	t = l4 | T
	F = 1
	G = t & F
	H = l4 | (W<<3|X<<4|U<<(uint(F)%32))&254
	if V != 0 {
		goto E
	}
	I = H | 256
F:
	f = G | I
	if c == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aB != 0 {
		goto G
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = f & g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = f & 133921791
	J = int32(uint32(f) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J & g
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = int32(uint32(f)>>7) & g
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = int32(uint32(f)>>4) & g
	K = 8
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = J&6 | int32(uint32(f)>>24)&K
	L = f ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = int32(uint32(L)>>12) & g
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = int32(uint32(L)>>(uint(K)%32)) & g
g:
	if G != 0 {
		goto H
	}
	O = 0
I:
	m.StepsLeft = b - 1
	aD = Fn6112(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if (base.B2i32(aF != 0)|t)&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5402(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = -1
b:
	m.StepsLeft = b - 1
	Fn6044(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = l
h:
	m.G0 = e + 4112
	m.StepsLeft = b
	return u
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R-12)))
	n = S
	goto k
l:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		i = v
		goto n
	}
	goto m
d:
	u = 0
	goto h
o:
	m.StepsLeft = b - 1
	Y = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	if Y != l3 {
		goto K
	}
	m.StepsLeft = b - 1
	x = Fn7390(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		p = 0
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ac != 0 {
		goto L
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ae & 8087648
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = j
	y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = y
M:
	m.StepsLeft = b - 1
	o = Fn6034(m, d, x, 0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if o != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn6044(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 0
i:
	c = p
	goto s
K:
	w = 0
	m.StepsLeft = b - 1
	Fn679(m, 1, 8447528, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		u = w
		goto h
	}
a:
	m.StepsLeft = b
	return 0
L:
	if d == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ad&6889572 | 0
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
P:
	goto M
N:
	m.StepsLeft = b - 1
	ag = Fn6055(m, d, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		p = d
		goto i
	}
	m.StepsLeft = b - 1
	Fn6032(m, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto O
p:
	m.StepsLeft = b - 1
	am = Fn6055(m, k, q)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		z = k
		goto r
	}
	m.StepsLeft = b - 1
	Fn6032(m, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
t:
	m.StepsLeft = b - 1
	Fn6028(m, c, l5)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	A = Fn10592(m, r)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		B = A
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
	s = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	s = 0
	goto f
y:
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	ax = 47
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ax)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = 3645
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aA)+84)) = 3644
	goto D
E:
	I = H
	goto F
G:
	m.StepsLeft = b - 1
	Fn5231(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto g
H:
	aC = 12716148
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = N | 2
	O = N
	goto I
J:
	if t&1 != 0 {
		goto Q
	}
R:
	if h == 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aG != 0 {
		l = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if P == 0 {
		l = h
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn5022(m, P)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aH
	l = h
	goto b
Q:
	*(*int32)(unsafe.Add(a, _consts[77])) = O
	goto R
S:
	l = 0
	goto b
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, R, f, p, S, d, e, q, n, z, A, B, T, C, D, U int32
	var c, V, E, g, h, W, F, X, Y, G, r, Z, i, j, aa, H int32
	var ab, ac, ad, I, J, K, ae, af, L, s, t, N, ag, ah, o, ai int32
	var aj, ak, al, u, v, O, am, w, an, ao, ap, aq, ar, x, as, k int32
	var l, at, P, au, av, aw, ax, Q int32
	var ay float64
	_ = aq
	y = 0
	R = m.G0
	f = R - 32
	m.G0 = f
	if l1 == y {
		Q = y
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn4981(m, l1, 16, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = p + l1<<4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d - 16
	if uint32(e) < uint32(p) {
		Q = p
		goto c
	}
	q = 0
	if l0 == q {
		c = q
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		c = q
		goto d
	}
	z = 1
	A = n - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != z {
		goto h
	}
	C = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	D = B + A<<2
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	c = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	switch V - 1 {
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
	m.StepsLeft = b - 1
	x = Fn5529(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn10596(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	P = l + 16
	if k != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(k+P))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5523(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = e
	goto g
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return Q
a:
	m.StepsLeft = b
	return 0
j:
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto b
	}
l:
	ay = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 5
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto r
	}
	G = 2
s:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = G
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	g = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = h + 16
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	goto b
h:
	T = *(*int32)(unsafe.Add(a, uint32(B+n<<2-8)))
	C = T
	goto i
t:
	base.MemoryCopy(m, F, E, g)
	goto u
r:
	G = 3
	goto s
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn4508(m, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	m.StepsLeft = b - 1
	Fn4514(m, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	s = L
	t = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if ag <= s {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)+8))
	o = *(*int32)(unsafe.Add(a, uint32(ah+t)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ai == 18 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn7477(m, o, f+16, l3, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aq = Fn4552(m, ap, f+16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = s + 1
	t = t + 4
	goto v
p:
	m.StepsLeft = b - 1
	r = Fn5529(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	H = j + 16
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(i+H))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
y:
	base.MemoryCopy(m, H, r, i)
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 10397548
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn7477(m, aj, f, l3, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	u = al - 16
	v = 0
	if u == v {
		w = v
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 0 {
		w = v
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	w = am
f:
	m.StepsLeft = b - 1
	Fn7645(m, w, o, f+16, u)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
n:
	base.MemoryCopy(m, P, x, k)
	goto o
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a7, d, a8, aa, b, a9, g, e, H, ab, ac, ad, I, ba, ae, bb int32
	var bc, af, q, i, v, J, bd, be, ag, ah, bf, ai, aj, bg, w, K int32
	var bh, bi, ak, bj, al, bk, l, bl, r, L, am, bm, an, ao, ap, bn int32
	var n, aq, ar, f, as, N, bo, at, O, au, bp, av, aw, bq, ax, P int32
	var Q, br, ay, R, az, bs, aA, bt, B, C, aB, S, bu, bv, bw, aC int32
	var aD, aE, bx, by, bz, bA, aF, aG, k, x, bB, y, T, bC, s, bD int32
	var aH, D, aI, bE, bF, aJ, aK, U, h, V, aL, aM, aN, W, bG, aO int32
	var bH, bI, aP, t, j, z, X, bJ, bK, aQ, aR, bL, aS, aT, bM, A int32
	var Y, bN, bO, aU, bP, aV, bQ, o, bR, u, Z, aW, bS, aX, aY, aZ int32
	var bT, p, a0, a1, E, a2, bU, bV, bW, bX, bY, bZ, a3, F, b0, a4 int32
	var b1, b2, b3, b4, a5, b5, b6, b7, b8, b9, a6, ca, cb, G int32
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if a8 == 1 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b0
	a4 = l5 + 4192
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, l5+32, d+12, l4)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l5)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.StepsLeft = c - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, l5+4, d+8, a4+a5<<2)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	m.StepsLeft = c - 1
	a6 = Fn7504(m, l0, l1, l2, b9, l5+96, a5, l6, l7)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if a6 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 0
	if b7 == 15 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = 0
	if b3 == 15 {
		goto x
	}
z:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cb
	G = a6
i:
	m.G0 = d + 16
	m.StepsLeft = c
	return G
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	b = l5 + 32
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	if a9 == 14 {
		goto A
	}
	aG = aa
B:
	k = aG
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = k
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l4 == x {
		D = x
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if bB != 0 {
		goto E
	}
	y = x
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = y + 4
	if uint32(T) <= uint32(l4) {
		goto G
	}
	s = y
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l4) <= uint32(s) {
		goto I
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if bD < 0 {
		U = s
		goto j
	}
	aH = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	s = aH
	goto H
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	G = 0
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	g = d + 4
	e = d + 12
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	i = q & 255
	if 0 <= q {
		aq = i
		goto r
	}
	if uint32(q) <= 4294967263 {
		goto K
	}
	if uint32(q) <= 4294967279 {
		goto L
	}
	if 4294967284 < uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 7
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if l4 == w {
		goto M
	}
	switch i - 240 {
	case 0:
		goto N
	default:
		l = 3
	case 4:
		goto O
	}
f:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	r = bl
	L = l
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l4) <= uint32(r) {
		goto Q
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -64 <= am {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am&63 | bm<<6
	an = 1
	ao = r + an
	ap = L - an
	if ap != 0 {
		r = ao
		L = ap
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = bn
s:
	if uint32(f) <= 127 {
		goto S
	}
	if uint32(f) <= 2047 {
		goto T
	}
	if uint32(f) <= 65535 {
		goto U
	}
	if 1114111 < uint32(f) {
		goto V
	}
	ax = 4
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(P+ax) {
		goto l
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P + Q
	br = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(br)
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + Q
	R = 63
	az = 128
	bs = int32(uint32(f)>>12)&R | az
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bs)
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + Q
	bt = int32(uint32(f)>>6)&R | az
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bt)
	B = ax
	C = f&R | -128
m:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(C)
	S = B
t:
	if uint32(base.I32_extend8_s(S)) <= 4 {
		goto W
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bv)
	bw = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(bw)
	aC = d + 11
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	aD = aC
X:
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 0
	aE = d + 8
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	bz = Fn7504(m, l0, l1, l2, aD-aE, aE, bx-by, l6, l7)
	a = m.M
	c = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		F = aF
		goto h
	}
	aG = aF
	goto B
k:
	f = 2097151
	goto s
b:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ar)
	goto k
r:
	f = aq
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	aq = 3145727
	goto r
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ac == ab {
		l = H
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32(I) < uint32(ac) {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(ba) < uint32(I) {
		goto b
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + ae
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I&63 | bc<<6
	l = H - ae
	goto f
K:
	if uint32(q) < 4294967234 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 31
	l = 1
	goto f
n:
	l = 2
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 15
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if l4 == v {
		goto Y
	}
	if i != 237 {
		goto Z
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -97 < ai {
		goto b
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v + aj
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai&31 | bg<<6
	l = aj
	goto f
Y:
	J = 2
	if i == 237 {
		be = 40832
		*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(be)
		n = J
		goto c
	}
	if i != 224 {
		n = J
		goto c
	}
	bd = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bd)
	n = J
	goto c
Z:
	if i != 224 {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((ag - -64)&255) < 224 {
		goto b
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v + ah
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag&63 | bf<<6
	l = ah
	goto f
M:
	K = 3
	switch i - 240 {
	case 0:
		goto aa
	default:
		n = K
		goto c
	case 4:
	}
	bi = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bi)
	n = K
	goto c
aa:
	bh = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bh)
	n = K
	goto c
O:
	al = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -113 < al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al&15 | bk<<6
	goto n
N:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32((ak - -64)&255) < 208 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak&63 | bj<<6
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	n = L
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	goto b
l:
	S = 254
	goto t
S:
	B = 1
	C = f
	goto m
T:
	as = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(N+as) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	bo = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bo)
	B = as
	C = f&63 | -128
	goto m
U:
	at = 3
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(O+at) {
		goto l
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O + au
	bp = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bp)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = av + au
	aw = 63
	bq = int32(uint32(f)>>6)&aw | 128
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bq)
	B = at
	C = f&aw | -128
	goto m
V:
	S = 255
	goto t
W:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = bu
	goto X
a:
	m.StepsLeft = c
	return 0
ab:
	F = a3
	goto h
ac:
	m.StepsLeft = c - 1
	bU = Fn7504(m, l0, l1, l2, U-k, k, a2-k, l6, l7)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto ad
	}
	if E == 3145727 {
		goto ae
	}
	m.StepsLeft = c - 1
	bY = Fn7504(m, l0, l1, l2, 3, 8388622, 0, l6, l7)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bY != 0 {
		k = a3
		goto C
	}
	goto ab
j:
	h = d + 12
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	j = t & 255
	if 0 <= t {
		a0 = j
		goto u
	}
	if uint32(t) <= 4294967263 {
		goto ag
	}
	if uint32(t) <= 4294967279 {
		goto ah
	}
	if 4294967284 < uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j & 7
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if l4 == A {
		goto ai
	}
	switch j - 240 {
	case 0:
		goto aj
	default:
		o = 3
	case 4:
		goto ak
	}
g:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	u = bR
	Z = o
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l4) <= uint32(u) {
		goto am
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if -64 <= aW {
		goto an
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW&63 | bS<<6
	aX = 1
	aY = u + aX
	aZ = Z - aX
	if aZ != 0 {
		u = aY
		Z = aZ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = bT
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) < 1114112 {
		x = a2
		goto D
	}
	goto ac
q:
	if D == k {
		goto ao
	}
	aI = D - k
	m.StepsLeft = c - 1
	bE = Fn7504(m, l0, l1, l2, aI, k, aI, l6, l7)
	a = m.M
	c = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE == 0 {
		F = aJ
		goto h
	}
	aK = aJ
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	G = 1
	goto i
E:
	U = x
	goto j
G:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if bC&-2139062144 != 0 {
		U = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	y = T
	goto F
I:
	D = s
	goto q
ao:
	aK = D
	goto ap
o:
	E = 2097151
	goto v
d:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a1)
	goto o
u:
	E = a0
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	a0 = 3145727
	goto u
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if aM == aL {
		o = V
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(W) < uint32(aM) {
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(bG) < uint32(W) {
		goto d
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + aO
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W&63 | bI<<6
	o = V - aO
	goto g
ag:
	if uint32(t) < 4294967234 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j & 31
	o = 1
	goto g
p:
	o = 2
	goto g
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j & 15
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if l4 == z {
		goto aq
	}
	if j != 237 {
		goto ar
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -97 < aS {
		goto d
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z + aT
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS&31 | bM<<6
	o = aT
	goto g
aq:
	X = 2
	if j == 237 {
		bK = 40832
		*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bK)
		p = X
		goto e
	}
	if j != 224 {
		p = X
		goto e
	}
	bJ = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bJ)
	p = X
	goto e
ar:
	if j != 224 {
		goto p
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((aQ - -64)&255) < 224 {
		goto d
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z + aR
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ&63 | bL<<6
	o = aR
	goto g
ai:
	Y = 3
	switch j - 240 {
	case 0:
		goto as
	default:
		p = Y
		goto e
	case 4:
	}
	bO = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bO)
	p = Y
	goto e
as:
	bN = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bN)
	p = Y
	goto e
ak:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -113 < aV {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV&15 | bQ<<6
	goto p
aj:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((aU - -64)&255) < 208 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU&63 | bP<<6
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	p = Z
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto d
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = bW
	goto h
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bX
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 14
	G = 1
	goto i
}
func Fn7571(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, e, R, S, T, n, u, U, V, W, i, X, v, w, Y int32
	var x, y, z, A, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj int32
	var ak, B, al, p, j, C, c, am, an, g, k, ao, ap, d, aq, ar int32
	var D, E, q, as, F, at, G, H, I, J, K, au, av, r, L, s int32
	var aw, N, l, O, ax, ay, az, aA, P, aB, aC, t, aD, aE int32
	var f int64
	_, _, _, _, _ = ac, ae, ag, ai, ak
	h = 0
	Q = m.G0
	e = Q - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 44
	m.StepsLeft = b - 1
	S = Fn709(m, R, 8461380, e+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if u == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = X - 5
	if uint32(v) <= 13 {
		goto e
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+32))
	x = base.B2i32(Y == 0)
g:
	if x != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ab != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(n)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
e:
	w = 1
	if int32(base.Ui32(int32(16035))>>(uint(v)%32))&w != 0 {
		x = w
		goto g
	}
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if y != 0 {
		goto k
	}
l:
	A = 10786296
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 7, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto m
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ac = 12717888
	ad = *(*int32)(unsafe.Add(a, _consts[80]))
	o = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = o
	ae = 12717876
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = o
	ag = 12717892
	ah = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = o
	ai = 12717896
	aj = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	ak = 12717884
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = e + 36
	if j != 0 {
		goto o
	}
p:
	if p == 0 {
		t = 115
		goto c
	}
	C = 0
	m.StepsLeft = b - 1
	c = Fn6046(m, C, C)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		t = 2
		goto c
	}
	m.StepsLeft = b - 1
	Fn6095(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g
	if base.B2i32(c == g)|base.B2i32(p == g) == g {
		goto q
	}
	N = g
r:
	l = N
s:
	if l != 0 {
		goto t
	}
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	P = aA
v:
	m.StepsLeft = b - 1
	Fn6032(m, l)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6044(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = P
c:
	*(*int32)(unsafe.Add(a, _consts[80])) = ad
	*(*int32)(unsafe.Add(a, _consts[81])) = af
	*(*int32)(unsafe.Add(a, _consts[82])) = ah
	*(*int32)(unsafe.Add(a, _consts[83])) = aj
	*(*int32)(unsafe.Add(a, _consts[84])) = B
	if B == 0 {
		goto w
	}
x:
	if t != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	Fn5431(m, i, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto p
q:
	m.StepsLeft = b - 1
	k = Fn5282(m, p, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if k != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = -1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if E != 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if as == -554844497 {
		goto B
	}
C:
	at = *(*int32)(unsafe.Add(a, uint32(q)+88))
	G = 0
	H = at
D:
	I = G
	J = H
	K = 4
E:
	au = *(*int32)(unsafe.Add(a, uint32(c+K)))
	m.StepsLeft = b - 1
	Fn5484(m, I, J, au, 1, c+384)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = 0
	goto s
F:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967297
	r = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = 0
	if base.B2i32(r == L)|base.B2i32(d == L) != 0 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s + aw
G:
	N = d
	goto r
y:
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	d = m.T0[ap].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5265(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto z
A:
	I = E
	J = h
	K = 500
	goto E
B:
	F = *(*int32)(unsafe.Add(a, uint32(q)+124))
	if F != 0 {
		G = F
		H = h
		goto D
	}
	goto C
t:
	m.StepsLeft = b - 1
	O = Fn6098(m, c, l, 0, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if j != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5400(m, O)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
I:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 0 {
		P = 0
		goto v
	}
	goto u
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	goto I
w:
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	goto x
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, o, X, Y, i, C, D, Z, E, F, G, H, I, aa, p int32
	var q, J, ab, r, ac, K, L, N, ad, s, O, ae, t, af, ag, ah int32
	var P, u, v, Q, R, w, S, x, ai, aj, ak, j, e, k, al, y int32
	var am, an, ao, T, d, l, z, ap, aq, ar, as, U, A, g, n, at int32
	var h, V, B, au, av, aw, c int32
	W = m.G0
	f = W - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if l2 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	i = Fn4501(m, Y, 8465252, 9)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 10 {
		goto l
	}
	E = i
	F = C
m:
	G = 0
	if F != 6 {
		u = G
		v = G
		goto c
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aa == H {
		goto n
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q == p {
		s = p
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ab == 1 {
		N = J
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn3189(m, q)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch ac - 1 {
	case 0:
		N = r
		goto g
	case 1:
		goto o
	default:
		s = p
	}
f:
	O = s
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	m.StepsLeft = b - 1
	Fn4474(m, 8522830, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if af != 0 {
		c = t
		goto a
	}
	if l1&268435456 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = t
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
c:
	switch X - 14 {
	case 0:
		j = 46
		e = 4
		k = 3
		goto d
	default:
	case 3:
		goto s
	}
t:
	x = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	if ai != 0 {
		c = x
		goto a
	}
	if l1&268435456 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = x
	goto a
e:
	P = 0
	u = P
	v = P
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = Z
	goto m
n:
	u = H
	v = I + 16
	goto c
g:
	ad = *(*int32)(unsafe.Add(a, uint32(N)+8))
	s = ad + 16
	goto f
o:
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if K != 0 {
		goto w
	}
	L = 8496529
x:
	O = L
	goto p
w:
	L = K + 16
	goto x
b:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = t
	goto a
d:
	if u == 0 {
		goto h
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if j == al {
		goto h
	}
	y = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	if am != 0 {
		c = y
		goto a
	}
	if l1&268435456 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = y
	goto a
s:
	Q = 6
	R = 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if w == 45 {
		goto A
	}
	S = 58
	if w == S {
		j = S
		e = R
		k = Q
		goto d
	}
	goto t
A:
	j = w
	e = R
	k = Q
	goto d
u:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = x
	goto a
h:
	T = 1
	d = 0
	l = d
	z = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == k {
		c = d
		goto a
	}
	if uint32(k-T) <= uint32(l) {
		goto i
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e+z+16))))
	if j == ap {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq != 0 {
		c = d
		goto a
	}
	if l1&268435456 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = d
	goto a
y:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = y
	goto a
E:
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	if au != 0 {
		c = d
		goto a
	}
	if l1&268435456 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = d
	goto a
i:
	U = z + (e + T)
	A = U + (e ^ 15)
	g = A
	n = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(uint32(A+e) <= uint32(g))
	if at == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = n
j:
	if uint32(A+e) <= uint32(g) {
		l = l + 1
		z = U
		goto B
	}
	goto E
C:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
I:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	V = h - 48
	if uint32(V&255) < 10 {
		B = V
		goto k
	}
	if uint32((h-97)&255) <= 5 {
		goto J
	}
	if 5 < uint32((h-65)&255) {
		goto j
	}
	B = h - 55
k:
	if 268435455 < uint32(n) {
		goto j
	}
	g = g + 1
	n = B&255 + n<<4
	goto H
J:
	B = h - 87
	goto k
F:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, u, Q, R, S, T, U, h, V, W, X, Y, Z int32
	var k, l, aa, n, ab, o, p, v, ac, i, w, x, y, q, ad, ae int32
	var af, c, d, r, ag, z, ah, A, ai, aj, ak, B, C, e, D, E int32
	var F, s, al, am, j, an, t, ao, G, H, ap, aq, I, J, f, g int32
	var K, ar, as, at int32
	_ = Y
	L = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if L != 0 {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	h = l3
o:
	switch h - 2 {
	case 0:
		goto p
	case 1:
		goto d
	default:
	}
q:
	m.StepsLeft = b - 1
	Y = Fn7840(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = h
e:
	l = 1
	switch k - 2 {
	case 0:
		goto c
	case 1:
		o = l
		goto f
	default:
		f = l
		g = l
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if K != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	if g != 0 {
		goto t
	}
g:
	m.StepsLeft = b
	return f
h:
	J = 1
	f = J
	g = J
	goto b
i:
	f = I
	g = 0
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch p {
	case 0:
		goto u
	case 1:
		f = p
		g = o
		goto b
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = p - 1
u:
	i = 0
	w = l0 + 796
	if base.B2i32(l1 == i)|(base.B2i32(w == i)|base.B2i32(l0 == i)) == i {
		goto w
	}
j:
	I = 2
	goto i
c:
	n = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ab&32 == 0 {
		f = n
		g = n
		goto b
	}
	o = n
	goto f
x:
	m.StepsLeft = b - 1
	Fn7791(m, l0, 8514065)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	N = Fn7842(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	m.StepsLeft = b - 1
	u = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, l0+796)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u < 0 {
		goto x
	}
	if u != 0 {
		I = 3
		goto i
	}
	if 1 < l3 {
		k = l3
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if 1 < R {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7792(m, l0, 8664916)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7793(m, l0, 8444427)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	h = U
	goto o
d:
	m.StepsLeft = b - 1
	W = Fn7842(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto h
	}
	k = h
	goto e
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if V&32 == 0 {
		goto q
	}
	goto d
v:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = v
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8559890)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = v
	g = o
	goto b
k:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8444384)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	m.StepsLeft = b - 1
	q = Fn7783(m, l0, x, y, 1, 20)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = q
	af = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = af | 512
	c = q + y*20
	d = w
	r = 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	A = ah & 11
	if A == z {
		goto A
	}
	C = A
B:
	e = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = e & (0 - e)
	if e != D {
		e = D ^ e
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s = Fn7782(m, l0, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if s == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		t = j
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, s, an, j)
	t = j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = ao + 1
	G = c + 20
F:
	H = 1
	if H < r {
		c = G
		d = d + 20
		r = r - H
		goto z
	}
	m.StepsLeft = b - 1
	Fn7779(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
y:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8444524)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if ai&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7793(m, l0, 8492126)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	B = ak & 11
	if B == 0 {
		goto k
	}
	C = B
	goto B
D:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	t = F
	goto l
E:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8393299)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = c
	goto F
r:
	m.StepsLeft = b - 1
	Fn7779(m, l0, K)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
G:
	m.StepsLeft = b - 1
	Fn7791(m, l0, 8514119)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if as&32 == 0 {
		goto G
	}
	goto g
	goto g
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, Z, b, aa, q, r, ab, s, ac, ad, t, ae, af, ag, u, v int32
	var ah, ai, aj, e, ak, w, x, al, am, an, y, z, ao, A, B, ap int32
	var aq, ar, C, D, as, E, F, at, au, av, G, H, aw, I, J, ax int32
	var ay, az, K, L, aA, N, O, aB, aC, aD, P, Q, aE, R, S, aF int32
	var aG, aH, T, U, aI, V, f, aJ, aK, aL, W, X, aM, g, h, i int32
	var j, k, l, n, o, aN, Y, aO, d int32
	p = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	t = 0
	m.StepsLeft = c - 1
	ae = Fn7840(m, l0, t, t)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		d = p
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	u = ag << 24
	v = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	e = ah | ai<<16 | aj<<8 | u
	if base.B2i32(u < v)&base.B2i32(v <= e-1) != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = ak << 24
	x = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	y = al | am<<16 | an<<8 | w
	z = base.B2i32(w < x) & base.B2i32(x <= y-1)
	if z != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	A = ao << 24
	B = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	C = ap | aq<<16 | ar<<8 | A
	D = base.B2i32(A < B) & base.B2i32(B <= C-1)
	if D != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	E = as << 24
	F = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	G = at | au<<16 | av<<8 | E
	H = base.B2i32(E < F) & base.B2i32(F <= G-1)
	if H != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	I = aw << 24
	J = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	K = ax | ay<<16 | az<<8 | I
	L = base.B2i32(I < J) & base.B2i32(J <= K-1)
	if L != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	N = aA << 24
	O = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	P = aB | aC<<16 | aD<<8 | N
	Q = base.B2i32(N < O) & base.B2i32(O <= P-1)
	if Q != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	R = aE << 24
	S = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	T = aF | aG<<16 | aH<<8 | R
	U = base.B2i32(R < S) & base.B2i32(S <= T-1)
	if U != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V = aI << 24
	f = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	W = aJ | aK<<16 | aL<<8 | V
	X = base.B2i32(V < f) & base.B2i32(f <= W-1)
	if X == f {
		goto f
	}
a:
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8575918)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = p
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
d:
	m.StepsLeft = c - 1
	Fn7833(m, l0, b, 32)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ab&32 != 0 {
		goto g
	}
	s = base.B2i32(q&2048 == 0)
h:
	if s == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	ad = Fn2088(m, ac, b, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ad
i:
	goto e
b:
	m.StepsLeft = c
	return 0
g:
	s = base.B2i32(q&r != r)
	goto h
f:
	if X != 0 {
		goto j
	}
	g = W
k:
	if U != 0 {
		goto l
	}
	h = T
m:
	if Q != 0 {
		goto n
	}
	i = P
o:
	if L != 0 {
		goto p
	}
	j = K
q:
	if H != 0 {
		goto r
	}
	k = G
s:
	if D != 0 {
		goto t
	}
	l = C
u:
	if z != 0 {
		goto v
	}
	n = y
w:
	o = 0
	if base.B2i32(l0 == o)|base.B2i32(l1 == o) == o {
		goto x
	}
y:
	Y = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+358)))
	if aO&1 != 0 {
		d = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = i
	d = Y
	goto c
j:
	g = 0
	goto k
l:
	h = 0
	goto m
n:
	i = 0
	goto o
p:
	j = 0
	goto q
r:
	k = 0
	goto s
t:
	l = 0
	goto u
v:
	n = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN | 4
	goto y
}
func Fn7988(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ac, c, A, l, ad, ae, n, o, B, C, D, p, E, F, G int32
	var H, q, r, I, J, K, s, L, N, t, u, O, P, Q, v, R int32
	var S, af, ag, ah, ai, w, aj, ak, f, h, T, al, am, x, an, ao int32
	var ap, aq, ar, as, at, au, av, U, aw, ax, ay, az, i, aA, j, aB int32
	var V, d, aC, aD, W, X, Y, aE, aF, aG, aH, aI, y, aJ, aK, aL int32
	var Z, aa, k, z, aM, ab, aN, e int32
	_ = aq
	g = 0
	ac = m.G0
	c = ac - 1840
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	A = 768
	base.MemoryFill(m, c+784, g, A)
	base.MemoryFill(m, c+16, g, A)
	l = c + 1568
	m.StepsLeft = a - 1
	ad = Fn7775(m, l, 6, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 6 {
		e = g
		goto b
	}
	n = l
	o = 8640310
	B = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C == D {
		goto h
	}
	F = C - D
i:
	if F != 0 {
		e = g
		goto b
	}
	G = 3
	H = l | G
	q = H
	r = 8613428
	I = G
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if J == K {
		goto k
	}
	N = J - K
l:
	if N != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	af = Fn7775(m, c+1568, 7, l0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 7 {
		e = g
		goto b
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1570)))
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1568)))
	w = int32(*(*int8)(unsafe.Add(b, uint32(c)+1572)))
	if w < 0 {
		goto o
	}
p:
	f = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	T = c + 1567
	m.StepsLeft = a - 1
	al = Fn7775(m, T, 1, l0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		e = h
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1567)))
	if x == 59 {
		e = h
		goto b
	}
	if x != 44 {
		goto q
	}
	m.StepsLeft = a - 1
	ay = Fn7775(m, c+1568, 9, l0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 9 {
		e = h
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1572)))
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1568)))
	if uint32(ai) < uint32(i+aA) {
		e = h
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1574)))
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1570)))
	if uint32(ah) < uint32(j+aB) {
		e = h
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	m.StepsLeft = a - 1
	d = Fn7711(m, i, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		e = h
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	W = int32(uint32(aD)>>6) & 1
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[86]))) = W
	if base.I32_extend8_s(V) < 0 {
		goto r
	}
	if 0 <= w {
		goto s
	}
t:
	m.StepsLeft = a - 1
	aJ = Fn7984(m, d, l0, i, j, c+784, W, c+12)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto c
	}
u:
	if f != -1 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = aa
	z = aa<<2 + d + 3084
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(b, uint32(z)))
	if aM == 0 {
		goto f
	}
	ab = k - 1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ab
	k = ab
	z = z - 4
	goto x
b:
	m.G0 = c + 1840
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
h:
	p = 1
	E = B - p
	if E != 0 {
		n = n + p
		o = o + p
		B = E
		goto g
	}
	F = 0
	goto i
k:
	s = 1
	L = I - s
	if L != 0 {
		q = q + s
		r = r + s
		I = L
		goto j
	}
	N = 0
	goto l
m:
	t = H
	u = 8613421
	O = 3
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if P == Q {
		goto z
	}
	S = P - Q
A:
	if S != 0 {
		e = g
		goto b
	}
	goto n
z:
	v = 1
	R = O - v
	if R != 0 {
		t = t + v
		u = u + v
		O = R
		goto y
	}
	S = 0
	goto A
o:
	m.StepsLeft = a - 1
	aj = Fn7983(m, l0, int32(2)<<(uint(w&7)%32), c+784)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		e = g
		goto b
	}
	goto p
q:
	if x != 33 {
		goto e
	}
	m.StepsLeft = a - 1
	an = Fn7775(m, T, 1, l0)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		e = h
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1567)))
	if ap == 249 {
		goto B
	}
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn7985(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto C
	}
	goto e
B:
	*(*int32)(unsafe.Add(b, uint32(c)+1584)) = 0
	m.StepsLeft = a - 1
	aq = Fn7985(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1587)))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1584)))
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	au = Fn7985(m, l0, c+1584, c+12)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto D
	}
	if at&1 != 0 {
		goto E
	}
	U = f
F:
	f = U
	goto e
E:
	U = as
	goto F
c:
	m.StepsLeft = a - 1
	Fn7713(m, d)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = h
	goto b
r:
	X = 1
	Y = c + 16
	m.StepsLeft = a - 1
	aE = Fn7983(m, l0, X<<(uint(V&7+X)%32), Y)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1576)))
	m.StepsLeft = a - 1
	aH = Fn7984(m, d, l0, i, j, Y, int32(uint32(aG)>>6)&1, c+12)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto u
	}
	goto c
s:
	y = 255
	*(*uint8)(unsafe.Add(b, uint32(c)+1297)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(c)+1041)) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(c)+785)) = uint8(y)
	goto t
v:
	if f == -1 {
		goto G
	}
	if f < -1 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[87])))
	if aL != 0 {
		goto H
	}
	if 255 < uint32(f) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[88])))
	if Z != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[88]))) = f
	*(*int32)(unsafe.Add(b, uint32(d+f<<2)+uint32(_consts[89]))) = 127
d:
	goto w
G:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[88]))) = -1
	goto d
H:
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[88]))) = f
	goto d
I:
	*(*int32)(unsafe.Add(b, uint32(d+Z<<2)+uint32(_consts[89]))) = 0
	goto J
K:
	if k == 0 {
		goto c
	}
	e = d
	goto b
f:
	goto K
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, X, c, Y, Z, aa, g, E, o, f, d, p, ab, ac, ad, ae int32
	var af, ag, F, j, G, q, r, s, k, t, H, u, v, ah, I, J int32
	var K, h, ai, aj, L, ak, al, w, x, y, N, l, z, A, am, an int32
	var ao, O, B, P, Q, n, C, ap, aq, R, S, T, D, ar, U, as int32
	var at, au, av, aw, ax, ay, az, aA, V, aB, aC, W, aD, e int32
	i = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	Y = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	Z = base.I32_div_s(int32(8), Y)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if aa != 0 {
		e = 1
		goto b
	}
	g = base.I32_extend16_s(Z)
	E = l0 + 3088
	o = 0
	f = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if ab <= f {
		e = p
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ac < d {
		e = p
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn7769(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn7769(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	j = F + (f ^ -1)
	if base.B2i32(j < 0)|base.B2i32(F <= j) != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if G != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 3 <= w {
		goto h
	}
	switch w {
	case 0:
		goto f
	case 1:
		e = p
	case 2:
		goto i
	default:
		goto d
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
j:
	e = 1
	goto b
a:
	goto j
i:
	m.StepsLeft = a - 1
	aw = Fn7769(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if aw == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn7769(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	V = aA + d
	aB = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aB < V {
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+4))
	W = aC + f
	aD = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if W < aD {
		o = V
		f = W
		goto e
	}
	e = 1
	goto b
f:
	o = 0
	f = f + 1
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	q = G
	r = 0
	s = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q <= r {
		d = s
		goto d
	}
	k = 0
	t = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = k + r
	u = k + s
	v = k + 1
	if base.B2i32(g < v)|base.B2i32(t <= H) != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+4))
	I = -1
	J = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	K = 8 - v*J
	h = ah & (int32(int64(I<<(uint(J)%32))^int64(I)) << (uint(K) % 32)) >> (uint(K) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	ai = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if base.B2i32(h < 0)|base.B2i32(ai <= u) != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aj <= h {
		goto a
	}
	L = E + h<<2
	ak = *(*int32)(unsafe.Add(b, uint32(L)))
	if ak != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn7725(m, l0, u, j, h)
	b = m.M
	a = m.StepsLeft
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = v
	t = al
	goto l
m:
	q = t
	r = H
	s = u
	goto k
n:
	*(*int32)(unsafe.Add(b, uint32(L))) = 0
	goto o
h:
	x = 0
	y = x
	N = w
	l = d
	z = x
	A = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A < N {
		goto q
	}
	if y&1 == 0 {
		d = l
		goto d
	}
	m.StepsLeft = a - 1
	au = Fn7769(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		d = l
		goto d
	}
	e = 1
	goto b
q:
	m.StepsLeft = a - 1
	am = Fn7769(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+4))
	O = ao + z
	if O < g {
		goto r
	}
	B = g
s:
	P = 0
	if P < B {
		goto t
	}
	Q = P
u:
	n = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = n + l
	if n == Q {
		goto w
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ap <= C {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = n + 1
	S = int32(*(*int16)(unsafe.Add(b, uint32(l2)+20)))
	T = -1
	D = aq >> (uint(8-R*S) % 32) & int32(int64(T<<(uint(S)%32))^int64(T))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ar <= D {
		goto a
	}
	U = E + D<<2
	as = *(*int32)(unsafe.Add(b, uint32(U)))
	if as != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn7725(m, l0, C, j, D)
	b = m.M
	a = m.StepsLeft
	n = R
	goto v
r:
	B = O
	goto s
t:
	Q = B
	goto u
w:
	at = *(*int32)(unsafe.Add(b, uint32(c)+4))
	y = y + 1
	N = at
	l = C
	z = z - g
	A = g + A
	goto p
x:
	*(*int32)(unsafe.Add(b, uint32(U))) = 0
	goto y
	goto f
}
func Fn8049(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, w, N, x, O, i, P, y, z, Q, R, k, A, S, B, T int32
	var l, n, o, p, U, q, d, V, c, W, f, C, D, X, E, Y int32
	var Z, aa, F, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, g, r, s, t, u, e, v, G, H, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, I, aB, aC, aD, h, aE, J, aF, aG, aH int32
	var aI, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, L, aS, aT, aU, aV int32
	_, _, _, _, _ = ad, ag, aM, aP, aU
	j = 0
	w = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != w {
		goto f
	}
	i = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)))
	k = R
h:
	A = 16
	S = *(*int32)(unsafe.Add(b, uint32(k)+12))
	B = k + A
	m.StepsLeft = a - 1
	T = Fn10596(m, B)
	b = m.M
	a = m.StepsLeft
	if S == T {
		goto i
	}
	l = 9
	n = i
	o = 1
	p = A
b:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	q = 0
	m.StepsLeft = a - 1
	d = Fn3160(m, B, 8608286, 8, q, q)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	c = Fn4953(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = q
	C = 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f <= 15 {
		goto l
	}
	if C == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn3128(m, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	F = 8474025
p:
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, F, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	aU = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	x = 1
	m.StepsLeft = a - 1
	Fn671(m, x, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		l = w
		n = j
		o = j
		p = j
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	y = 1
	m.StepsLeft = a - 1
	z = Fn689(m, i, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z != 0 {
		k = z
		goto h
	}
	l = 9
	n = i
	o = y
	p = 16
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
m:
	ac = *(*int32)(unsafe.Add(b, uint32(d)+104))
	m.StepsLeft = a - 1
	ad = Fn3139(m, d, 0, 2)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)+104))
	m.StepsLeft = a - 1
	ag = Fn3139(m, d, ac, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)))
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	ak = Fn7704(m, ai, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto q
	}
d:
	L = 0
	m.StepsLeft = a - 1
	Fn10345(m, L, 2, 8473985, L)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = a - 1
	D = Fn3126(m, d, f+c, 16-f)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = 0
	if E < D {
		f = D + f
		C = E
		goto k
	}
	goto n
o:
	F = 8474052
	goto p
s:
	g = af - 16
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == r*(s*t) {
		goto e
	}
	u = 24
	e = 16711935
	v = 8
	G = base.I32_rotr(s, u)&e | base.I32_rotr(s&e, v)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_rotr(t, u)&e | base.I32_rotr(t&e, v)
	H = base.I32_rotr(r, u)&e | base.I32_rotr(r&e, v)
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	m.StepsLeft = a - 1
	ar = Fn7704(m, H, G)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto t
	}
u:
	goto d
q:
	am = *(*int32)(unsafe.Add(b, uint32(c)+12))
	an = *(*int32)(unsafe.Add(b, uint32(c)))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ap = Fn7704(m, am*an, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto s
	}
	goto d
e:
	m.StepsLeft = a - 1
	aC = Fn4978(m, g)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aC
	h = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g <= h {
		goto w
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	J = Fn3126(m, d, aE+h, g-h)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 0 < J {
		h = J + h
		goto v
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn4930(m, aG)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn3128(m, d)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto x
	}
	K = 8396581
y:
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, K, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
z:
	ay = *(*int32)(unsafe.Add(b, uint32(c)))
	az = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ay*(az*aA) == g {
		goto e
	}
	I = 0
	m.StepsLeft = a - 1
	Fn10345(m, I, 2, 8411539, I)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
t:
	at = *(*int32)(unsafe.Add(b, uint32(c)+12))
	au = *(*int32)(unsafe.Add(b, uint32(c)))
	av = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	aw = Fn7704(m, at*au, av)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto z
	}
	goto u
w:
	m.StepsLeft = a - 1
	aM = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	aP = Fn718(m, l1, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(aR-8))) = c
	m.StepsLeft = a
	return
x:
	K = 8396606
	goto y
}
func Fn8117(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, c, X, B, Y, k, j, Z, aa, l, ab, C, D, p, q int32
	var E, F, ac, ad, G, n, H, o, I, ae, r, J, s, af, ag, K int32
	var ah, ai, aj, t, ak, al, L, am, an, u, N, ao, ap, aq, ar, v int32
	var as, at, O, au, av, w, aw, ax, P, ay, az, x, aA, aB, Q, aC int32
	var aD, y, aE, R, S, aF, aG, e, f, g, h, i, aH, aI, T, aJ int32
	var aK, aL, aM, aN, aO, z, aP, U, A, aQ, V, aR int32
	d = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 8 {
		goto l
	}
	k = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 8 {
		goto m
	}
	r = j
n:
	J = 1
	if r != 0 {
		goto o
	}
	e = 18
	f = k
	g = J
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ-40)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = base.I32_rem_s(z, int32(360))
	if z < 0 {
		goto q
	}
	U = z
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = base.I32_rem_s(A, int32(360))
	if A < 0 {
		goto s
	}
	V = A
t:
	m.StepsLeft = b - 1
	Fn7738(m, aK, aL, aM, aN, aO, U, V, T, 2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto p
u:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aI
	goto e
l:
	B = 8
	m.StepsLeft = b - 1
	Fn671(m, B, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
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
f:
	t = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 4 {
		goto v
	}
	L = 3
	m.StepsLeft = b - 1
	am = Fn696(m, t, c+24, L)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto g
	}
	e = 0
	f = t
	g = L
	h = d
	i = 9
	goto a
o:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = 0
	f = k
	g = J
	h = aj + 16
	i = 3
	goto a
c:
	s = l0 - -64
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af == 4 {
		goto w
	}
	K = 2
	m.StepsLeft = b - 1
	ah = Fn696(m, s, c+28, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto f
	}
	e = 0
	f = s
	g = K
	h = d
	i = 9
	goto a
m:
	if j == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if l == j {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ab&1 != 0 {
		goto x
	}
	G = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(n == j)
	if n == j {
		o = H
		goto d
	}
	if n != 0 {
		G = n
		goto y
	}
	o = H
d:
	I = o
z:
	if I != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[91]))
	r = ae
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if C == 0 {
		goto A
	}
	D = C + 1
	p = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = D - 1
	E = 0
	F = base.B2i32(q != E)
	if q == E {
		o = F
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	if ad != j {
		D = q
		p = p + 4
		goto B
	}
	o = F
	goto d
A:
	I = 0
	goto z
w:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	goto f
g:
	u = l0 + 96
	N = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ao == N {
		goto C
	}
	m.StepsLeft = b - 1
	aq = Fn696(m, u, c+20, 4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto h
	}
	e = 0
	f = u
	g = N
	h = d
	i = 9
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	goto g
h:
	v = l0 + 112
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if as == 4 {
		goto D
	}
	O = 5
	m.StepsLeft = b - 1
	au = Fn696(m, v, c+16, O)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		goto i
	}
	e = 0
	f = v
	g = O
	h = d
	i = 9
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	goto h
i:
	w = l0 + 128
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aw == 4 {
		goto E
	}
	P = 6
	m.StepsLeft = b - 1
	ay = Fn696(m, w, c+12, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto j
	}
	e = 0
	f = w
	g = P
	h = d
	i = 9
	goto a
D:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	goto i
j:
	x = l0 + 144
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aA == 4 {
		goto F
	}
	Q = 7
	m.StepsLeft = b - 1
	aC = Fn696(m, x, c+8, Q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto k
	}
	e = 0
	f = x
	g = Q
	h = d
	i = 9
	goto a
E:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	goto j
k:
	y = l0 + 160
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aE == 4 {
		goto G
	}
	S = 8
	m.StepsLeft = b - 1
	aF = Fn696(m, y, c+4, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto u
	}
	e = 0
	f = y
	g = S
	h = d
	i = 9
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	goto k
G:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	T = R
	goto e
q:
	U = aP
	goto r
s:
	V = aQ
	goto t
}
func Fn8148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aQ, e, aR, W, aS, w, f, aT, aU, x, aV, X, Y, G, H int32
	var Z, aa, aW, aX, ab, y, ac, z, ad, aY, I, ae, J, aZ, a0, af int32
	var a1, a2, a3, K, a4, ag, ah, a5, a6, i, j, k, l, n, a7, a8 int32
	var h, ai, a9, c, ba, aj, o, bb, p, bc, q, bd, be, L, A, bf int32
	var bg, bh, bi, ak, al, r, am, an, ao, N, s, ap, aq, O, t, ar int32
	var as, P, u, at, bj, v, au, av, aw, B, Q, bk, R, ax, C, ay int32
	var S, T, bl, az, aA, aB, g, D, U, E, F, bm, bn, aC, bo, aD int32
	var bp, aE, bq, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, V, aP int32
	d = 0
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 3 {
		goto h
	}
	w = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 8 {
		goto i
	}
	I = f
j:
	ae = 1
	if I != 0 {
		goto k
	}
	i = 18
	j = ae
	k = w
	l = d
	n = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, n, j, l, i, k)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	ai = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	c = *(*int32)(unsafe.Add(a, uint32(a9-40)))
	if base.B2i32(c == ai)|base.B2i32(uint32(h-256) < 4294966785) != 0 {
		V = d
		goto c
	}
	if h == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if ba != 0 {
		goto n
	}
	aj = 4102
o:
	o = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb <= o {
		V = 1
		goto c
	}
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p < bc {
		goto r
	}
	o = o + 1
	goto p
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a8
	goto f
h:
	W = 3
	m.StepsLeft = b - 1
	Fn671(m, W, W)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	K = l0 + 80
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a4 == 4 {
		goto t
	}
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn696(m, K, e+12, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto s
	}
	i = 0
	j = ah
	k = K
	l = d
	n = 9
	goto a
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = 0
	j = ae
	k = w
	l = a3 + 16
	n = 3
	goto a
d:
	J = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aZ == 4 {
		goto u
	}
	af = 2
	m.StepsLeft = b - 1
	a1 = Fn696(m, J, e+8, af)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto g
	}
	i = 0
	j = af
	k = J
	l = d
	n = 9
	goto a
i:
	if f == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if x == f {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aV&1 != 0 {
		goto v
	}
	ab = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(y == f)
	if y == f {
		z = ac
		goto e
	}
	if y != 0 {
		ab = y
		goto w
	}
	z = ac
e:
	ad = z
x:
	if ad != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[91]))
	I = aY
	goto j
v:
	X = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if X == 0 {
		goto y
	}
	Y = X + 1
	G = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = Y - 1
	Z = 0
	aa = base.B2i32(H != Z)
	if H == Z {
		z = aa
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+288))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+G)))
	if aX != f {
		Y = H
		G = G + 4
		goto z
	}
	z = aa
	goto e
y:
	ad = 0
	goto x
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	h = ag
	goto f
c:
	if V == 1 {
		goto A
	}
	aP = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	goto l
m:
	V = 1
	goto c
n:
	aj = 4101
	goto o
r:
	m.StepsLeft = b - 1
	q = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, p, o)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if be != 0 {
		goto C
	}
	A = q << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c+6200+A)))
	bg = *(*int32)(unsafe.Add(a, uint32(A+(c+2064))))
	bh = *(*int32)(unsafe.Add(a, uint32(A+(c+1040))))
	bi = *(*int32)(unsafe.Add(a, uint32(A+(c+16))))
	ak = bg
	al = bh
	r = bf
	am = bi
D:
	an = am + h
	ao = 0
	if ao < an {
		goto E
	}
	N = ao
F:
	if 255 <= N {
		goto G
	}
	s = N
H:
	ap = h + al
	aq = 0
	if aq < ap {
		goto I
	}
	O = aq
J:
	if 255 <= O {
		goto K
	}
	t = O
L:
	ar = h + ak
	as = 0
	if as < ar {
		goto M
	}
	P = as
N:
	if 255 <= P {
		goto O
	}
	u = P
P:
	at = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if bj == at {
		goto Q
	}
	S = t<<8 + s<<16 + u + r<<24
R:
	if S == -1 {
		goto S
	}
	aO = S
T:
	m.StepsLeft = b - 1
	Fn7725(m, c, p, o, aO)
	a = m.M
	b = m.StepsLeft
	p = p + 1
	goto q
C:
	L = 255
	ak = q & L
	al = int32(uint32(q)>>8) & L
	r = int32(uint32(q)>>24) & 127
	am = int32(uint32(q)>>16) & L
	goto D
E:
	N = an
	goto F
G:
	s = 255
	goto H
I:
	O = ap
	goto J
K:
	t = 255
	goto L
M:
	P = ar
	goto N
O:
	u = 255
	goto P
Q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 0
	if au < v {
		goto U
	}
	av = au
V:
	aw = c + 3088
	B = at
	Q = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != av {
		goto X
	}
	if v == 256 {
		ay = -1
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 1
	R = v
Z:
	ax = R << 2
	*(*int32)(unsafe.Add(a, uint32(aw+ax))) = 0
	C = c + ax
	*(*int32)(unsafe.Add(a, uint32(C+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(C+16))) = s
	*(*int32)(unsafe.Add(a, uint32(C+2064))) = u
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89]))) = r
	ay = R
Y:
	S = ay
	goto R
U:
	av = v
	goto V
X:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bk != 0 {
		R = B
		goto Z
	}
	B = B + 1
	Q = Q + 4
	goto W
S:
	T = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if bl == T {
		goto aa
	}
	aN = t<<8 + s<<16 + u + r<<24
ab:
	aO = aN
	goto T
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = 0
	if aA < az {
		goto ac
	}
	aB = aA
ad:
	g = c + 6200
	D = -1
	U = 1
	E = T
	F = T
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == aB {
		aN = D
		goto ab
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if bm == 0 {
		goto af
	}
	aK = D
	aL = U
	aM = F
ag:
	g = g + 4
	D = aK
	U = aL
	E = E + 1
	F = aM
	goto ae
ac:
	aB = az
	goto ad
af:
	bn = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bn - t
	bo = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bo - s
	bp = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bp - u
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = bq - r
	aG = aC*aC + aD*aD + aE*aE + aF*aF
	aH = U | base.B2i32(aG < F)
	if aH != 0 {
		goto ah
	}
	aI = F
ai:
	if aH != 0 {
		goto aj
	}
	aJ = D
ak:
	aK = aJ
	aL = 0
	aM = aI
	goto ag
ah:
	aI = aG
	goto ai
aj:
	aJ = E
	goto ak
A:
	aP = 3
	goto B
}
func Fn8171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Z, c, w, E, aa, q, e, ab, ac, r, ad, F, G, x, y int32
	var H, I, ae, af, J, s, K, t, L, ag, z, N, u, A, ah, ai int32
	var O, P, Q, R, aj, ak, al, v, B, S, am, an, T, U, V, ao int32
	var ap, g, h, i, j, k, aq, f, l, ar, d, C, as, D, at, W int32
	var X, n, au, o, av, Y, aw, ax, ay, az int32
	p = 0
	Z = m.G0
	c = Z - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-4) <= 4294967292 {
		goto j
	}
	q = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto k
	}
	z = e
l:
	N = 1
	if z != 0 {
		goto m
	}
	g = 9
	h = q
	i = p
	j = N
	k = 18
c:
	m.StepsLeft = b - 1
	Fn672(m, g, j, i, k, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
d:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(ar-40)))
	if f|l == 0 {
		goto n
	}
	W = 1
	X = l ^ W
	if f&X == W {
		goto o
	}
	if f|X == 0 {
		goto p
	}
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	m.StepsLeft = b - 1
	ay = Fn4510(m, c+72, c+56)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	goto b
j:
	E = 1
	m.StepsLeft = b - 1
	Fn671(m, E, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		g = E
		h = p
		i = p
		j = p
		k = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	if w != 3 {
		goto q
	}
	B = l0 + 80
	S = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch am - S {
	case 0:
		T = S
		U = 0
		goto h
	default:
	case 3:
		goto r
	}
	V = 3
	m.StepsLeft = b - 1
	ao = Fn696(m, B, c+88, V)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		f = 0
		l = v
		goto d
	}
	g = 9
	h = B
	i = 0
	j = V
	k = 1
	goto c
m:
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = 3
	h = q
	i = al + 16
	j = N
	k = 0
	goto c
e:
	u = 1
	if w == u {
		f = u
		l = u
		goto d
	}
	A = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 1 {
	case 0:
		O = 0
		P = u
		goto i
	default:
	case 3:
		goto s
	}
	Q = 0
	R = 2
	m.StepsLeft = b - 1
	aj = Fn696(m, A, c+92, R)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		v = Q
		goto g
	}
	g = 9
	h = A
	i = Q
	j = R
	k = 1
	goto c
k:
	if e == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if r == e {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ad&1 != 0 {
		goto t
	}
	J = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(s == e)
	if s == e {
		t = K
		goto f
	}
	if s != 0 {
		J = s
		goto u
	}
	t = K
f:
	L = t
v:
	if L != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[91]))
	z = ag
	goto l
t:
	F = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if F == 0 {
		goto w
	}
	G = F + 1
	x = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = G - 1
	H = 0
	I = base.B2i32(y != H)
	if y == H {
		t = I
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+x)))
	if af != e {
		G = y
		x = x + 4
		goto x
	}
	t = I
	goto f
w:
	L = 0
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = O
	v = P
	goto g
s:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	O = ai
	P = 0
	goto i
q:
	f = 1
	l = v
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = U
	f = T
	l = v
	goto d
r:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	T = 0
	U = an
	goto h
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if C < 0 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if D < 0 {
		goto z
	}
	if C != 0 {
		goto A
	}
B:
	if D != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	m.StepsLeft = b - 1
	Fn679(m, 2, 8402418, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	m.StepsLeft = b - 1
	Fn679(m, 3, 8402418, c+48)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = C
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = D
	goto D
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if n < 0 {
		goto E
	}
	if n != 0 {
		goto F
	}
G:
	if n != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	m.StepsLeft = b - 1
	Fn679(m, 2, 8402418, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = n
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = n
	goto I
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if o < 0 {
		goto J
	}
	if o != 0 {
		goto K
	}
L:
	if o != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	m.StepsLeft = b - 1
	Fn679(m, 3, 8402418, c+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = o
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = o
	goto N
}
func Fn8287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, v, b, j, g, w, r, k, e, x, h, ag, ah, ai, y, aj int32
	var z, s, ak, A, B, t, al, C, D, E, u, F, G, H, I, J int32
	var K, L, i, N, c, l, O, n, o, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, f, d, p, q, ab, ac, ad int32
	var ae int64
	af = m.G0
	v = 16
	b = af - v
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l1 + v
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = x & 15
	switch h - 1 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto e
	case 8, 9, 10, 11:
		goto f
	case 12, 13, 14:
		goto g
	default:
		F = g
		G = w
		H = r
		I = k
	}
h:
	J = F ^ j
	K = j ^ I
	L = j ^ H
	i = J + (K + L) + (j ^ G)
	N = i + L
	c = 16
	l = -2048144789
	O = (int32(uint32(N)>>(uint(c)%32)) ^ N) * l
	n = 13
	o = -1028477387
	P = (int32(uint32(O)>>(uint(n)%32)) ^ O) * o
	Q = int32(uint32(P)>>(uint(c)%32)) ^ P
	R = (int32(uint32(i)>>(uint(c)%32)) ^ i) * l
	S = (int32(uint32(R)>>(uint(n)%32)) ^ R) * o
	T = i + K
	U = (int32(uint32(T)>>(uint(c)%32)) ^ T) * l
	V = (int32(uint32(U)>>(uint(n)%32)) ^ U) * o
	W = int32(uint32(V)>>(uint(c)%32)) ^ V
	X = i + J
	Y = (int32(uint32(X)>>(uint(c)%32)) ^ X) * l
	Z = (int32(uint32(Y)>>(uint(n)%32)) ^ Y) * o
	aa = int32(uint32(Z)>>(uint(c)%32)) ^ Z
	f = Q + (int32(uint32(S)>>(uint(c)%32)) ^ S) + W + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + Q
	d = 16711935
	p = 8
	q = 24
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotr(f&d, p) | base.I32_rotr(f, q)&d
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotr(ab&d, p) | base.I32_rotr(ab, q)&d
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotr(ac&d, p) | base.I32_rotr(ac, q)&d
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotr(ad&d, p) | base.I32_rotr(ad, q)&d
	m.G0 = b + c
	return
a:
	F = C
	G = w ^ (u*-888307712|int32(uint32(u*597399067)>>17))*-1425107063
	H = D
	I = E
	goto h
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	C = A
	D = r ^ (t*-1752629248|int32(uint32(t*-1425107063)>>16))*951274213
	E = B
	u = al
	goto a
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = z
	B = k ^ (s*-1781923840|int32(uint32(s*951274213)>>15))*-1578923117
	t = ak
	goto b
g:
	y = int32(uint32(x) >> (uint(128-h<<3) % 32))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = (int32(uint32(y*-1578923117)>>14)|y*776732672)*597399067 ^ g
	s = aj
	goto c
f:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = g
	s = int32(uint32(ai) >> (uint(96-h<<3) % 32))
	goto c
e:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = g
	B = k
	t = int32(uint32(ah) >> (uint(64-h<<3) % 32))
	goto b
d:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	C = g
	D = r
	E = k
	u = int32(uint32(ag) >> (uint(32-h<<3) % 32))
	goto a
}
func Fn8407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, o, p, q, r, s, f, t, u, g int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, h, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, x, z, B, D, F, H, J, L, O, Q, S, U, W, Y, aa
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ae, ag, ai, ak, am, ao, aq, as, au, aw, ay, aA
	j = m.G0
	c = j - 336
	m.G0 = c
	d = c + 4
	base.MemoryFill(m, d, int32(0), int32(332))
	k = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8556984, 16, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = 10884784
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10388308
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	e = Fn763(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[95])) = e
	*(*int32)(unsafe.Add(b, uint32(e)+252)) = 4463
	p = *(*int32)(unsafe.Add(b, _consts[96]))
	base.MemoryFill(m, d, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8485827, 13, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10388308
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	m.StepsLeft = a - 1
	t = Fn760(m, d, p, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[97])) = t
	g = 1
	m.StepsLeft = a - 1
	v = Fn400(m, 8640007, 12, g, g, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn400(m, 8631598, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn400(m, 8626551, 13, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn400(m, 8617101, 13, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn400(m, 8618870, 17, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn400(m, 8637071, 18, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn400(m, 8627518, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn400(m, 8617202, 17, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn400(m, 8644472, 22, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn400(m, 8629335, 28, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn400(m, 8633525, 27, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn400(m, 8626372, 31, 2048, 1, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	U = Fn400(m, 8615310, 20, h, h, l1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn400(m, 8639376, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn400(m, 8642042, 24, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aa = Fn400(m, 8641206, 28, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn400(m, 8629315, 19, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn400(m, 8642253, 15, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	ag = Fn400(m, 8637912, 16, i, i, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn400(m, 8638658, 25, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn400(m, 8631291, 20, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn400(m, 8615575, 17, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn400(m, 8666250, 15, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn400(m, 8633663, 20, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn400(m, 8634501, 21, 7, 1, l1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	au = Fn400(m, 8642114, 27, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn400(m, 8642503, 32, 9, 1, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn400(m, 8668159, 16, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn400(m, 8634660, 26, 11, 1, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.G0 = c + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, D, V, k, d, c, o, E, e, v, p, F, G, H, f, W int32
	var X, l, j, w, n, q, x, Y, I, J, y, r, s, K, z, t int32
	var A, B, L, N, C, O, P, Q, R, S, T, Z, U, aa, ab, g int32
	var h, i, ac, ad, ae int32
	u = l2 + l3<<2
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = D + V
	d = l2
	c = D
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(k) <= uint32(c))|base.B2i32(uint32(u) <= uint32(d)) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k - c
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return (d - l2) >> 2
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = 38
	h = d + 4
	i = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(g) <= uint32(i))|base.B2i32(uint32(u) <= uint32(h)) == 0 {
		goto h
	}
	if uint32(k) <= uint32(v+1) {
		d = h
		c = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ad != 59)|base.B2i32(uint32(u) <= uint32(h)) != 0 {
		d = h
		c = i
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	*(*int32)(unsafe.Add(b, uint32(h))) = ae
	d = h + 4
	c = i + 1
	goto b
d:
	d = d + 4
	c = v + 2
	goto b
f:
	o = c + 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if E != 38 {
		*(*int32)(unsafe.Add(b, uint32(d))) = E
		d = d + 4
		c = o
		goto b
	}
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = c + e
	if e == k-1-c {
		goto j
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(v+1))))
	F = 255
	G = 0
	if base.B2i32(base.B2i32(p == 35)|base.B2i32(uint32((p-48)&F) < 10) == G)&base.B2i32(25 < uint32((p&223-65)&F)) == G {
		goto k
	}
	H = e + 1
	f = H + c
	if p != 59 {
		g = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(W != 35)|base.B2i32(k-o < 2) == 0 {
		goto l
	}
	if uint32(H) < 2 {
		g = f
		goto a
	}
	r = 10885312
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == 0 {
		g = f
		goto a
	}
	if e == 0 {
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if K == 0 {
		goto o
	}
	z = c + 2
	t = s
	A = e - 1
	B = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(A == L)|(base.B2i32(B != N)|base.B2i32(N == L)) != 0 {
		Q = t
		R = B
		goto q
	}
	C = 1
	O = t + C
	P = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if P != 0 {
		z = z + C
		t = O
		A = A - C
		B = P
		goto p
	}
	Q = O
	R = 0
q:
	S = Q
	T = R
r:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	U = T - Z
s:
	if U == 0 {
		goto t
	}
u:
	r = r + 8
	goto m
j:
	g = k
	goto a
k:
	e = e + 1
	goto i
l:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if X|32 == 120 {
		goto v
	}
	if e == 1 {
		g = f
		goto a
	}
	q = c + 2
	x = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(q) {
		y = x
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	I = Y - 48
	J = 10
	if uint32(I&255) < uint32(J) {
		q = q + 1
		x = I + x*J
		goto w
	}
	g = f
	goto a
e:
	if 1114111 < uint32(y) {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = y
	goto d
v:
	if e == 2 {
		g = f
		goto a
	}
	l = c + 3
	j = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(l) {
		y = j
		goto e
	}
	w = l + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32((n-48)&255) <= 9 {
		goto x
	}
	if uint32((n-65)&255) <= 5 {
		goto y
	}
	if 5 < uint32((n-97)&255) {
		g = f
		goto a
	}
	l = w
	j = j<<4 + n - 87
	goto c
x:
	l = w
	j = n + j<<4 - 48
	goto c
y:
	l = w
	j = j<<4 + n - 55
	goto c
z:
	ab = *(*int32)(unsafe.Add(b, uint32(r+4)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ab
	goto d
n:
	U = 0
	goto s
o:
	S = s
	T = 0
	goto r
t:
	m.StepsLeft = a - 1
	aa = Fn10596(m, s)
	b = m.M
	a = m.StepsLeft
	if aa == e {
		goto z
	}
	goto u
h:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	*(*int32)(unsafe.Add(b, uint32(h))) = ac
	h = h + 4
	i = i + 1
	goto g
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, O, P, Q, R, p, f, d, A, B, S, h, C, q, T int32
	var r, D, E, F, i, j, s, g, t, U, V, G, H, I, u, e int32
	var J, W, X, Y, Z, aa, ab, ac, k, ad, ae, af, v, ag, ah, l int32
	var ai, aj, ak, w, al, am, an, n, ao, ap, aq, K, x, L, ar, as int32
	var at, o, au, av, aw, y, ax, ay, az, aA, aB, aC, aD, aE, aF, z int32
	var aG, aH, aI, aJ int32
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	m.StepsLeft = c - 1
	Q = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	p = l0
	f = l1 + 3
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 3 {
		goto l
	}
	if l3 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	aE = Fn8421(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = 66
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(aG)
	aH = 10267
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 3
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aJ
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	p = p + 4
	f = f - 1
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(d) <= 1119 {
		h = d<<1 + 10919376
		goto f
	}
	if d == 8254 {
		goto m
	}
	A = d << 1
	if uint32(d+-8192) <= 4351 {
		h = A + 10905232
		goto f
	}
	if uint32(d-19968) <= 20991 {
		h = A + 10890384
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(d) < uint32(B) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(S) <= uint32(d) {
		goto i
	}
	h = (d-B)<<1 + 10972304
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C != 0 {
		r = C
		goto j
	}
n:
	switch d - 65504 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if d == 0 {
		goto r
	}
	if d == 165 {
		goto s
	}
	if d == 65340 {
		goto t
	}
	if d != 65293 {
		goto u
	}
	e = 8541
b:
	J = 0
	if e|base.B2i32(d == J) == J {
		goto v
	}
	if uint32(e) <= 127 {
		goto w
	}
	if uint32(e-160) <= 63 {
		goto x
	}
	if uint32(e) <= 37502 {
		goto y
	}
	if 65536 <= uint32(e) {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = az
	m.StepsLeft = c - 1
	Fn8668(m, d, 4533, l2)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	goto d
g:
	e = u
	goto b
e:
	j = 11553
	s = 10972768
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 11647 {
		goto B
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if V != d {
		goto C
	}
	e = j
	goto b
j:
	D = 65535
	E = r & D
	F = 32640
	if uint32(F) < uint32((r+F)&D) {
		u = E
		goto g
	}
	i = E
	goto e
i:
	q = d - 57344
	if 1879 < uint32(q) {
		goto n
	}
	T = base.I32_div_u_s(q&65535, int32(94))
	r = T*162 + q + 32545
	goto j
m:
	i = 65662
	goto e
t:
	e = 8512
	goto b
q:
	e = 8780
	goto b
p:
	e = 8562
	goto b
o:
	e = 8561
	goto b
r:
	e = d
	goto b
s:
	i = 65628
	goto e
u:
	if d != 8741 {
		i = 0
		goto e
	}
	e = 8514
	goto b
D:
	G = 65535
	H = 94
	I = base.I32_div_u_s(g&G, H)
	u = (g - I*H + I<<8 + 31009) & G
	goto g
B:
	g = 0
	t = 10973296
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == 376 {
		u = i
		goto g
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if d == U {
		goto D
	}
	g = g + 1
	t = t + 2
	goto E
C:
	j = j + 1
	s = s + 2
	goto A
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = X
	m.StepsLeft = c - 1
	Fn8668(m, d, 4533, l2)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto d
w:
	m.StepsLeft = c - 1
	ab = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad != 0 {
		goto F
	}
	v = k
G:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 1
	goto d
F:
	ae = 66
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ae)
	af = 10267
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	v = k + 3
	goto G
x:
	m.StepsLeft = c - 1
	ag = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai != 2 {
		goto H
	}
	w = l
I:
	al = e & 127
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 1
	goto d
H:
	aj = 73
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aj)
	ak = 10267
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	w = l + 3
	goto I
y:
	m.StepsLeft = c - 1
	am = Fn8421(m, l2, b+12, b+8, f+1)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao != 3 {
		goto J
	}
	x = n
K:
	L = 8
	ar = e<<(uint(L)%32) | int32(uint32(e&65280)>>(uint(L)%32))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 2
	goto d
J:
	ap = 66
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ap)
	aq = 9243
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aq)
	K = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	x = n + K
	goto K
z:
	m.StepsLeft = c - 1
	as = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 1 {
		goto L
	}
	y = o
M:
	ax = e & 127
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 1
	goto d
L:
	av = 74
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(av)
	aw = 10267
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	y = o + 3
	goto M
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, n, y, z, i, j, g, d, o, p, A, h, f int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, q, r int32
	var e, k, l, s, t, Q, u, R, S int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	n = l1 << 1
	m.StepsLeft = c - 1
	y = Fn8421(m, l2, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	i = l0
	j = l1
	g = n - 2
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = S
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
d:
	i = i + 4
	j = j - 1
	g = g - 2
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d) <= 1119 {
		goto j
	}
	o = d << 1
	if uint32(d+-8192) <= 4351 {
		h = o + 10905232
		goto e
	}
	if uint32(d-19968) <= 20991 {
		h = o + 10890384
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(d) < uint32(p) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(A) <= uint32(d) {
		goto f
	}
	h = (d-p)<<1 + 10972304
e:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if f != 0 {
		goto k
	}
f:
	switch d - 65504 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if d == 0 {
		goto o
	}
	if d == 165 {
		goto p
	}
	if base.B2i32(d == 175)|base.B2i32(d == 8254) != 0 {
		goto q
	}
	if d == 8741 {
		goto r
	}
	if d != 65293 {
		goto s
	}
	e = 8541
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = e & 255
	if e&256 != 0 {
		goto t
	}
	s = l + 126
u:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(s)
	if uint32(e) < 24320 {
		goto v
	}
	t = 177
w:
	Q = int32(uint32(int32(uint32(e)>>8)+511)>>1) + t
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	u = k + 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto d
r:
	e = 8514
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	u = r + 1
	goto x
y:
	if 255 < uint32(f) {
		e = f
		goto a
	}
	q = f
	goto g
q:
	e = 8497
	goto a
k:
	if uint32(f) < 32896 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
	m.StepsLeft = c - 1
	Fn8668(m, d, 4537, l2)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	O = Fn8421(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
	goto c
j:
	h = d<<1 + 10919376
	goto e
z:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = c - 1
	Fn8668(m, d, 4537, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	m.StepsLeft = c - 1
	G = Fn8421(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	goto d
n:
	e = 8780
	goto a
m:
	e = 8562
	goto a
l:
	e = 8561
	goto a
o:
	q = 0
	goto g
p:
	e = 8559
	goto a
s:
	if d != 65340 {
		goto z
	}
	e = 8512
	goto a
t:
	s = l - base.B2i32(uint32(l) < 96) + 32
	goto u
v:
	t = 113
	goto w
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	d := m.M
	var u, E, h, k, c, l, r, q, e, v, f, w, x, i, j, s int32
	var t, n, y, z, o, F, G, A, p, B, C, D, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	E = *(*int32)(unsafe.Add(d, uint32(l1)))
	h = u + E
	k = l2
	c = u
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(l2+l3<<2) <= uint32(k)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = h - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = g
	return (k - l2) >> 2
a:
	*(*int32)(unsafe.Add(d, uint32(k))) = b
	k = k + 4
	c = a
	goto f
b:
	a = e
	b = -1
	goto a
c:
	D = int32(*(*uint16)(unsafe.Add(d, uint32(C+f<<1+B))))
	if D != 0 {
		a = e
		b = D
		goto a
	}
	goto b
d:
	B = -322
	C = 10889328
	goto c
g:
	l = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	q = base.I32_extend8_s(r)
	if 0 <= q {
		a = l
		b = r
		goto a
	}
	if base.B2i32(93 < uint32((q+95)&255))|base.B2i32(uint32(h) <= uint32(l)) == 0 {
		goto h
	}
	if base.B2i32(q != -114)|base.B2i32(uint32(h) <= uint32(l)) == 0 {
		goto i
	}
	i = -1
	if base.B2i32(q != -113)|base.B2i32(uint32(h) <= uint32(l)) != 0 {
		a = l
		b = i
		goto a
	}
	if h == c+2 {
		goto j
	}
	j = c + 3
	s = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((s+95)&255) {
		a = j
		b = i
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if 93 < uint32((t+95)&255) {
		a = j
		b = i
		goto a
	}
	n = s*94 + t - 15134
	if uint32(n) <= 7371 {
		goto k
	}
	if uint32(n-7869) <= 187 {
		goto l
	}
	if 8056 < uint32(n) {
		goto m
	}
	A = 0
n:
	p = A
e:
	if p == 166 {
		goto o
	}
	if p == 0 {
		a = j
		b = i
		goto a
	}
	a = j
	b = p
	goto a
h:
	e = c + 2
	v = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((v+95)&255) {
		goto b
	}
	f = r*94 + v - 15134
	if uint32(f) <= 298 {
		goto p
	}
	if uint32(f-1289) < 94 {
		goto q
	}
	if uint32(f) < 7969 {
		goto d
	}
	if uint32(f) <= 8056 {
		goto b
	}
	a = e
	b = f + 49287
	goto a
p:
	switch f - 192 {
	case 0:
		a = e
		b = 65340
		goto a
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	switch f - 241 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if f == 221 {
		goto v
	}
	if f != 298 {
		goto d
	}
	a = e
	b = 65506
	goto a
u:
	a = e
	b = 65505
	goto a
t:
	a = e
	b = 65504
	goto a
v:
	a = e
	b = 65293
	goto a
s:
	a = e
	b = 8741
	goto a
r:
	a = e
	b = 65374
	goto a
q:
	B = -2578
	C = 10972768
	goto c
i:
	w = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 63 <= uint32((w+95)&255) {
		goto w
	}
	x = w + 65216
x:
	a = c + 2
	b = x
	goto a
w:
	x = -1
	goto x
j:
	a = h
	b = i
	goto a
k:
	y = int32(*(*uint16)(unsafe.Add(d, uint32(n<<1)+uint32(_consts[100]))))
	if y == 126 {
		goto y
	}
	z = y
z:
	p = z & 65535
	goto e
y:
	z = -162
	goto z
l:
	o = -776
A:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if o == 0 {
		a = j
		b = i
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(d, uint32(o)+uint32(_consts[101]))))
	if F != s<<8|t {
		o = o + 2
		goto A
	}
	G = int32(*(*uint16)(unsafe.Add(d, uint32(o)+uint32(_consts[102]))))
	p = G
	goto e
m:
	A = n + 50227
	goto n
o:
	a = j
	b = 65508
	goto a
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, O, P, z, e, A, d, Q, R, c, J, S, T, aN, aO, U int32
	var p, E, F, f, V, W, aP, aQ, X, q, Y, Z, g, aa, ab, aR int32
	var aS, ac, r, G, ad, H, ae, h, af, ag, aT, aU, ah, s, K, B int32
	var i, ai, aj, aV, aW, ak, t, al, am, j, an, ao, aX, aY, ap, u int32
	var C, aq, ar, as, I, at, au, k, av, aw, aZ, a0, ax, v, L, D int32
	var l, ay, az, a1, a2, aA, w, aB, aC, aD, N, n, aE, aF, a3, a4 int32
	var aG, x, aH, a5, aI, aJ, aK, aL, aM, y int32
	o = l0 + l1
	O = l0
	P = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = O
	e = P
	A = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = z + 4
	Q = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = d - 4
	if uint32(R) < uint32(o) {
		goto q
	}
	y = e ^ 1
b:
	m.StepsLeft = a
	return y & 1
a:
	y = 0
	goto b
q:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if Q != 0 {
		goto r
	}
	if c == 43 {
		goto s
	}
	if base.B2i32(uint32(c-47) < 11)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(c == 0)|base.B2i32(c == 45)) != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	a5 = Fn8593(m, c)
	b = m.M
	a = m.StepsLeft
	aI = a5
u:
	if aI != 0 {
		goto m
	}
	aJ = c - 33
	if int32(1)<<(uint(aJ)%32)&-1140850113 != 0 {
		goto v
	}
	aK = 0
w:
	if aK != 0 {
		goto n
	}
	aL = c - 91
	if base.B2i32(uint32(aL) <= 5)&base.B2i32(aL != 1)|base.B2i32(uint32(c-123) < 3) != 0 {
		goto n
	}
	aM = 0
x:
	if c == 0 {
		goto m
	}
	if aM == 0 {
		goto a
	}
m:
	d = d + 1
	Q = 0
	goto p
r:
	J = d - 3
	S = c - 65
	if uint32(S&255) < 26 {
		p = S
		goto c
	}
	if uint32((c-97)&255) <= 25 {
		goto y
	}
	if uint32((c-48)&255) <= 9 {
		goto z
	}
	switch c - 43 {
	case 0:
		p = 62
		goto c
	default:
	case 2:
		goto A
	case 4:
		goto B
	}
	T = 253
	m.StepsLeft = a - 1
	aN = Fn8593(m, c)
	b = m.M
	a = m.StepsLeft
	if aN != 0 {
		p = T
		goto c
	}
	m.StepsLeft = a - 1
	aO = Fn8595(m, c)
	b = m.M
	a = m.StepsLeft
	if aO|base.B2i32(c == 0) != 0 {
		p = T
		goto c
	}
	if 0 <= base.I32_extend8_s(c) {
		goto C
	}
	U = -1
D:
	p = U
c:
	E = p & 255
	if 252 <= uint32(E) {
		goto E
	}
	if J == o {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	V = f - 65
	if uint32(V&255) < 26 {
		q = V
		goto d
	}
	if uint32((f-97)&255) <= 25 {
		goto F
	}
	if uint32((f-48)&255) <= 9 {
		goto G
	}
	switch f - 43 {
	case 0:
		q = 62
		goto d
	default:
	case 2:
		goto H
	case 4:
		goto I
	}
	W = 253
	m.StepsLeft = a - 1
	aP = Fn8593(m, f)
	b = m.M
	a = m.StepsLeft
	if aP != 0 {
		q = W
		goto d
	}
	m.StepsLeft = a - 1
	aQ = Fn8595(m, f)
	b = m.M
	a = m.StepsLeft
	if aQ|base.B2i32(f == 0) != 0 {
		q = W
		goto d
	}
	if 0 <= base.I32_extend8_s(f) {
		goto J
	}
	X = -1
K:
	q = X
d:
	Y = q & 255
	if 251 < uint32(Y) {
		goto a
	}
	Z = d - 2
	if Z == o {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	aa = g - 65
	if uint32(aa&255) < 26 {
		r = aa
		goto e
	}
	if uint32((g-97)&255) <= 25 {
		goto L
	}
	if uint32((g-48)&255) <= 9 {
		goto M
	}
	switch g - 43 {
	case 0:
		r = 62
		goto e
	default:
	case 2:
		goto N
	case 4:
		goto O
	}
	ab = 253
	m.StepsLeft = a - 1
	aR = Fn8593(m, g)
	b = m.M
	a = m.StepsLeft
	if aR != 0 {
		r = ab
		goto e
	}
	m.StepsLeft = a - 1
	aS = Fn8595(m, g)
	b = m.M
	a = m.StepsLeft
	if aS|base.B2i32(g == 0) != 0 {
		r = ab
		goto e
	}
	if 0 <= base.I32_extend8_s(g) {
		goto P
	}
	ac = -1
Q:
	r = ac
e:
	G = r & 255
	if 251 < uint32(G) {
		goto a
	}
	ad = Y<<4 | E<<10
	if e&1 == base.B2i32(ad&64512 != 56320) {
		goto a
	}
	H = (e ^ -1) & base.B2i32(53 < uint32(E)) & base.B2i32(uint32(ad) < 56320)
	ae = d - 1
	if o == ae {
		goto R
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	af = h - 65
	if uint32(af&255) < 26 {
		s = af
		goto f
	}
	if uint32((h-97)&255) <= 25 {
		goto S
	}
	if uint32((h-48)&255) <= 9 {
		goto T
	}
	switch h - 43 {
	case 0:
		s = 62
		goto f
	default:
	case 2:
		goto U
	case 4:
		goto V
	}
	ag = 253
	m.StepsLeft = a - 1
	aT = Fn8593(m, h)
	b = m.M
	a = m.StepsLeft
	if aT != 0 {
		s = ag
		goto f
	}
	m.StepsLeft = a - 1
	aU = Fn8595(m, h)
	b = m.M
	a = m.StepsLeft
	if aU|base.B2i32(h == 0) != 0 {
		s = ag
		goto f
	}
	if 0 <= base.I32_extend8_s(h) {
		goto W
	}
	ah = -1
X:
	s = ah
f:
	K = s & 255
	if 252 <= uint32(K) {
		goto Y
	}
	if d == o {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	ai = i - 65
	if uint32(ai&255) < 26 {
		t = ai
		goto g
	}
	if uint32((i-97)&255) <= 25 {
		goto Z
	}
	if uint32((i-48)&255) <= 9 {
		goto aa
	}
	switch i - 43 {
	case 0:
		t = 62
		goto g
	default:
	case 2:
		goto ab
	case 4:
		goto ac
	}
	aj = 253
	m.StepsLeft = a - 1
	aV = Fn8593(m, i)
	b = m.M
	a = m.StepsLeft
	if aV != 0 {
		t = aj
		goto g
	}
	m.StepsLeft = a - 1
	aW = Fn8595(m, i)
	b = m.M
	a = m.StepsLeft
	if aW|base.B2i32(i == 0) != 0 {
		t = aj
		goto g
	}
	if 0 <= base.I32_extend8_s(i) {
		goto ad
	}
	ak = -1
ae:
	t = ak
g:
	al = t & 255
	if 251 < uint32(al) {
		goto a
	}
	am = d + 1
	if am == o {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	an = j - 65
	if uint32(an&255) < 26 {
		u = an
		goto h
	}
	if uint32((j-97)&255) <= 25 {
		goto af
	}
	if uint32((j-48)&255) <= 9 {
		goto ag
	}
	switch j - 43 {
	case 0:
		u = 62
		goto h
	default:
	case 2:
		goto ah
	case 4:
		goto ai
	}
	ao = 253
	m.StepsLeft = a - 1
	aX = Fn8593(m, j)
	b = m.M
	a = m.StepsLeft
	if aX != 0 {
		u = ao
		goto h
	}
	m.StepsLeft = a - 1
	aY = Fn8595(m, j)
	b = m.M
	a = m.StepsLeft
	if aY|base.B2i32(j == 0) != 0 {
		u = ao
		goto h
	}
	if 0 <= base.I32_extend8_s(j) {
		goto aj
	}
	ap = -1
ak:
	u = ap
h:
	C = u & 255
	if 251 < uint32(C) {
		goto a
	}
	aq = K<<8 | G<<14
	if H == base.B2i32(aq&64512 != 56320) {
		goto a
	}
	ar = 2
	as = (aq | al<<(uint(ar)%32) | int32(uint32(C)>>4)) & 65535
	I = (H ^ -1) & base.B2i32(55295 < uint32(as)) & base.B2i32(uint32(as) < 56320)
	at = d + ar
	if o == at {
		goto al
	}
	au = d + 3
	k = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	av = k - 65
	if uint32(av&255) < 26 {
		v = av
		goto i
	}
	if uint32((k-97)&255) <= 25 {
		goto am
	}
	if uint32((k-48)&255) <= 9 {
		goto an
	}
	switch k - 43 {
	case 0:
		v = 62
		goto i
	default:
	case 2:
		goto ao
	case 4:
		goto ap
	}
	aw = 253
	m.StepsLeft = a - 1
	aZ = Fn8593(m, k)
	b = m.M
	a = m.StepsLeft
	if aZ != 0 {
		v = aw
		goto i
	}
	m.StepsLeft = a - 1
	a0 = Fn8595(m, k)
	b = m.M
	a = m.StepsLeft
	if a0|base.B2i32(k == 0) != 0 {
		v = aw
		goto i
	}
	if 0 <= base.I32_extend8_s(k) {
		goto aq
	}
	ax = -1
ar:
	v = ax
i:
	L = v & 255
	if 252 <= uint32(L) {
		goto as
	}
	if au == o {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d+3))))
	ay = l - 65
	if uint32(ay&255) < 26 {
		w = ay
		goto j
	}
	if uint32((l-97)&255) <= 25 {
		goto at
	}
	if uint32((l-48)&255) <= 9 {
		goto au
	}
	switch l - 43 {
	case 0:
		w = 62
		goto j
	default:
	case 2:
		goto av
	case 4:
		goto aw
	}
	az = 253
	m.StepsLeft = a - 1
	a1 = Fn8593(m, l)
	b = m.M
	a = m.StepsLeft
	if a1 != 0 {
		w = az
		goto j
	}
	m.StepsLeft = a - 1
	a2 = Fn8595(m, l)
	b = m.M
	a = m.StepsLeft
	if a2|base.B2i32(l == 0) != 0 {
		w = az
		goto j
	}
	if 0 <= base.I32_extend8_s(l) {
		goto ax
	}
	aA = -1
ay:
	w = aA
j:
	aB = w & 255
	if 251 < uint32(aB) {
		goto a
	}
	aC = L<<6 | C<<12
	if I == base.B2i32(aC&64512 != 56320) {
		y = 0
		goto b
	}
	aD = (aB | aC) & 65535
	z = d + 4
	e = (I ^ -1) & base.B2i32(55295 < uint32(aD)) & base.B2i32(uint32(aD) < 56320)
	A = 1
	goto l
y:
	p = c - 71
	goto c
z:
	p = c + 4
	goto c
A:
	p = 252
	goto c
B:
	p = 63
	goto c
C:
	U = -2
	goto D
E:
	F = 0
	if (e|base.B2i32(253 < uint32(E)))&1 == F {
		z = J
		e = F
		A = F
		goto l
	}
	y = F
	goto b
F:
	q = f - 71
	goto d
G:
	q = f + 4
	goto d
H:
	q = 252
	goto d
I:
	q = 63
	goto d
J:
	X = -2
	goto K
L:
	r = g - 71
	goto e
M:
	r = g + 4
	goto e
N:
	r = 252
	goto e
O:
	r = 63
	goto e
P:
	ac = -2
	goto Q
R:
	y = base.B2i32(H|G&3 == 0)
	goto b
S:
	s = h - 71
	goto f
T:
	s = h + 4
	goto f
U:
	s = 252
	goto f
V:
	s = 63
	goto f
W:
	ah = -2
	goto X
Y:
	B = 0
	if H|(base.B2i32(G&3 != B)|base.B2i32(253 < uint32(K))) == B {
		z = d
		e = B
		A = B
		goto l
	}
	y = B
	goto b
Z:
	t = i - 71
	goto g
aa:
	t = i + 4
	goto g
ab:
	t = 252
	goto g
ac:
	t = 63
	goto g
ad:
	ak = -2
	goto ae
af:
	u = j - 71
	goto h
ag:
	u = j + 4
	goto h
ah:
	u = 252
	goto h
ai:
	u = 63
	goto h
aj:
	ap = -2
	goto ak
al:
	y = base.B2i32(I|C&15 == 0)
	goto b
am:
	v = k - 71
	goto i
an:
	v = k + 4
	goto i
ao:
	v = 252
	goto i
ap:
	v = 63
	goto i
aq:
	ax = -2
	goto ar
as:
	D = 0
	if I|(base.B2i32(C&15 != D)|base.B2i32(253 < uint32(L))) == D {
		z = au
		e = D
		A = D
		goto l
	}
	y = D
	goto b
at:
	w = l - 71
	goto j
au:
	w = l + 4
	goto j
av:
	w = 252
	goto j
aw:
	w = 63
	goto j
ax:
	aA = -2
	goto ay
s:
	N = d - 3
	if o == N {
		goto az
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	aE = n - 65
	if uint32(aE&255) < 26 {
		x = aE
		goto k
	}
	if uint32((n-97)&255) <= 25 {
		goto aA
	}
	if uint32((n-48)&255) <= 9 {
		goto aB
	}
	switch n - 43 {
	case 0:
		x = 62
		goto k
	default:
	case 2:
		goto aC
	case 4:
		goto aD
	}
	aF = 253
	m.StepsLeft = a - 1
	a3 = Fn8593(m, n)
	b = m.M
	a = m.StepsLeft
	if a3 != 0 {
		x = aF
		goto k
	}
	m.StepsLeft = a - 1
	a4 = Fn8595(m, n)
	b = m.M
	a = m.StepsLeft
	if a4|base.B2i32(n == 0) != 0 {
		x = aF
		goto k
	}
	if 0 <= base.I32_extend8_s(n) {
		goto aE
	}
	aG = -1
aF:
	x = aG
k:
	aH = x & 255
	if aH == 252 {
		goto aG
	}
	if uint32(aH) <= 252 {
		z = N
		A = 1
		goto l
	}
	goto a
az:
	y = e ^ 1
	goto b
aA:
	x = n - 71
	goto k
aB:
	x = n + 4
	goto k
aC:
	x = 252
	goto k
aD:
	x = 63
	goto k
aE:
	aG = -2
	goto aF
aG:
	O = d - 2
	P = e
	goto o
t:
	aI = 1
	goto u
n:
	aM = 1
	goto x
v:
	aK = base.B2i32(uint32(aJ) <= 31)
	goto w
}
func Fn8716(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ae, c, D, E, af, F, h, ag, G, H, ah, ai, I, J, K int32
	var L, aj, ak, e, al, am, f, an, ao, d, ap, aq, ar, as, at, au int32
	var g, av, N, O, P, j, k, l, n, aw, ax, Q, R, o, p, S int32
	var T, U, q, r, s, t, ay, az, V, W, u, X, aA, v, w, Y int32
	var Z, x, y, z, A, aB, aC, aa, ab, B, ac, aD, ad, i, aE int32
	C = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(D) {
		goto k
	}
	if D == 0 {
		goto c
	}
	h = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ag - 1 {
	case 0:
		goto c
	default:
	case 3:
		goto l
	case 5:
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	ah = Fn703(m, h, c+12, c+8, H)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto n
	}
	I = 9
	J = h
	K = H
	L = 29
o:
	m.StepsLeft = b - 1
	Fn672(m, I, K, 0, L, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, _consts[103])) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
d:
	if base.B2i32(i&2095104 != 55296)&base.B2i32(uint32(i) <= 1114111) == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	*(*int32)(unsafe.Add(a, _consts[103])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	i = ad
	goto d
e:
	if g == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N != 4 {
		v = g
		w = N
		goto f
	}
	O = g + 16
	P = 8550114
	if O == P {
		goto s
	}
	j = O
	k = P
	l = 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto u
	}
	n = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[26]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[26]))))
	if Q == R {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = Q - R
g:
	if o == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S != 4 {
		v = p
		w = S
		goto f
	}
	T = p + 16
	U = 8523269
	if T == U {
		goto w
	}
	q = T
	r = U
	s = 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto y
	}
	t = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[26]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[26]))))
	if V == W {
		q = q + t
		r = r + t
		s = s - t
		goto x
	}
	u = V - W
h:
	if u == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = X
	w = aA
f:
	if w != 6 {
		goto i
	}
	Y = v + 16
	Z = 8390699
	if Y == Z {
		goto z
	}
	x = Y
	y = Z
	z = 6
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto B
	}
	A = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[26]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))))
	if aa == ab {
		x = x + A
		y = y + A
		z = z - A
		goto A
	}
	B = aa - ab
j:
	if B != 0 {
		goto i
	}
	ac = 3
	*(*int32)(unsafe.Add(a, _consts[103])) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = au
	goto e
c:
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	switch ak {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 3:
		goto E
	}
	at = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	goto a
k:
	E = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		F = 0
		I = E
		J = F
		K = C
		L = F
		goto o
	}
b:
	m.StepsLeft = b
	return
m:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	g = G
	goto e
E:
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ar = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	as = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(as)
	goto a
D:
	m.StepsLeft = b - 1
	f = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1735290732
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
C:
	m.StepsLeft = b - 1
	e = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1701736302
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = av
	goto d
s:
	o = 0
	goto g
u:
	o = 0
	goto g
v:
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
w:
	u = 0
	goto h
y:
	u = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8411689, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
z:
	B = 0
	goto j
B:
	B = 0
	goto j
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8411664, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, X, c, n, y, Y, o, Z, aa, z, A, ab, d, p, B, C int32
	var D, ac, ad, g, q, E, F, G, ae, H, I, r, s, t, u, af int32
	var ag, f, h, i, ah, J, K, L, k, N, ai, v, aj, ak, al, am int32
	var O, an, w, x, ao, ap, aq, ar, as, P, Q, at, au, av, j, aw int32
	var R, ax, S, ay, l, az, aA, aB, T, U, V, aC, aD, aE, W int32
	_, _ = ap, aA
	e = 0
	X = m.G0
	c = X - 608
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto h
	}
	o = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Z == 6 {
		goto i
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn689(m, o, z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto e
	}
	r = 9
	s = o
	t = z
	u = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, r, t, 0, u, s)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	m.G0 = c + 608
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn8721(m, h, 3)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 3
	S = 0
	m.StepsLeft = a - 1
	Fn4504(m, c+80, 27, S, S)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = -108
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 0 {
		goto l
	}
	T = c + 80
	U = 0
	m.StepsLeft = a - 1
	V = Fn8765(m, d, T, U, U, l2, i)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, T)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = V
	aE = *(*int32)(unsafe.Add(b, uint32(V)+4))
	if aE&64 != 0 {
		goto m
	}
	W = 262
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = W
	goto c
o:
	ag = *(*int32)(unsafe.Add(b, uint32(q)))
	f = g
	h = ag
	goto b
h:
	y = 1
	m.StepsLeft = a - 1
	Fn671(m, y, 3)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		r = y
		s = e
		t = e
		u = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	if n == 1 {
		f = e
		h = e
		goto b
	}
	p = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B != 6 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(b, uint32(p)))
	g = ad
g:
	if n != 3 {
		f = g
		h = e
		goto b
	}
	q = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if E == 6 {
		goto o
	}
	if E == 1 {
		f = g
		h = e
		goto b
	}
	F = 3
	m.StepsLeft = a - 1
	G = Fn689(m, q, F)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		f = g
		h = G
		goto b
	}
	H = q
	I = F
q:
	r = 9
	s = H
	t = I
	u = 5
	goto f
i:
	aa = *(*int32)(unsafe.Add(b, uint32(o)))
	d = aa
	goto e
p:
	if B == 1 {
		g = e
		goto g
	}
	C = 2
	m.StepsLeft = a - 1
	D = Fn689(m, p, C)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto g
	}
	H = p
	I = C
	goto q
j:
	*(*int32)(unsafe.Add(b, uint32(c)+604)) = f + 16
	J = 0
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = J
	K = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = K
	L = K
	k = J
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L != 0 {
		goto s
	}
	if k&1 == 0 {
		goto t
	}
	P = c + 24
	Q = 0
	m.StepsLeft = a - 1
	at = Fn8765(m, d, P, Q, Q, l2, i)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, P)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = at
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	aw = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if aw&64 != 0 {
		goto u
	}
	R = 262
v:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = R
	goto c
w:
	ax = *(*int32)(unsafe.Add(b, uint32(c)+72))
	L = ax
	k = 1
	goto r
s:
	N = c + 80
	ai = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	v = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+604, c+72, N, 128, c+76)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if (k|base.B2i32(4 < uint32(v)))&1 == 0 {
		goto x
	}
	if k&1 == 0 {
		goto y
	}
z:
	w = v
	x = c + 80
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	ap = Fn4548(m, c+24, ao, c+8)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = w - 1
	x = x + 4
	goto A
x:
	m.StepsLeft = a - 1
	ak = Fn8765(m, d, 0, N, v, l2, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = ak
	goto d
y:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 3
	am = *(*int32)(unsafe.Add(b, uint32(c)+72))
	O = 0
	m.StepsLeft = a - 1
	Fn4504(m, c+24, am, O, O)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
t:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if ar&64 != 0 {
		j = d
		goto d
	}
	as = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = as + 1
	j = d
	goto d
u:
	R = 6
	goto v
l:
	az = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[107])))
	m.StepsLeft = a - 1
	aA = Fn4550(m, c+80, az, c+24)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = l + 4
	goto k
m:
	W = 6
	goto n
}
func Fn8769(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, c, t, z, aa, u, ab, ac, A, B, ad, l, n, ae, af int32
	var C, D, ag, ah, e, f, ai, E, F, G, aj, o, p, q, r, ak int32
	var i, al, am, an, ao, ap, aq, H, ar, I, as, J, K, at, L, N int32
	var O, P, Q, g, au, av, R, S, s, h, v, T, U, aw, w, x int32
	var ax, ay, az, V, aA, aB, aC, W, aD, aE, y, aF, X, j, k, aG int32
	var Y, aH int32
	d = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-4) <= 4294967292 {
		goto k
	}
	u = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto l
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn689(m, u, A)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if B != 0 {
		l = B
		goto f
	}
	o = 9
	p = u
	q = A
	r = 4
e:
	m.StepsLeft = b - 1
	Fn672(m, o, q, 0, r, p)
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
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto m
	}
	R = c + 8
	S = 0
	s = g
	h = S
	v = S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(v) < uint32(T) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = T - h
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if x != 1 {
		goto h
	}
	V = 11556944
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA != V {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aB&2 != 0 {
		y = V
		goto q
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(ay) < 3 {
		goto r
	}
	W = Q
s:
	m.StepsLeft = b - 1
	aD = Fn8751(m, l+16, aC, g, x, W&1, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = aD
q:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	j = Fn10596(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Y = k + 16
	if j != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(j+Y))) = uint8(aH)
	goto b
i:
	as = *(*int32)(unsafe.Add(a, _consts[109]))
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	K = Fn4981(m, J, 4, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = J << 2
	if L != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	O = N
	P = 1
	Q = I
	goto g
c:
	if f != 0 {
		goto y
	}
	if e == 0 {
		I = i
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ap = Fn8715(m, e+16, ao, c+12, c+8, 0, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	H = 1
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = ar
	P = H
	Q = i
	goto g
A:
	i = base.B2i32(G != 0)
	goto c
B:
	i = 0
	goto c
k:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		o = z
		p = d
		q = d
		r = d
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	if t == 1 {
		I = d
		goto i
	}
	n = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ae - 1 {
	case 0:
		e = d
		f = d
		goto d
	default:
	case 5:
		goto C
	case 6:
		goto D
	}
	C = 2
	m.StepsLeft = b - 1
	D = Fn689(m, n, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D != 0 {
		e = D
		f = d
		goto d
	}
	o = 9
	p = n
	q = C
	r = 27
	goto e
l:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	l = ac
	goto f
d:
	if t != 3 {
		i = d
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ai - 2 {
	case 0:
		goto B
	case 1:
		i = 1
		goto c
	default:
	}
	E = 3
	F = l0 + 80
	m.StepsLeft = b - 1
	G = Fn693(m, F, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if G != 2 {
		goto A
	}
	o = 9
	p = F
	q = E
	r = 2
	goto e
C:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	e = ah
	f = d
	goto d
D:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	e = d
	f = af
	goto d
y:
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	am = Fn8714(m, f, c+12, c+8, 2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	H = base.B2i32(al != f)
	goto z
w:
	base.MemoryCopy(m, K, as, L)
	goto x
m:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528882, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if aw <= 8 {
		goto E
	}
	if h == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s-h<<2))) = U
	w = h
j:
	s = s + 4
	h = w
	v = v + 1
	goto n
E:
	w = h + 1
	goto j
F:
	w = 0
	goto j
p:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	W = az
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	base.MemoryCopy(m, Y, X, j)
	goto v
}
func Fn9053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, K, L, f, q, N, r, O, k, P, Q, R, s, S int32
	var T, U, t, u, V, l, W, v, X, n, Y, w, Z, x, aa, ab int32
	var ac, ad, g, y, ae, z, af, A, ag, c, B, C, e, ah, h, ai int32
	var D, aj, ak, al, o, am, E, i, j, an, F, ao, ap, aq, ar, as int32
	var at, G, au, H, p int32
	_, _ = Q, ac
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2999(m, J, 13, d+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if L == 3 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if t != 0 {
		l = t
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = u
	l = u
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	n = Fn3160(m, W+v, X+v, l1|8, 0, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if n != 0 {
		goto j
	}
	x = 0
k:
	if x == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+84))
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = ag | 128
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < 2 {
		goto e
	}
	C = c + 16
	e = B - 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if ah != 47 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if e != 0 {
		goto m
	}
n:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(aj)
	o = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(am)+96))
	m.StepsLeft = b - 1
	i = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	F = j + 16
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 92
	as = 8748
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 265
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aq
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	m.StepsLeft = b - 1
	G = Fn4501(m, at+44, 8550436, 14)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto q
	}
	H = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = H
	p = 0
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	Q = Fn527(m, P, k, 8451276, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = -1
	goto g
s:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	T = Fn85(m, s, 8403716, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto d
j:
	x = Z
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ae - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto c
	}
	if y&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = A
	p = -1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	ac = Fn527(m, ab, 0, 8707352, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		o = c
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	o = c
	goto f
m:
	base.MemoryCopy(m, D, C, e)
	goto n
o:
	base.MemoryCopy(m, F, E, i)
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = au
	goto r
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, au, c, n, t, u, j, I, av, aw, ax, d, f, ay, J, K int32
	var L, az, N, O, aA, aB, P, aC, Q, aD, v, w, x, aE, R, S int32
	var q, C, aF, aG, aH, aI, aJ, T, U, y, V, W, X, aK, Y, Z int32
	var aL, o, g, h, aa, ab, z, aM, ac, ad, ae, aN, af, r, D, E int32
	var ag, ah, ai, F, aj, ak, al, aO, aP, aQ, A, aR, aS, aT, aU, p int32
	var am, aV, aW, aX, s, i, aY, an, aZ, ao, a0, a1, a2, a3, ap, aq int32
	var G, ar, a4, a5, a6, a7, a8, a9, e, B, ba, bb, bc, bd, be, as int32
	var bf, bg, at, bh, k int32
	var l, bi, bj, bk, bl, bm, bn, bo int64
	_ = aE
	H = 0
	au = m.G0
	c = au - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = l3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+166)) = l
	n = -1
	t = c + 236
	u = c + 232
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	switch I - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 91 {
		goto p
	}
	if uint32(f) <= 236 {
		goto q
	}
	if uint32(f) <= 240 {
		goto r
	}
	if uint32(f) < 244 {
		goto s
	}
	N = 7
	O = 8470250
	if f != 244 {
		g = N
		h = O
		goto a
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= aA {
		g = N
		h = O
		goto a
	}
j:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= aK {
		goto c
	}
	Y = 2
t:
	Z = Y + d
	aL = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	if -64 <= aL {
		goto c
	}
	o = Z + 1
f:
	d = o + 1
	goto e
d:
	m.G0 = c + 256
	m.StepsLeft = b
	return k
u:
	if 1 < uint32(g) {
		k = n
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+232))
	z = 0
	if ab == z {
		r = z
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ac = base.B2i32(aM == 47)
	ad = ab - ac
	if uint32(ad) < 5 {
		r = z
		goto g
	}
	ae = aa + ac
	m.StepsLeft = b - 1
	aN = Fn10583(m, ae, 8476369, 5)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		r = z
		goto g
	}
	if ad == 5 {
		r = 1
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	r = base.B2i32(af == 47) | base.B2i32(af == 92)
g:
	if r != 0 {
		k = n
		goto d
	}
	if 8 <= uint32(l2) {
		goto v
	}
w:
	m.StepsLeft = b - 1
	al = Fn1421(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if al == 0 {
		goto x
	}
	A = al
y:
	m.StepsLeft = b - 1
	aR = Fn1424(m, A)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		p = A
		goto k
	}
	at = A
z:
	m.StepsLeft = b - 1
	Fn4930(m, at)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	k = n
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	goto u
o:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw != 46 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ax != 46 {
		goto h
	}
	g = 3
	h = 8566752
	goto a
n:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if av != 46 {
		goto h
	}
	g = 4
	h = 8566724
	goto a
A:
	g = 7
	h = 8470250
	goto a
c:
	goto A
i:
	Y = 1
	goto t
B:
	T = 4
	U = 8566724
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if y == 0 {
		g = T
		h = U
		goto a
	}
	if uint32(y) < 46 {
		d = q
		goto e
	}
	if y != 46 {
		goto C
	}
	V = 3
	W = 8566752
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if X == 47 {
		g = V
		h = W
		goto a
	}
	if X != 0 {
		d = q
		goto e
	}
	g = V
	h = W
	goto a
s:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aJ {
		goto c
	}
	goto j
D:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((aI+112)&255) {
		goto c
	}
	goto j
E:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= aH {
		goto c
	}
	goto i
l:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aG {
		goto c
	}
	goto i
F:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= aF {
		goto c
	}
	o = d + 1
	goto f
G:
	q = d + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(C) < 46 {
		d = q
		goto e
	}
	if C == 46 {
		goto B
	}
	if 48 <= uint32(C) {
		d = q
		goto e
	}
	g = 2
	h = 8519996
	goto a
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aB == 47 {
		goto I
	}
	v = j
	w = I
J:
	x = 1
	aE = base.B2i32(d+x+(v^-1) == w)
	if d+x+(v^-1) == w {
		goto K
	}
	R = 7
L:
	if d+x+(v^-1) == w {
		goto M
	}
	S = 8470250
N:
	g = R
	h = S
	goto a
p:
	if uint32(f) <= 41 {
		goto O
	}
	if uint32(f) <= 47 {
		goto P
	}
	if f != 63 {
		o = d
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ay == 47 {
		goto Q
	}
	K = j
R:
	*(*int32)(unsafe.Add(a, uint32(u))) = d + 1 + (K ^ -1)
	L = 0
	g = L
	h = L
	goto a
O:
	if uint32(f) <= 12 {
		goto S
	}
	if uint32(f) < 26 {
		goto c
	}
	o = d
	goto f
S:
	if f == 0 {
		goto H
	}
	goto c
P:
	if f == 47 {
		goto G
	}
	if f != 42 {
		o = d
		goto f
	}
	g = 6
	h = 8475931
	goto a
Q:
	J = j + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	K = J
	goto R
q:
	if uint32(f) <= 193 {
		goto T
	}
	if uint32(f) < 224 {
		goto F
	}
	if f != 224 {
		goto l
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if az&224 != 160 {
		goto c
	}
	goto i
T:
	if f == 92 {
		goto U
	}
	if base.I32_extend8_s(f) < 0 {
		goto c
	}
	o = d
	goto f
U:
	g = 5
	h = 8519985
	goto a
r:
	switch f - 237 {
	case 0:
		goto E
	default:
		goto l
	case 3:
		goto D
	}
I:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = j + P
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = aC - P
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	v = aD
	w = Q
	goto J
K:
	R = x
	goto L
M:
	S = 0
	goto N
C:
	if 48 <= uint32(y) {
		d = q
		goto e
	}
	g = T
	h = U
	goto a
k:
	am = 0
	m.StepsLeft = b - 1
	aV = Fn3157(m, p, am, c+16, am)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		at = p
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+236))
	s = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	i = Fn4978(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	an = i + 16
	if s != 0 {
		goto V
	}
W:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(s+an))) = uint8(aZ)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ao&16384 != 0 {
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ap = ao
	aq = 17
	G = a3
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	m.StepsLeft = b - 1
	ar = Fn4536(m, l0+36, i, c+240)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if ar != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bd&64 != 0 {
		k = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	as = be - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as == 0 {
		goto m
	}
	k = n
	goto d
aa:
	m.StepsLeft = b - 1
	aT = Fn4988(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	p = aT
	goto k
v:
	D = l1
	E = 8682340
	ag = 7
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ah == ai {
		goto ac
	}
	ak = ah - ai
ad:
	if ak == 0 {
		goto aa
	}
	goto w
ac:
	F = 1
	aj = ag - F
	if aj != 0 {
		D = D + F
		E = E + F
		ag = aj
		goto ab
	}
	ak = 0
	goto ad
b:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	aP = Fn4988(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	A = aP
	goto y
V:
	base.MemoryCopy(m, an, aX, s)
	goto W
m:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	k = n
	goto d
ae:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = i
	m.StepsLeft = b - 1
	a0 = Fn4536(m, l0+124, i, c+240)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = a2
	aq = 25
	G = 0
	goto Y
Z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if a5&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	a8 = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	e = a8
ag:
	*(*int32)(unsafe.Add(a, uint32(ar))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	bi = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = bk
	ba = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i
	bl = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = bm
	bb = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 3
	*(*uint16)(unsafe.Add(a, uint32(e)+106)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = B
	bn = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+166))
	*(*int64)(unsafe.Add(a, uint32(e)+98)) = bo
	k = B
	goto d
af:
	m.StepsLeft = b - 1
	a6 = Fn4928(m, 112)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	e = a6
	goto ag
}
func Fn9452(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, c, n, E, F, G, o, H, I, d, h, J, p, K, L int32
	var N, O, i, j, q, k, f, P, e, Q, R, S, r, T, U, V int32
	var s, W, X, Y, t, Z, aa, ab, u, ac, ad, ae, af, v, ag, ah int32
	var ai, w, aj, ak, al, am, x, an, ao, ap, y, aq, ar, g, z, A int32
	var as, at, au, B, av, C, aw, ax int32
	_, _, _, _, _, _, _, _, _ = K, T, W, Z, ac, ag, aj, an, aq
	l = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(n)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 30
	m.StepsLeft = b - 1
	F = Fn709(m, E, 8718400, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = o - I
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if N == 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch i {
	case 0:
		j = h
		goto d
	case 1:
		goto g
	case 2, 3:
		f = i
		goto h
	default:
	}
	if i != 9021976 {
		goto i
	}
	j = h
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j)+236)))
	if q&64 != 0 {
		goto j
	}
	if q&32 == 0 {
		goto k
	}
	k = 3
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	f = k
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if P == 0 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+168))
	g = R & 15728640
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+236)))
	as = A | 128
	*(*uint16)(unsafe.Add(a, uint32(z)+236)) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	B = Fn9451(m, at, f, au, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(C)+236)))
	ax = aw&65407 | A&128
	*(*uint16)(unsafe.Add(a, uint32(C)+236)) = uint16(ax)
	if B != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[115]))
	p = 0
	m.StepsLeft = b - 1
	K = Fn527(m, J, p, 8424986, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
p:
	if e != 8192 {
		goto q
	}
	if f == 3 {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	x = 0
	m.StepsLeft = b - 1
	an = Fn527(m, am, x, 8516755, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, _consts[115]))
	t = 0
	m.StepsLeft = b - 1
	Z = Fn527(m, Y, t, 8631762, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
g:
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	s = 0
	m.StepsLeft = b - 1
	W = Fn527(m, V, s, 8631835, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	r = 0
	m.StepsLeft = b - 1
	T = Fn527(m, S, r, 8631835, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	j = O
	goto d
j:
	k = 2
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == 0 {
		g = e
		goto c
	}
	if e != 9021976 {
		goto p
	}
	goto n
t:
	ap = *(*int32)(unsafe.Add(a, _consts[115]))
	y = 0
	m.StepsLeft = b - 1
	aq = Fn527(m, ap, y, 8672947, y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	if e != 4096 {
		goto t
	}
	if f == 3 {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ae != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[115]))
	v = 0
	m.StepsLeft = b - 1
	ag = Fn527(m, af, v, 8516613, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	ab = *(*int32)(unsafe.Add(a, _consts[115]))
	u = 0
	m.StepsLeft = b - 1
	ac = Fn527(m, ab, u, 8493720, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	g = 1048576
	goto c
r:
	ai = *(*int32)(unsafe.Add(a, _consts[115]))
	w = 0
	m.StepsLeft = b - 1
	aj = Fn527(m, ai, w, 8493816, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
s:
	g = 2097152
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, i, d, x, y, e, z, A, B, C, k, D, E, F int32
	var G, H, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, ae, o, af, p, q, ag, r int32
	var s, ah, ai, aj, ak, al, am, an, ao, ap, t, aq, ar, as, at, f int32
	var u, au, av, aw, v, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, j, aK, aL, g int32
	var aM int64
	_, _, _, _, _, _, _, _, _ = D, G, O, V, ac, aq, av, aC, aK
	h = 0
	w = m.G0
	b = w - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if l3 <= h {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	if x&128 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	e = Fn9367(m, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = c - 1
	G = Fn3139(m, e, F, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn3126(m, e, b+96, 30)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 30 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	if Q&8 != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	if s != ah {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+110))
	if ai != aj {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+118))
	if ak != al {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+114))
	if am == an {
		goto k
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + t
	m.StepsLeft = c - 1
	aq = Fn4445(m, l2, 0, 8687056, b+32)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	g = -1
e:
	m.G0 = b + 128
	m.StepsLeft = c
	return g
b:
	if l3 == 1 {
		g = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	av = Fn3139(m, i, au, 0)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = c - 1
	az = Fn2827(m, b+96, i, ay)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	aC = Fn3139(m, i, aB, 0)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE^l1 != -1 {
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	aG = aF | 1
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(aG)
	g = 0
	goto e
a:
	m.StepsLeft = c
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+48))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + k
	*(*int32)(unsafe.Add(a, uint32(b))) = B + k
	m.StepsLeft = c - 1
	D = Fn4445(m, l2, 0, 8713862, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+48))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + l
	m.StepsLeft = c - 1
	O = Fn4445(m, l2, 0, 8702017, b - -64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
i:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+60))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	m.StepsLeft = c - 1
	V = Fn3139(m, e, R+(S+(T+U))+30, 0)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	X = Fn3126(m, e, b+80, 16)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 16 {
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ae == 75 {
		goto m
	}
	o = 0
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if af == 80 {
		goto o
	}
	p = 0
p:
	q = b + 80 + p
	aM = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = aM
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+118)) = ag
	goto j
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+48))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + n
	m.StepsLeft = c - 1
	ac = Fn4445(m, l2, 0, 8701912, b+48)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
m:
	o = 4
	goto n
o:
	p = o
	goto p
k:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f = as + (s + at) + 30
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(u == 0)|base.B2i32(f == u) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto b
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + j
	m.StepsLeft = c - 1
	aK = Fn4445(m, l2, 0, 8702203, b+j)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = v
	goto e
}
func Fn9831(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ao, i, J, K, ap, q, L, N, O, aq, ar, r, P, Q, R int32
	var s, t, u, v, as, at, c, w, j, S, au, av, T, aw, f, x int32
	var ax, ay, az, aA, k, g, aB, U, V, y, z, W, X, aC, aD, Y int32
	var l, Z, n, aa, aE, h, aF, aG, ab, aH, ac, aI, A, ad, d, ae int32
	var af, aJ, aK, aL, aM, ag, B, e, ah, aN, aO, C, D, ai, aP, E int32
	var F, aj, aQ, aR, G, H, ak, aS, al, o, aT, I, aU, aV, aW, am int32
	var aX, aY, aZ, a0, a1, a2, an int32
	_, _ = az, a0
	p = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-3) <= 4294967293 {
		goto n
	}
	q = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ar
f:
	P = 0
	if J == 1 {
		c = P
		goto d
	}
	Q = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 8 {
		goto p
	}
	if R == 1 {
		c = P
		goto d
	}
	s = 9
	t = Q
	u = 2
	v = 19
g:
	m.StepsLeft = b - 1
	Fn672(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if j == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	x = 0
	if base.B2i32(f == x)|base.B2i32(c == x) == x {
		goto r
	}
	d = f
s:
	if c != 0 {
		goto t
	}
	ae = w - 12
u:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aK = Fn9829(m, i+12, r)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == -1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = aM & 7
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = 0
	if ag&1|base.B2i32(B == e) != 0 {
		goto h
	}
	if base.B2i32(e == 0)|base.B2i32(3 < uint32(ag)) != 0 {
		C = ah
		goto i
	}
	m.StepsLeft = b - 1
	aN = Fn4717(m, e, B)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aO = Fn4717(m, B, e)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		C = ah
		goto i
	}
h:
	C = 1
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 0 {
		goto w
	}
	ai = int32(uint32(D)>>10) & 7
	if ai != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D&7<<2)+uint32(_consts[119])))
	E = aP
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = 0
	if E&1|base.B2i32(F == e) != 0 {
		goto j
	}
	if base.B2i32(e == 0)|base.B2i32(3 < uint32(E)) != 0 {
		G = aj
		goto k
	}
	m.StepsLeft = b - 1
	aQ = Fn4717(m, e, F)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aR = Fn4717(m, F, e)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		G = aj
		goto k
	}
j:
	G = 1
k:
	if G == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&512 != 0 {
		goto A
	}
	al = 0
	if base.B2i32(H&128 == al)|base.B2i32(c == al) != 0 {
		goto c
	}
	o = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	I = o + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if aU == 0 {
		goto C
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if aY&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = at
	goto d
n:
	K = 1
	m.StepsLeft = b - 1
	Fn671(m, K, 2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		s = K
		t = p
		u = p
		v = 0
		goto g
	}
b:
	m.StepsLeft = b
	return
o:
	N = 1
	if L == N {
		r = p
		goto f
	}
	m.StepsLeft = b - 1
	O = Fn689(m, q, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if O != 0 {
		r = O
		goto f
	}
	s = 9
	t = q
	u = N
	v = 5
	goto g
q:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	if S != 0 {
		goto D
	}
E:
	T = 0
	m.StepsLeft = b - 1
	Fn4470(m, T, 8425164, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
D:
	au = *(*int32)(unsafe.Add(a, uint32(S)+16))
	av = *(*int32)(unsafe.Add(a, _consts[120]))
	if au == av {
		goto a
	}
	goto E
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if a2 != 0 {
		goto F
	}
	an = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
	goto a
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	a0 = Fn506(m, aZ, 8496625, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
r:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ax&16 != 0 {
		goto I
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k != g {
		goto J
	}
	h = f
K:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w-12)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG == ab {
		A = h
		goto m
	}
	if h != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	ac = Fn4503(m, ab+88, aF)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = aI
m:
	ad = A
O:
	d = ad
	goto s
I:
	ay = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	az = Fn506(m, ay, 8450958, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
J:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aB&1 != 0 {
		goto P
	}
	Y = k
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(l == g)
	if l == g {
		n = Z
		goto e
	}
	if l != 0 {
		Y = l
		goto Q
	}
	n = Z
e:
	aa = n
R:
	if aa == 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	h = aE
	goto K
P:
	U = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if U == 0 {
		goto S
	}
	V = U + 1
	y = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = V - 1
	W = 0
	X = base.B2i32(z != W)
	if z == W {
		n = X
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+y)))
	if aD != g {
		V = z
		y = y + 4
		goto T
	}
	n = X
	goto e
S:
	aa = 0
	goto R
L:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&4 != 0 {
		A = h
		goto m
	}
	goto M
N:
	ad = 0
	goto O
t:
	ae = c + 16
	goto u
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aJ&32 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
w:
	if D&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
x:
	E = ai
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ak != 0 {
		goto U
	}
	if H&128 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
U:
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
C:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aV) < 1073741824 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if aW&4 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn4378(m, o)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if am != 0 {
		o = am
		goto B
	}
	goto a
F:
	an = 3
	goto G
}
func Fn10036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, i, L, g, t, u, o, N, v, p, O, d int32
	var w, P, Q, x, R, y, h, S, q, z, A, T, B, U, V, W int32
	var X, e, Y, Z, aa, ab, C, ac, ad, j, ae, af, k, ag, D, ah int32
	var ai, aj, E, r, s, ak, al, f, am, an, l, ao, ap, aq, F, ar int32
	var G, as, n, at, au, av, aw, ax, ay, az, aA int32
	_ = av
	H = m.G0
	c = H - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	J = Fn709(m, I, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(i-44)))
	if L == 3 {
		goto b
	}
	g = i - 72
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		goto f
	}
g:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8576524, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = o
h:
	m.StepsLeft = b - 1
	p = Fn10029(m, g, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	d = i - 60
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 0 {
		goto i
	}
	y = w
j:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	m.StepsLeft = b - 1
	h = Fn5464(m, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	q = h
	z = -1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + 1
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != 0 {
		q = q + 4
		z = A
		goto l
	}
	B = A
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = h
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = B
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = Fn5609(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
o:
	if e == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ad - 1 {
	case 0:
		goto q
	case 1:
		j = 8509085
		goto c
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	j = 8590539
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8590100, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		v = u
		goto h
	}
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(i-68)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	x = Fn5544(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = x
	goto j
k:
	B = 0
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = C
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
u:
	m.StepsLeft = b - 1
	Fn5523(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
s:
	j = 8526555
	goto c
r:
	j = 8474733
	goto c
e:
	m.StepsLeft = b - 1
	Fn5523(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
t:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	D = Fn4508(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	m.StepsLeft = b - 1
	ai = Fn4515(m, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	E = 0
	r = E
	s = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak <= r {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = *(*int32)(unsafe.Add(a, uint32(al+s)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch am - 1 {
	case 0, 6, 7:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
z:
	r = r + 1
	s = s + 4
	goto v
d:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	av = Fn4551(m, au, c+32)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[121]))
	if ax != 0 {
		goto e
	}
	goto z
w:
	n = 0
	m.StepsLeft = b - 1
	Fn10037(m, g, f, c+32, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if F != 0 {
		goto A
	}
	G = 0
B:
	m.StepsLeft = b - 1
	Fn10038(m, g, ap, c+32, 3, aq, G, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = 0
	m.StepsLeft = b - 1
	Fn10037(m, g, an, c+32, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
A:
	ar = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = ar
	goto B
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, c, J, K, L, s, N, t, O, u, P, Q, R, S, T int32
	var U, l, v, w, V, d, W, x, y, X, Y, Z, f, h, n, z int32
	var aa, ab, A, o, ac, B, ad, ae, af, ag, e, ah, C, p, ai, D int32
	var aj, E, ak, F, al, i, j, am, an, ao, ap, aq, q, ar, as, at int32
	var au, av, aw, ax, r, ay, az, aA, aB, aC, G, aD, H, aE int32
	var k int64
	_, _, _, _, _ = ah, ai, aj, ak, al
	g = 0
	I = m.G0
	c = I - 4160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 4148
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 4156
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4144
	m.StepsLeft = b - 1
	K = Fn709(m, J, 8513326, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 8 {
		goto f
	}
	u = g
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if P == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	m.StepsLeft = b - 1
	S = Fn10227(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if base.B2i32(v == l)|base.B2i32(w < l) != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	d = m.T0[V].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	m.StepsLeft = b - 1
	y = Fn5124(m, v, w, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if y != 0 {
		f = d
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
	H = 0
	m.StepsLeft = b - 1
	Fn10345(m, H, 2, 8610059, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = N - 16
	m.StepsLeft = b - 1
	Fn10207(m, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = t
	goto g
h:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528769, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	h = c + 32
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	if h == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(aa+1) {
		goto o
	}
	m.StepsLeft = b - 1
	ab = Fn10590(m, h, n)
	a = m.M
	b = m.StepsLeft
	A = ab
p:
	o = A
d:
	if o != 0 {
		goto q
	}
	e = l
r:
	ah = 12717888
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	p = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = p
	ai = 12717876
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = p
	aj = 12717892
	E = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = p
	ak = 12717896
	F = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	al = 12717884
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	m.StepsLeft = b - 1
	j = Fn5770(m, f, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	m.StepsLeft = b - 1
	ap = Fn5803(m, j, e, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	if s != 8 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	r = u
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[80])) = C
	*(*int32)(unsafe.Add(a, _consts[81])) = D
	*(*int32)(unsafe.Add(a, _consts[82])) = E
	*(*int32)(unsafe.Add(a, _consts[83])) = F
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	if i == 0 {
		goto w
	}
x:
	goto b
n:
	m.StepsLeft = b - 1
	z = Fn10592(m, n)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = z
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
	o = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	o = 0
	goto d
q:
	m.StepsLeft = b - 1
	ac = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	B = ac + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	if ad != 47 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	af = Fn5172(m, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = af
	goto r
y:
	ae = 47
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(ae)
	goto z
e:
	*(*int32)(unsafe.Add(a, _consts[80])) = C
	*(*int32)(unsafe.Add(a, _consts[81])) = D
	*(*int32)(unsafe.Add(a, _consts[82])) = E
	*(*int32)(unsafe.Add(a, _consts[83])) = F
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	if i == 0 {
		goto A
	}
B:
	if e != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn5265(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto l
s:
	q = 0
	m.StepsLeft = b - 1
	ar = Fn719(m, l1, l2, q, q, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = ax - 16
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5265(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5778(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	goto x
A:
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	goto B
C:
	aA = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
m:
	G = 0
	m.StepsLeft = b - 1
	Fn4470(m, G, 8610059, G)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, h, d, K, o, L, N, j, O, p, P, e, Q, R, S int32
	var i, T, U, f, V, W, q, X, Y, g, Z, aa, ab, ac, ad, ae int32
	var af, ag, r, ah, ai, s, aj, k, ak, al, am, t, u, an, ao, v int32
	var ap, aq, w, x, ar, as, y, at, au, z, av, A, aw, ax, ay, az int32
	var aA, B, C, aB, aC, D, aD, aE, aF, l, E, aG, F, G, aH, aI int32
	var H, aJ, aK, I, aL, c int32
	_, _, _, _ = Q, V, Z, ae
	n = 0
	J = m.G0
	h = J - 48
	m.G0 = h
	d = -1
	if base.B2i32(l0 == n)|base.B2i32(l1 == n) != 0 {
		c = d
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
f:
	if j == 0 {
		goto c
	}
	if j == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	p = O
h:
	if p == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 8761111
	e = 0
	m.StepsLeft = b - 1
	Q = Fn5494(m, e, e, e, P, e, 25, 1, 3, e, e, e, e, e, 8461360, h+32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = d
b:
	m.G0 = h + 48
	m.StepsLeft = b
	return c
c:
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	i = m.T0[S].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 7
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ae = Fn5323(m, ad, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn5291(m, ag, 8722844)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if r < 0 {
		c = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn5291(m, ai, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if s < 0 {
		c = d
		goto b
	}
	k = s + r
	if l2 != 0 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 0 {
		goto m
	}
	B = 8724185
n:
	m.StepsLeft = b - 1
	C = Fn5260(m, az, 1, B)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if C < 0 {
		c = d
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	D = Fn5291(m, aC, 8722596)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if D < 0 {
		c = d
		goto b
	}
	E = k + C + D
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l0 + 28
	m.StepsLeft = b - 1
	G = Fn5260(m, aG, 1, F)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if G < 0 {
		c = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	H = Fn5291(m, aI, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H < 0 {
		c = d
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	I = Fn5260(m, aK, 1, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if I < 0 {
		c = d
		goto b
	}
	c = E + G + H + I
	goto b
e:
	j = 0
	goto f
g:
	p = 0
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h))) = 8760285
	f = 0
	m.StepsLeft = b - 1
	V = Fn5494(m, f, f, f, U, f, 25, 2, 3, f, f, f, f, f, 8461360, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8760285
	g = 0
	m.StepsLeft = b - 1
	Z = Fn5494(m, g, g, g, Y, g, 25, 2, 3, g, g, g, g, g, 8461360, h+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = d
	goto b
d:
	if l < 0 {
		c = d
		goto b
	}
	E = k + u + v + x + y + z + l
	goto o
p:
	m.StepsLeft = b - 1
	aE = Fn5260(m, A, 1, 8724185)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = aE
	goto d
k:
	if l3 == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am != 0 {
		goto r
	}
	t = 8724185
s:
	m.StepsLeft = b - 1
	u = Fn5260(m, al, 1, t)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if u < 0 {
		c = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn5291(m, ao, 8723009)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v < 0 {
		c = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = l0 + 28
	m.StepsLeft = b - 1
	x = Fn5260(m, aq, 1, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x < 0 {
		c = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn5291(m, as, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if y < 0 {
		c = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn5260(m, au, 1, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if z < 0 {
		c = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn5291(m, A, 8724157)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = ax
	goto d
q:
	m.StepsLeft = b - 1
	Fn10251(m, l0, 1, 8761323)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = d
	goto b
r:
	t = 8761975
	goto s
l:
	c = k
	goto b
m:
	B = 8761975
	goto n
}
func Fn10440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, s, az, aA, bX, aB, aC, c, aD, N, x, bY, aE, aF, aG, O int32
	var bZ, P, b0, d, e, b1, aH, aI, aJ, Q, aK, aL, aM, R, aN, S int32
	var aO, T, aP, aQ, i, n, y, aR, aS, aT, U, aU, aV, V, z, aW int32
	var W, A, B, X, aX, aY, aZ, a0, b2, h, b3, a1, a2, a3, Y, a4 int32
	var a5, a6, Z, a7, aa, a8, ab, a9, ba, j, o, C, bb, bc, bd, ac int32
	var be, bf, ad, D, bg, ae, E, F, af, bh, bi, bj, bk, ag, bl, p int32
	var b4, bm, b5, t, u, ah, bn, G, k, bo, ai, aj, ak, bp, bq, br int32
	var al, bs, am, H, b6, bt, bu, b7, bv, bw, b8, v, q, bx, by, an int32
	var bz, bA, ao, b9, bB, ca, ap, cb, cc, aq, cd, f, g, ce, bC, bD int32
	var bE, ar, bF, bG, bH, as, bI, at, bJ, au, bK, bL, l, r, I, bM int32
	var bN, bO, av, bP, bQ, aw, J, bR, ax, K, L, ay, bS, bT, bU, bV int32
	var w int32
	bW = m.G0
	s = bW - 16
	m.G0 = s
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch az - 46 {
	case 0:
		goto q
	case 1:
		ag = l0
		goto h
	default:
	}
	if az != 0 {
		c = l0
		goto j
	}
k:
	aC = *(*int32)(unsafe.Add(a, _consts[76]))
	if aC != 0 {
		ag = aC
		goto h
	}
r:
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
	w = -1
d:
	m.G0 = s + 16
	m.StepsLeft = b
	return w
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	ca = Fn10596(m, bB)
	a = m.M
	b = m.StepsLeft
	ap = ca + 1
	if uint32(ap) <= uint32(b9) {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aq = Fn10610(m, cc, ap)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = cd
	g = aq
w:
	if (f^g)&3 != 0 {
		goto x
	}
	if f&3 == 0 {
		l = f
		r = g
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bC)
	if bC == 0 {
		goto a
	}
	bD = 1
	bE = g + bD
	ar = f + bD
	if ar&3 == 0 {
		goto y
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	if bF == 0 {
		goto a
	}
	bG = 2
	bH = g + bG
	as = f + bG
	if as&3 == 0 {
		goto z
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bI)
	if bI == 0 {
		goto a
	}
	at = 3
	bJ = g + at
	au = f + at
	if au&at == 0 {
		goto A
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(bK)
	if bK == 0 {
		goto a
	}
	bL = 4
	l = f + bL
	r = g + bL
e:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	bM = -2139062144
	if (16843008-I|I)&bM != bM {
		ax = l
		K = I
		L = r
		goto l
	}
	bN = l
	bO = I
	av = r
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bO
	bP = 4
	bQ = av + bP
	aw = bN + bP
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	bR = -2139062144
	if (16843008-J|J)&bR == bR {
		bN = aw
		bO = J
		av = bQ
		goto B
	}
	ax = aw
	K = J
	L = bQ
l:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(K)
	if K&255 == 0 {
		goto a
	}
	ay = ax + 1
	bS = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 1
	bU = bS + bT
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(bV)
	if bV != 0 {
		ay = ay + bT
		bS = bU
		goto C
	}
a:
	w = ao
	goto d
h:
	m.StepsLeft = b - 1
	Fn10456(m)
	a = m.M
	b = m.StepsLeft
	bl = ag - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = bl + 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b4 == 47 {
		bl = p
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, _consts[127]))
	if bm != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[27])) = 44
	ao = -1
G:
	if ao != -1 {
		goto s
	}
	w = -1
	goto d
j:
	aD = *(*int32)(unsafe.Add(a, _consts[128]))
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	x = Fn10596(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bY = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+N-aE))))
	aG = base.B2i32(aF != 47)
	O = x + bY + aG + aE
	bZ = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(bZ) < uint32(O) {
		goto H
	}
	d = aD
	e = N
I:
	if (e^d)&3 != 0 {
		goto J
	}
	if e&3 == 0 {
		i = e
		n = d
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aH)
	if aH == 0 {
		goto b
	}
	aI = 1
	aJ = d + aI
	Q = e + aI
	if Q&3 == 0 {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	if aK == 0 {
		goto b
	}
	aL = 2
	aM = d + aL
	R = e + aL
	if R&3 == 0 {
		goto L
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
	if aN == 0 {
		goto b
	}
	S = 3
	aO = d + S
	T = e + S
	if T&S == 0 {
		goto M
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aP)
	if aP == 0 {
		goto b
	}
	aQ = 4
	i = e + aQ
	n = d + aQ
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = -2139062144
	if (16843008-y|y)&aR != aR {
		W = i
		A = y
		B = n
		goto m
	}
	aS = i
	aT = y
	U = n
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	aU = 4
	aV = U + aU
	V = aS + aU
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = -2139062144
	if (16843008-z|z)&aW == aW {
		aS = V
		aT = z
		U = aV
		goto N
	}
	W = V
	A = z
	B = aV
m:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(A)
	if A&255 == 0 {
		goto b
	}
	X = W + 1
	aX = B
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	aZ = aX + aY
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
	if a0 != 0 {
		X = X + aY
		aX = aZ
		goto O
	}
b:
	if aF != 47 {
		goto P
	}
Q:
	h = d + x + aG
	if (c^h)&3 != 0 {
		goto R
	}
	if c&3 == 0 {
		j = c
		o = h
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a1)
	if a1 == 0 {
		goto c
	}
	a2 = 1
	a3 = h + a2
	Y = c + a2
	if Y&3 == 0 {
		goto S
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	if a4 == 0 {
		goto c
	}
	a5 = 2
	a6 = h + a5
	Z = c + a5
	if Z&3 == 0 {
		goto T
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	if a7 == 0 {
		goto c
	}
	aa = 3
	a8 = h + aa
	ab = c + aa
	if ab&aa == 0 {
		goto U
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	if a9 == 0 {
		goto c
	}
	ba = 4
	j = c + ba
	o = h + ba
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = -2139062144
	if (16843008-C|C)&bb != bb {
		ae = j
		E = C
		F = o
		goto n
	}
	bc = j
	bd = C
	ac = o
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd
	be = 4
	bf = ac + be
	ad = bc + be
	D = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = -2139062144
	if (16843008-D|D)&bg == bg {
		bc = ad
		bd = D
		ac = bf
		goto V
	}
	ae = ad
	E = D
	F = bf
n:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(E)
	if E&255 == 0 {
		goto c
	}
	af = ae + 1
	bh = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = bh + bi
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bk)
	if bk != 0 {
		af = af + bi
		bh = bj
		goto W
	}
c:
	ag = d
	goto h
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aA == 0 {
		goto k
	}
	if aA != 47 {
		goto X
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bX == 0 {
		goto k
	}
	aB = 2
Y:
	c = aB + l0
	goto j
X:
	aB = 0
	goto Y
H:
	m.StepsLeft = b - 1
	P = Fn10610(m, aD, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = O
	*(*int32)(unsafe.Add(a, _consts[128])) = P
	b0 = *(*int32)(unsafe.Add(a, _consts[76]))
	d = P
	e = b0
	goto I
J:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = e
	A = b1
	B = d
	goto m
K:
	i = Q
	n = aJ
	goto f
L:
	i = R
	n = aM
	goto f
M:
	i = T
	n = aO
	goto f
P:
	b2 = 47
	*(*uint16)(unsafe.Add(a, uint32(d+x))) = uint16(b2)
	goto Q
R:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ae = c
	E = b3
	F = h
	goto n
S:
	j = Y
	o = a3
	goto g
T:
	j = Z
	o = a6
	goto g
U:
	j = ab
	o = a8
	goto g
Z:
	by = p + v - 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = by + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bz == 47 {
		by = an
		goto aa
	}
	if bz != 0 {
		goto ab
	}
	bA = 8686401
ac:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bA
	ao = q
	goto G
E:
	b5 = *(*int32)(unsafe.Add(a, _consts[130]))
	t = 0
	u = -1
	ah = bm
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = b5 + ah<<3
	G = *(*int32)(unsafe.Add(a, uint32(bn-8)))
	m.StepsLeft = b - 1
	k = Fn10596(m, G)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(u != -1)&base.B2i32(uint32(k) <= uint32(t)) != 0 {
		v = t
		q = u
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(k == 0)&base.B2i32(bo != 47) != 0 {
		goto o
	}
	ai = 0
	if k == ai {
		am = ai
		goto p
	}
	aj = p
	ak = G
	bp = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bq == br {
		goto af
	}
	am = bq - br
p:
	if am != 0 {
		v = t
		q = u
		goto i
	}
	if k != 0 {
		goto ag
	}
	bv = bo
ah:
	bw = bv & 255
	if bw == 47 {
		goto o
	}
	if bw != 0 {
		v = t
		q = u
		goto i
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	b8 = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	v = k
	q = b8
i:
	bx = ah - 1
	if bx != 0 {
		t = v
		u = q
		ah = bx
		goto ad
	}
	if q != -1 {
		goto Z
	}
	goto F
af:
	al = 1
	bs = bp - al
	if bs != 0 {
		aj = aj + al
		ak = ak + al
		bp = bs
		goto ae
	}
	am = ai
	goto p
ag:
	H = k
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(G-1)))))
	if b6 != 47 {
		bu = H
		goto aj
	}
	bt = H - 1
	if bt != 0 {
		H = bt
		goto ai
	}
	bu = 0
aj:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+p))))
	bv = b7
	goto ah
ab:
	bA = an
	goto ac
t:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = bB
	g = cb
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	w = -1
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
	w = -1
	goto d
x:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ax = f
	K = ce
	L = g
	goto l
y:
	l = ar
	r = bE
	goto e
z:
	l = as
	r = bH
	goto e
A:
	l = au
	r = bJ
	goto e
}
func Fn10505(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
