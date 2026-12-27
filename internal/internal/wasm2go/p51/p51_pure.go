package p51

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p45"
	"unsafe"
)

func Fn1813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, c, N, aT, A, B, aU, O, aV, aW, ae, aX, aY, aZ, a0 int32
	var P, af, a1, a2, ag, ah, ai, a3, a4, aj, a5, ak, al, am, a6, p int32
	var a7, an, Q, ao, k, R, C, ap, aq, S, D, E, T, U, ar, a8 int32
	var F, d, l, as, q, a9, at, au, G, V, H, ba, av, aw, ax, I int32
	var W, J, bb, ay, az, X, e, K, bc, bd, Y, aA, be, bf, bg, bh int32
	var bi, bj, bk, f, bl, bm, r, aB, Z, bn, aC, bo, aD, aE, aF, s int32
	var aa, aG, bp, g, bq, aH, h, t, i, br, aI, aJ, bs, n, ab, bt int32
	var bu, bv, aK, aL, aM, u, ac, L, bw, bx, by, o, bz, bA, bB, v int32
	var aN, ad, bC, aO, bD, aP, aQ, aR, bE, bF, w, x, y, z, bG int32
	var bH int64
	j = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto n
	}
	A = l0 + 48
	B = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 7 {
		goto o
	}
	O = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto p
	}
	ae = 2
	m.StepsLeft = b - 1
	aX = Fn697(m, O, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	w = O
	x = j
	y = ae
	z = B
c:
	m.StepsLeft = b - 1
	Fn673(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn672(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if N == 2 {
		goto q
	}
	P = l0 + 80
	af = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - af {
	case 0:
		ag = af
		ah = j
		goto h
	default:
	case 3:
		goto r
	}
	ai = 3
	m.StepsLeft = b - 1
	a3 = Fn697(m, P, c+8, ai)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	aj = 0
t:
	if N != 4 {
		p = 0
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a5 - 2 {
	case 0:
		goto u
	case 1:
		p = 1
		goto d
	default:
	}
	ak = 4
	al = l0 + 96
	m.StepsLeft = b - 1
	am = Fn694(m, al, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am == 2 {
		w = al
		x = 2
		y = ak
		z = B
		goto c
	}
	p = base.B2i32(am != 0)
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if aj == 0 {
		k = an
		R = p
		goto v
	}
	Q = an
	ao = p
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	k = Q
	R = ao
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto A
	}
	if uint32(E+D) <= uint32(k) {
		U = E
		goto B
	}
	T = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	U = T
B:
	if U <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn4543(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(F)+20))
	as = *(*int32)(unsafe.Add(a, uint32(F)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if a9&4 != 0 {
		goto E
	}
	if as == l {
		goto F
	}
	ax = l * 24
	I = d
	W = ax
	J = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		X = d + ax
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if bb != 0 {
		goto H
	}
	ay = J
I:
	az = 24
	I = I + az
	W = W - az
	J = ay
	goto G
p:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto g
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	Q = a0
	ao = 0
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aj = ag
	goto t
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	ag = 0
	ah = a2
	goto h
s:
	w = P
	x = 1
	y = ai
	z = B
	goto c
u:
	p = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
y:
	ap = k + C
	aq = 0
	if aq < ap {
		goto J
	}
	S = aq
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	D = S
	goto z
J:
	S = ap
	goto K
A:
	T = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
f:
	aa = 0
	aG = d + l<<4
	if R&(base.B2i32(q != aa)|at) == aa {
		goto L
	}
	u = s
	ac = (s - d) >> 4
	L = aa
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aG {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bw != 0 {
		goto N
	}
	aR = L
O:
	u = u + 16
	ac = ac + 1
	L = aR
	goto M
E:
	at = base.B2i32(as != l)
	if at == 0 {
		goto P
	}
	au = l << 4
	G = d
	V = au
	H = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		s = d + au
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if ba != 0 {
		goto R
	}
	av = H
S:
	aw = 16
	G = G + aw
	V = V - aw
	H = av
	goto Q
P:
	s = d + q<<4
	goto f
R:
	if !(q <= H) {
		av = H + 1
		goto S
	}
	s = G
	goto f
e:
	e = X
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+l*24 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bc != 0 {
		goto U
	}
	aF = K
V:
	e = e + 24
	K = aF
	goto T
F:
	X = d + q*24
	goto e
H:
	if !(q <= J) {
		ay = J + 1
		goto I
	}
	X = I
	goto e
U:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= K {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aA != 0 {
		goto W
	}
	if R != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bj = Fn4587(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bl == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(bm != 10)|base.B2i32(aB != 1) == 0 {
		goto Y
	}
	aD = aB
	aE = r
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
j:
	aF = K + 1
	goto V
W:
	m.StepsLeft = b - 1
	be = Fn4574(m, Y, aA, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto i
X:
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bh = Fn4585(m, Y, bg, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto i
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if aC&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aD = bo
	aE = Z
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF + (i - bE)
	goto b
L:
	m.StepsLeft = b - 1
	Fn4549(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = s
	t = bq + aH<<4
	i = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aG {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(br) <= uint32(i) {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aI != 0 {
		goto ab
	}
	aL = t
	aM = i
ac:
	h = h + 16
	t = aL
	i = aM
	goto aa
ab:
	if aI != 10 {
		n = h
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs != 1 {
		n = h
		goto l
	}
	n = aJ + 8
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bt != 0 {
		goto ad
	}
	aK = ab
ae:
	bH = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = t + 16
	aM = i + 1
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = bv
	goto ae
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= L {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn4585(m, by, ac, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bB != 10)|base.B2i32(aN != 1) == 0 {
		goto af
	}
	aP = aN
	aQ = v
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
m:
	aR = L + 1
	goto O
af:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if aO&65280 == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = bD
	aQ = ad
	goto ag
}
func Fn1817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, k, p, am, x, an, y, v, h, ao, K, L, ap, N, z, aq int32
	var ar, as, at, O, w, au, av, aw, d, P, ax, ay, e, q, az, aA int32
	var aB, aC, Q, aD, aE, R, A, B, C, aF, aG, D, aH, S, aI, aJ int32
	var aK, aL, aM, aN, T, aO, f, aP, aQ, aR, U, aS, V, aT, E, l int32
	var r, n, W, X, aU, o, F, aV, aW, aX, Y, Z, aa, ab, c, aY int32
	var aZ, a0, a1, i, G, ac, ad, a2, j, g, a3, ae, a4, af, ag, a5 int32
	var s, a6, a7, a8, a9, ba, bb, bc, bd, ah, be, ai, bf, bg, bh, bi int32
	var bj, bk, aj, ak, bl, bm, t, H, I, J, bn, bo, bp, bq int32
	var u, br, bs, bt int64
	_, _ = bj, bo
	al = m.G0
	k = al - 32
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if am&8 != 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return
k:
	x = 0
	m.StepsLeft = b - 1
	Fn673(m, 10, p, x, x, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	y = l0 + 48
	v = 0
	h = y
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != p {
		goto n
	}
	if 33554432 <= uint64(u) {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if p != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ay != 0 {
		goto c
	}
	e = d
	q = y
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = R
	B = aE * 24
	C = R + 20
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if S&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto a
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ao == 7 {
		av = *(*int32)(unsafe.Add(a, uint32(h)))
		br = int64(*(*uint32)(unsafe.Add(a, uint32(av)+24)))
		v = v + 1
		h = h + 16
		u = u + br
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 10 {
		goto u
	}
	N = h
	z = K
v:
	switch z {
	case 0:
		O = 8599186
		goto g
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	at = Fn668(m, z)
	a = m.M
	b = m.StepsLeft
	w = at
d:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	m.StepsLeft = b - 1
	Fn679(m, v+1, 8580129, k+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	z = ap
	goto v
g:
	w = O
	goto d
x:
	O = 8641412
	goto g
w:
	w = 8654103
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	w = as + 16
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554432
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8417413, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	c = Fn4543(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4551(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a1
	G = a0 * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto B
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ac == 0 {
		goto h
	}
	if ac != 10 {
		j = i
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a2 != 1 {
		j = i
		goto i
	}
	j = ad + 8
i:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a3 != 0 {
		goto C
	}
D:
	if g != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bj = Fn4587(m, c, j)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
h:
	aj = 24
	i = i + aj
	G = G - aj
	goto A
p:
	e = P
	q = l0 - -64
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	goto a
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aF != 0 {
		goto F
	}
G:
	D = 24
	A = A + D
	B = B - D
	C = C + D
	goto s
F:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		goto c
	}
	goto G
e:
	I = l0 - -64
	J = p - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto I
	}
	if H == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bq + 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bm + (n - bl)
	t = f
	H = ak
	goto e
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK != aL {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&192 != 0 {
		goto f
	}
	T = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO == T {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		t = d
		H = T
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4543(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4549(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = 4
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aR << (uint(U) % 32)
	l = aT
	r = aS + V<<(uint(U)%32)
	n = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if W != 10 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if aU != 1 {
		o = l
		goto j
	}
	o = X + 8
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aV != 0 {
		goto M
	}
	Y = F
N:
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	Z = r + 16
	aa = n + 1
O:
	ab = 16
	E = E - ab
	l = l + ab
	r = Z
	n = aa
	goto K
L:
	if W != 0 {
		o = l
		goto j
	}
	Z = r
	aa = n
	goto O
M:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aX
	goto N
B:
	t = c
	H = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
	goto D
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + 1
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	ag = af * 24
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ag + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = bt
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 & -17
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 == 0 {
		goto Q
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bd = Fn4521(m, g+16, bc)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bd
	}
P:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ah
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = (ah | be) << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(ai+bf)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bh+ai))) = ag
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 1
	goto h
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
	goto R
I:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bo = Fn1814(m, t, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	I = I + 16
	J = J - 1
	goto H
}
func Fn1820(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, e, C, Y, aI, Z, D, aa, aJ, r, aK, ab, ac, ad, aL int32
	var ae, s, c, f, t, aM, aN, af, ag, E, d, ah, u, aO, aP, aQ int32
	var ai, i, aj, ak, v, aR, aS, aT, aU, p, q, aV, aW, F, aX, al int32
	var G, H, I, am, an, ao, J, ap, K, aY, aZ, a0, a1, a2, a3, a4 int32
	var L, a5, a6, a7, aq, a8, a9, g, ba, N, ar, as, bb, bc, bd, w int32
	var x, O, be, bf, n, o, y, at, P, z, bg, bh, bi, j, au, av int32
	var aw, bj, bk, bl, Q, ax, ay, A, bm, bn, R, h, az, B, bo, bp int32
	var bq, aA, k, aB, aC, S, aD, br, aE, aF, aG, bs, bt, bu, bv, bw int32
	var T, bx, by, bz, U, V, W, X, bA int32
	var bB, bC, bD, bE float64
	_, _ = a6, by
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto p
	}
	D = l0 + 48
	aa = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto q
	}
	if C == 1 {
		ae = l
		goto i
	}
	r = l0 - -64
	if C != 3 {
		s = l
		c = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aK - 2 {
	case 0:
		ae = r
		goto i
	case 1:
		s = 1
		c = r
		goto e
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn694(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ad == 2 {
		U = ac
		V = 2
		W = ab
		X = aa
		goto f
	}
	s = base.B2i32(ad != 0)
	c = r
e:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn4543(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	m.StepsLeft = b - 1
	Fn4549(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = 4
	as = ba + N<<(uint(ar)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&ar == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto j
	}
	w = as
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 4
	w = w + 16
	x = x + 1
	goto t
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn673(m, X, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn672(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		Z = 0
		U = Z
		V = Z
		W = l
		X = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
q:
	U = D
	V = 6
	W = 1
	X = aa
	goto f
i:
	s = 0
	c = ae
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto d
v:
	R = af
	h = ag
	az = l
	B = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = bq
	k = bp
	aB = B
	aC = h + 24
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 0 {
		goto g
	}
	if S == 10 {
		goto z
	}
	aE = h
	aF = S
A:
	aG = aF & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != bs {
		goto g
	}
	if 4 <= uint32(aG) {
		goto B
	}
C:
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	T = 4
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	by = Fn4587(m, bx, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	R = R - 1
	h = aC
	az = k
	B = aB
	goto w
s:
	m.StepsLeft = b - 1
	aM = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto v
	}
	E = af
	d = ag
	ah = l
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aO&4 != 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aQ
	i = aP
	aj = u
	ak = d + 24
G:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aR - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn4738(m, c, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
b:
	E = E - 1
	d = ak
	ah = i
	u = aj
	goto E
F:
	ai = u
	i = ah
	aj = u + 1
	ak = d + 16
	goto G
c:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	L = 4
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a6 = Fn4587(m, a5, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
L:
	bE = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(bE, base.F64_convert_i32_s(a2)) != 0 {
		goto b
	}
	goto c
J:
	if v != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if aV <= 57 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F != aX {
		goto b
	}
	al = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = p + al
	I = q + al
	am = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto P
	}
	K = an - ao
m:
	if K == 0 {
		goto c
	}
	goto b
I:
	switch v - 4 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto h
	}
H:
	switch v - 4 {
	case 0:
	case 1:
		goto L
	default:
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == aT {
		goto c
	}
	goto b
Q:
	bD = *(*float64)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bD, base.F64_convert_i32_s(aU)) != 0 {
		goto c
	}
	goto b
R:
	bB = *(*float64)(unsafe.Add(a, uint32(c)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bB, bC) != 0 {
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	aY = Fn4769(m, p, q)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	goto b
M:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if aW < 58 {
		goto S
	}
	goto N
P:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto O
	}
	K = G
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a3&64 != 0 {
		L = 6
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	L = 262
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + (A - bm)
	goto d
u:
	A = N + t
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	n = as
	o = bf
	y = N
	at = 0
	P = be
	z = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		A = y
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = bh
	au = z
	av = bi
	aw = o + 24
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj != 0 {
		goto W
	}
	ax = n
	ay = y
X:
	n = ax
	o = aw
	y = ay
	at = j
	P = P - 1
	z = au
	goto T
U:
	j = at
	au = z + 1
	av = z
	aw = o + 16
	goto V
W:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	Q = 4
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ax = n + 16
	ay = y + 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bk&64 != 0 {
		Q = 6
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
	Q = 262
	goto o
x:
	aA = B
	k = az
	aB = B + 1
	aC = h + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
	goto A
B:
	m.StepsLeft = b - 1
	bt = Fn4744(m, c, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto g
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bv&64 != 0 {
		T = 6
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	T = 262
	goto k
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, au, av, bh, bi, bj, bk, bl, bm, bn, G, H, I, J, K, L int32
	var N, s, t, u, v, w, x, y, k, p, z, l, q, n, A, r int32
	var aw, ax, ay, bo, bp, O, B, az, bq, br, bs, aA, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, P, ak, al, Q, aH, c, d, e, g, f, h int32
	var i, am, bt, bu, bv, j, bw, bx, by, aI, an, bz, bA, bB, aJ, aK int32
	var aL, R, S, C, ao, bC, aM, bD, aN, aO, bE, bF, bG, bH, aP, ap int32
	var bI, bJ, bK, D, T, U, aq, aQ, aR, aS, bL, bM, bN, aT, ar, bO int32
	var bP, bQ, o, E, V, bR, bS, bT, as, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, at, a9, ba, bb, bc, bd, be, bf int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, bg int32
	F = 0
	if base.B2i32(l1 == F)|base.B2i32(l2 == F) == F {
		goto p
	}
	bg = F
q:
	m.StepsLeft = b
	return bg
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = au & 1
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = bi
	H = bh
	I = bl
	J = bm
	K = bk
	L = bj
	N = bn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = s
	z = v
	l = t
	q = w
	n = y
	A = u
	r = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		ah = s
		ai = t
		aj = u
		P = v
		ak = w
		al = x
		Q = y
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	if base.B2i32(ax == ay)|base.B2i32(r == ay) != 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(n+aw))))
	if bo != bp {
		goto s
	}
	O = n + 1
	if uint32(O) < uint32(ax) {
		goto t
	}
	if uint32(l) < uint32(O) {
		Z = p
		aa = z
		ab = l
		ac = q
		ad = n
		ae = A
		af = r
		ag = 2
		goto a
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = p + B
	if B != O {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = 0
	aB = az
	aC = aA
	aD = l + (n ^ -1)
	aE = bs
	aF = aA
w:
	aG = 1
	p = aB
	z = aC
	l = aD
	q = q + aG
	n = aF
	A = aE
	r = r - aG
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	bg = ag
	goto q
b:
	Z = W
	aa = g
	ab = X
	ac = f
	ad = i
	ae = Y
	af = h
	ag = 2
	goto a
x:
	Z = be
	aa = g
	ab = 0
	ac = f
	ad = i
	ae = bf
	af = h
	ag = 2
	goto a
h:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	at = 1
	a9 = e - at
	ba = d - at
	bb = c + at
	if am == 0 {
		goto z
	}
	bc = 1
	bd = 0
	G = bb
	H = ba
	I = a9
	J = bd
	K = f + bc
	L = h - bc
	N = bd
	goto c
i:
	am = base.B2i32(uint32(i) <= uint32(g))
	if am == 0 {
		goto A
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = bv
B:
	if base.B2i32(j != 32)&base.B2i32(j != 9)|(k|av) == 0 {
		goto C
	}
	if au&2 != 0 {
		goto D
	}
E:
	if base.B2i32(64 < uint32(j-62))&base.B2i32(28 <= uint32(j-33)) != 0 {
		goto j
	}
	if 1 < uint32(e) {
		D = c
		T = d
		U = e
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF == 0 {
		D = c
		T = d
		U = e
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bG+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bH = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	aP = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = ap + aP
	T = d + (bJ ^ -1)
	U = bK
k:
	if T == 0 {
		be = D
		bf = U
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
	aq = 1
	aQ = U - aq
	aR = T - aq
	aS = D + aq
	if uint32(i) <= uint32(g) {
		aZ = aS
		a0 = aR
		a1 = aQ
		a2 = k
		goto l
	}
	a5 = aS
	a6 = aR
	a7 = aQ
	a8 = k
H:
	s = a5
	t = a6
	u = a7
	v = g + 1
	w = f
	x = h
	y = i
	k = a8
	goto d
f:
	if base.B2i32(uint32(P) < uint32(Q))|al != 0 {
		c = ah
		d = ai
		e = aj
		g = P
		f = ak
		h = al
		i = Q
		goto i
	}
	aH = 0
	Z = ah
	aa = P
	ab = ai
	ac = ak
	ad = Q
	ae = aj
	af = aH
	ag = aH
	goto a
I:
	ah = p
	ai = l
	aj = A
	P = z
	ak = q
	al = r
	Q = n
	goto f
g:
	goto I
s:
	c = p
	d = l
	e = A
	g = z
	f = q
	h = r
	i = n
	goto i
t:
	aB = p
	aC = z
	aD = l
	aE = A
	aF = O
	goto w
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+B))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(br)
	B = B + 1
	goto u
e:
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt+g))))
	j = bu
	goto B
C:
	if 1 < uint32(e) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bx+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	by = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	aI = c + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = an + aI
	H = d + (bA ^ -1)
	I = bB
	J = g
	K = f
	L = h
	N = i
	goto c
m:
	if d == 0 {
		be = c
		bf = e
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto e
	}
	aK = 1
	aL = 0
	R = aL
	S = aL
	C = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h-aK != S {
		goto M
	}
N:
	if C != 0 {
		s = c
		t = d
		u = e
		v = g
		w = f
		x = h
		y = i
		k = C
		goto d
	}
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI, bz, an)
	goto K
n:
	R = aN
	S = S + 1
	C = aO
	goto L
O:
	if base.B2i32(ao != 32)&base.B2i32(ao != 9)|R != 0 {
		goto e
	}
	aN = 0
	aO = C + 1
	goto n
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aJ+R))))
	if ao != bC {
		goto O
	}
	aM = R + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) < uint32(bD) {
		aN = aM
		aO = C
		goto n
	}
	goto N
l:
	a3 = 1
	a4 = 0
	s = aZ
	t = a0
	u = a1
	v = a4
	w = f + a3
	x = h - a3
	y = a4
	k = a2
	goto d
j:
	if 3 < uint32(e) {
		o = c
		E = d
		V = e
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bL == 0 {
		o = c
		E = d
		V = e
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bM+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bN = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bN)
	aT = c + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = ar + aT
	E = d + (bP ^ -1)
	V = bQ
o:
	if uint32(E) < 3 {
		W = o
		X = E
		Y = V
		goto b
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bT)
	as = 3
	aU = V - as
	aV = E - as
	aW = o + as
	aX = 0
	aY = k - base.B2i32(k != aX)
	if am == aX {
		a5 = aW
		a6 = aV
		a7 = aU
		a8 = aY
		goto H
	}
	aZ = aW
	a0 = aV
	a1 = aU
	a2 = aY
	goto l
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bE) <= uint32(e) {
		goto j
	}
	goto E
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aP, bI, ap)
	goto G
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aT, bO, ar)
	goto Q
z:
	G = bb
	H = ba
	I = a9
	J = g + 1
	K = f
	L = h
	N = i
	goto c
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, j, Z, C, aa, ab, D, l, ac, ad, c, v, E, ae, af int32
	var ag, F, d, ah, ai, aj, G, ak, H, al, am, an, ao, I, ap, aq int32
	var ar, J, as, at, au, av, aw, ax, K, ay, az, aA, L, aB, aC, aD int32
	var aE, aF, aG, aH, aI, w, k, x, e, N, aJ, q, g, O, h, r int32
	var aK, s, aL, P, t, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, Q int32
	var aV, aW, R, aX, aY, aZ, n, a0, a1, S, o, a2, y, a3, a4, T int32
	var U, i, p, a5, V, W, z, a6, a7, a8, a9, u, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, bi, B, bj int32
	if uint32(l2) <= uint32(l1) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 47 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+72)) = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bd - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto l
	default:
		B = l1
	}
h:
	m.StepsLeft = b
	return B
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 1
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn2281(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
k:
	j = l1 + 1
	if uint32(l2) <= uint32(j) {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ab - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	case 58:
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Q
	i = j
c:
	p = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a5 != 47 {
		goto r
	}
	V = 0
	W = p + 1
	m.StepsLeft = b - 1
	z = Fn2276(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		u = V
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn2277(m, l0, W, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		p = z
		goto p
	}
	m.StepsLeft = b - 1
	Fn2281(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	u = V
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2249(m, ba, 9638752)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = C
	i = l2
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = D
	if uint32(l2) <= uint32(l) {
		T = l2
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 58 {
		goto u
	}
	S = l + 1
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(l2) {
		goto w
	}
	y = l2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+44)) = y
	T = y
t:
	U = T
y:
	i = U
	goto c
e:
	if n == 0 {
		goto d
	}
	i = n
	goto c
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = R
	m.StepsLeft = b - 1
	aY = Fn2289(m, l0, d+1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	c = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto B
	default:
	}
	if v != 64 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = K
	m.StepsLeft = b - 1
	ay = Fn2290(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
	goto e
o:
	D = l1 + 2
	m.StepsLeft = b - 1
	l = Fn2286(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	if c == j {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c
	aE = 9638752
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aG
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if k != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn2281(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	E = Fn2287(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	c = E
	goto A
C:
	if v != 58 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	d = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto z
	default:
	case 4:
		goto H
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto I
	case 31:
		goto J
	}
	m.StepsLeft = b - 1
	au = Fn2288(m, l0, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	i = d
	goto c
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = d + 1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = J
	m.StepsLeft = b - 1
	as = Fn2290(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto e
H:
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = G
	m.StepsLeft = b - 1
	H = Fn2274(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		B = G
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn2289(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
	goto e
G:
	m.StepsLeft = b - 1
	ah = Fn2288(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		i = l2
		goto c
	}
	goto f
I:
	d = d + 1
	goto F
D:
	m.StepsLeft = b - 1
	Fn2283(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = 0
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	g = 1
	if base.B2i32(k == N)|base.B2i32(x == N)|base.B2i32(uint32(e) <= uint32(x)) != 0 {
		f = g
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(O)
	h = q + 12
	m.StepsLeft = b - 1
	r = Fn2271(m, h, x, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r == O)|base.B2i32(uint32(e) <= uint32(r)) != 0 {
		f = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2268(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2271(m, h, r+1, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(s == 0)|base.B2i32(uint32(e) <= uint32(s)) != 0 {
		f = g
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL != 46 {
		f = g
		goto b
	}
	P = 1
	m.StepsLeft = b - 1
	Fn2268(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn2271(m, h, s+P, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == 0)|base.B2i32(uint32(e) <= uint32(t)) != 0 {
		f = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2268(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn2271(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2268(m, h, k+3)
	a = m.M
	b = m.StepsLeft
	f = 0
b:
	m.G0 = q + 16
	if f == 0 {
		i = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9638752, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	i = c
	goto c
u:
	U = l
	goto y
K:
	o = o + 1
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((a2-48)&255) <= 9 {
		goto K
	}
	y = o
	goto x
q:
	u = l2
	goto g
r:
	u = p
	goto g
l:
	m.StepsLeft = b - 1
	A = Fn2280(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bf = Fn2277(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn2278(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, h, l, g, S, e, T, n, aM, U, V, aN, aO, W, aP int32
	var aQ, B, aR, aS, w, q, d, X, o, C, Y, aT, aU, D, aV, aW int32
	var Z, aX, aY, aZ, a0, aa, ab, ac, a1, ad, x, ae, a2, f, a3, af int32
	var E, r, y, ag, ah, a4, ai, a5, a6, j, s, a7, F, k, aj, i int32
	var z, a8, a9, ak, al, am, ba, bb, t, bc, bd, be, an, bf, bg, bh int32
	var ao, bi, G, H, ap, aq, ar, I, as, bj, bk, bl, J, bm, bn, bo int32
	var at, bp, K, au, bq, br, bs, A, bt, bu, bv, av, bw, aw, bx, by int32
	var bz, ax, bA, bB, ay, u, p, bC, az, aA, bD, aB, aC, bE, aD, aE int32
	var bF, bG, aF, aG, v, L, N, bH, bI, aH, bJ, aI, bK, bL, aJ, O int32
	var aK, P, Q, bM, R int32
	var bN, bO int64
	_, _ = aM, bt
	aL = m.G0
	c = aL - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = c + 16384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = l1
	h = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = c
	l = c
	g = c
	S = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = l3
	X = g + (l-g)&-4
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(X) {
		goto v
	}
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
	if uint32(o) < uint32(X) {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	br = Fn2595(m, g, (bq-g)>>2, c+16388)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = br
h:
	if g == c {
		R = A
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn2360(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = A
i:
	m.G0 = c + 16416
	m.StepsLeft = b
	return R
y:
	R = 2
	goto i
z:
	m.StepsLeft = b - 1
	bv = Fn2584(m, d)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	if av != 0 {
		goto A
	}
	aw = 2
B:
	switch aw&255&255 - 3 {
	case 0:
		P = l
		Q = g
		goto j
	case 1:
		goto C
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if uint32(l) < uint32(bJ) {
		goto D
	}
	m.StepsLeft = b - 1
	aI = Fn2593(m, g, c, c+16408, c+16404, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	aJ = aI
	O = bL
E:
	aK = O + 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = aK
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	P = aK
	Q = aJ
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	l = P
	g = Q
	S = bM
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = T & 255
	if 0 <= T {
		goto F
	}
	if n&224 == 192 {
		goto G
	}
	if n&240 == 224 {
		goto H
	}
	if n&248 == 240 {
		goto I
	}
	w = e + 1
g:
	q = w
	d = 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = q
	if uint32(d) <= 1114111 {
		goto z
	}
	A = 12
	goto h
F:
	aM = base.B2i32(h-e <= 0)
	if h-e <= 0 {
		goto J
	}
	U = e + 1
K:
	if h-e <= 0 {
		goto L
	}
	V = n
M:
	q = U
	d = V
	goto d
J:
	U = h
	goto K
L:
	V = 2097151
	goto M
G:
	if h-e < 2 {
		w = h
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	d = n<<6&1984 | aN&127
	goto d
H:
	if h-e < 3 {
		w = h
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	W = 127
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 3
	d = aO&W | (n<<12&61440 | aP&W<<6)
	goto d
I:
	if h-e < 4 {
		w = h
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	B = 127
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	q = e + 4
	d = aQ&B | (n<<18&1835008 | aR&B<<12 | aS&B<<6)
	goto d
v:
	C = o + 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aT = Fn2584(m, Y)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	D = aU << 3
	if D+10405136 != 10405136 {
		goto N
	}
	if 11171 < uint32(Y-44032) {
		o = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if aY&36 == 0 {
		o = C
		goto f
	}
l:
	goto w
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
	if aV&aW != 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[11]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(Z) < uint32(aX) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	o = C
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	aa = 2
	ab = c + 16388
	ac = 0
	a1 = m.G0
	ad = 16
	x = a1 - ad
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 830
	ae = x + 12
	a2 = m.G0
	f = a2 - ad
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	E = ac
	r = af
	y = g
	ag = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, f+4, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto P
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	K = 2
n:
	au = 16
	m.G0 = f + au
	m.G0 = x + au
	A = K
	goto h
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	r = j
	y = bp
	goto m
R:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		J = r
		goto o
	}
	as = r - 8
	if I == as {
		J = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, I, as, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bl
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bn = Fn2583(m, l0, bm, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	K = bn
	goto n
O:
	if uint32(g+(a0-g)>>(uint(aa)%32)<<(uint(aa)%32)) <= uint32(y) {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y + 4
	E = 1
	ag = ah
	goto m
a:
	m.StepsLeft = b
	return 0
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = a6
	s = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(j) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a7 != 0 {
		goto S
	}
	F = j - 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, aj, F, j+8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((t-k)>>3) < uint32(bd) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	an = Fn2583(m, l0, be, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		K = an
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	G = k
	H = k + (s - ao)
r:
	ap = G + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	j = ap
	s = H
	goto p
S:
	G = j
	H = s
	goto r
T:
	i = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(k) < uint32(i)) {
		al = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
		am = al + 8
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
		j = am
		goto p
	}
	z = i - 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if uint32(a8) <= uint32(a9) {
		i = z
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	*(*int64)(unsafe.Add(a, uint32(z))) = bN
	if uint32(i) < uint32(F) {
		goto U
	}
	ak = z
V:
	i = ak
	goto s
U:
	ak = i + 8
	goto V
q:
	G = t
	H = s
	goto r
k:
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = v
	P = v
	Q = aG
	goto j
C:
	if 1114110 < uint32(d) {
		u = 9804512
		goto e
	}
	if uint32(d) <= 210041 {
		goto X
	}
	if uint32(d) < 917505 {
		goto b
	}
	if uint32(d) <= 983040 {
		goto Y
	}
	if uint32(d) < 1048573 {
		goto b
	}
	ay = 9804736
	if uint32(d) < 1048577 {
		u = ay
		goto e
	}
	if uint32(d) < 1114109 {
		goto b
	}
	if d != 1114110 {
		u = ay
		goto e
	}
b:
	u = 9804512
e:
	p = u
c:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	az = bC << 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[12]))))
	if aA != 0 {
		goto Z
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = aB
	aC = aB
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if uint32(bE) < uint32(l+aD<<2) {
		goto ab
	}
	aF = l
	aG = g
ac:
	v = aF
	L = 0
	N = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if uint32(bH) <= uint32(L) {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	aH = 4
	v = v + aH
	L = L + 1
	N = N + aH
	goto ad
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[14]))))
	aw = bw
	goto B
X:
	if uint32(d) <= 83526 {
		goto ae
	}
	if uint32(d) < 90368 {
		goto b
	}
	if uint32(d) <= 101874 {
		goto af
	}
	if uint32(d) < 110576 {
		goto b
	}
	ax = 2
	bA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32))+uint32(_consts[15])))
	p = bA<<(uint(ax)%32) + 9804512
	goto c
ae:
	if uint32(d) <= 57344 {
		goto ag
	}
	if uint32(d) < 63743 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[16]))))
	p = by<<2 + 9804512
	goto c
ag:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[17]))))
	p = bx<<2 + 9804512
	goto c
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[18]))))
	p = bz<<2 + 9804512
	goto c
Y:
	if uint32(d) <= 917999 {
		goto ah
	}
	if d != 983040 {
		goto b
	}
	u = 9804736
	goto e
ah:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[19]))))
	p = bB<<2 + 9804512
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = aA
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[20]))))
	aC = bD<<2 + 10489936
	goto aa
ab:
	m.StepsLeft = b - 1
	aE = Fn2593(m, g, c, c+16408, c+16404, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	aF = bG
	aG = aE
	goto ac
D:
	aJ = g
	O = l
	goto E
}
func Fn3032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aX, c, x, R, aY, n, aZ, S, T, a0, U, a1, o, V, W int32
	var a2, X, Y, p, y, a3, a4, Z, aa, ab, a5, a6, q, z, ac, a7 int32
	var a8, ad, ae, af, a9, ba, f, i, ag, ah, ai, bb, g, d, aj, r int32
	var bc, ak, A, j, B, k, C, al, bd, be, D, am, an, ao, E, F int32
	var bf, bg, bh, bi, bj, bk, ap, bl, bm, aq, ar, bn, as, at, bo, bp int32
	var bq, br, G, au, av, bs, bt, H, aw, ax, ay, I, az, bu, bv, l int32
	var bw, aA, bx, J, by, K, L, aB, bz, N, aC, aD, bA, bB, s, aE int32
	var bC, O, P, aF, aG, aH, aI, aJ, bD, bE, bF, bG, bH, bI, bJ, e int32
	var aK, aL, bK, aM, bL, aN, aO, aP, aQ, aR, aS, bM, bN, bO, bP, Q int32
	var bQ, aT, aU, t, u, v, w, bR int32
	var aV, bS, bT, aW, bU, bV int64
	_, _, _, _ = bp, bw, bC, bH
	h = 0
	aX = m.G0
	c = aX - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-4) <= 4294967292 {
		goto m
	}
	n = l0 + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ != 6 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U != 0 {
		o = U
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, 12))
	X = 0
	Y = a1
o:
	p = 1
	if x == p {
		f = p
		i = p
		goto d
	}
	y = l0 - -64
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a3 - 1 {
	case 0:
		Z = 0
		aa = p
		goto f
	default:
	case 3:
		goto p
	}
	ab = 2
	m.StepsLeft = b - 1
	a5 = Fn697(m, y, c+44, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		aT = ab
		aU = y
		goto g
	}
	q = 0
q:
	if x != 3 {
		goto r
	}
	z = l0 + 80
	ac = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a7 - ac {
	case 0:
		ad = ac
		ae = 0
		goto h
	default:
	case 3:
		goto s
	}
	af = 3
	m.StepsLeft = b - 1
	a9 = Fn697(m, z, c+40, af)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		aT = af
		aU = z
		goto g
	}
	f = 0
	i = q
d:
	if Y == 0 {
		goto t
	}
	ag = f & i
	if ag != 0 {
		g = 0
		goto i
	}
	ah = 1
	ai = i ^ ah
	if f&ai == ah {
		goto u
	}
	if ai|f == 0 {
		goto v
	}
	bS = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bS
	bT = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bT
	g = c + 24
i:
	d = X + 16
	aj = 0
	m.StepsLeft = b - 1
	r = Fn3190(m, d, aj, aj)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if r == 13187376 {
		goto w
	}
	if r == 0 {
		goto j
	}
x:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	if ap == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	bl = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, d, 1, g, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto y
	}
	aq = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn673(m, t, u, 0, w, v)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
m:
	R = 1
	m.StepsLeft = b - 1
	Fn672(m, R, 3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		t = R
		u = h
		v = h
		w = h
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	a2 = Fn18585(m, o+V)
	a = m.M
	b = m.StepsLeft
	if W == a2 {
		X = o
		Y = W
		goto o
	}
	t = 9
	u = 1
	v = n
	w = V
	goto c
n:
	S = 1
	m.StepsLeft = b - 1
	T = Fn690(m, n, S)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if T != 0 {
		o = T
		goto e
	}
	t = 9
	u = S
	v = n
	w = 16
	goto c
g:
	t = 9
	u = aT
	v = aU
	w = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	q = aa
	goto q
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = a4
	aa = 0
	goto f
r:
	f = 1
	i = q
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	f = ad
	i = q
	goto d
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = 0
	ae = a8
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aV = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aV
	g = c + 24
	goto i
v:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8535846, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
A:
	br = m.G0
	G = br - 16
	m.G0 = G
	m.StepsLeft = b - 1
	au = Fn18422(m, d, G+12, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	av = -1
	if au == av {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	bt = m.G0
	H = bt - 96
	m.G0 = H
	m.StepsLeft = b - 1
	aw = Fn18413(m, au, 1, bs, H+32)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto C
	}
	ax = 0
D:
	m.G0 = H + 96
	ay = ax
E:
	m.G0 = G + 16
	if ay != 0 {
		goto F
	}
G:
	bJ = m.G0
	e = bJ - 48
	m.G0 = e
	m.StepsLeft = b - 1
	aK = Fn18422(m, d, e+44, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	aL = -1
	if aK == aL {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	if g != 0 {
		goto I
	}
	aM = 0
J:
	m.StepsLeft = b - 1
	bL = Fn18420(m, aK, bK, aM)
	a = m.M
	b = m.StepsLeft
	aN = bL
K:
	m.G0 = e + 48
	if aN == -1 {
		goto L
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn3029(m, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	if ag == 0 {
		goto M
	}
	as = 0
	m.StepsLeft = b - 1
	at = Fn3195(m, d, 8765711, 8, as, as)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if at != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ak != 0 {
		goto O
	}
	ao = d
P:
	E = ao
	F = 0
k:
	m.StepsLeft = b - 1
	bf = Fn18479(m, F)
	a = m.M
	b = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	bh = Fn18479(m, bg)
	a = m.M
	b = m.StepsLeft
	if bf-bh == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bi = Fn1429(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	A = 8898624
	j = d
	B = 6
	k = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	al = 0
	if base.B2i32(C == al)|base.B2i32(B == al) != 0 {
		E = j
		F = k
		goto k
	}
	if k != C {
		goto R
	}
S:
	D = 1
	am = j + D
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an != 0 {
		A = A + D
		j = am
		B = B - D
		k = an
		goto Q
	}
	ao = am
	goto P
R:
	m.StepsLeft = b - 1
	bd = Fn18479(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn18479(m, C)
	a = m.M
	b = m.StepsLeft
	if bd != be {
		E = j
		F = k
		goto k
	}
	goto S
y:
	aq = 3
	goto z
M:
	ar = 0
	m.StepsLeft = b - 1
	Fn18325(m, ar, 2, 8595759, ar)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	m.StepsLeft = b - 1
	bp = Fn3155(m, at, 3)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	ay = av
	goto E
T:
	ax = -1
	goto D
C:
	*(*int32)(unsafe.Add(a, _consts[23])) = aw
	goto T
F:
	I = 8414968
	az = 0
	bu = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	m.StepsLeft = b - 1
	bv = Fn18571(m, 8768941, bu, 4)
	a = m.M
	b = m.StepsLeft
	if bv == az {
		goto U
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bw = base.B2i32(l == 114)
	if l == 114 {
		goto V
	}
	aA = 268435456
W:
	m.StepsLeft = b - 1
	bx = Fn18576(m, I, 43)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto X
	}
	J = aA
Y:
	m.StepsLeft = b - 1
	by = Fn18576(m, I, 120)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto Z
	}
	K = J
aa:
	if l == 114 {
		goto ab
	}
	L = K | 4096
ac:
	if l == 119 {
		goto ad
	}
	aB = L
ae:
	bz = m.G0
	N = bz - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aC = Fn18422(m, d, N+12, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	aD = -1
	if aC == aD {
		goto af
	}
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	bB = Fn18417(m, aC, bA, aB|base.B2i32(l == 97))
	a = m.M
	b = m.StepsLeft
	s = bB
ag:
	m.G0 = N + 16
	if s < 0 {
		O = az
		goto l
	}
	m.StepsLeft = b - 1
	aE = Fn18523(m, s, I)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		O = aE
		goto l
	}
	m.StepsLeft = b - 1
	bC = Fn18407(m, s)
	a = m.M
	b = m.StepsLeft
	O = 0
l:
	P = O
ah:
	if P == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bH = Fn18532(m, P)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
U:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	P = 0
	goto ah
V:
	aA = 67108864
	goto W
X:
	J = 335544320
	goto Y
Z:
	K = J | 16384
	goto aa
ab:
	L = K
	goto ac
ad:
	aB = L | 32768
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	s = aD
	goto ag
ai:
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	if aG == 0 {
		goto aj
	}
	aI = aG
ak:
	if uint32(aF) <= 76 {
		goto al
	}
	aJ = 0
am:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[26]))))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	bF = Fn18481(m, bD+12303128, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8509675, c+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aj:
	aH = 30490640
	*(*int32)(unsafe.Add(a, _consts[25])) = aH
	aI = aH
	goto ak
al:
	aJ = aF
	goto am
H:
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	aN = aL
	goto K
I:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aW
	bU = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bV
	aM = e + 8
	goto J
L:
	aO = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
	if aP == 0 {
		goto an
	}
	aR = aP
ao:
	if uint32(aO) <= 76 {
		goto ap
	}
	aS = 0
aq:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[26]))))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	bO = Fn18481(m, bM+12303128, bN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8513526, c)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
an:
	aQ = 30490640
	*(*int32)(unsafe.Add(a, _consts[25])) = aQ
	aR = aQ
	goto ao
ap:
	aS = aO
	goto aq
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, k, al, l, am, an, c, d, p, ao, x, ap, y, aq, ar, z int32
	var r, as, A, at, B, au, av, C, D, aw, E, ax, F, h, ay, az int32
	var G, aA, H, I, aB, J, aC, aD, K, L, i, aE, N, s, aF, O int32
	var aG, P, aH, aI, Q, aJ, aK, aL, R, q, aM, aN, n, aO, aP, aQ int32
	var aR, e, aS, o, aT, aU, aV, aW, f, S, aX, T, aY, U, aZ, a0 int32
	var V, W, a1, X, a2, Y, a3, a4, Z, aa, j, a5, ab, t, a6, ac int32
	var a7, a8, a9, ad, ba, bb, ae, bc, bd, be, af, u, bf, bg, v, bh int32
	var ag, bi, ah, bj, bk, bl, w, bm, ai, bn, aj, bo, bp, bq, g int32
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am != 6 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an != 6 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D & aw & 512
	if D&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto f
	}
	F = p + r
	m.StepsLeft = b - 1
	h = Fn5019(m, d, 1, F, 24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = az & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aA + 1
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G | E
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		g = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		q = c
		goto d
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aQ = Fn4707(m, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	aV = Fn4707(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto u
	}
	aa = S + W
	m.StepsLeft = b - 1
	j = Fn5014(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ab = j + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = a6 + 1
	if ac != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a7&a8&512 | 22
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	af = be - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto c
	}
	u = f
j:
	m.StepsLeft = b - 1
	Fn4966(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bh == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4681(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bm == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4681(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bq
	goto b
d:
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = l1
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ao
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto z
	}
	y = 262
A:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		g = l1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		q = d
		goto d
	}
	g = l1
	goto b
z:
	y = 6
	goto A
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + as
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&64 != 0 {
		goto B
	}
	B = 262
C:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		g = l1
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
B:
	B = 6
	goto C
f:
	L = p + r
	m.StepsLeft = b - 1
	i = Fn5014(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	N = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aF + 1
	if O != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E | 22
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		g = l1
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = l1
		goto b
	}
	q = c
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	I = 16
	base.MemoryCopy(m, h+p+I, c+I, H)
	goto q
D:
	base.MemoryCopy(m, N, d+16, s)
	goto E
F:
	base.MemoryCopy(m, N+s, c+16, O)
	goto G
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aO&64 != 0 {
		e = n
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		f = o
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	f = o
	goto h
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aX
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY&64 != 0 {
		goto H
	}
	U = 262
I:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		u = e
		goto j
	}
	goto c
H:
	U = 6
	goto I
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = l0 + a1
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto J
	}
	Y = 262
K:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Y
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		u = f
		goto j
	}
	goto c
J:
	Y = 6
	goto K
v:
	base.MemoryCopy(m, ab, e+16, t)
	goto w
x:
	base.MemoryCopy(m, ab+t, f+16, ac)
	goto y
}
func Fn3758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, c, R, S, T, h, U, t, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, k, al, am, l int32
	var v, an, ao, ap, aq, ar, as, w, at, au, av, x, aw, y, ax, ay int32
	var az, z, n, aA, o, aB, aC, d, A, aD, aE, aF, aG, B, aH, aI int32
	var aJ, C, aK, g, aL, D, f, aM, aN, E, F, aO, p, aP, G, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, e, q, aZ, a0, a1, I, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, r, bk, K, bl, L, bm, bn, bo, bp, bq, s, br, N, bs int32
	var O, bt, bu, bv, bw int32
	_, _, _, _, _ = aY, a3, a5, a9, bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3755(m, l0+P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[27]))
	if S != 0 {
		goto m
	}
	switch c + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ag != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah != 62 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ai != 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	if aj != 1727 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + am
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
f:
	m.StepsLeft = b - 1
	Fn160(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn155(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5012(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bs - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4681(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bv + 28
a:
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4681(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	if uint32(c-1) <= 4294967293 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto d
p:
	m.StepsLeft = b - 1
	Fn155(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5012(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 2
	goto b
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto r
	}
	w = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = av + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aw & 776
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 1 {
		goto t
	}
	z = x
u:
	n = z << 4
	aA = *(*int32)(unsafe.Add(a, _consts[29]))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aA-o) < uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = o + n
	d = o
	A = y | 1114112
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aD&16 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aF = Fn3256(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = aF
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		f = C
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn5014(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		f = g
		goto i
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
i:
	if f&1 != 0 {
		goto B
	}
	E = f
C:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[31])) = d
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	if F == 1727 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV | 131072
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aX&4 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = d
e:
	m.StepsLeft = b - 1
	Fn160(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn155(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5012(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bi != 149 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bl - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4681(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo&6 == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bp)+8)) = 0
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + as
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = az + x
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn3260(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	A = y | 1376256
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn3257(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+f)))
	E = aN
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aP == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4681(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
k:
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b
	return aU | 1
E:
	aY = 13689592
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[30])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[29])) = a0
	*(*int32)(unsafe.Add(a, _consts[33])) = q
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a1 - e
	if I == 16384 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if 31 < uint32(a7) {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if I == a8 {
		a9 = 13690700
		ba = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
		*(*int32)(unsafe.Add(a, _consts[36])) = e
		bb = 13690704
		bc = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, _consts[34])) = bc + 1
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if 31 < uint32(a2) {
		goto l
	}
	a3 = 13690708
	a4 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, _consts[38])) = e
	a5 = 13690712
	a6 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = a6 + 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[39])) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13689968
	goto G
}
func Fn4044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, ao, p, C, D, ap, c, q, E, aq, d, F, G, ar, f int32
	var as, at, H, i, I, au, J, av, h, aw, K, ax, ay, az, aA, r int32
	var aB, aC, aD, aE, s, aF, L, aG, N, aH, aI, t, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, u, aS, O, aT, P, aU, aV, Q, aW, g, aX int32
	var aY, R, j, S, aZ, T, a0, v, k, U, a1, a2, a3, V, a4, a5 int32
	var a6, a7, n, a8, a9, W, ba, bb, bc, bd, w, be, X, bf, Y, bg int32
	var bh, bi, Z, bj, bk, bl, bm, bn, x, bo, aa, bp, ab, bq, br, bs int32
	var bt, bu, bv, y, bw, ac, bx, ad, by, bz, bA, ae, bB, af, ag, bC int32
	var ah, z, bD, bE, bF, bG, ai, o, bH, bI, aj, bJ, bK, A, bL, ak int32
	var bM, al, bN, bO, bP, am, bQ, B, bR, bS, bT, e int32
	var bU, bV, bW, bX int64
	_ = aM
	an = m.G0
	l = an - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto o
	}
	c = p
	q = C
p:
	if q&255 == 10 {
		goto q
	}
	d = c
	F = q
r:
	switch F&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 10 {
		goto u
	}
	ah = d
	z = af
v:
	switch z {
	case 0:
		ai = 8599186
		goto e
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn668(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8580802, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aj
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+12)) = -1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bL == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4681(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[27]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn3328(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	c = D
	q = ap
	goto p
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bT
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	if aK == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bt = Fn3781(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bw == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4681(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[27]))
	if bA != 0 {
		goto c
	}
	if bt != 0 {
		goto A
	}
	e = l1 + 28
	goto b
s:
	if c != d {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	H = f
	i = f + 8
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = bV
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aw) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	K = Fn4568(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		r = K
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aA
i:
	m.StepsLeft = b - 1
	aB = Fn4564(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4681(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	d = E + 8
	F = aq
	goto r
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	i = d
	I = ar + 1
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	r = h
	goto i
z:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aL) < 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4413(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	if aO == 0 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4681(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
k:
	if c != d {
		goto G
	}
	m.StepsLeft = b - 1
	g = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = g
	j = g + 8
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(T))) = bX
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) < 2 {
		n = v
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	V = a3
J:
	m.StepsLeft = b - 1
	a4 = Fn4568(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a7
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	m.StepsLeft = b - 1
	W = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bk = Fn4564(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bo == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4681(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bs + 28
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Q
	j = d
	S = aW + 1
	goto H
I:
	V = k
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+12)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if be == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4681(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[27]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bB == 1 {
		B = ae
		goto g
	}
	e = ae
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	z = bC
	goto v
e:
	o = ai
	goto d
x:
	ai = 8641412
	goto e
w:
	o = 8654103
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ax, e, i, ay, az, P, x, n, Q, R, S, T, y, U, V int32
	var z, aA, aB, r, aC, W, A, X, Y, Z, B, C, aD, aE, aF, h int32
	var aa, D, E, ab, aG, ac, s, aH, aI, aJ, aK, F, aL, aM, aN, ad int32
	var aO, aP, c, aQ, ae, aR, aS, af, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, t, a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, ag, bd int32
	var be, v, bf, j, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, bw, bx, ah, by, bz, bA, bB, bC, bD, p int32
	var bE, bF, bG, bH, bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ai, I, aj, ak, bT, bU, bV, bW, w, bX, bY, k, bZ, b0, b1, b2 int32
	var al, b3, J, b4, b5, b6, b7, b8, b9, am, ca, cb, cc, cd, ce, an int32
	var K, f, ao, q, L, cf, cg, ap, ch, N, aq, ci, cj, ar, as, at int32
	var ck, cl, au, av, cm, g, cn, co, cp, aw, cq, cr, d int32
	var l int64
	_, _, _, _ = aC, b6, cd, co
	O = 0
	ax = m.G0
	e = ax - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if l2 == O {
		goto g
	}
	i = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == ay {
		h = i
		goto e
	}
	if l2 != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z == 2147483647 {
		h = i
		goto e
	}
	B = Z
	C = Y
r:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if B < aD {
		h = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+B*20)))
	h = aF
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = h
	if h != 0 {
		goto g
	}
	aa = 8598245
	if l2 == aa {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	D = l2
	E = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != aG {
		goto v
	}
	ac = 1
	if ab != 0 {
		D = D + ac
		E = E + ac
		goto u
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aI = Fn5474(m, aH, l2, e+76)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if F != 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	ad = m.T0[aN].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		goto k
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	P = Fn5540(m, az, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	n = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == 0 {
		h = i
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = (n - 1) & P
	S = Q + R<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		h = i
		goto e
	}
	y = S
	U = R
	V = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(z == 2147483647)|base.B2i32(P != V) == 0 {
		goto y
	}
z:
	r = U + 1
	aC = base.B2i32(r == n)
	if r == n {
		goto A
	}
	W = r
B:
	if r == n {
		goto C
	}
	A = y + 8
D:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		y = A
		U = W
		V = X
		goto x
	}
	h = i
	goto e
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+z<<3)))
	if aB == l2 {
		B = z
		C = x
		goto r
	}
	goto z
A:
	W = 0
	goto B
C:
	A = Q
	goto D
s:
	s = 1
	goto i
t:
	s = 0
	goto i
v:
	s = 0
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if aS != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	af = Fn5058(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if af != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	if aV == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	if aW == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a0 != 0 {
		goto n
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a1 != 0 {
		goto F
	}
	if uint32(l4) <= uint32(l3) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	a5 = Fn5439(m, a4, c, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	H = Fn5057(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if H == 0 {
		goto H
	}
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if bM != 0 {
		goto J
	}
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bQ = Fn5402(m, l0+108, bO, bP, c, H)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bQ & bS
	ai = 136
	I = H
	aj = -9
L:
	ak = l0 + ai
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bT & aj
	if I != 0 {
		aw = I
		goto o
	}
	d = c
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aM - 1
	c = F
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto l
n:
	if l3 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	u = Fn5241(m, l0, a8, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	goto d
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	t = Fn5241(m, l0, a2, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c
	goto d
o:
	cq = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = c
	goto b
f:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bU&8 != 0 {
		d = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if bW != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = c
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bX != 3 {
		d = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bY != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 != 105 {
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b1 != 100 {
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b2 != 0 {
		goto h
	}
	al = 1
	m.StepsLeft = b - 1
	b3 = Fn18814(m, k, al, al)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto M
	}
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b6 = Fn5385(m, l0+108, b5, k, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = c
	goto b
G:
	v = l3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l4) <= uint32(v) {
		goto P
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bf != 38 {
		v = v + 1
		goto O
	}
	m.StepsLeft = b - 1
	j = Fn6101(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bh == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	G = Fn5057(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	br = Fn5402(m, l0+108, bp, bq, c, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = 100
	I = G
	aj = br
	goto L
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if bt == 0 {
		p = j
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn5418(m, l1, l2, e+16, 50)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ah = Fn5400(m, l0+108, bw, bx, o, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if bz != 1 {
		goto V
	}
W:
	if base.B2i32(o == e+16)|base.B2i32(l1 == o) == 0 {
		goto X
	}
Y:
	if ah == 0 {
		p = j
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = ah
j:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bG = Fn5402(m, l0+108, bE, bF, c, p)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bG & bI
	aw = p
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bk = Fn5402(m, l0+108, bi, bj, c, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bk & bm
	d = c
	goto b
S:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = j
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Y
H:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bN | 8
	goto K
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	am = Fn5387(m, b8, b9, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if am < 0 {
		goto Z
	}
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	if c == f {
		g = f
		goto c
	}
	if an == 0 {
		goto ab
	}
	q = an
ac:
	L = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if L == 0 {
		goto ad
	}
ae:
	if K == 0 {
		g = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg == 13 {
		g = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto af
	}
	N = 0
ag:
	if L == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if aq == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	ar = Fn5149(m, aq, ci, N, cj)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		av = ar
		goto ah
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if as == 0 {
		g = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if at == 0 {
		g = f
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	au = Fn5149(m, at, ck, N, cl)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		g = f
		goto c
	}
	av = au
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(av)+40))
	g = base.B2i32(uint32(cm-3) < 2)
c:
	if g == 0 {
		d = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	co = Fn5391(m, l0+108, cn, k, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 539, 2, k, J, J, J, 8971115, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto N
Z:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = c
	goto b
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cd = Fn5385(m, l0+108, cc, k, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = c
	goto b
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao == 0 {
		g = f
		goto c
	}
	q = ao
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if cf == 0 {
		g = f
		goto c
	}
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = ch
	goto ag
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a6, c, j, a7, g, F, a8, am, an, u, a9, ba, v, bb, ao int32
	var ap, w, bc, bd, aq, G, ar, n, H, be, as, bf, f, k, bg, bh int32
	var I, J, K, at, bi, au, o, x, bj, bk, L, N, O, av, bl, aw int32
	var p, ax, h, bm, y, ay, P, Q, R, bn, az, aA, S, aB, T, U int32
	var V, W, aC, bo, aD, q, X, bp, z, aE, Y, Z, aa, bq, aF, aG int32
	var ab, aH, ac, br, ad, ae, af, aI, bs, aJ, r, aK, l, bt, bu, aL int32
	var ag, aM, s, ah, bv, bw, aN, aO, A, bx, by, aP, aQ, bz, bA, aR int32
	var aS, B, bB, bC, d, i, bD, aT, t, bE, aU, ai, bF, bG, aj, bH int32
	var bI, bJ, bK, bL, bM, bN, aV, bO, bP, bQ, aW, bR, bS, bT, bU, C int32
	var aX, ak, bV, aY, bW, bX, aZ, a0, a1, a2, bY, bZ, a3, b0, b1, b2 int32
	var a4, b3, b4, b5, b6, b7, D, a5, b8, b9, ca, E, e int32
	_, _, _, _, _, _, _ = a9, bc, bt, bx, bB, bW, b8
	al = 0
	a6 = m.G0
	c = a6 - 96
	m.G0 = c
	if l0 == al {
		e = al
		goto c
	}
	j = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a7 <= 0 {
		d = j
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		d = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		d = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	switch a8 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		d = j
	case 3:
		goto y
	case 4:
		goto z
	}
b:
	m.StepsLeft = b - 1
	i = Fn5406(m, l0, l1, l2, c+92)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aT < t {
		goto A
	}
	if t <= 0 {
		goto B
	}
	if 178956970 < uint32(t) {
		goto C
	}
	aU = 1
	ai = int32(uint32(t+aU)>>(uint(aU)%32)) + t
D:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bG = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aj = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, bF, ai*12)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aj != 0 {
		goto E
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bI&2 == 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return e
g:
	d = 1
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aP == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	aQ = Fn5086(m, aP, l3, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aQ == -5 {
		goto G
	}
	if 0 <= aQ {
		d = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	m.StepsLeft = b - 1
	bB = Fn5366(m, l0, aR, 504, 2, aS, l3, B, B, 8964040, c+32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = B
	goto b
y:
	v = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if v != 0 {
		goto H
	}
	aL = c + 92
	ag = 0
	if base.B2i32(l3 == ag)|base.B2i32(aL == ag) != 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aM == 58 {
		goto n
	}
	s = ag
	ah = aM
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto p
	}
	if ah != 58 {
		goto J
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s+1))))
	if bw == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
h:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	bx = Fn5366(m, l0, aN, 515, 2, l3, aO, A, A, 8967457, c+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = A
	goto b
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	u = 0
	m.StepsLeft = b - 1
	a9 = Fn5366(m, l0, am, 528, 2, an, u, u, u, 8956796, c+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = u
	goto b
w:
	d = 0
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == 1 {
		goto K
	}
	aq = c + 92
	G = 0
	if base.B2i32(l3 == G)|base.B2i32(aq == G) != 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ar == 58 {
		goto o
	}
	n = G
	H = ar
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto q
	}
	if H != 58 {
		goto M
	}
	as = l3 + n + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	f = as
N:
	if f == 0 {
		goto O
	}
	h = v
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bm - 2 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	m.StepsLeft = b - 1
	bt = Fn5366(m, l0, l, 519, 2, l, l, l, l, 8972816, c+80)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	w = 0
	m.StepsLeft = b - 1
	bc = Fn5366(m, l0, ao, 529, 2, ap, w, w, w, 8960073, c - -64)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = w
	goto b
o:
	f = 0
	goto N
q:
	goto o
M:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l3+1)))))
	n = n + 1
	H = be
	goto L
O:
	k = v
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bg - 2 {
	case 0:
		goto T
	default:
		goto e
	case 2:
		goto U
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != 0 {
		k = ax
		goto S
	}
	goto h
U:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	switch bj - 1 {
	case 0:
		goto f
	case 1:
		goto V
	default:
		goto e
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bh != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I == l3 {
		goto W
	}
	if I == 0 {
		goto X
	}
	if l3 == 0 {
		goto Y
	}
	J = I
	K = l3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if at != bi {
		goto aa
	}
	au = 1
	if at != 0 {
		J = J + au
		K = K + au
		goto Z
	}
	o = 1
i:
	if o == 0 {
		goto f
	}
	goto g
W:
	o = 1
	goto i
X:
	o = 0
	goto i
Y:
	o = 0
	goto i
aa:
	o = 0
	goto i
V:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bk != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if L == l3 {
		goto ab
	}
	if L == 0 {
		goto ac
	}
	if l3 == 0 {
		goto ad
	}
	N = L
	O = l3
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av != bl {
		goto af
	}
	aw = 1
	if av != 0 {
		N = N + aw
		O = O + aw
		goto ae
	}
	p = 1
j:
	if p != 0 {
		goto g
	}
	goto f
ab:
	p = 1
	goto j
ac:
	p = 0
	goto j
ad:
	p = 0
	goto j
af:
	p = 0
	goto j
d:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != 0 {
		h = aK
		goto P
	}
	goto h
R:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	switch bp - 1 {
	case 0:
		goto d
	case 1:
		goto ag
	default:
		goto e
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(y == l3)|base.B2i32(ay <= 0) != 0 {
		goto r
	}
	if y == 0 {
		goto ah
	}
	if l3 == 0 {
		goto ai
	}
	P = y
	Q = l3
	R = ay - 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aA = bn - az
	if aA != 0 {
		aB = aA
		goto ak
	}
	if R == 0 {
		goto r
	}
	S = 1
	if az != 0 {
		P = P + S
		Q = Q + S
		R = R - S
		goto aj
	}
r:
	aB = 0
ak:
	T = aB
s:
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == f {
		goto al
	}
	if U == 0 {
		goto am
	}
	if f == 0 {
		goto an
	}
	V = U
	W = f
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aC != bo {
		goto ap
	}
	aD = 1
	if aC != 0 {
		V = V + aD
		W = W + aD
		goto ao
	}
	q = 1
k:
	if q == 0 {
		goto d
	}
	goto g
ah:
	T = -1
	goto s
ai:
	T = 1
	goto s
al:
	q = 1
	goto k
am:
	q = 0
	goto k
an:
	q = 0
	goto k
ap:
	q = 0
	goto k
ag:
	z = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if z == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(z == l3)|base.B2i32(aE <= 0) != 0 {
		goto t
	}
	if z == 0 {
		goto aq
	}
	if l3 == 0 {
		goto ar
	}
	Y = z
	Z = l3
	aa = aE - 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aG = bq - aF
	if aG != 0 {
		aH = aG
		goto at
	}
	if aa == 0 {
		goto t
	}
	ab = 1
	if aF != 0 {
		Y = Y + ab
		Z = Z + ab
		aa = aa - ab
		goto as
	}
t:
	aH = 0
at:
	ac = aH
u:
	if ac != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if ad == f {
		goto au
	}
	if ad == 0 {
		goto av
	}
	if f == 0 {
		goto aw
	}
	ae = ad
	af = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aI != bs {
		goto ay
	}
	aJ = 1
	if aI != 0 {
		ae = ae + aJ
		af = af + aJ
		goto ax
	}
	r = 1
l:
	if r != 0 {
		goto g
	}
	goto d
aq:
	ac = -1
	goto u
ar:
	ac = 1
	goto u
au:
	r = 1
	goto l
av:
	r = 0
	goto l
aw:
	r = 0
	goto l
ay:
	r = 0
	goto l
n:
	goto h
p:
	goto n
J:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s+(l3+1)))))
	s = s + 1
	ah = bv
	goto I
G:
	m.StepsLeft = b - 1
	Fn5363(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = 0
	goto c
v:
	ak = aX + C*12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	if i == 0 {
		E = C
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bV != 4 {
		E = C
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aY == 0 {
		goto az
	}
	a0 = aY
aA:
	a1 = 0
	m.StepsLeft = b - 1
	a2 = Fn5084(m, a0, a1, a1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(bZ+a3*12)+8)) = a2
	if a2 != 0 {
		E = a3
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b0&2 != 0 {
		goto aB
	}
	a4 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, a4, b3, b4, 23, a4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = d
	goto c
A:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = aT
	aX = bE
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = bU
	aX = aj
	goto v
F:
	aW = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, aW, bR, bS, 23, aW)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = d
	goto c
C:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bL&2 != 0 {
		goto aC
	}
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, aV, bO, bP, 23, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = d
	goto c
B:
	ai = 10
	goto D
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = d
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E + 1
	e = d
	goto c
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b6+b7*12)+8)) = D
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	m.StepsLeft = b - 1
	b8 = Fn5366(m, l0, i, 1, 2, a5, D, D, D, 8962299, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = ca
	goto m
az:
	m.StepsLeft = b - 1
	bW = Fn5362(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aZ == 0 {
		goto aD
	}
	a0 = aZ
	goto aA
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn5551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, a1, a2, F, G, a3, a4, aa, s, a5, ab, ac, H, a6, I int32
	var ad, a7, a8, ae, af, v, w, x, c, y, l, z, A, a9, ag, t int32
	var ba, ah, ai, J, bb, K, aj, bc, u, n, q, L, ak, al, B, bd int32
	var am, an, N, ao, O, g, be, bf, P, Q, bg, bh, d, e, bi, bj int32
	var C, ap, D, aq, ar, as, f, at, au, E, av, aw, ax, ay, o, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, R, aI, aJ, bk, bl, bm, bn, bo int32
	var bp, bq, aK, aL, S, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, T int32
	var aV, aW, br, bs, bt, bu, bv, bw, bx, aX, aY, U, j, k, V, W int32
	var aZ, by, bz, bA, bB, X, Y, bC, bD, a0, Z, p int32
	h = 0
	if l0 == h {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	if l0 == l1 {
		goto r
	}
	i = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch a1 - i {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 6, 7:
		goto u
	default:
		c = l0
		y = h
		l = h
		z = i
	case 17:
		p = i
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 18 < uint32(A) {
		u = h
		goto f
	}
	if int32(1)<<(uint(A)%32)&408 == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 0 {
		goto w
	}
	ai = l1
x:
	J = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if J == 0 {
		u = l1
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bb != 1 {
		u = l1
		goto f
	}
	K = J
	aj = 2
y:
	bc = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bc {
		u = l1
		goto f
	}
	n = K
	q = aj
	L = l1
k:
	if n == c {
		goto z
	}
	if base.B2i32(q != 3)|base.B2i32(uint32(l) < 2) != 0 {
		goto l
	}
	an = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if N == 0 {
		goto l
	}
	if N != n {
		an = N
		goto A
	}
d:
	m.StepsLeft = b
	return 1
p:
	m.StepsLeft = b
	return -2
q:
	m.StepsLeft = b
	return -2
r:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return p
c:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bi == e {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bj == e {
		goto b
	}
	C = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ap != 0 {
		goto B
	}
	f = C
	at = d
C:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if au != 0 {
		goto D
	}
	ay = e
	o = C
E:
	if ay != at {
		goto F
	}
	if o <= f {
		S = e
		r = o
		goto m
	}
	az = (o - f) & 7
	if az == 0 {
		goto G
	}
	aA = o
	aB = e
	aC = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aA - aD
	aF = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	aG = aC - aD
	if aG != 0 {
		aA = aE
		aB = aF
		aC = aG
		goto H
	}
	aH = aE
	R = aF
I:
	if 4294967288 < uint32(f-o) {
		S = R
		r = f
		goto m
	}
	aI = aH
	aJ = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	aL = aI - 8
	if f < aL {
		aI = aL
		aJ = aK
		goto J
	}
	S = aK
	r = f
m:
	if f <= r {
		U = d
		goto n
	}
	aM = (f - r) & 7
	if aM == 0 {
		goto K
	}
	aN = f
	aO = d
	aP = aM
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	aR = aN - aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aT = aP - aQ
	if aT != 0 {
		aN = aR
		aO = aS
		aP = aT
		goto L
	}
	aU = aR
	T = aS
M:
	if 4294967288 < uint32(r-f) {
		U = T
		goto n
	}
	aV = aU
	aW = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	aY = aV - 8
	if r < aY {
		aV = aY
		aW = aX
		goto N
	}
	U = aX
n:
	j = U
	k = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if V == W {
		goto P
	}
	if V == 0 {
		goto Q
	}
	if W != 0 {
		j = W
		k = V
		goto O
	}
	m.StepsLeft = b
	return -2
i:
	d = l1
	e = l0
	goto c
g:
	c = v
	y = l0
	l = w
	z = x
	goto h
o:
	v = ae
	w = af
	x = 0
	goto g
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = a8
	af = 1
	goto o
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto R
	}
	ac = l0
S:
	H = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if H == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if a6 != 1 {
		goto U
	}
	I = H
	ad = 2
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if a7 < 0 {
		ae = I
		af = ad
		goto o
	}
	v = l0
	w = 0
	x = i
	goto g
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != 1 {
		c = l0
		y = h
		l = h
		z = i
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 <= F {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 0 <= G {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a3 != a4 {
		goto i
	}
	if G < F {
		goto d
	}
	if !(G <= F) {
		goto b
	}
	c = l0
	y = 0
	l = h
	z = i
	goto h
R:
	s = aa
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a5 == 1 {
		I = s
		ad = 3
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ab != 0 {
		s = ab
		goto W
	}
	ac = s
	goto S
T:
	v = l0
	w = h
	x = i
	goto g
U:
	v = l0
	w = h
	x = i
	goto g
j:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be != 1 {
		d = g
		e = c
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf != 1 {
		d = g
		e = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= P {
		d = g
		e = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= Q {
		d = g
		e = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bg != bh {
		d = g
		e = c
		goto c
	}
	if Q < P {
		goto d
	}
	if Q <= P {
		d = g
		e = c
		goto c
	}
	goto b
f:
	if z != 0 {
		g = l1
		goto j
	}
	n = l1
	q = 0
	L = u
	goto k
v:
	if A == 2 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		n = a9
		q = 1
		L = l1
		goto k
	}
	if A != 18 {
		u = h
		goto f
	}
	goto d
w:
	t = ag
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ba == 1 {
		K = t
		aj = 3
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ah != 0 {
		t = ah
		goto X
	}
	ai = t
	goto x
z:
	if q == l {
		goto Y
	}
	if l < q {
		goto Z
	}
	am = -1
aa:
	m.StepsLeft = b
	return am
Y:
	ak = L
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = -1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if B == 0 {
		p = al
		goto a
	}
	if B == y {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bd != 1 {
		ak = B
		goto ab
	}
	p = al
	goto a
Z:
	am = 1
	goto aa
l:
	if base.B2i32(l != 3)|base.B2i32(q < 2) != 0 {
		g = n
		goto j
	}
	ao = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if O == 0 {
		g = n
		goto j
	}
	if O != c {
		ao = O
		goto ac
	}
	p = -1
	goto a
B:
	D = ap
	aq = C
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == e {
		p = 1
		goto a
	}
	ar = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if as != 0 {
		D = as
		aq = ar
		goto ad
	}
	f = ar
	at = D
	goto C
D:
	E = au
	av = C
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		goto b
	}
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ax != 0 {
		E = ax
		av = aw
		goto ae
	}
	ay = E
	o = aw
	goto E
F:
	m.StepsLeft = b
	return -2
G:
	aH = o
	R = e
	goto I
K:
	aU = f
	T = d
	goto M
P:
	aZ = 1
	by = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if k == by {
		p = aZ
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bz == k {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bA != 1 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 1 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= X {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= Y {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bC != bD {
		goto e
	}
	if Y < X {
		goto d
	}
	if Y <= X {
		goto e
	}
	goto b
Q:
	m.StepsLeft = b
	return -2
e:
	a0 = k
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if Z == 0 {
		goto b
	}
	if j != Z {
		a0 = Z
		goto af
	}
	p = aZ
	goto a
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, X, Y, Z, aa, ab, ac, ad, a5, e, a6, ae, j, o, af int32
	var y, a7, z, a8, a9, ba, bb, bc, bd, be, bf, ag, ah, ai, f, aj int32
	var bg, c, bh, bi, bj, ak, A, B, d, C, al, am, D, r, bk, E int32
	var an, ao, g, F, p, G, bl, ap, H, bm, bn, bo, I, aq, ar, as int32
	var at, bp, au, bq, av, aw, ax, J, br, s, bs, K, ay, az, h, L int32
	var q, N, bt, aA, O, bu, bv, bw, P, aB, aC, aD, aE, bx, aF, by int32
	var aG, aH, aI, aJ, Q, R, aK, k, t, S, bz, bA, bB, bC, aL, l int32
	var u, bD, bE, bF, aM, aN, bG, bH, bI, aO, bJ, bK, aP, bL, bM, bN int32
	var aQ, bO, bP, bQ, bR, bS, T, bT, bU, aR, aS, i, aT, aU, v, aV int32
	var bV, bW, U, w, bX, aW, aX, aY, bY, aZ, bZ, b0, b1, V, x, a0 int32
	var W, a1, b2, b3, b4, a2, b5, b6, a3, b7, b8 int32
	n = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a4 != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto o
	}
	ad = X
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	e = m.T0[a5].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if e == 0 {
		aW = n
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		goto q
	}
	f = n
	aj = 1
r:
	bg = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		U = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	bi = Fn5136(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	if f == 0 {
		goto s
	}
	ak = 1
	A = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	d = A + 1
	if uint32(d) < uint32(f) {
		goto u
	}
v:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if R == Q {
		v = Q
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK == 0 {
		v = Q
		goto h
	}
	k = ak
	t = aK
	S = R
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	switch bz - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = -1
	}
d:
	aT = S + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		k = i
		t = aU
		S = aT
		goto w
	}
	v = i
h:
	if d != f {
		ak = v
		A = d
		goto t
	}
	aV = v
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if aj == 0 {
		goto A
	}
B:
	switch aV - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	m.StepsLeft = b
	return
o:
	Z = X
	aa = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z + 4
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if ac != 0 {
		Z = ab
		aa = ac
		goto E
	}
	ad = ab
	goto p
i:
	if V != 0 {
		goto F
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
f:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aY == aX {
		goto H
	}
	aZ = aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5520(m, aY, aZ, b0, 18, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	V = aW
	goto i
a:
	m.StepsLeft = b
	return
g:
	if l1 != 0 {
		aW = U
		goto f
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5520(m, w, w, w, 18, w)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	V = U
	goto i
q:
	j = ae
	o = e
	af = n
	y = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	z = m.T0[a7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z == 0 {
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ba = Fn5738(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn5738(m, l1, j, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	ag = y + 1
	ah = af + base.B2i32(a9 == 3)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai != 0 {
		j = ai
		o = o + 4
		af = ah
		y = ag
		goto J
	}
	f = ag
	aj = base.B2i32(ah == 0)
	goto r
s:
	aV = 1
	goto z
u:
	C = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e + C<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if D == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if r == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if bk == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto c
	}
	an = r + 4
	ao = 0
	g = D
	F = E
	p = an
	G = base.B2i32(base.B2i32(E == ao) == ao)
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bn = Fn5739(m, bm, F)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = p + 4
	if I == 0 {
		av = g
		aw = I
		ax = aq
		goto k
	}
	ar = g
	as = I
	at = aq
N:
	g = ar
	F = as
	p = at
	G = 1
	goto j
b:
	aJ = C + 1
	if aJ != f {
		C = aJ
		goto K
	}
	goto v
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if J == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	s = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if s == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if bs == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto b
	}
	ay = s + 4
	az = 0
	h = J
	L = K
	q = ay
	N = base.B2i32(base.B2i32(K == az) == az)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bv = Fn5739(m, bu, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = q + 4
	if P == 0 {
		aG = h
		aH = P
		aI = aB
		goto m
	}
	aC = h
	aD = P
	aE = aB
Q:
	h = aC
	L = aD
	q = aE
	N = 1
	goto l
k:
	g = av
	F = aw
	p = ax
	G = 0
	goto j
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 0
	m.StepsLeft = b - 1
	Fn5723(m, l1, bp, 1021, 8968861, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl == 0 {
		goto c
	}
	ap = g + 4
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		av = ap
		aw = H
		ax = p
		goto k
	}
	ar = ap
	as = H
	at = an
	goto N
m:
	h = aG
	L = aH
	q = aI
	N = 0
	goto l
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 0
	m.StepsLeft = b - 1
	Fn5723(m, l1, bx, 1001, 8968902, aF, aF)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
O:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt == 0 {
		goto b
	}
	aA = h + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == 0 {
		aG = aA
		aH = O
		aI = q
		goto m
	}
	aC = aA
	aD = O
	aE = ay
	goto Q
y:
	l = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u != 0 {
		goto R
	}
	if l == 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bR = Fn5146(m, aQ, 8397910, l, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = bR
n:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	if bU != 0 {
		goto U
	}
	aR = k
V:
	if T != 0 {
		goto W
	}
	aS = aR
X:
	i = aS
	goto d
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bB = Fn5146(m, bA, 8420205, 0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto Y
	}
	aL = k
Z:
	i = aL
	goto d
Y:
	aL = -1
	goto Z
R:
	if l == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bG == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bJ = Fn5146(m, aN, u, l, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto ac
	}
	aP = k
ad:
	i = aP
	goto d
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bE = Fn5146(m, bD, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto ae
	}
	aM = k
af:
	i = aM
	goto d
ae:
	aM = -1
	goto af
ab:
	m.StepsLeft = b - 1
	bH = Fn5146(m, aN, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	aO = k
ah:
	i = aO
	goto d
ag:
	aO = -1
	goto ah
ac:
	aP = -1
	goto ad
S:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bM = Fn5146(m, bL, 8397910, 0, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = bM
	goto n
T:
	m.StepsLeft = b - 1
	bP = Fn5146(m, aQ, 8397910, 0, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = bP
	goto n
U:
	aR = 2
	goto V
W:
	aS = -1
	goto X
A:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bW = bV | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bW)
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b
	return
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = bY
	goto I
F:
	x = e
	a0 = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if W != 0 {
		goto aj
	}
ak:
	a3 = a0 - 1
	if a3 != 0 {
		x = x + 4
		a0 = a3
		goto ai
	}
	goto G
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a1 != 0 {
		goto al
	}
	a2 = W
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ak
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = b4
	goto am
}
func Fn5848(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ao, e, c, E, ap, f, F, aq, ar, g, G, as, at, H, au int32
	var av, aw, h, I, ax, ay, i, J, az, aA, K, aB, aC, aD, aE, aF int32
	var j, L, aG, aH, k, N, aI, aJ, O, aK, P, aL, aM, aN, l, Q int32
	var aO, aP, n, R, aQ, aR, aS, aT, o, S, aU, aV, p, T, aW, aX int32
	var aY, aZ, q, U, a0, a1, r, V, a2, a3, s, W, a4, a5, a6, a7 int32
	var a8, a9, t, X, ba, bb, u, Y, bc, bd, be, bf, v, Z, bg, bh int32
	var w, aa, bi, bj, ab, x, ac, bk, bl, ad, bm, bn, bo, bp, y, ae int32
	var bq, br, z, af, bs, bt, A, ag, bu, bv, ah, bw, bx, ai, d, aj int32
	var ak, by, bz, bA, bB, bC, B, al, bD, bE, C, am, bF, bG, bH, bI int32
	var bJ, bK, an, bL int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
n:
	if 0 < D {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto o
p:
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(ao+e<<2)))
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	switch E - 2 {
	case 0, 19:
		goto s
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto b
	case 2, 3:
		goto t
	case 4, 5, 6:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 20, 21, 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	default:
	}
	switch E - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	an = e + 1
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if an < bL {
		e = an
		goto r
	}
	goto q
D:
	bJ = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bJ].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
z:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(B)))
	bD = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bD].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	C = al
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(C)))
	bF = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bF].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if am != 0 {
		C = am
		goto F
	}
c:
	bH = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bH].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(y)))
	bq = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bq].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	z = ae
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(z)))
	bs = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bs].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if af != 0 {
		z = af
		goto G
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A != 0 {
		goto H
	}
I:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if ai != 0 {
		goto J
	}
K:
	bB = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bB].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(v)))
	bg = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	w = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(w)))
	bi = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bi].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aa != 0 {
		w = aa
		goto L
	}
e:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if ab != 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ad != 0 {
		goto O
	}
P:
	bo = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bo].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
y:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(t)))
	ba = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	u = X
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)))
	bc = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bc].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		u = Y
		goto Q
	}
f:
	be = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[be].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if q == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(q)))
	a0 = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
	r = U
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(r)))
	a2 = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto R
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if s != 0 {
		goto S
	}
T:
	a8 = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[a8].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
u:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(o)))
	aU = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	p = S
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(p)))
	aW = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T != 0 {
		p = T
		goto U
	}
h:
	aY = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	aO = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto i
	}
	n = Q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)))
	aQ = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto V
	}
i:
	aS = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(j)))
	aG = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aG].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	k = L
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	aI = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aI].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto W
	}
j:
	O = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if O != 0 {
		goto X
	}
Y:
	P = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if P != 0 {
		goto Z
	}
aa:
	aM = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	aE = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	ax = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	i = I
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	az = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[az].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if J != 0 {
		i = J
		goto ab
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if K != 0 {
		goto ac
	}
ad:
	aC = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	aq = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[aq].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	g = F
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	as = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto ae
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if H != 0 {
		goto af
	}
ag:
	av = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn5844(m, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
af:
	m.StepsLeft = a - 1
	Fn6023(m, H)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto ag
ac:
	m.StepsLeft = a - 1
	Fn6023(m, K)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ad
X:
	m.StepsLeft = a - 1
	Fn5111(m, O)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn6023(m, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto aa
S:
	W = *(*int32)(unsafe.Add(b, uint32(s)))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
ah:
	a4 = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, W)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto ai
M:
	x = ab
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	bk = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ac != 0 {
		x = ac
		goto aj
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, ad)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
H:
	ag = *(*int32)(unsafe.Add(b, uint32(A)+16))
	if ag != 0 {
		goto ak
	}
	ah = A
al:
	bw = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bw].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
ak:
	m.StepsLeft = a - 1
	Fn5685(m, ag)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ah = bv
	goto al
J:
	d = ai
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if ak != 0 {
		goto an
	}
m:
	bz = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		d = aj
		goto am
	}
	goto K
an:
	m.StepsLeft = a - 1
	Fn5685(m, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aF, e, aG, aH, j, aI, S, t, aJ, aK, T, aL, aM, aN, aO int32
	var U, aP, aQ, u, k, v, aR, aS, aT, V, w, aU, aV, aW, aX, aY int32
	var W, x, f, d, X, Y, G, Z, l, aa, n, ab, y, ac, aZ, ad int32
	var a0, z, A, a1, ae, B, af, ag, H, a2, ah, ai, a3, a4, a5, aj int32
	var I, a6, a7, a8, a9, ak, ba, h, J, bb, g, bc, al, K, bd, C int32
	var L, be, N, am, bf, an, ao, bg, ap, aq, O, ar, bh, as, bi, o int32
	var at, bj, au, bk, bl, bm, D, av, aw, bn, ax, ay, P, az, bo, p int32
	var E, aA, bp, q, i, Q, bq, F, R, br, bs, aB, bt, bu, aC, bv int32
	var bw, r, aD, bx, by, aE, bz, bA, c int32
	var bB int64
	_ = a1
	s = 0
	aF = m.G0
	e = aF - 32
	m.G0 = e
	if l1 == s {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aG != aH {
		goto f
	}
	c = s
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j <= aI {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 2147483647 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+v*20)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aS == aT {
		goto q
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if aV&32 == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<3)+4))
	if aW != aY {
		goto c
	}
	c = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto g
m:
	if j <= 0 {
		goto r
	}
	if 89478485 < uint32(j) {
		goto d
	}
	S = 1
	t = int32(uint32(j+S)>>(uint(S)%32)) + j
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	T = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, aJ, t<<3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if T == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	U = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, aN, t*20)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if U == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U
	goto n
r:
	t = 16
	goto s
b:
	m.StepsLeft = b
	return 0
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	F = bq + i<<3
	if l1 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = bu + i*20
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aC
	aD = bw
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = by
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = i + aE
	c = aE
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = x & (d - 1)
	G = X + Y<<3
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != 0 {
		goto w
	}
	ag = G
	H = s
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = 1
	if uint32(int32(uint32(d)>>(uint(ah)%32))) < uint32(a2+ah) {
		goto y
	}
	if H != 0 {
		goto z
	}
	ai = ag
A:
	p = f
	E = ai
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aA
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bp + 1
	q = p
	i = aA
	Q = 2147483647
	goto e
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 0 {
		goto v
	}
	goto p
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	q = k
	i = W
	Q = v
	goto e
q:
	if l3 != 0 {
		goto B
	}
	V = 8482406
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 42, 3, V, w, w, w, 8973484, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = w
	goto a
B:
	c = 0
	goto a
h:
	if d != 0 {
		goto C
	}
	h = 16
D:
	J = h << 3
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	g = m.T0[bb].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if g == 0 {
		goto g
	}
	if J != 0 {
		goto E
	}
F:
	al = h - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bd != 0 {
		goto G
	}
	au = K
H:
	bk = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	av = al & x
	aw = g + av<<3
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bn == 0 {
		p = D
		E = aw
		goto i
	}
	ax = av
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	if ay != h {
		goto J
	}
	P = 0
K:
	az = g + P<<3
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if bo != 0 {
		ax = P
		goto I
	}
	p = D
	E = az
	goto i
y:
	if 0 <= d {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	c = -1
	goto a
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+y*20)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a4 == a5 {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a7&32 == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if a8 != a9 {
		goto j
	}
	c = 0
	goto a
w:
	l = G
	aa = Y
	n = s
	ab = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y == 2147483647 {
		goto O
	}
	if ab != x {
		z = n
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ad = aZ + y<<3
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a0 == u {
		goto L
	}
	z = n
k:
	A = aa + 1
	a1 = base.B2i32(A == d)
	if A == d {
		goto P
	}
	ae = A
Q:
	if A == d {
		goto R
	}
	B = l + 8
S:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 0 {
		l = B
		aa = ae
		n = z
		ab = af
		goto N
	}
	ag = B
	H = z
	goto x
O:
	if n != 0 {
		goto T
	}
	ac = l
U:
	z = ac
	goto k
T:
	ac = n
	goto U
P:
	ae = 0
	goto Q
R:
	B = X
	goto S
z:
	ai = H
	goto A
M:
	if l3 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aj = 8482406
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	I = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 42, 3, aj, u, I, I, 8973427, e+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	c = I
	goto a
V:
	c = 0
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	q = f
	i = ak
	Q = y
	goto e
C:
	h = d << 1
	goto D
E:
	base.MemoryFill(m, g, int32(0), J)
	goto F
G:
	C = K
	L = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	N = be + L<<3
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if am == 0 {
		o = C
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bf == 2147483647 {
		o = C
		goto l
	}
	an = am & al
	ao = g + an<<3
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bg != 0 {
		goto X
	}
	as = ao
Y:
	bB = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = bB
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	o = bi
l:
	at = L + 1
	bj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(at) < uint32(bj) {
		C = o
		L = at
		goto W
	}
	au = o
	goto H
X:
	ap = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	if aq != h {
		goto aa
	}
	O = 0
ab:
	ar = g + O<<3
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bh != 0 {
		ap = O
		goto Z
	}
	as = ar
	goto Y
aa:
	O = aq
	goto ab
J:
	P = ay
	goto K
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	br = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = bs + i*20
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	r = aB
	aD = R
	goto u
}
func Fn6175(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, cs, aD, bo, ct, bp, aE, W, bq, X, cu, cv, aF, Y, cw, e int32
	var f, c, Z, cx, aa, aG, ab, cy, ac, aH, ad, cz, br, ae, aI, af int32
	var cA, bs, k, l, A, cB, ag, aJ, cC, bt, bu, bv, bw, aK, bx, aL int32
	var s, t, ah, by, cD, bz, bA, aM, ai, cE, aj, aN, ak, cF, al, aO int32
	var am, cG, bB, an, aP, ao, cH, bC, n, o, B, cI, ap, aQ, cJ, bD int32
	var bE, bF, bG, aR, bH, aS, u, v, aq, bI, cK, bJ, bK, bL, bM, bN int32
	var aT, C, aU, D, aV, bO, cL, cM, aW, bP, bQ, bR, aX, aY, cN, cO int32
	var cP, aZ, p, a0, a1, bS, bT, g, d, a2, bU, a3, bV, E, ar, as int32
	var cQ, cR, bW, a4, at, bX, bY, F, bZ, b0, b1, a5, a6, au, av, cS int32
	var b2, b3, a7, a8, aw, b4, b5, G, b6, b7, b8, a9, ax, H, ba, b9 int32
	var w, I, cT, J, ca, x, cU, cV, cb, bb, K, ay, cW, cc, q, cX int32
	var cd, bc, L, h, bd, N, ce, cf, az, cY, cg, cZ, c0, ch, ci, O int32
	var c1, y, c2, aA, P, j, c3, be, c4, cj, z, ck, bf, cl, c5, Q int32
	var bg, r, cm, cn, bh, R, bi, S, bj, co, c6, c7, bk, cp, cq, cr int32
	var bl, bm, c8, c9, da, aB, bn, db, aC, T, dc, U, V int32
	i = 0
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cs != 7 {
		V = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	bo = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	ct = *(*int32)(unsafe.Add(b, uint32(aD)+16))
	bp = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	aE = bp
	W = ct + bp*(bo<<1&8^24)
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == 0 {
		V = i
		goto a
	}
	if bo&4 != 0 {
		goto E
	}
	X = W - 24
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(W-16))))
	if cu != 12 {
		goto F
	}
	cv = *(*int32)(unsafe.Add(b, uint32(X)))
	aF = X
	Y = cv
o:
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if cw != 6 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(Y)))
	f = e + 16
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	Z = 0
	if base.B2i32(f&3 == Z)|base.B2i32(c == Z) == Z {
		goto G
	}
	k = f
	l = c
	A = base.B2i32(c != Z)
e:
	if A == 0 {
		goto p
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(58 == cB)|base.B2i32(uint32(l) < 4) == 0 {
		goto H
	}
	bx = k
	aL = l
I:
	if aL == 0 {
		goto p
	}
	s = bx
	t = aL
b:
	ah = s
	by = t
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 58 == cD {
		goto K
	}
	bz = 1
	bA = by - bz
	if bA != 0 {
		ah = ah + bz
		by = bA
		goto J
	}
p:
	aM = 0
L:
	if aM == 0 {
		V = i
		goto a
	}
	ai = 0
	if base.B2i32(f&3 == ai)|base.B2i32(c == ai) == ai {
		goto M
	}
	n = f
	o = c
	B = base.B2i32(c != ai)
f:
	if B == 0 {
		goto q
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(32 == cI)|base.B2i32(uint32(o) < 4) == 0 {
		goto N
	}
	bH = n
	aS = o
O:
	if aS == 0 {
		goto q
	}
	u = bH
	v = aS
c:
	aq = u
	bI = v
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if 32 == cK {
		goto Q
	}
	bJ = 1
	bK = bI - bJ
	if bK != 0 {
		aq = aq + bJ
		bI = bK
		goto P
	}
q:
	bL = 0
R:
	if uint32(bL) < uint32(aM) {
		V = i
		goto a
	}
	if uint32(c) < 13 {
		goto h
	}
	bM = 8853169
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bN != 0 {
		goto S
	}
	bR = bM
T:
	aX = bR
	aY = 0
r:
	m.StepsLeft = a - 1
	cN = Fn18479(m, aY)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	m.StepsLeft = a - 1
	cP = Fn18479(m, cO)
	b = m.M
	a = m.StepsLeft
	if cN-cP != 0 {
		goto h
	}
	aZ = c + f
	p = e + 29
	a0 = e + 30
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) <= uint32(p) {
		goto s
	}
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	switch a1 - 10 {
	case 0, 3:
		bS = 1
		goto V
	default:
	}
	bS = base.B2i32(a1 == 9) | base.B2i32(a1 == 32)
V:
	if bS == 0 {
		goto s
	}
	bT = 1
	p = p + bT
	a0 = a0 + bT
	goto U
a:
	m.StepsLeft = a
	return V
h:
	aE = aE - 1
	W = aF
	goto D
E:
	bq = W - 16
	aF = bq
	Y = bq
	goto o
F:
	aF = X
	Y = X
	goto o
G:
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cx == 58 {
		goto W
	}
	aa = c - 1
	aG = 0
	ab = e + 17
	if base.B2i32(ab&3 == aG)|base.B2i32(aa == aG) != 0 {
		k = ab
		l = aa
		A = base.B2i32(aa != aG)
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cy == 58 {
		s = ab
		t = aa
		goto b
	}
	ac = c - 2
	aH = 0
	ad = e + 18
	if base.B2i32(ad&3 == aH)|base.B2i32(ac == aH) != 0 {
		k = ad
		l = ac
		A = base.B2i32(ac != aH)
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cz == 58 {
		s = ad
		t = ac
		goto b
	}
	br = 3
	ae = c - br
	aI = 0
	af = e + 19
	if base.B2i32(af&br == aI)|base.B2i32(ae == aI) != 0 {
		k = af
		l = ae
		A = base.B2i32(ae != aI)
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cA == 58 {
		s = af
		t = ae
		goto b
	}
	bs = c - 4
	k = e + 20
	l = bs
	A = base.B2i32(bs != 0)
	goto e
W:
	s = f
	t = c
	goto b
H:
	ag = k
	aJ = l
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = *(*int32)(unsafe.Add(b, uint32(ag)))
	bt = cC ^ 976894522
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		s = ag
		t = aJ
		goto b
	}
	bv = 4
	bw = ag + bv
	aK = aJ - bv
	if 3 < uint32(aK) {
		ag = bw
		aJ = aK
		goto X
	}
	bx = bw
	aL = aK
	goto I
K:
	aM = ah
	goto L
M:
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cE == 32 {
		goto Y
	}
	aj = c - 1
	aN = 0
	ak = e + 17
	if base.B2i32(ak&3 == aN)|base.B2i32(aj == aN) != 0 {
		n = ak
		o = aj
		B = base.B2i32(aj != aN)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cF == 32 {
		u = ak
		v = aj
		goto c
	}
	al = c - 2
	aO = 0
	am = e + 18
	if base.B2i32(am&3 == aO)|base.B2i32(al == aO) != 0 {
		n = am
		o = al
		B = base.B2i32(al != aO)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cG == 32 {
		u = am
		v = al
		goto c
	}
	bB = 3
	an = c - bB
	aP = 0
	ao = e + 19
	if base.B2i32(ao&bB == aP)|base.B2i32(an == aP) != 0 {
		n = ao
		o = an
		B = base.B2i32(an != aP)
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cH == 32 {
		u = ao
		v = an
		goto c
	}
	bC = c - 4
	n = e + 20
	o = bC
	B = base.B2i32(bC != 0)
	goto f
Y:
	u = f
	v = c
	goto c
N:
	ap = n
	aQ = o
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(ap)))
	bD = cJ ^ 538976288
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		u = ap
		v = aQ
		goto c
	}
	bF = 4
	bG = ap + bF
	aR = aQ - bF
	if 3 < uint32(aR) {
		ap = bG
		aQ = aR
		goto Z
	}
	bH = bG
	aS = aR
	goto O
Q:
	bL = aq
	goto R
S:
	aT = e + 17
	C = bM
	aU = 12
	D = bN
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bO = 0
	if base.B2i32(aV == bO)|base.B2i32(aU == bO) != 0 {
		aX = C
		aY = D
		goto r
	}
	if D != aV {
		goto ab
	}
ac:
	aW = 1
	bP = C + aW
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if bQ != 0 {
		aT = aT + aW
		C = bP
		aU = aU - aW
		D = bQ
		goto aa
	}
	bR = bP
	goto T
ab:
	m.StepsLeft = a - 1
	cL = Fn18479(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn18479(m, aV)
	b = m.M
	a = m.StepsLeft
	if cL != cM {
		aX = C
		aY = D
		goto r
	}
	goto ac
ad:
	g = aZ
	d = aZ
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(p) {
		goto af
	}
	a2 = 1
	bU = d - a2
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(bU))))
	switch a3 - 10 {
	case 0, 3:
		bV = a2
		goto ag
	default:
	}
	bV = base.B2i32(a3 == 9) | base.B2i32(a3 == 32)
ag:
	if bV != 0 {
		g = g - a2
		d = bU
		goto ae
	}
af:
	E = 0
	ar = a0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = E + p
	cQ = base.B2i32(uint32(d) <= uint32(as))
	if uint32(d) <= uint32(as) {
		goto t
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cR == 47 {
		goto t
	}
	bW = 1
	E = E + bW
	ar = ar + bW
	goto ah
s:
	goto ad
ai:
	if E == 0 {
		goto aj
	}
	a4 = p
	at = E
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = 0
	bY = base.B2i32(at != bX)
	if at == bX {
		a5 = bY
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	bZ = F - 33
	if int32(1)<<(uint(bZ)%32)&13949 != 0 {
		goto al
	}
	b0 = 0
am:
	if b0|base.B2i32(uint32(F-94) < 3) != 0 {
		goto j
	}
	switch F - 124 {
	case 0, 2:
		goto j
	default:
	}
	if uint32((F-48)&255) < 10 {
		goto j
	}
	if 25 < uint32((F&223-65)&255) {
		a5 = bY
		goto i
	}
j:
	b1 = 1
	a4 = a4 + b1
	at = at - b1
	goto ak
t:
	goto ai
d:
	V = U
	goto a
an:
	if a5|cQ != 0 {
		U = i
		goto d
	}
	a6 = as + 1
	au = ar
	av = a6
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(av) {
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if cS == 59 {
		goto u
	}
	b2 = 1
	au = au + b2
	av = av + b2
	goto ao
i:
	goto an
aj:
	a5 = 1
	goto i
al:
	b0 = base.B2i32(uint32(bZ) <= 13)
	goto am
ap:
	if uint32(g) < uint32(au) {
		goto aq
	}
	b3 = au
ar:
	a7 = b3 - ar
	if a7 == 0 {
		goto as
	}
	a8 = a6
	aw = a7
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = 0
	b5 = base.B2i32(aw != b4)
	if aw == b4 {
		a9 = b5
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	b6 = G - 33
	if int32(1)<<(uint(b6)%32)&13949 != 0 {
		goto au
	}
	b7 = 0
av:
	if b7|base.B2i32(uint32(G-94) < 3) != 0 {
		goto l
	}
	switch G - 124 {
	case 0, 2:
		goto l
	default:
	}
	if uint32((G-48)&255) < 10 {
		goto l
	}
	if 25 < uint32((G&223-65)&255) {
		a9 = b5
		goto k
	}
l:
	b8 = 1
	a8 = a8 + b8
	aw = aw - b8
	goto at
u:
	goto ap
aq:
	b3 = g
	goto ar
aw:
	if a9 != 0 {
		U = i
		goto d
	}
	ax = a7 + a6
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(ax) {
		U = i
		goto d
	}
	H = ax + 1
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(H) {
		goto ay
	}
	ba = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	switch ba - 10 {
	case 0, 3:
		b9 = 1
		goto az
	default:
	}
	b9 = base.B2i32(ba == 9) | base.B2i32(ba == 32)
az:
	if b9 == 0 {
		w = H
		goto w
	}
	H = H + 1
	goto ax
k:
	goto aw
as:
	a9 = 1
	goto k
au:
	b7 = base.B2i32(uint32(b6) <= 13)
	goto av
aA:
	I = w
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(I) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	switch cT - 59 {
	case 0, 2:
		J = I
		goto x
	default:
	}
	I = I + 1
	goto aB
w:
	goto aA
ay:
	w = g
	goto w
aD:
	ca = J - w
	x = w + ca
	if uint32(d) <= uint32(x) {
		U = i
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cU == 59 {
		ax = x
		goto v
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(x)+1)))
	if cV != 34 {
		goto aE
	}
	m.StepsLeft = a - 1
	q = Fn5014(m, (J^-1+g)&-8+24)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	cd = q + 16
	bc = x
	L = 0
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = h + bc
	N = bd + 2
	if uint32(d) <= uint32(N) {
		goto y
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if base.B2i32(ce == 34)|base.B2i32(ce == 92) != 0 {
		goto y
	}
	h = h + 1
	goto aG
x:
	goto aD
aC:
	J = g
	goto x
g:
	*(*int32)(unsafe.Add(b, uint32(T))) = 0
	m.StepsLeft = a - 1
	Fn4966(m, T)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto m
	}
	ax = aC
	goto v
aH:
	db = 0
	*(*uint8)(unsafe.Add(b, uint32(be))) = uint8(db)
	aC = aA
	T = j
	goto g
n:
	if ca != 7 {
		aC = Q
		T = r
		goto g
	}
	cm = 8449299
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cn != 0 {
		goto aI
	}
	cr = cm
aJ:
	bl = cr
	bm = 0
z:
	m.StepsLeft = a - 1
	c8 = Fn18479(m, bm)
	b = m.M
	a = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	m.StepsLeft = a - 1
	da = Fn18479(m, c9)
	b = m.M
	a = m.StepsLeft
	if c8-da != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = 0
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == bg {
		goto aL
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(aB+r+16))))
	if base.B2i32(bn != 9)&(base.B2i32(bn == 127)|base.B2i32(uint32(bn) < 32)) != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = aB + 1
	goto aK
A:
	P = aA - bb
	m.StepsLeft = a - 1
	j = Fn5014(m, P&-8+24)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	be = j + 16
	if P != 0 {
		goto aM
	}
aN:
	c4 = 0
	*(*uint8)(unsafe.Add(b, uint32(P+be))) = uint8(c4)
	if uint32(g) < uint32(ay) {
		goto aO
	}
	cj = ay
aP:
	z = cj - J - 2
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == -1 {
		goto aH
	}
	ck = z + j
	bf = int32(*(*int8)(unsafe.Add(b, uint32(ck+16))))
	switch bf - 10 {
	case 0, 3:
		cl = 1
		goto aR
	default:
	}
	cl = base.B2i32(bf == 9) | base.B2i32(bf == 32)
aR:
	if cl != 0 {
		goto aS
	}
	c5 = 0
	*(*uint8)(unsafe.Add(b, uint32(ck+17))) = uint8(c5)
	Q = aA
	bg = z + 1
	r = j
	goto n
aE:
	cb = 1
	bb = x + cb
	K = bb
	ay = J + cb
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(K) {
		goto aU
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if cW == 59 {
		aA = K
		goto A
	}
	cc = 1
	K = K + cc
	ay = ay + cc
	goto aT
aU:
	aA = g
	goto A
m:
	m.StepsLeft = a
	return 0
B:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = O
	c1 = 0
	*(*uint8)(unsafe.Add(b, uint32(O+cd))) = uint8(c1)
	y = ci
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(y) {
		Q = y
		bg = O
		r = q
		goto n
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if c2 == 59 {
		Q = y
		bg = O
		r = q
		goto n
	}
	y = y + 1
	goto aV
aW:
	ci = ch
	O = h + L
	goto B
aX:
	cf = L + cd
	if h != 0 {
		goto aY
	}
aZ:
	if uint32(d) <= uint32(N) {
		goto a0
	}
	az = bd + 3
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cY != 92 {
		ch = az
		goto C
	}
	if uint32(d) <= uint32(az) {
		goto a1
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	*(*uint8)(unsafe.Add(b, uint32(h+cf))) = uint8(c0)
	bc = N
	L = h + L + 1
	goto aF
y:
	goto aX
aY:
	base.MemoryCopy(m, cf, bc+2, h)
	goto aZ
C:
	goto aW
a0:
	ch = bd + 2
	goto C
a1:
	cg = h + L
	cZ = 92
	*(*uint8)(unsafe.Add(b, uint32(q+cg+16))) = uint8(cZ)
	ci = az
	O = cg + 1
	goto B
aM:
	base.MemoryCopy(m, be, bb, P)
	goto aN
aO:
	cj = g
	goto aP
aS:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = z
	z = z - 1
	goto aQ
aI:
	bh = w + 1
	R = cm
	bi = 6
	S = cn
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	co = 0
	if base.B2i32(bj == co)|base.B2i32(bi == co) != 0 {
		bl = R
		bm = S
		goto z
	}
	if S != bj {
		goto a3
	}
a4:
	bk = 1
	cp = R + bk
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if cq != 0 {
		bh = bh + bk
		R = cp
		bi = bi - bk
		S = cq
		goto a2
	}
	cr = cp
	goto aJ
a3:
	m.StepsLeft = a - 1
	c6 = Fn18479(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c7 = Fn18479(m, bj)
	b = m.M
	a = m.StepsLeft
	if c6 != c7 {
		bl = R
		bm = S
		goto z
	}
	goto a4
aL:
	U = r
	goto d
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, d6, d7, d8, bI, d9, ea, eb, ec, ed, ee, bJ, ef, F, eg, eh int32
	var ei, s, G, ej, d, ek, e, el, em, en, av, t, aw, bK, bL, ax int32
	var bM, ay, az, bN, aA, aB, bO, aC, aD, bP, bQ, bR, bS, aE, u, bT int32
	var bU, v, bV, bW, bX, bY, bZ, b0, aF, b1, b2, b3, eo, ep, eq, c int32
	var H, aG, er, es, b4, et, aH, eu, b5, b6, h, w, ev, ew, b7, ex int32
	var ey, x, ez, eA, b8, b9, ca, cb, g, aI, cc, cd, ce, cf, aJ, y int32
	var cg, I, J, i, ch, ci, j, k, cj, K, ck, cl, cm, cn, co, L int32
	var aK, aL, aM, N, cp, aN, aO, cq, O, cr, P, Q, aP, cs, ct, cu int32
	var cv, aQ, f, aR, l, n, o, cw, aS, cx, cy, cz, cA, cB, cC, aT int32
	var aU, cD, aV, cE, aW, cF, aX, cG, aY, cH, aZ, a0, cI, cJ, cK, R int32
	var S, T, U, z, V, cL, cM, cN, a1, cO, cP, cQ, a2, cR, W, X int32
	var Y, a3, cS, cT, cU, cV, a4, cW, cX, cY, cZ, c0, a5, c1, a6, a7 int32
	var Z, aa, A, c2, ab, c3, ac, ad, eB, a8, eC, c4, eD, c5, eE, a9 int32
	var c6, c7, ba, bb, c8, eF, c9, da, db, p, q, r, dc, B, bc, bd int32
	var be, dd, de, df, ae, bf, bg, bh, bi, C, dg, af, bj, dh, di, D int32
	var ag, ah, ai, aj, bk, bl, dj, dk, eG, dl, dm, dn, eH, eI, bm, do int32
	var eJ, dp, bn, eK, ak, bo, al, bp, dq, bq, dr, eL, eM, br, bs, ds int32
	var bt, eN, eO, bu, eP, eQ, dt, du, am, eR, an, bv, eS, dv, bw, dw int32
	var ao, eT, ap, bx, eU, dx, by, dy int32
	var eV, bz, eW, bA, dz, dA, dB, dC, aq, dD, eX, dE, eY, ar, dF, eZ int64
	var dG, e0, dH, bB, dI, E, dJ, e1, dK, bC, dL, e2, dM, e3, as, dN int64
	var e4, dO, e5, dP, dQ, bD, dR, dS, e6, e7, dT, e8, e9, at, dU, fa int64
	var fb, dV, fc, fd, dW, bE, dX, dY, fe, ff, dZ, bF, d0, fg, fh, d1 int64
	var fi, fj, au, d2, fk, fl, d3, fm, fn, d4, d5, bG int64
	bH = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d6 == bH {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ea+eb<<2-4)))
	if ec == 0 {
		goto n
	}
	F = 0
	m.StepsLeft = b - 1
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if l0 == 0 {
		goto o
	}
	s = l0
p:
	m.StepsLeft = b - 1
	G = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	em = Fn6501(m, e, l3)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<2-4)))
	bK = 0
	bL = 16
	ax = int32(uint32(aw) >> (uint(bL) % 32))
	if ax != 0 {
		goto q
	}
	bM = bK
r:
	if ax != 0 {
		goto s
	}
	ay = aw
t:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto u
	}
	bN = 0
v:
	if az != 0 {
		goto w
	}
	aA = ay
x:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto y
	}
	bO = 0
z:
	if aB != 0 {
		goto A
	}
	aC = aA
B:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto C
	}
	bP = 0
D:
	if aD != 0 {
		goto E
	}
	bQ = aC
F:
	bR = base.B2i32(aw != bK) | bM | bN | bO | bP + base.B2i32(1 < uint32(bQ))
	bS = 32
	aE = base.I32_rem_s(bR, bS)
	u = bS - bR
	if t <= 0 {
		goto d
	}
	if t != 1 {
		goto G
	}
	b1 = F
	b2 = F
H:
	b3 = av + b1<<2
	eo = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = int32(int64(eo<<(uint(u)%32)) | int64(b2))
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	ep = Fn6457(m, d, l2, u)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c < H {
		goto I
	}
	aG = c + 1
	m.StepsLeft = b - 1
	er = Fn6502(m, d, aG)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	b4 = (c-H)<<2 + 4
	if b4 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = aG
L:
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = eu + c<<2
	if c != 1 {
		goto M
	}
	bz = 0
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(b5-4)))
	w = aH - c
	m.StepsLeft = b - 1
	ev = Fn6502(m, s, w)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7 ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	x = c + 1
	m.StepsLeft = b - 1
	ez = Fn6502(m, G, x)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto b
	}
	if 0 < w {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	dn = 1
	if l1 == 0 {
		bm = dn
		goto e
	}
	m.StepsLeft = b - 1
	eH = Fn6459(m, l1, d, u)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		bm = dn
		goto e
	}
b:
	bm = 0
e:
	if l4 != 0 {
		goto Q
	}
f:
	if bm == 0 {
		goto R
	}
	if l0 != 0 {
		goto S
	}
T:
	if l1 != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return 1
m:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8415788)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bI = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 103, bI, bI)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8415788)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 107, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	eh = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	s = eh
	goto p
q:
	bM = bL
	goto r
s:
	ay = ax
	goto t
u:
	bN = 8
	goto v
w:
	aA = az
	goto x
y:
	bO = 4
	goto z
A:
	aC = aB
	goto B
C:
	bP = 2
	goto D
E:
	bQ = aD
	goto F
G:
	bT = 0 - aE
	bU = int32(uint32(bT)>>8) | bT
	v = av
	bV = F
	bW = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(bW) | int64(bX<<(uint(u)%32)))
	bY = v + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(int32(uint32(bX)>>(uint(aE)%32))&bU) | int64(bZ<<(uint(u)%32)))
	b0 = int32(uint32(bZ)>>(uint(aE)%32)) & bU
	aF = bV + 2
	if t&2147483646 != aF {
		v = v + 8
		bV = aF
		bW = b0
		goto W
	}
	if t&1 == 0 {
		goto d
	}
	b1 = aF
	b2 = b0
	goto H
I:
	aH = H
	goto L
J:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, et+H<<2, int32(0), b4)
	goto K
M:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b5-8))))
	bz = eV
	goto N
O:
	b8 = 2
	b9 = 4
	ca = w << (uint(b8) % 32)
	cb = c & 3
	g = b6 + aH<<(uint(b8)%32) - b9
	aI = b6 + ca
	cc = ca + ey
	cd = bH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = g - 4
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if cf == h {
		i = -1
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if g == aI {
		goto Y
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(g-8))))
	bA = eW
Z:
	m.StepsLeft = b - 1
	y = Fn6438(m, cf, aJ, h)
	a = m.M
	b = m.StepsLeft
	dz = bz * base.I64_extend_i32_u(y)
	if uint64(dz) <= uint64(base.I64_extend_i32_u(aJ-y*h)<<32|bA) {
		i = y
		goto c
	}
	cg = 1
	I = aJ + h*(cg-y)
	J = y - cg
	dA = dz
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < uint32(h) {
		i = J
		goto c
	}
	dB = dA - bz
	if uint64(base.I64_extend_i32_u(I)<<32|bA) < uint64(dB) {
		I = I + h
		J = J - 1
		dA = dB
		goto aa
	}
	i = J
c:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = 0
	if c <= 0 {
		goto ab
	}
	if 4 <= uint32(c) {
		goto ac
	}
	aK = ch
	aL = ci
	aM = c
	dI = dC
ad:
	E = base.I64_extend_i32_u(i)
	N = 0
	dJ = dI
	cp = aM
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(aL+N))))
	dK = e1*E + dJ
	*(*uint32)(unsafe.Add(a, uint32(aK+N))) = uint32(dK)
	aN = N + 4
	bC = int64(uint64(dK) >> 32)
	aO = cp - 1
	if aO != 0 {
		N = aN
		dJ = bC
		cp = aO
		goto ae
	}
	if uint32(aM) < 4 {
		bD = bC
		goto g
	}
	cq = 0
	O = cq
	cr = cq
	dL = bC
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O + (aK + aN)
	Q = O + (aL + aN)
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	dM = e2*E + dL
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(dM)
	aP = 4
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+aP))))
	as = 32
	dN = e3*E + int64(uint64(dM)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+aP))) = uint32(dN)
	cs = 8
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+cs))))
	dO = e4*E + int64(uint64(dN)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+cs))) = uint32(dO)
	ct = 12
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ct))))
	dP = e5*E + int64(uint64(dO)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+ct))) = uint32(dP)
	dQ = int64(uint64(dP) >> (uint(as) % 64))
	cu = cr + aP
	if aO != cu {
		O = O + 16
		cr = cu
		dL = dQ
		goto af
	}
	bD = dQ
g:
	cv = base.I32_wrap_i64(bD)
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aQ+c<<2))) = cv
	f = aI - 4
	aR = 0
	if x <= aR {
		goto ah
	}
	if 4 <= uint32(x) {
		goto ai
	}
	S = f
	T = f
	U = aQ
	z = x
	V = aR
aj:
	if z&1 != 0 {
		goto ak
	}
	cO = S
	cP = T
	cQ = U
	a2 = V
	cR = z
al:
	if z == 1 {
		a6 = a2
		goto h
	}
	W = cO
	X = cP
	Y = cQ
	a3 = a2
	cS = cR
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	cU = cT - a3
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cU - cV
	a4 = 4
	cW = *(*int32)(unsafe.Add(a, uint32(X+a4)))
	cX = base.B2i32(uint32(cU) < uint32(cV)) + base.B2i32(uint32(cT) < uint32(a3))
	cY = cW - cX
	cZ = *(*int32)(unsafe.Add(a, uint32(Y+a4)))
	*(*int32)(unsafe.Add(a, uint32(W+a4))) = cY - cZ
	c0 = base.B2i32(uint32(cY) < uint32(cZ)) + base.B2i32(uint32(cW) < uint32(cX))
	a5 = 8
	c1 = cS - 2
	if c1 != 0 {
		W = W + a5
		X = X + a5
		Y = Y + a5
		a3 = c0
		cS = c1
		goto am
	}
	a6 = c0
h:
	a7 = a6
an:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if c <= 0 {
		goto i
	}
	aa = 0
	A = aa - a7
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(c) < uint32(b9)) == aa {
		goto ao
	}
	c6 = aa
ap:
	c7 = c6 << 2
	ba = c2 + c7
	bb = c7 + Z
	c8 = cb
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF & A
	c9 = 4
	da = c8 - 1
	if da != 0 {
		ba = ba + c9
		bb = bb + c9
		c8 = da
		goto aq
	}
i:
	dR = 0
	db = 0
	if c <= db {
		goto ar
	}
	if 4 <= uint32(c) {
		goto as
	}
	bf = f
	bg = f
	bh = Z
	bi = c
	dX = dR
at:
	dY = dX
	C = db
	dg = bi
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bh+C))))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(bg+C))))
	dZ = fe + (dY + ff)
	*(*uint32)(unsafe.Add(a, uint32(bf+C))) = uint32(dZ)
	bF = int64(uint64(dZ) >> 32)
	af = C + 4
	bj = dg - 1
	if bj != 0 {
		dY = bF
		C = af
		dg = bj
		goto au
	}
	if uint32(bi) < 4 {
		bG = bF
		goto j
	}
	dh = 0
	di = dh
	d0 = bF
	D = dh
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = D + (bf + af)
	ah = D + (bh + af)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	ai = D + (bg + af)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	d1 = fg + (d0 + fh)
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(d1)
	aj = 4
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+aj))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+aj))))
	au = 32
	d2 = fi + (fj + int64(uint64(d1)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+aj))) = uint32(d2)
	bk = 8
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bk))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bk))))
	d3 = fk + (fl + int64(uint64(d2)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bk))) = uint32(d3)
	bl = 12
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bl))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bl))))
	d4 = fm + (fn + int64(uint64(d3)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bl))) = uint32(d4)
	d5 = int64(uint64(d4) >> (uint(au) % 64))
	dj = di + aj
	if bj != dj {
		di = dj
		d0 = d5
		D = D + 16
		goto av
	}
	bG = d5
j:
	dk = base.I32_wrap_i64(bG)
aw:
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + eG
	dl = cc - 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = i - a7
	dm = cd + 1
	if dm != w {
		g = ce
		aI = f
		cc = dl
		cd = dm
		goto X
	}
	goto P
Y:
	bA = 0
	goto Z
ab:
	cv = 0
	goto ag
ac:
	aq = base.I64_extend_i32_u(i)
	j = ch
	k = ci
	cj = c
	dD = dC
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	dE = eX*aq + dD
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(dE)
	K = 4
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(k+K))))
	ar = 32
	dF = eY*aq + int64(uint64(dE)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+K))) = uint32(dF)
	ck = 8
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(k+ck))))
	dG = eZ*aq + int64(uint64(dF)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+ck))) = uint32(dG)
	cl = 12
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(k+cl))))
	dH = e0*aq + int64(uint64(dG)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+cl))) = uint32(dH)
	bB = int64(uint64(dH) >> (uint(ar) % 64))
	cm = 16
	cn = j + cm
	co = k + cm
	L = cj - K
	if uint32(K) <= uint32(L) {
		j = cn
		k = co
		cj = L
		dD = bB
		goto ax
	}
	if L == 0 {
		bD = bB
		goto g
	}
	aK = cn
	aL = co
	aM = L
	dI = bB
	goto ad
ah:
	a7 = 0
	goto an
ai:
	l = f
	n = f
	o = aQ
	cw = x
	aS = aR
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = cx - aS
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cy - cz
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(n+cA)))
	if uint32(cx) < uint32(aS) {
		goto az
	}
	cC = 0
aA:
	aT = cB + (cC - base.B2i32(uint32(cy) < uint32(cz)))
	aU = 4
	cD = *(*int32)(unsafe.Add(a, uint32(o+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+cA))) = aT - cD
	aV = 8
	cE = *(*int32)(unsafe.Add(a, uint32(n+aV)))
	aW = cE - base.B2i32(uint32(aT) < uint32(cD)) - base.B2i32(uint32(cB) < uint32(aT))
	cF = *(*int32)(unsafe.Add(a, uint32(o+aV)))
	*(*int32)(unsafe.Add(a, uint32(l+aV))) = aW - cF
	aX = 12
	cG = *(*int32)(unsafe.Add(a, uint32(n+aX)))
	aY = cG - base.B2i32(uint32(aW) < uint32(cF)) - base.B2i32(uint32(cE) < uint32(aW))
	cH = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	*(*int32)(unsafe.Add(a, uint32(l+aX))) = aY - cH
	aZ = base.B2i32(uint32(cG) < uint32(aY)) + base.B2i32(uint32(aY) < uint32(cH))
	a0 = 16
	cI = l + a0
	cJ = o + a0
	cK = n + a0
	R = cw - aU
	if uint32(aU) <= uint32(R) {
		l = cI
		n = cK
		o = cJ
		cw = R
		aS = aZ
		goto ay
	}
	if R == 0 {
		a6 = aZ
		goto h
	}
	S = cI
	T = cK
	U = cJ
	z = R
	V = aZ
	goto aj
az:
	cC = -1
	goto aA
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(T)))
	cM = cL - V
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cM - cN
	a1 = 4
	cO = S + a1
	cP = T + a1
	cQ = U + a1
	a2 = base.B2i32(uint32(cM) < uint32(cN)) + base.B2i32(uint32(cL) < uint32(V))
	cR = z - 1
	goto al
ao:
	ab = 0
	c3 = aa
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + Z
	ad = ab + c2
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB & A
	a8 = 4
	eC = *(*int32)(unsafe.Add(a, uint32(ad+a8)))
	*(*int32)(unsafe.Add(a, uint32(ac+a8))) = eC & A
	c4 = 8
	eD = *(*int32)(unsafe.Add(a, uint32(ad+c4)))
	*(*int32)(unsafe.Add(a, uint32(ac+c4))) = eD & A
	c5 = 12
	eE = *(*int32)(unsafe.Add(a, uint32(ad+c5)))
	*(*int32)(unsafe.Add(a, uint32(ac+c5))) = eE & A
	a9 = c3 + a8
	if c&2147483644 != a9 {
		ab = ab + 16
		c3 = a9
		goto aB
	}
	if cb == 0 {
		goto i
	}
	c6 = a9
	goto ap
ar:
	dk = 0
	goto aw
as:
	p = f
	q = f
	r = Z
	dc = c
	dS = dR
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	dT = e6 + (dS + e7)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(dT)
	B = 4
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(r+B))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+B))))
	at = 32
	dU = e8 + e9 + int64(uint64(dT)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+B))) = uint32(dU)
	bc = 8
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(r+bc))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(q+bc))))
	dV = fa + fb + int64(uint64(dU)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bc))) = uint32(dV)
	bd = 12
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(r+bd))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(q+bd))))
	dW = fc + fd + int64(uint64(dV)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bd))) = uint32(dW)
	bE = int64(uint64(dW) >> (uint(at) % 64))
	be = 16
	dd = p + be
	de = r + be
	df = q + be
	ae = dc - B
	if uint32(B) <= uint32(ae) {
		p = dd
		q = df
		r = de
		dc = ae
		dS = bE
		goto aC
	}
	if ae == 0 {
		bG = bE
		goto j
	}
	bf = dd
	bg = df
	bh = de
	bi = ae
	dX = bE
	goto at
Q:
	do = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if do != 0 {
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dp = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dp
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(eK+dp<<2)))
	if uint32(bn) <= uint32(ak) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = bn - ak
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bo - al
	bp = 1
	dq = (bo - bp) & 15
	if al&bp == 0 {
		br = al
		bs = dq
		goto l
	}
	bq = 1
	dr = al - bq
	if bo&15 != bq {
		br = dr
		bs = dq - bq
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	br = dr
	bs = 15
l:
	if bn == ak+bp {
		goto k
	}
	ds = br
	bt = bs
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 0 {
		goto aF
	}
	bu = bt - 1
aG:
	if bu != 0 {
		goto aH
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eQ
	dt = 15
aI:
	du = ds - 2
	if du != 0 {
		ds = du
		bt = dt
		goto aE
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ak
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = do - 1
	goto f
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eO
	bu = 15
	goto aG
aH:
	dt = bu - 1
	goto aI
R:
	m.StepsLeft = b
	return 0
S:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < am {
		goto aJ
	}
	dw = am
aK:
	if dw == 0 {
		goto aL
	}
aM:
	goto T
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = am
	bv = eR + am<<2 - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS != 0 {
		bw = an
		goto aO
	}
	dv = 1
	if dv < an {
		an = an - dv
		bv = bv - 4
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	dw = bw
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aM
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ao {
		goto aP
	}
	dy = ao
aQ:
	if dy == 0 {
		goto aR
	}
aS:
	goto V
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = ao
	bx = eT + ao<<2 - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eU != 0 {
		by = ap
		goto aU
	}
	dx = 1
	if dx < ap {
		ap = ap - dx
		bx = bx - 4
		goto aT
	}
	by = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = by
	dy = by
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto aS
}
func Fn7095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aJ, h, aK, p, I, aL, e, aM, i, d, aN, aO, aP, ab, aQ int32
	var aR, aS, aT, aU, aV, q, aW, aX, aY, ac, aZ, a0, ad, a1, ae, r int32
	var s, J, a2, a3, a4, B, a5, t, af, C, ag, ah, K, ai, aj, L int32
	var N, O, D, ak, P, Q, a6, al, R, a7, j, a8, a9, ba, bb, am int32
	var bc, bd, be, bf, bg, bh, bi, n, S, bj, bk, bl, u, bm, bn, bo int32
	var an, bp, bq, T, ao, br, bs, g, v, bt, bu, bv, c, bw, bx, w int32
	var U, E, V, f, by, bz, bA, k, bB, bC, bD, bE, ap, aq, ar, bF int32
	var as, at, W, bG, au, av, bH, aw, l, ax, F, x, X, bI, bJ, bK int32
	var Y, bL, bM, ay, az, aA, y, z, A, Z, bN, bO, bP, o, G, aB int32
	var bQ, aC, bR, bS, aD, bT, bU, bV, aE, aF, bW, bX, aa, bY, bZ, b0 int32
	var b1, b2, b3, aG, b4, aH, b5, b6, b7, b8, aI int32
	_, _, _ = aT, bT, b2
	H = 0
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	if l2 != 0 {
		goto p
	}
	p = H
q:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l3
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	aL = m.G0
	e = aL - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 3331
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 3330
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3329
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 3328
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	if p == I {
		goto r
	}
	if p == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+40))
	aa = bX
t:
	m.StepsLeft = b - 1
	bY = Fn11540(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn11540(m, aa)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY != b0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	m.StepsLeft = b - 1
	b2 = Fn6743(m, p, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
f:
	m.G0 = e + 32
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aG != 0 {
		goto u
	}
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, 0, l2, l4)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aI = b7
v:
	m.G0 = h + 32
	m.StepsLeft = b
	return aI
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = aK
	goto q
r:
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	d = Fn11546(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	aR = Fn11544(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto y
	}
z:
	if d == 0 {
		goto c
	}
	aV = m.G0
	q = aV - 128
	m.G0 = q
	base.MemoryFill(m, q+12, int32(0), int32(116))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if base.B2i32(aX == 1) == 0 {
		v = H
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	ac = 1
	if aY&ac == 0 {
		v = ac
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if base.B2i32(a0 == 1) == 0 {
		v = 0
		goto d
	}
	ad = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if a1&ad != 0 {
		goto A
	}
	v = ad
d:
	m.G0 = q + 128
	if v == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu == 1) == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn6248(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if c == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bx
C:
	if w <= 0 {
		goto D
	}
	U = w
	E = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	f = U - 1
	if base.B2i32(c == V)|base.B2i32(f < V) != 0 {
		k = V
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= f {
		k = 0
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+f<<2)))
	k = bA
h:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC == 1) == 0 {
		az = U
		aA = E
		goto i
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bD&2 != 0 {
		goto F
	}
	at = 0
	if base.B2i32(c == at)|base.B2i32(f < at) != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= f {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = bG + f<<2
	if W-1 != f {
		goto G
	}
	aw = f
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
j:
	l = E - 1
I:
	ax = 1
	if uint32(ax) < uint32(f+ax) {
		U = f
		E = l
		goto E
	}
	F = 0
	if l <= F {
		y = F
		z = l
		goto e
	}
	x = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	if base.B2i32(c == X)|base.B2i32(x < X) != 0 {
		Y = X
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI <= x {
		Y = 0
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+x<<2)))
	Y = bK
k:
	m.StepsLeft = b - 1
	bL = Fn6743(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto K
	}
	ay = x + 1
	if l != ay {
		x = ay
		goto J
	}
	y = F
	z = l
e:
	if y < z {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn6249(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	goto f
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8658802)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 786691, ab, ab)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	aT = Fn11696(m, 64)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
b:
	v = g
	goto d
N:
	r = 13396384
	s = ae
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if a2&1 != 0 {
		goto P
	}
	T = J
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ao != 0 {
		r = r + 20
		s = ao
		J = T
		goto O
	}
	if T <= 0 {
		goto R
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	bs = br & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bs)
	g = 1
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	if ae != 0 {
		goto N
	}
	g = 0
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = s
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	B = Fn6258(m, a4, q+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if B == -1 {
		goto S
	}
	n = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(S == n)|base.B2i32(B < n) != 0 {
		u = n
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if bj <= B {
		u = 0
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+B<<2)))
	u = bl
l:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+104)))
	if bm&1 != 0 {
		g = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.B2i32(bo == 1) == 0 {
		g = n
		goto b
	}
	an = 0
	m.StepsLeft = b - 1
	bp = Fn11502(m, u, an, an)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp < 0 {
		g = n
		goto b
	}
T:
	T = J + 1
	goto Q
S:
	t = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if af == t {
		R = t
		goto m
	}
	C = a3
	ag = af
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(K == 0)|base.B2i32(K != ai) != 0 {
		P = K
		Q = ai
		goto n
	}
	aj = 1
	L = ah + aj
	N = s + aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if D == 0 {
		P = D
		Q = O
		goto n
	}
	ak = 1
	if D == O {
		L = L + ak
		N = N + ak
		goto V
	}
	P = D
	Q = O
n:
	if P-Q == 0 {
		goto W
	}
	al = ag - 1
	if al != 0 {
		C = C + 20
		ag = al
		goto U
	}
	R = 0
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	j = Fn11498(m, s, a7, R)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if j == 0 {
		g = t
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a9
	m.StepsLeft = b - 1
	ba = Fn11729(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ba
	am = 0
	m.StepsLeft = b - 1
	bc = Fn11502(m, j, am, am)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = d
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bg = Fn6261(m, bf, j)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn11491(m, j)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = t
	goto b
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	R = a6
	goto m
X:
	m.StepsLeft = b - 1
	Fn11491(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = t
	goto b
R:
	g = 0
	goto b
i:
	y = az
	z = aA
	goto e
B:
	w = -1
	goto C
D:
	az = 0
	aA = w
	goto i
F:
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = 1
	aq = bE + ap
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	ar = k + 16
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bF + ap
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(i+12))) = as
	l = E
	goto I
G:
	av = (W + (f ^ -1)) << 2
	if av != 0 {
		goto Y
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bH - 1
	goto H
Y:
	base.MemoryCopy(m, au, au+4, av)
	goto Z
K:
	y = F
	z = l
	goto e
L:
	A = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(c == Z)|base.B2i32(A < Z) != 0 {
		o = Z
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN <= A {
		o = 0
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+A<<2)))
	o = bP
o:
	G = o + 16
	aB = i + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bR <= 0 {
		goto ab
	}
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = bV - 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aE
	aF = A + 1
	if z != aF {
		A = aF
		goto aa
	}
	goto M
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = bS + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	m.StepsLeft = b - 1
	bT = Fn11489(m, o, 0, 1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ac
s:
	aa = 0
	goto t
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	aH = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, aG, l2, l4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aH != 0 {
		aI = aH
		goto v
	}
	goto g
	goto g
}
func Fn7241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, ds, dt, E, du, F, bc, bd, be, bf, bg, l, bh, bi, bj int32
	var bk, n, d, dv, bl, dw, dx, bm, dy, dz, o, bn, bo, f, bp, bq int32
	var p, br, bs, bt, bu, bv, q, bw, j, r, bx, G, by, dA, dB, H int32
	var dC, bz, bA, bB, bC, dD, dE, I, J, K, dF, bD, dG, L, s, bE int32
	var bF, bG, N, bH, bI, O, P, bJ, bK, Q, R, bL, S, T, bM, U int32
	var V, bN, bO, bP, bQ, bR, bS, bT, bU, dH, W, bV, bW, X, bX, Y int32
	var Z, bY, aa, ab, bZ, ac, ad, b0, b1, ae, b2, b3, dI, dJ, dK, b4 int32
	var af, dL, b5, dM, dN, ag, b6, dO, dP, ah, b7, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, ai, aj, ak, d0, b8, d1, al, t, b9, ca, cb int32
	var am, cc, cd, an, ao, ce, cf, ap, aq, cg, ar, as, ch, at, au, ci int32
	var cj, ck, cl, cm, cn, co, cp, d2, av, cq, cr, aw, cs, ax, ay, ct int32
	var az, aA, cu, aB, aC, cv, cw, aD, cx, d3, d4, aE, d5, d6, u, cy int32
	var cz, g, cA, cB, v, cC, cD, cE, cF, cG, w, cH, k, x, cI, aF int32
	var cJ, d7, d8, aG, d9, cK, cL, ea, eb, aH, cM, cN, ec, ed, cO, ee int32
	var cP, aI, ef, y, aJ, z, aK, cQ, aL, cR, eg, eh, aM, aN, cS, aO int32
	var ei, ej, aP, ek, el, cT, cU, em, en, cV, eo, cW, aQ, ep, A, aR int32
	var B, aS, cX, aT, cY, eq, er, aU, aV, cZ, aW, es, et, aX, eu, ev int32
	var c0, c1, c2, ew, c3, ex, ey, ez, eA, eB, aY, aZ, c4, eC, eD, eE int32
	var c5, h, eF, eG, eH, eI, eJ, c6, eK, eL, eM, eN, eO, c7, c8, c int32
	var eP, c9, eQ, da, a0, eR, C, a1, D, a2, db, a3, dc, eS, eT, a4 int32
	var a5, dd, a6, eU, eV, a7, eW, eX, de, df, dg, eY, eZ, dh, e0 int32
	var di, a8, dj, e1, e2, dk, e3, a9, dl, e4, e5, dm, dn, ba, do, e6 int64
	var e7, dp, e8, bb, dq, e9, fa, dr int64
	e = 0
	if base.B2i32(base.B2i32(l1 == 3)|base.B2i32(5 < uint32(l1))|(base.B2i32(l2 == e)|l3) == e)|base.B2i32(l1 <= 1) == e {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8878427)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	dh = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 118, dh, dh)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b - 1
	i = Fn11737(m, 4096, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if i != 0 {
		goto G
	}
	dg = e
H:
	m.StepsLeft = b
	return dg
a:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn6432(m, l6)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn6434(m, l6)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if E == 0 {
		c = e
		goto b
	}
	if 2048 < l1 {
		goto I
	}
	F = 64
J:
	if l2 != 0 {
		goto K
	}
	bc = 3
L:
	if l2 != 0 {
		goto M
	}
	bd = 1
N:
	if uint32(l1) < 513 {
		goto O
	}
	be = 128
P:
	if uint32(l1) < 4097 {
		goto Q
	}
	bf = 2048
R:
	if uint32(l1) < 2049 {
		goto S
	}
	bg = bf
T:
	if uint32(l1) < 1025 {
		goto U
	}
	l = bg
V:
	bh = 1
	bi = l - bh
	bj = l << (uint(bh) % 32)
	bk = base.B2i32(uint32(l1) < 32)
	n = e
	d = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn6432(m, l6)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[47]))))
	m.StepsLeft = b - 1
	af = Fn6434(m, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b5 {
		goto X
	}
	if b5 != 1 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ag = dN
g:
	if uint32(b4) < uint32(ag) {
		goto Z
	}
	b7 = b4
aa:
	m.StepsLeft = b - 1
	dQ = Fn6905(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto c
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dS = Fn6460(m, 0, af, l0, l3, l6)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dU = Fn6464(m, l0, l0, af)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto c
	}
	if l4 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	dY = Fn6461(m, l0, l0, l4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto c
	}
ad:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = aj - 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d0&4 != 0 {
		goto ae
	}
	if aj == 0 {
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d2+ak<<2)))
	cq = 0
	cr = 16
	aw = int32(uint32(av) >> (uint(cr) % 32))
	if aw != 0 {
		goto ag
	}
	cs = cq
ah:
	if aw != 0 {
		goto ai
	}
	ax = av
aj:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto ak
	}
	ct = 0
al:
	if ay != 0 {
		goto am
	}
	az = ax
an:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto ao
	}
	cu = 0
ap:
	if aA != 0 {
		goto aq
	}
	aB = az
ar:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto as
	}
	cv = 0
at:
	if aC != 0 {
		goto au
	}
	cw = aB
av:
	aD = ak<<5 | base.B2i32(av != cq) | cs | ct | cu | cv + base.B2i32(1 < uint32(cw))
h:
	if l1 <= aD {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	d5 = Fn6461(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto c
	}
ay:
	u = 2
	cy = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[48]))))
	dn = 0
	if cz == 0 {
		goto aA
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto aB
	}
	ba = base.I64_extend_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto aC
	}
	cG = g
	dq = dn
aD:
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+cG<<2-4))))
	fa = base.I64_rem_u_s(e9|dq<<32, ba)
	dr = fa
aE:
	w = base.I32_wrap_i64(dr)
i:
	if w == -1 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(w)
	cH = cy + 1
	if l != cH {
		u = u + 2
		cy = cH
		goto az
	}
	k = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 2
	cI = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))))
	if bk&base.B2i32(0 <= k) != 0 {
		goto aH
	}
aI:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+i))))
	cK = base.I32_rem_u_s(k+d9, aF)
	if l2 != 0 {
		goto aJ
	}
	if cK != 0 {
		goto j
	}
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < cL {
		goto aL
	}
	if cL != 1 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = eb
k:
	cM = aH + k
	if uint32(b7^-1) < uint32(cM) {
		goto aN
	}
	k = cM
	goto aF
b:
	m.StepsLeft = b - 1
	Fn11740(m, i, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if l6 != 0 {
		goto aO
	}
l:
	dg = c
	goto H
I:
	F = 128
	goto J
K:
	bc = 5
	goto L
M:
	bd = 3
	goto N
O:
	be = 64
	goto P
Q:
	bf = 1024
	goto R
S:
	bg = 384
	goto T
U:
	l = be
	goto V
aP:
	c = c7
	goto b
m:
	if l5 == 0 {
		goto d
	}
	c2 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch ew - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		c = c2
		goto b
	}
W:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[47]))))
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn6907(m, l0, l1, bl, bl, l6)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		c = n
		goto b
	}
	bm = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dy = Fn6516(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto n
	}
	c = bm
	goto b
aT:
	c = b2
	goto b
n:
	o = 2
	bn = 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))))
	di = 0
	if bo == 0 {
		goto aV
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		goto aW
	}
	a8 = base.I64_extend_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 1 {
		goto aX
	}
	bv = f
	dl = di
aY:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(bp+bv<<2-4))))
	e5 = base.I64_rem_u_s(e4|dl<<32, a8)
	dm = e5
aZ:
	q = base.I32_wrap_i64(dm)
o:
	if q == -1 {
		goto a0
	}
	*(*uint16)(unsafe.Add(a, uint32(o+i))) = uint16(q)
	bw = bn + 1
	if l != bw {
		o = o + 2
		bn = bw
		goto aU
	}
	j = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	bx = bi
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))))
	if bk&base.B2i32(0 <= j) != 0 {
		goto a3
	}
a4:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(r+i))))
	bz = base.I32_rem_u_s(j+dC, G)
	if l2 != 0 {
		goto a5
	}
	if bz != 0 {
		goto p
	}
	bA = 2
a6:
	bB = bA + j
	if uint32(bB) <= uint32(dv^-1) {
		j = bB
		goto a1
	}
a7:
	b2 = 0
	b3 = 1
	m.StepsLeft = b - 1
	dI = Fn6907(m, l0, l1, b3, b3, l6)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		bm = b2
		goto aS
	}
	goto aT
aV:
	q = -1
	goto o
aW:
	q = 0
	goto o
aX:
	bq = f & 2147483646
	p = f<<2 + bp - 8
	br = f
	dj = di
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(p+4))))
	dk = 32
	e3 = base.I64_rem_u_s(e2|dj<<(uint(dk)%64), a8)
	a9 = base.I64_rem_u_s(e1|e3<<(uint(dk)%64), a8)
	bs = 2
	bt = br - bs
	bu = bq - bs
	if bu != 0 {
		bq = bu
		p = p - 8
		br = bt
		dj = a9
		goto a8
	}
	if f&1 == 0 {
		dm = a9
		goto aZ
	}
	bv = bt
	dl = a9
	goto aY
a0:
	c = 0
	goto b
a9:
	m.StepsLeft = b - 1
	dD = Fn6477(m, l0, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto ba
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = J - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dF&4 != 0 {
		goto bb
	}
	if J == 0 {
		goto bc
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(dH+K<<2)))
	bV = 0
	bW = 16
	X = int32(uint32(W) >> (uint(bW) % 32))
	if X != 0 {
		goto bd
	}
	bX = bV
be:
	if X != 0 {
		goto bf
	}
	Y = W
bg:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto bh
	}
	bY = 0
bi:
	if Z != 0 {
		goto bj
	}
	aa = Y
bk:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto bl
	}
	bZ = 0
bm:
	if ab != 0 {
		goto bn
	}
	ac = aa
bo:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto bp
	}
	b0 = 0
bq:
	if ad != 0 {
		goto br
	}
	b1 = ac
bs:
	ae = K<<5 | base.B2i32(W != bV) | bX | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
q:
	if ae == l1 {
		goto m
	}
	goto a7
r:
	goto a9
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < by {
		goto bt
	}
	if by != 1 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	H = dB
s:
	if uint32(H+j) < uint32(G*G) {
		goto r
	}
	goto a4
bt:
	H = -1
	goto s
bu:
	H = 0
	goto s
p:
	bC = bx - 1
	if bC != 0 {
		r = r + 2
		bx = bC
		goto a2
	}
	goto r
a5:
	if 2 <= uint32(bz) {
		goto p
	}
	bA = 4
	goto a6
ba:
	c = 0
	goto b
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bD {
		goto bv
	}
	bT = I
bw:
	if J != 0 {
		goto bx
	}
	bU = 0
by:
	ae = bU
	goto q
bv:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = dG
	s = K
	bE = I
	bF = bD
	bG = I
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto bA
	}
	N = -1
bB:
	bH = 0
	bI = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(bI) % 32))
	if P != 0 {
		goto bC
	}
	bJ = bH
bD:
	bK = 0
	if P != 0 {
		goto bE
	}
	Q = O
bF:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto bG
	}
	bL = bK
bH:
	if R != 0 {
		goto bI
	}
	S = Q
bJ:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto bK
	}
	bM = 0
bL:
	if T != 0 {
		goto bM
	}
	U = S
bN:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto bO
	}
	bN = 0
bP:
	if V != 0 {
		goto bQ
	}
	bO = U
bR:
	if s != 0 {
		goto bS
	}
	bP = bJ | base.B2i32(O != bK) | bL | bM | bN + base.B2i32(1 < uint32(bO))
bT:
	bQ = (N^-1)&32 + bE + bP
	bR = 1
	bS = bF - bR
	if bS != 0 {
		L = L + 4
		s = s - bR
		bE = bQ
		bF = bS
		bG = N
		goto bz
	}
	bT = bQ
	goto bw
bA:
	N = bG
	goto bB
bC:
	bJ = bI
	goto bD
bE:
	Q = P
	goto bF
bG:
	bL = 8
	goto bH
bI:
	S = R
	goto bJ
bK:
	bM = 4
	goto bL
bM:
	U = T
	goto bN
bO:
	bN = 2
	goto bP
bQ:
	bO = V
	goto bR
bS:
	bP = bH
	goto bT
bx:
	bU = bT
	goto by
bc:
	ae = 0
	goto q
bd:
	bX = bW
	goto be
bf:
	Y = X
	goto bg
bh:
	bY = 8
	goto bi
bj:
	aa = Z
	goto bk
bl:
	bZ = 4
	goto bm
bn:
	ac = ab
	goto bo
bp:
	b0 = 2
	goto bq
br:
	b1 = ad
	goto bs
c:
	if l6 != 0 {
		goto bU
	}
t:
	c = 0
	goto b
X:
	ag = -1
	goto g
Y:
	ag = 0
	goto g
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b6 {
		goto bV
	}
	if b6 != 1 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ah = dP
u:
	b7 = ah
	goto aa
bV:
	ah = -1
	goto u
bW:
	ah = 0
	goto u
ac:
	m.StepsLeft = b - 1
	dW = Fn6477(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto ad
	}
	goto c
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b8 {
		goto bX
	}
	co = ai
bY:
	if aj != 0 {
		goto bZ
	}
	cp = 0
b0:
	aD = cp
	goto h
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = d1
	t = ak
	b9 = ai
	ca = b8
	cb = ai
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto b2
	}
	am = -1
b3:
	cc = 0
	cd = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(cd) % 32))
	if ao != 0 {
		goto b4
	}
	ce = cc
b5:
	cf = 0
	if ao != 0 {
		goto b6
	}
	ap = an
b7:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto b8
	}
	cg = cf
b9:
	if aq != 0 {
		goto ca
	}
	ar = ap
cb:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto cc
	}
	ch = 0
cd:
	if as != 0 {
		goto ce
	}
	at = ar
cf:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto cg
	}
	ci = 0
ch:
	if au != 0 {
		goto ci
	}
	cj = at
cj:
	if t != 0 {
		goto ck
	}
	ck = ce | base.B2i32(an != cf) | cg | ch | ci + base.B2i32(1 < uint32(cj))
cl:
	cl = (am^-1)&32 + b9 + ck
	cm = 1
	cn = ca - cm
	if cn != 0 {
		al = al + 4
		t = t - cm
		b9 = cl
		ca = cn
		cb = am
		goto b1
	}
	co = cl
	goto bY
b2:
	am = cb
	goto b3
b4:
	ce = cd
	goto b5
b6:
	ap = ao
	goto b7
b8:
	cg = 8
	goto b9
ca:
	ar = aq
	goto cb
cc:
	ch = 4
	goto cd
ce:
	at = as
	goto cf
cg:
	ci = 2
	goto ch
ci:
	cj = au
	goto cj
ck:
	ck = cc
	goto cl
bZ:
	cp = co
	goto b0
af:
	aD = 0
	goto h
ag:
	cs = cr
	goto ah
ai:
	ax = aw
	goto aj
ak:
	ct = 8
	goto al
am:
	az = ay
	goto an
ao:
	cu = 4
	goto ap
aq:
	aB = aA
	goto ar
as:
	cv = 2
	goto at
au:
	cw = aC
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cx {
		goto cm
	}
	if cx != 1 {
		goto cn
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aE = d4
v:
	if uint32(bc) <= uint32(aE) {
		goto ay
	}
	goto ax
cm:
	aE = -1
	goto v
cn:
	aE = 0
	goto v
aA:
	w = -1
	goto i
aB:
	w = 0
	goto i
aC:
	cB = g & 2147483646
	v = g<<2 + cA - 8
	cC = g
	do = dn
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	dp = 32
	e8 = base.I64_rem_u_s(e7|do<<(uint(dp)%64), ba)
	bb = base.I64_rem_u_s(e6|e8<<(uint(dp)%64), ba)
	cD = 2
	cE = cC - cD
	cF = cB - cD
	if cF != 0 {
		cB = cF
		v = v - 8
		cC = cE
		do = bb
		goto co
	}
	if g&1 == 0 {
		dr = bb
		goto aE
	}
	cG = cE
	dq = bb
	goto aD
aN:
	m.StepsLeft = b - 1
	em = Fn6905(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto ab
	}
	goto c
cp:
	m.StepsLeft = b - 1
	ec = Fn6477(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l6 != 0 {
		goto cq
	}
w:
	if ec != 0 {
		goto m
	}
	c = 0
	goto b
x:
	goto cp
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cJ {
		goto cr
	}
	if cJ != 1 {
		goto cs
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aG = d8
y:
	if uint32(aG+k) < uint32(aF*aF) {
		goto x
	}
	goto aI
cr:
	aG = -1
	goto y
cs:
	aG = 0
	goto y
j:
	cN = cI - 1
	if cN != 0 {
		x = x + 2
		cI = cN
		goto aG
	}
	goto x
aJ:
	if uint32(cK) < 2 {
		goto aK
	}
	goto j
aL:
	aH = -1
	goto k
aM:
	aH = 0
	goto k
cq:
	cO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cO != 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cP = ee - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cP
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	y = *(*int32)(unsafe.Add(a, uint32(ef+cP<<2)))
	if uint32(aI) <= uint32(y) {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	z = aI - y
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aJ - z
	aK = 1
	cQ = (aJ - aK) & 15
	if z&aK == 0 {
		aM = z
		aN = cQ
		goto A
	}
	aL = 1
	cR = z - aL
	if aJ&15 != aL {
		aM = cR
		aN = cQ - aL
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eh
	aM = cR
	aN = 15
A:
	if aI == y+aK {
		goto z
	}
	cS = aM
	aO = aN
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto cv
	}
	aP = aO - 1
cw:
	if aP != 0 {
		goto cx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = el
	cT = 15
cy:
	cU = cS - 2
	if cU != 0 {
		cS = cU
		aO = cT
		goto cu
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = y
	goto w
ct:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cO - 1
	goto w
cv:
	ei = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ej
	aP = 15
	goto cw
cx:
	cT = aP - 1
	goto cy
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cV != 0 {
		goto cz
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cW
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	A = *(*int32)(unsafe.Add(a, uint32(ep+cW<<2)))
	if uint32(aQ) <= uint32(A) {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	B = aQ - A
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aR - B
	aS = 1
	cX = (aR - aS) & 15
	if B&aS == 0 {
		aU = B
		aV = cX
		goto C
	}
	aT = 1
	cY = B - aT
	if aR&15 != aT {
		aU = cY
		aV = cX - aT
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = er
	aU = cY
	aV = 15
C:
	if aQ == A+aS {
		goto B
	}
	cZ = aU
	aW = aV
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto cB
	}
	aX = aW - 1
cC:
	if aX != 0 {
		goto cD
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ev
	c0 = 15
cE:
	c1 = cZ - 2
	if c1 != 0 {
		cZ = c1
		aW = c0
		goto cA
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = A
	goto t
cz:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cV - 1
	goto t
cB:
	es = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = et
	aX = 15
	goto cC
cD:
	c0 = aX - 1
	goto cE
d:
	aY = d + 1
	if l2 == 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	eD = Fn6455(m, E, l0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto cG
	}
	c5 = F
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	m.StepsLeft = b - 1
	eF = Fn7242(m, l0, 1, l6, h, l5)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	switch eF + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	m.StepsLeft = b - 1
	eH = Fn7242(m, E, 1, l6, 0, l5)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	switch eH + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	if l5 == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch eJ - 1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
		c = h
		goto b
	}
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, l5)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		c = c2
		goto b
	}
	goto d
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32, int32, int32))(m, 0, d, ex)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto d
cF:
	aZ = 0
	m.StepsLeft = b - 1
	c4 = Fn7242(m, l0, F, l6, aZ, l5)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c4 == 0 {
		n = aZ
		d = aY
		goto f
	}
	if c4 == -1 {
		c = aZ
		goto b
	}
	c = 1
	goto b
cG:
	c = 0
	goto b
e:
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		c5 = c8
		goto cH
	}
	goto aP
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, 2, d, l5)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		c = h
		goto b
	}
	goto e
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c6 == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, 2, d, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto e
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if c9 != 0 {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	da = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = da
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	C = *(*int32)(unsafe.Add(a, uint32(eR+da<<2)))
	if uint32(a0) <= uint32(C) {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	D = a0 - C
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = a1 - D
	a2 = 1
	db = (a1 - a2) & 15
	if D&a2 == 0 {
		a4 = D
		a5 = db
		goto E
	}
	a3 = 1
	dc = D - a3
	if a1&15 != a3 {
		a4 = dc
		a5 = db - a3
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eT
	a4 = dc
	a5 = 15
E:
	if a0 == C+a2 {
		goto D
	}
	dd = a4
	a6 = a5
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto cM
	}
	a7 = a6 - 1
cN:
	if a7 != 0 {
		goto cO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eX
	de = 15
cP:
	df = dd - 2
	if df != 0 {
		dd = df
		a6 = de
		goto cL
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = C
	goto l
cK:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = c9 - 1
	goto l
cM:
	eU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eV
	a7 = 15
	goto cN
cO:
	de = a7 - 1
	goto cP
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, aO, k, d, aP, H, aQ, I, aR, e, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at, aS int32
	var g, aT, aU, au, aV, av, aW, aX, aw, aY, ax, aZ, c, ay, a0, az int32
	var a1, h, aA, aB, a2, w, i, a3, aC, a4, l, a5, x, a6, a7, a8 int32
	var n, a9, ba, bb, o, p, bc, bd, y, z, be, q, aD, bf, r, bg int32
	var bh, bi, bj, s, A, bk, bl, bm, t, bn, u, bo, bp, aE, bq, br int32
	var bs, bt, bu, aF, aG, bv, v, B, bw, bx, by, aH, bz, bA, C, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aI, bM, bN, bO, aJ, bP int32
	var D, bQ, bR, bS, bT, bU, aK, bV, bW, bX, aL, bY, bZ, b0, b1, E int32
	var b2, b3, b4, b5, aM, b6, b7, j, b8, aN, b9, ca, F int32
	G = 0
	aO = m.G0
	k = aO - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == G {
		goto o
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	J = 8601073
	m.StepsLeft = a - 1
	K = Fn18585(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn18587(m, e, J, K)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e+K))))
	O = base.B2i32(N != 46) & base.B2i32(N != 0)
q:
	if O == 0 {
		f = 1
		goto b
	}
	P = 8813954
	m.StepsLeft = a - 1
	Q = Fn18585(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	R = Fn18587(m, e, P, Q)
	b = m.M
	a = m.StepsLeft
	if R != 0 {
		goto r
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e+Q))))
	T = base.B2i32(S != 46) & base.B2i32(S != 0)
s:
	if T == 0 {
		f = 6
		goto b
	}
	U = 8797172
	m.StepsLeft = a - 1
	V = Fn18585(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn18587(m, e, U, V)
	b = m.M
	a = m.StepsLeft
	if W != 0 {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e+V))))
	Y = base.B2i32(X != 46) & base.B2i32(X != 0)
u:
	if Y == 0 {
		f = 2
		goto b
	}
	Z = 8826494
	m.StepsLeft = a - 1
	aa = Fn18585(m, Z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn18587(m, e, Z, aa)
	b = m.M
	a = m.StepsLeft
	if ab != 0 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e+aa))))
	ad = base.B2i32(ac != 46) & base.B2i32(ac != 0)
w:
	if ad == 0 {
		f = 8
		goto b
	}
	ae = 8804978
	m.StepsLeft = a - 1
	af = Fn18585(m, ae)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn18587(m, e, ae, af)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(e+af))))
	ai = base.B2i32(ah != 46) & base.B2i32(ah != 0)
y:
	if ai == 0 {
		f = 7
		goto b
	}
	aj = 8674661
	m.StepsLeft = a - 1
	ak = Fn18585(m, aj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn18587(m, e, aj, ak)
	b = m.M
	a = m.StepsLeft
	if al != 0 {
		goto z
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e+ak))))
	an = base.B2i32(am != 46) & base.B2i32(am != 0)
A:
	if an == 0 {
		f = 4
		goto b
	}
	ao = 8674707
	m.StepsLeft = a - 1
	ap = Fn18585(m, ao)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn18587(m, e, ao, ap)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(e+ap))))
	as = base.B2i32(ar != 46) & base.B2i32(ar != 0)
C:
	if as != 0 {
		goto D
	}
	f = 0
b:
	at = 0
	aS = m.G0
	g = aS - 48
	m.G0 = g
	if d == at {
		goto E
	}
	if l0 != 0 {
		c = l0
		goto i
	}
	m.StepsLeft = a - 1
	av = Fn6587(m, 13260520)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if av != 0 {
		c = av
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aw = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aw, 8822996)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524301, ax, ax)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	j = aw
d:
	m.G0 = g + 48
	F = j
j:
	m.G0 = k + 16
	m.StepsLeft = a
	return F
o:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, H, 8411860)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 124, I, I)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		F = H
		goto j
	}
a:
	m.StepsLeft = a
	return 0
D:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aN, 8411860)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = e
	m.StepsLeft = a - 1
	Fn11734(m, 34, 117, 8504848, k)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	F = aN
	goto j
p:
	O = L
	goto q
r:
	T = R
	goto s
t:
	Y = W
	goto u
v:
	ad = ab
	goto w
x:
	ai = ag
	goto y
z:
	an = al
	goto A
B:
	as = aq
	goto C
E:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 124, au, au)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = at
	goto d
i:
	switch f {
	case 0:
		goto F
	case 1, 2, 6:
		goto G
	default:
	case 4:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 167, aJ, aJ)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto K
	}
k:
	j = 0
	goto d
f:
	m.StepsLeft = a - 1
	Fn6858(m, t)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7773(m, l1, E)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 149, aM, aM)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	j = c
	goto d
L:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = d
	m.StepsLeft = a - 1
	Fn11734(m, 34, 119, 8504810, g)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = a - 1
	D = Fn6420(m, 22)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = D
	if D != 0 {
		goto M
	}
	aK = 0
N:
	m.StepsLeft = a - 1
	Fn6418(m, aK)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524301, aL, aL)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
F:
	aF = 59
	m.StepsLeft = a - 1
	aG = Fn18577(m, d, aF)
	b = m.M
	a = m.StepsLeft
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bv == aF {
		goto O
	}
	v = 0
P:
	if v == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	B = Fn6587(m, 13260360)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = B
	if B == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(b, uint32(B)+4))
	m.StepsLeft = a - 1
	Fn6612(m, bx)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn7425(m, v+1, l1)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(bA)+4)) = aH
	if aH == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	C = Fn6296(m, d, v-d)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	bC = Fn6562(m, C, 0)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(bE))) = bC
	m.StepsLeft = a - 1
	Fn11740(m, C, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(b, uint32(bG)))
	if bH != 0 {
		goto e
	}
m:
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6639(m, bI, 13260360)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 147, aI, aI)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
H:
	m.StepsLeft = a - 1
	t = Fn6587(m, 13225512)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if t == 0 {
		E = G
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn7772(m, l1, d)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if u == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	bs = Fn8497(m, t, u)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		E = u
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = t
	m.StepsLeft = a - 1
	Fn7773(m, l1, u)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
I:
	if l3 != 0 {
		goto R
	}
	z = 0
	be = m.G0
	q = be - 16
	m.G0 = q
	m.StepsLeft = a - 1
	aD = Fn8493(m, q, d)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if aD == 0 {
		s = z
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if r == 0 {
		s = z
		goto g
	}
	m.StepsLeft = a - 1
	bh = Fn6576(m, r, q, aD)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn6418(m, r)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	s = z
g:
	m.G0 = q + 16
	A = s
T:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8822996)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn11734(m, 34, 118, 8504810, g+16)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = a - 1
	ay = Fn6562(m, d, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ay == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	j = c
	goto d
R:
	az = 0
	a1 = m.G0
	h = a1 - 32
	m.G0 = h
	aA = 47
	m.StepsLeft = a - 1
	aB = Fn18577(m, d, aA)
	b = m.M
	a = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if a2 == aA {
		goto U
	}
	w = az
V:
	if w != 0 {
		goto W
	}
X:
	y = 0
n:
	m.G0 = h + 32
	A = y
	goto T
U:
	w = aB
	goto V
W:
	m.StepsLeft = a - 1
	i = Fn6295(m, d)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if i == 0 {
		y = az
		goto n
	}
	aC = i + (w - d)
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(aC))) = uint8(a4)
	m.StepsLeft = a - 1
	l = Fn8493(m, h, i)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l == 0 {
		goto Y
	}
	x = 0
	m.StepsLeft = a - 1
	a6 = Fn8493(m, h+l, aC+1)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a6 != l {
		goto Z
	}
	m.StepsLeft = a - 1
	n = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if n == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	ba = Fn6576(m, n, h, l<<1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		y = n
		goto n
	}
	o = x
	p = n
h:
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, p)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto X
Y:
	o = i
	p = 0
	goto h
Z:
	o = x
	p = 0
	goto h
aa:
	o = x
	p = 0
	goto h
S:
	s = r
	goto g
Q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aE, 8671135)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = d
	m.StepsLeft = a - 1
	Fn11734(m, 34, 150, 8504663, g+32)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	E = aE
	goto f
O:
	v = aG
	goto P
M:
	m.StepsLeft = a - 1
	bR = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bS = Fn6415(m, D, d, bR)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aK = bU
	goto N
K:
	m.StepsLeft = a - 1
	Fn8472(m, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, c, G, s, t, d, l, n, i, H, I, o, J, K, L int32
	var e, N, u, j, O, P, p, Q, R, S, f, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, k, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, h, aW, aX, v, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, x, bm, bn, bo, bp, y, bq, z, br, bs, bt, bu, bv, bw int32
	var bx, by, A, bz, B, C, bA, D int32
	var E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, O, U, X, Z, ac, ae, ag, aj, am, ap, ar, at, av, az, aC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aJ, aM, aP, aR, aU, a2, a5, a8, ba, bh, br, bv, bx
	r = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	if l1 == r {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = G
h:
	if 0 < s {
		goto i
	}
j:
	m.G0 = c + 288
	m.StepsLeft = b
	return 1
g:
	s = -1
	goto h
i:
	t = l3 + 12
	d = l3 + 8
	l = l3 + 6
	n = l3 + 4
	i = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 8993003
	m.StepsLeft = b - 1
	H = Fn6342(m, l2, 8983927, c+256)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l1 == o)|base.B2i32(i < o) != 0 {
		e = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J <= i {
		e = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	e = L
e:
	if e == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N
m:
	if 0 < u {
		goto n
	}
o:
	C = i + 1
	if l1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = bA
q:
	if C < D {
		i = C
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	u = -1
	goto m
n:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 8993003
	m.StepsLeft = b - 1
	O = Fn6342(m, l2, 8983915, c+240)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	if base.B2i32(e == p)|base.B2i32(j < p) != 0 {
		f = p
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= j {
		f = 0
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
	f = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	A = j + 1
	if e == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	B = bz
x:
	if A < B {
		j = A
		goto r
	}
	goto o
b:
	m.StepsLeft = b - 1
	bx = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 8993003
	m.StepsLeft = b - 1
	ae = Fn6342(m, l2, 8983811, c+224)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	m.StepsLeft = b - 1
	ag = Fn6342(m, l2, 8503683, c+208)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn6330(m, l2, 8984347)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 8993003
	m.StepsLeft = b - 1
	at = Fn6342(m, l2, 8976845, c+176)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8993003
	m.StepsLeft = b - 1
	av = Fn6342(m, l2, 8950839, c+160)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn7546(m, l2, k+4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	az = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aB != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 8993003
	m.StepsLeft = b - 1
	aJ = Fn6342(m, l2, 8976870, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto B
	}
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8993003
	m.StepsLeft = b - 1
	aU = Fn6342(m, l2, 8984308, c+96)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 0
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aZ = Fn6629(m, c+280, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+280))
	if uint64(E) <= 2 {
		goto E
	}
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a4 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8993003
	m.StepsLeft = b - 1
	bc = Fn6342(m, l2, 8950776, c+48)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	q = h + 20
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bf = Fn6545(m, l2, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bh = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	bj = Fn6342(m, l2, 8951036, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		goto b
	}
	w = h + 28
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	x = Fn6568(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn7563(m, x, c+272, c+276)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	y = Fn8828(m, 0, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	br = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, q, w, t, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8993003
	m.StepsLeft = b - 1
	Z = Fn6342(m, l2, 8950627, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ac = Fn7482(m, l2, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	m.StepsLeft = b - 1
	U = Fn6342(m, l2, 8951176, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	X = Fn7482(m, l2, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 8993003
	m.StepsLeft = b - 1
	am = Fn6342(m, l2, 8984105, c+192)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ap = Fn8498(m, l2, ao, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8993003
	m.StepsLeft = b - 1
	aC = Fn6342(m, l2, 8951458, c+144)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	aF = Fn7547(m, l2, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8993003
	m.StepsLeft = b - 1
	aM = Fn6342(m, l2, 8951176, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aP = Fn7482(m, l2, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8806116)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 786690, v, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8993003
	a1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	a2 = Fn6342(m, l2, a1, c+80)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8993003
	m.StepsLeft = b - 1
	a5 = Fn6342(m, l2, 8950495, c - -64)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	a8 = Fn6545(m, l2, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn6330(m, l2, 8992977)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto H
d:
	m.StepsLeft = b - 1
	bt = Fn6326(m, l2, 8992977, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn7682(m, l2, w, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
w:
	B = -1
	goto x
p:
	D = -1
	goto q
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, p, c, w, ak, al, x, am, an, ao, ap, aq, i, y, z, A int32
	var j, B, q, k, ar, l, as, at, au, r, s, C, D, E, F, t int32
	var av, G, H, I, J, K, aw, ax, L, N, ay, az, aA, aB, O, u int32
	var aC, aD, aE, P, aF, aG, aH, f, g, Q, R, aI, S, T, aJ, e int32
	var aK, v, U, aL, aM, aN, n, V, aO, W, X, aP, aQ, aR, aS, aT int32
	var aU, Y, aV, aW, aX, Z, aY, aZ, aa, ab, a0, a1, a2, o, a3, ac int32
	var a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, af, h, bo, bp, ag, bq, br, bs, bt, ah int32
	var bu, bv, bw, d int32
	var ai int64
	_ = bm
	aj = m.G0
	p = aj - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6, 7, 8, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 28:
		goto n
	default:
	}
	switch l1 - 101 {
	case 0:
		goto o
	default:
	case 15:
		goto p
	case 16:
		goto q
	case 21:
		goto r
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ag == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bq = Fn6329(m, ag, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	d = bq
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b - 1
	bs = Fn6329(m, Z, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bv | bw&15
	d = bs
	goto a
n:
	m.StepsLeft = b - 1
	bm = Fn7818(m, l0, p+15, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 < af {
		goto u
	}
	h = af
v:
	if h == 0 {
		d = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, l3, bo+bp, h)
	d = h
	goto a
l:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bh = Fn6334(m, l3, bg, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if 0 < bh {
		goto w
	}
x:
	d = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aY <= 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ & -16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < aa {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	bb = Fn6329(m, ba, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be | bf&15
	d = bb
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aQ == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aR & -16
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	aT = Fn6329(m, aS, 101, l2, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aW | aX&15
	d = aT
	goto a
q:
	if l3 == 0 {
		f = l2
		g = l2
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aH
	g = l2
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 4097 {
		e = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == aI {
		e = R
		goto e
	}
	if l2 <= 0 {
		goto D
	}
	S = 0
	m.StepsLeft = b - 1
	T = Fn11736(m, l2, 8993003, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if T == 0 {
		d = S
		goto a
	}
	e = T
e:
	if g < 4097 {
		n = Q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == aK {
		n = Q
		goto c
	}
	v = 0
	m.StepsLeft = b - 1
	U = Fn11736(m, l2, 8993003, v)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if U != 0 {
		n = U
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == aM {
		d = v
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, e, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	d = v
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 <= aA {
		goto E
	}
	if l2 <= 0 {
		goto F
	}
	O = 0
	m.StepsLeft = b - 1
	u = Fn11736(m, l2, 8993003, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if u == 0 {
		d = O
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn11740(m, aD, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	P = u
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 != 0 {
		goto H
	}
I:
	d = 1
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		d = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ay = Fn6329(m, N, 10, l2, l3)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = ay
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		d = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aw = Fn6329(m, K, 13, l2, l3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = aw
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i <= 0 {
		goto L
	}
	y = i & 3
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 0
	if 4 <= uint32(i) {
		goto M
	}
	C = j
	D = j
N:
	E = y
	F = C
	t = A + (D + z)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = F + base.B2i32(av == 10)
	H = 1
	I = E - H
	if I != 0 {
		E = I
		F = G
		t = t + H
		goto O
	}
	d = G
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = aq
	goto a
g:
	x = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < am {
		d = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	ao = Fn6329(m, an, 2, l2, l3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = ao
	goto a
f:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ak = Fn6329(m, w, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = ak
	goto a
P:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
L:
	d = 0
	goto a
M:
	B = j
	q = j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + (A + z)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 10
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	r = B + base.B2i32(ar == l) + base.B2i32(as == l) + base.B2i32(at == l) + base.B2i32(au == l)
	s = q + 4
	if i&2147483644 != s {
		B = r
		q = s
		goto Q
	}
	if y == 0 {
		d = r
		goto a
	}
	C = r
	D = s
	goto N
K:
	d = 0
	goto a
J:
	d = 0
	goto a
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = aB
	goto G
F:
	d = 0
	goto a
H:
	base.MemoryCopy(m, P, l3, l2)
	goto I
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = l2
	g = aG
	goto d
D:
	d = 0
	goto a
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != V {
		goto R
	}
S:
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == n {
		d = W
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, X, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	d = W
	goto a
R:
	m.StepsLeft = b - 1
	Fn11740(m, V, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto S
B:
	d = 0
	goto a
y:
	d = 0
	goto a
z:
	ab = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	o = Fn6326(m, a0, a1+a2, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a5 | a6&15
	if o <= 0 {
		d = o
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + o
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8 - o
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a9 & -16
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < ad {
		ab = ad
		goto T
	}
	goto A
w:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bk = Fn6334(m, l3, bj, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if 0 < bk {
		d = 1
		goto a
	}
	goto x
u:
	h = l2
	goto v
s:
	d = 0
	goto a
}
func Fn8003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bi, g, y, P, bj, h, bk, i, aj, z, A, ak, n, B, al int32
	var o, am, an, ao, ap, aq, Q, R, ar, as, at, au, av, C, D, r int32
	var e, S, T, E, s, bl, U, aw, ax, ay, t, V, az, j, F, aA int32
	var aB, bm, W, aC, bn, bo, bp, aD, aE, X, aF, G, Y, aG, bq, aH int32
	var br, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, Z, bs, k, H, p, I int32
	var aR, q, aS, aT, aU, aV, aW, aa, ab, aX, aY, aZ, a0, a1, J, K int32
	var u, f, x, a2, a3, bt, a4, bu, bv, bw, a5, ac, a6, a7, ad, bx int32
	var a8, ae, a9, ba, v, l, by, bz, bb, bc, bA, c, L, af, bB, ag int32
	var bC, bD, w, ah, bE, N, bF, bd, d, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, O, bO, bP, bQ, bR, be, bS, bf, bT, bg int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, bh, b2, b3 int64
	ai = 0
	bi = m.G0
	g = bi - 16
	m.G0 = g
	if l0 == ai {
		goto k
	}
	P = 0
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	if l1 == -1 {
		goto l
	}
	i = l1
m:
	aj = g + 12
	z = g + 8
	if 0 < i {
		goto n
	}
	a7 = 2
	m.StepsLeft = b - 1
	ad = Fn11736(m, a7, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ad == 0 {
		l = P
		goto d
	}
	a8 = ad
	ae = ad
	a9 = a7
o:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(ba)
	if z == ba {
		v = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	v = ae
g:
	if aj == 0 {
		l = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	l = v
d:
	m.G0 = h + 16
	if l == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = by
	bc = bz
q:
	bA = m.G0
	c = bA - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l4
	L = 0
	if l6 <= L {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	af = Fn7018(m, l9, 8819128, l10)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af == 0 {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn7014(m, af)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6756(m, af)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ag == 0 {
		O = L
		goto h
	}
	w = c + 32
	m.StepsLeft = b - 1
	ah = Fn8574(m, l8)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = 0
	if base.B2i32(ah == N)|N == N {
		goto r
	}
	bd = N
s:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(w))) = 8426843
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8471448
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	bU = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8444684
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bH
	bW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8719583
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bI
	bY = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8529805
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bJ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bK
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = b3
	m.StepsLeft = b - 1
	bL = Fn7016(m, ag, l7, l6, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7015(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = base.B2i32(bL != 0)
h:
	m.G0 = c + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn11742(m, bO, bP, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bg = O
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return bg
p:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, be, 8411880)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 524323, bf, bf)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bg = be
	goto t
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	bb = y
	bc = y
	goto q
l:
	m.StepsLeft = b - 1
	bk = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	i = bk
	goto m
n:
	A = P
	ak = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A + l0
	B = i - A
	if B <= 0 {
		goto v
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = al & 255
	if 0 <= al {
		C = o
		D = 1
		goto i
	}
	if o&224 == 192 {
		goto w
	}
	if o&240 == 224 {
		goto x
	}
	if o&248 != 240 {
		goto y
	}
	if uint32(B) < 4 {
		goto z
	}
	R = -3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ar&192 != 128 {
		r = R
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < as {
		r = R
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < at {
		r = R
		goto e
	}
	au = ar<<12&258048 | o<<18&1835008
	if uint32(au-1114112) < 4293918720 {
		goto A
	}
	av = 63
	C = at&av | as&av<<6 | au
	D = 4
i:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = C
	r = D
e:
	e = r
b:
	if e < 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1114111 < uint32(aL) {
		goto C
	}
	if 65535 < uint32(aL) {
		goto D
	}
	aM = 2
E:
	aN = aM + ak
	aO = A + e
	if aO < i {
		A = aO
		ak = aN
		goto u
	}
	aP = 0
	aQ = aN + 2
	m.StepsLeft = b - 1
	Z = Fn11736(m, aQ, 8993003, aP)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if Z == 0 {
		l = aP
		goto d
	}
	k = Z
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = H + l0
	I = i - H
	if I <= 0 {
		goto G
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = aR & 255
	if 0 <= aR {
		J = q
		K = 1
		goto j
	}
	if q&224 == 192 {
		goto H
	}
	if q&240 == 224 {
		goto I
	}
	if q&248 != 240 {
		goto J
	}
	if uint32(I) < 4 {
		goto K
	}
	ab = -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aX&192 != 128 {
		u = ab
		goto f
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aY {
		u = ab
		goto f
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if -65 < aZ {
		u = ab
		goto f
	}
	a0 = aX<<12&258048 | q<<18&1835008
	if uint32(a0-1114112) < 4293918720 {
		goto L
	}
	a1 = 63
	J = aZ&a1 | aY&a1<<6 | a0
	K = 4
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	u = K
f:
	f = u
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 65536 <= uint32(x) {
		goto M
	}
	bv = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = bw
	ac = k + 2
N:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a5)
	a6 = H + f
	if a6 < i {
		k = ac
		H = a6
		goto F
	}
	a8 = ac
	ae = Z
	a9 = aQ
	goto o
v:
	e = 0
	goto b
w:
	if B == 1 {
		goto O
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if am&192 != 128 {
		goto P
	}
	an = o << 6 & 1984
	if uint32(an) < 128 {
		goto Q
	}
	C = am&63 | an
	D = 2
	goto i
O:
	e = -1
	goto b
P:
	e = -3
	goto b
Q:
	e = -4
	goto b
x:
	if uint32(B) < 3 {
		goto R
	}
	ao = -3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ap&192 != 128 {
		r = ao
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < aq {
		r = ao
		goto e
	}
	Q = ap<<6&4032 | o<<12&61440
	if uint32(Q) < 2048 {
		goto S
	}
	if Q&63488 != 55296 {
		goto T
	}
	e = -2
	goto b
R:
	e = -1
	goto b
S:
	e = -4
	goto b
T:
	C = Q | aq&63
	D = 3
	goto i
y:
	e = -2
	goto b
z:
	e = -1
	goto b
A:
	e = -4
	goto b
B:
	S = 0
	if 1073741823 < uint32(i) {
		l = S
		goto d
	}
	T = i << 1
	E = T + 2
	if E < T {
		l = S
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn11736(m, E, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s == 0 {
		l = S
		goto d
	}
	U = 1
	aw = int32(uint32(T-U)>>(uint(U)%32)) + U
	ax = aw & 3
	ay = 0
	if 4 <= uint32(i) {
		goto U
	}
	X = ay
V:
	aF = 1
	G = X + s
	Y = l0 + int32(uint32(X)>>(uint(aF)%32))
	aG = ax << (uint(aF) % 32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bq)
	aH = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(G+aH))) = uint8(br)
	aI = 2
	aJ = aG - aI
	if aJ != 0 {
		G = G + aI
		Y = Y + aH
		aG = aJ
		goto W
	}
X:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(s+E-2))) = uint16(aK)
	if z == aK {
		v = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	v = s
	goto g
a:
	m.StepsLeft = b
	return 0
U:
	t = l0
	V = ay
	az = aw & -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = V + s
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(j+aA))) = uint8(F)
	aB = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(j+aB))) = uint8(bm)
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(j+W))) = uint8(F)
	aC = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t+aB))))
	*(*uint8)(unsafe.Add(a, uint32(j+aC))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(F)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t+aA))))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t+aC))))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(bp)
	aD = V + 8
	aE = az - W
	if aE != 0 {
		t = t + W
		V = aD
		az = aE
		goto Y
	}
	if ax == 0 {
		goto X
	}
	X = aD
	goto V
C:
	l = 0
	goto d
D:
	aM = 4
	goto E
G:
	f = 0
	goto c
H:
	if I == 1 {
		goto Z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aS&192 != 128 {
		goto aa
	}
	aT = q << 6 & 1984
	if uint32(aT) < 128 {
		goto ab
	}
	J = aS&63 | aT
	K = 2
	goto j
Z:
	f = -1
	goto c
aa:
	f = -3
	goto c
ab:
	f = -4
	goto c
I:
	if uint32(I) < 3 {
		goto ac
	}
	aU = -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV&192 != 128 {
		u = aU
		goto f
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aW {
		u = aU
		goto f
	}
	aa = aV<<6&4032 | q<<12&61440
	if uint32(aa) < 2048 {
		goto ad
	}
	if aa&63488 != 55296 {
		goto ae
	}
	f = -2
	goto c
ac:
	f = -1
	goto c
ad:
	f = -4
	goto c
ae:
	J = aa | aW&63
	K = 3
	goto j
J:
	f = -2
	goto c
K:
	f = -1
	goto c
L:
	f = -4
	goto c
M:
	a2 = x - 65536
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(x)
	a3 = 8
	bt = int32(uint32(x)>>(uint(a3)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bt)
	a4 = int32(uint32(a2) >> 10)
	bu = int32(uint32(a4+55296) >> (uint(a3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bu)
	a5 = a4
	ac = k + 4
	goto N
r:
	m.StepsLeft = b - 1
	bF = Fn18585(m, ah)
	a = m.M
	b = m.StepsLeft
	bd = bF
	goto s
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, ap, l, r, aq, ar, as, at, g, G, H, au, av, aw int32
	var ax, I, w, ay, n, h, az, aA, aB, aC, J, K, aD, aE, aF, aG int32
	var L, x, aH, aI, aJ, aK, N, O, P, Q, R, aL, aM, aN, aO, S int32
	var s, aP, T, o, U, aQ, aR, aS, aT, V, W, e, y, aU, aV, aW int32
	var aX, X, Y, Z, aa, ab, aY, aZ, a0, a1, ac, z, i, c, d, a2 int32
	var a3, a4, a5, ad, ae, A, a6, a7, a8, a9, t, B, C, ba, bb, bc int32
	var bd, af, u, ag, p, ah, ai, be, aj, bf, bg, ak, bh, bi, bj, D int32
	var v, bk, bl, bm, bn, bo, bp, bq, q, br, bs, bt, bu, al, bv, bw int32
	var am, bx, by, f, bz, bA, an, j int32
	var bB, bC, bD, ao, bE, bF, bG, bH, bI int64
	k = 0
	if base.B2i32(uint32(l5) < 16)|base.B2i32(uint32(l3) < uint32(l5)) != 0 {
		j = k
		goto c
	}
	if l1 != 0 {
		goto h
	}
	an = l5
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	j = 1
c:
	m.StepsLeft = b
	return j
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&16 != 0 {
		j = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E&2 != 0 {
		goto j
	}
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		j = k
		goto c
	}
b:
	if f == 0 {
		j = k
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bA = bz | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bA)
	an = f
	goto i
j:
	switch F {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
	default:
		j = k
		goto c
	}
	aP = m.G0
	T = 16
	o = aP - T
	m.G0 = o
	if l5 == T {
		goto p
	}
	W = l5 & 15
	if W != 0 {
		goto q
	}
	e = 16
r:
	y = l5 - e
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, y)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		z = 0
		goto f
	}
	X = 16 - e
	if X != 0 {
		goto s
	}
t:
	Y = 0
	Z = base.B2i32(e == Y)
	if Z == Y {
		goto u
	}
v:
	aa = l1 + y
	ab = aa - 16
	if Z == 0 {
		goto w
	}
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ab, o, 16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto y
	}
	ac = 0
z:
	z = ac
f:
	m.G0 = o + 16
	f = z
	goto b
o:
	ay = m.G0
	n = ay - 16
	m.G0 = n
	h = l5 & 15
	if h == 0 {
		goto A
	}
	if l5 == 16 {
		goto B
	}
	x = l5 & -16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		s = 0
		goto e
	}
	N = 16 - h
	if N != 0 {
		goto C
	}
D:
	O = 0
	P = base.B2i32(h == O)
	if P == O {
		goto E
	}
F:
	Q = l1 + x
	R = Q - 16
	if P == 0 {
		goto G
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, R, n, 16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto I
	}
	S = 0
J:
	s = S
e:
	m.G0 = n + 16
	f = s
	goto b
n:
	ap = m.G0
	l = ap - 16
	m.G0 = l
	r = l5 & -16
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto K
	}
	g = l5 & 15
	if g == 0 {
		w = r
		goto g
	}
	G = 16 - g
	if G != 0 {
		goto L
	}
M:
	if g != 0 {
		goto N
	}
O:
	H = 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+r+g-H, l, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto P
	}
	I = 0
Q:
	w = I
g:
	m.G0 = l + 16
	f = w
	goto b
a:
	m.StepsLeft = b
	return 0
K:
	w = 0
	goto g
L:
	base.MemoryFill(m, g+l, int32(0), G)
	goto M
N:
	base.MemoryCopy(m, l, r+l4, g)
	goto O
P:
	I = l5
	goto Q
A:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto R
	}
	J = 0
S:
	s = J
	goto e
R:
	J = l5
	goto S
B:
	K = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto T
	}
	L = 0
U:
	s = L
	goto e
T:
	L = K
	goto U
C:
	base.MemoryFill(m, h+n, int32(0), N)
	goto D
E:
	base.MemoryCopy(m, n, l4+x, h)
	goto F
G:
	base.MemoryCopy(m, Q, R, h)
	goto H
I:
	S = l5
	goto J
p:
	U = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, U)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto V
	}
	V = 0
W:
	z = V
	goto f
V:
	V = U
	goto W
q:
	e = W
	goto r
s:
	base.MemoryFill(m, e+o, int32(0), X)
	goto t
u:
	base.MemoryCopy(m, o, l4+y, e)
	goto v
w:
	base.MemoryCopy(m, aa, ab, e)
	goto x
y:
	ac = l5
	goto z
m:
	m.StepsLeft = b - 1
	bx = Fn8948(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto b
l:
	if l5&15 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bv = Fn8948(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = bv
Y:
	f = am
	goto b
k:
	i = m.G0
	c = i + -64
	m.G0 = c
	d = l5 & 15
	if d == 0 {
		goto Z
	}
	ae = d | 16
	if ae != l5 {
		goto aa
	}
	t = l1
	B = l4
ab:
	C = B + d
	bB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, C, 16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto ac
	}
	if d != 0 {
		goto ad
	}
ae:
	af = 16 - d
	if af != 0 {
		goto af
	}
ag:
	u = l0 + 32
	ag = 0
	if d != 1 {
		goto ah
	}
	v = ag
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+-32+v))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(t+16+v))) = uint8(bm)
aj:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(u))) = bG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, i+-32, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto ak
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
	q = l5
d:
	m.G0 = c - -64
	f = q
	goto b
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto al
	}
	ad = 0
am:
	q = ad
	goto d
al:
	ad = l5
	goto am
aa:
	A = l5 - ae
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		t = l1 + A
		B = l4 + A
		goto ab
	}
	q = 0
	goto d
ac:
	q = 0
	goto d
ad:
	base.MemoryCopy(m, i+-32, B, d)
	goto ae
af:
	base.MemoryCopy(m, i+-32+d, c+d, af)
	goto ag
ah:
	p = ag
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = t + p
	ai = c + p
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = i + -32 + p
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(ah+16))) = uint8(bg)
	ak = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ak))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ak))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(ah+17))) = uint8(bj)
	D = p + 2
	if l5&14 != D {
		p = D
		goto an
	}
	if l5&1 == 0 {
		goto aj
	}
	v = D
	goto ai
ak:
	q = 0
	goto d
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto ao
	}
	al = 0
ap:
	am = al
	goto Y
ao:
	al = l5
	goto ap
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, as, f, at, au, av, aw, ax, ay, G, az, aA, aB, aC, aD, aE int32
	var aF, aG, H, aH, aI, aJ, aK, I, aL, u, aM, aN, J, aO, v, w int32
	var aP, aQ, K, aR, x, aS, aT, aU, L, aV, aW, aX, y, N, O, P int32
	var Q, R, S, T, U, V, aY, d, W, X, z, A, Y, aZ, a0, Z int32
	var a1, aa, a2, a3, g, a4, l, a5, a6, a7, B, ab, ac, ad, C, a8 int32
	var a9, ba, bb, D, ae, r, bc, bd, be, h, i, bf, bg, af, bh, ag int32
	var bi, ah, bj, bk, ai, aj, ak, al, bl, o, am, an, bm, ao, bn, ap int32
	var bo, p, bp, k, bq, q, br, bs, bt, bu, bv, s, n, t, bw, bx int32
	var by, bz, E, bA, bB, aq, bC, bD, ar, bE, bF, e, bG, bH, bI, F int32
	var bJ, j int32
	c = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	m.StepsLeft = a - 1
	at = Fn9718(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		j = c
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if av == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aw == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 198, G, G)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
f:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aB != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aD != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aE == 0 {
		goto g
	}
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 115, H, H)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = c
	goto c
g:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aI == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if u == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if v != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 144, K, K)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = c
	goto c
k:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 132, I, I)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = c
	goto c
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, J, J)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = c
	goto c
o:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if uint32(aS) < 1073741824 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640289)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 200, L, L)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = c
	goto c
m:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w != 0 {
		goto o
	}
	goto n
h:
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if aW != 0 {
		goto p
	}
	y = 0
q:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	aY = m.G0
	d = aY - 48
	m.G0 = d
	W = 0
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = W
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = W
	if uint32(y) <= 16777215 {
		goto r
	}
	af = c
s:
	m.G0 = d + 48
	if af == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+4))
	al = *(*int32)(unsafe.Add(b, uint32(f)+12))
	bl = m.G0
	o = bl + -64
	m.G0 = o
	am = 1073741824
	an = 0
	if base.B2i32(base.B2i32(uint32(am) < uint32(ai))|base.B2i32(uint32(am) < uint32(ak)) == an)&base.B2i32(3221225471 < uint32(l2-1073741825)) == an {
		goto u
	}
	m.StepsLeft = a - 1
	p = Fn8576(m, u)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p <= 0 {
		goto v
	}
	m.StepsLeft = a - 1
	k = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if k == 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	bs = Fn8435(m, q, u)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(al))) = 16777216
	m.StepsLeft = a - 1
	bu = Fn8444(m, k, q)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto z
	}
	s = l1
	n = l2
	t = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bw = Fn8437(m, k, bk, ai)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	by = Fn8437(m, k, aj, ak)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto C
	}
	if uint32(p) <= uint32(n) {
		goto D
	}
	aq = 0
	m.StepsLeft = a - 1
	bC = Fn8439(m, k, o, aq)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		e = aq
		goto b
	}
	if n != 0 {
		goto E
	}
F:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn8430(m, k)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, q)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, o, 64)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	F = e
i:
	m.G0 = o - -64
	m.StepsLeft = a - 1
	Fn11740(m, aj, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = F
	goto c
p:
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	y = aX
	goto q
r:
	X = 12
	z = d + X
	A = 0
	Y = y << 3
	m.StepsLeft = a - 1
	aZ = Fn9722(m, z, A, A, v, w, N, O, x, P, Q, R, S, T, U, V, Y, A)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		h = c
		i = c
		goto d
	}
	Z = d + 40
	if Z == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	*(*int32)(unsafe.Add(b, uint32(Z))) = a1
	aa = 1
H:
	if aa == 0 {
		h = c
		i = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn6701(m, z)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	g = Fn11737(m, a3, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	l = d + 12
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	a6 = Fn9722(m, l, g, a5, v, w, N, O, x, P, Q, R, S, T, U, V, Y, d+44)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		h = c
		i = g
		goto d
	}
	B = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ab == B {
		goto J
	}
	C = ab
K:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+24)))
	if a8&1 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l)+8))
	D = C + bb
j:
	ae = D
M:
	if ae != g {
		h = c
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if r == 0 {
		h = c
		i = g
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bc != 4 {
		h = c
		i = g
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(r)+1)))
	if bd != 4 {
		h = c
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f+X))) = r + 2
	be = *(*int32)(unsafe.Add(b, uint32(d)+40))
	*(*int32)(unsafe.Add(b, uint32(f+4))) = be
	*(*int32)(unsafe.Add(b, uint32(f+8))) = g
	h = 1
	i = 0
d:
	m.StepsLeft = a - 1
	Fn11740(m, i, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6701(m, d+12)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = h
	goto s
G:
	aa = 0
	goto H
I:
	h = c
	i = 0
	goto d
J:
	ac = *(*int32)(unsafe.Add(b, uint32(l)))
	if ac == 0 {
		D = B
		goto j
	}
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	if ad == 0 {
		D = B
		goto j
	}
	C = ad
	goto K
L:
	a9 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	ba = *(*int32)(unsafe.Add(b, uint32(l)+8))
	ae = C + a9 - ba
	goto M
t:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ag, 8640289)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 141, ah, ah)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = ag
	goto c
u:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ao, 8594200)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 142, ap, ap)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = ao
	goto i
v:
	F = 0
	goto i
w:
	e = 0
	goto b
x:
	e = 0
	goto b
y:
	e = 0
	goto b
z:
	e = 0
	goto b
N:
	e = E
	goto b
B:
	e = 0
	goto b
C:
	e = 0
	goto b
O:
	ar = 16711935
	*(*int32)(unsafe.Add(b, uint32(al))) = base.I32_rotr(t, int32(24))&ar | base.I32_rotr(t&ar, int32(8))
	m.StepsLeft = a - 1
	bE = Fn8444(m, k, q)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		s = s + p
		n = n - p
		t = t + 1
		goto A
	}
	goto N
D:
	E = 0
	m.StepsLeft = a - 1
	bA = Fn8439(m, k, s, E)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		e = E
		goto b
	}
	if n != p {
		goto O
	}
	e = 1
	goto b
E:
	base.MemoryCopy(m, s, o, n)
	goto F
}
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a0, a1, cp, a2, cq, K, cr, L, a3, Z, cs, ct, cu, a4, cv int32
	var cw, cx, cy, a5, N, a6, cz, O, H, y, aa, ab, ac, cA, a7, cB int32
	var ad, P, a8, a9, ba, ae, bb, bc, af, ag, bd, be, ah, ai, bf, aj int32
	var ak, bg, al, am, bh, bi, bj, bk, bl, bm, bn, bo, cC, an, bp, bq int32
	var ao, br, ap, aq, bs, ar, as, bt, at, au, bu, bv, av, cD, v, x int32
	var cE, bw, cF, bx, by, c, cG, aw, bz, cH, bA, u, cI, bB, bC, d int32
	var cJ, cK, bD, cL, ax, cM, e, cN, bE, f, cO, g, cP, w, h, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bF, bG, c1, bH, bI, c2 int32
	var c3, bJ, bK, ay, bL, Q, c4, c5, c6, c7, az, aA, bM, bN, aB, bO int32
	var bP, c8, bQ, bR, bS, bT, bU, I, bV, bW, c9, bX, da, db, aC, dc int32
	var dd, de, aD, R, df, dg, dh, z, t, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, J, bY, S, bZ, T, dt, U, du, b0, dv, dw, b1 int32
	var dx, dy, b2, dz, dA, aE, aF, aG, b3, aH, aI, b4, b5, dB, dC, b6 int32
	var aJ, b7, b8, b9, V, W, ca, cb, cc, cd, ce, j, k, l, n, o int32
	var p, q, r, dD, dE, cf, dF, A, B, C, D, E, F, G, aK, cg int32
	var aL, aM, i, aN, aO, aP, aQ, aR, dG, dH, dI, dJ, ch, dK, ci, aS int32
	var dL, X, aT, Y, aU, cj, aV, ck, dM, dN, aW, aX, cl, aY, dO, dP int32
	var aZ, dQ, dR, cm, cn, dS, dT, dU, co int32
	s = 0
	a0 = l0 + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == s {
		goto k
	}
	K = a1
l:
	if l1 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 0
	cz = m.G0
	O = cz - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l4
	H = *(*int32)(unsafe.Add(a, uint32(N)+12))
	y = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if y != 0 {
		goto n
	}
	v = a6
o:
	m.StepsLeft = b - 1
	x = Fn8576(m, K)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+48))
	cF = *(*int32)(unsafe.Add(a, uint32(N)+52))
	bx = 0
	if base.B2i32(v == bx)|base.B2i32(x <= bx) != 0 {
		A = a6
		B = s
		C = s
		D = s
		E = s
		F = s
		G = s
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	c = Fn6660(m, 0, O+12, l5, 13342248)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aw = 104
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cH != x {
		V = aw
		W = c
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cI) < uint32(u) {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	m.StepsLeft = b - 1
	d = Fn6427(m, bw)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6432(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn6434(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn6434(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if ax == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	e = Fn11737(m, u, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bE = v << 1
	m.StepsLeft = b - 1
	f = Fn11737(m, bE, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11737(m, x, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	if g == 0 {
		goto x
	}
	w = 0
	m.StepsLeft = b - 1
	h = Fn8050(m, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if h == 0 {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cT = Fn8064(m, H, h, cR, cS, d)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	cW = Fn8071(m, H, h, 0, h, cV, d)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cY = Fn8066(m, H, h, bD, ax, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto B
	}
	if v < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	c0 = Fn6509(m, bD, f, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bF = c0
D:
	if bF < 0 {
		goto E
	}
	bG = v + f
	if v < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	c1 = Fn6509(m, ax, bG, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bH = c1
G:
	if bH < 0 {
		goto H
	}
	bI = 0
	m.StepsLeft = b - 1
	c2 = Fn8326(m, e, u, f, bE, bI, bI, K, bw, cF)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto I
	}
	if u == 0 {
		j = w
		k = aw
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	bJ = u & 3
	bK = 0
	if 4 <= uint32(u) {
		goto J
	}
	bM = w
	bN = bK
K:
	aB = bM + e
	bO = bN
	bP = bJ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bQ = c8 | bO
	bR = 1
	bS = bP - bR
	if bS != 0 {
		aB = aB + bR
		bO = bQ
		bP = bS
		goto L
	}
	bT = bQ
M:
	if bT&255 == 0 {
		goto N
	}
	bU = 0
	if u != 1 {
		goto O
	}
	R = bU
P:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(R+bC))))
	dh = df ^ dg
	*(*uint8)(unsafe.Add(a, uint32(l1+R))) = uint8(dh)
Q:
	z = 524294
	m.StepsLeft = b - 1
	t = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if t == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	dj = Fn8435(m, t, K)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dl = Fn8437(m, t, f, v)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dn = Fn8437(m, t, l1, u)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dp = Fn8437(m, t, bG, v)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dr = Fn8438(m, t, g, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	J = 0
	if x == J {
		goto S
	}
	bY = x & 3
	if 4 <= uint32(x) {
		goto T
	}
	aG = J
	b3 = J
U:
	aH = g + aG
	aI = bB + aG
	b4 = b3
	b5 = bY
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = dB ^ dC | b4
	aJ = 1
	b7 = b5 - aJ
	if b7 != 0 {
		aH = aH + aJ
		aI = aI + aJ
		b4 = b6
		b5 = b7
		goto V
	}
	b8 = b6
W:
	b9 = b8 & 255
X:
	if b9 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	aL = t
	aM = 1
	i = d
	aN = e
	aO = h
	aP = c
	aQ = f
	aR = g
e:
	m.StepsLeft = b - 1
	Fn11740(m, aN, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, aQ, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, aR, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8047(m, aO)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
f:
	m.StepsLeft = b - 1
	Fn6431(m, i)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6639(m, aP, 13342248)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8430(m, aL)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.G0 = O + 16
	co = aM
aa:
	m.StepsLeft = b
	return co
k:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a2 = Fn8878(m, a0, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a2 == 0 {
		co = s
		goto aa
	}
	K = a2
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	cr = m.G0
	L = cr - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l4
	a3 = 0
	m.StepsLeft = b - 1
	Z = Fn6660(m, a3, L+12, l5, 13342248)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if Z == 0 {
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cx
	m.StepsLeft = b - 1
	Fn6639(m, Z, 13342248)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a5 = 1
ac:
	m.G0 = L + 16
	m.StepsLeft = b
	return base.B2i32(a5 != 0)
ab:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8636336)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 53, 104, a4, a4)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = a3
	goto ac
n:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = ab - 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if cA&4 != 0 {
		goto ad
	}
	if ab == 0 {
		goto ae
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(cC+ac<<2)))
	bp = 0
	bq = 16
	ao = int32(uint32(an) >> (uint(bq) % 32))
	if ao != 0 {
		goto af
	}
	br = bp
ag:
	if ao != 0 {
		goto ah
	}
	ap = an
ai:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto aj
	}
	bs = 0
ak:
	if aq != 0 {
		goto al
	}
	ar = ap
am:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto an
	}
	bt = 0
ao:
	if as != 0 {
		goto ap
	}
	at = ar
aq:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ar
	}
	bu = 0
as:
	if au != 0 {
		goto at
	}
	bv = at
au:
	av = ac<<5 | base.B2i32(an != bp) | br | bs | bt | bu + base.B2i32(1 < uint32(bv))
g:
	cD = base.I32_div_s(av+7, int32(8))
	v = cD
	goto o
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < a7 {
		goto av
	}
	bn = aa
aw:
	if ab != 0 {
		goto ax
	}
	bo = 0
ay:
	av = bo
	goto g
av:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = cB
	P = ac
	a8 = aa
	a9 = a7
	ba = aa
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto aA
	}
	ae = -1
aB:
	bb = 0
	bc = 16
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = int32(uint32(af) >> (uint(bc) % 32))
	if ag != 0 {
		goto aC
	}
	bd = bb
aD:
	be = 0
	if ag != 0 {
		goto aE
	}
	ah = af
aF:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto aG
	}
	bf = be
aH:
	if ai != 0 {
		goto aI
	}
	aj = ah
aJ:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto aK
	}
	bg = 0
aL:
	if ak != 0 {
		goto aM
	}
	al = aj
aN:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto aO
	}
	bh = 0
aP:
	if am != 0 {
		goto aQ
	}
	bi = al
aR:
	if P != 0 {
		goto aS
	}
	bj = bd | base.B2i32(af != be) | bf | bg | bh + base.B2i32(1 < uint32(bi))
aT:
	bk = (ae^-1)&32 + a8 + bj
	bl = 1
	bm = a9 - bl
	if bm != 0 {
		ad = ad + 4
		P = P - bl
		a8 = bk
		a9 = bm
		ba = ae
		goto az
	}
	bn = bk
	goto aw
aA:
	ae = ba
	goto aB
aC:
	bd = bc
	goto aD
aE:
	ah = ag
	goto aF
aG:
	bf = 8
	goto aH
aI:
	aj = ai
	goto aJ
aK:
	bg = 4
	goto aL
aM:
	al = ak
	goto aN
aO:
	bh = 2
	goto aP
aQ:
	bi = am
	goto aR
aS:
	bj = bb
	goto aT
ax:
	bo = bn
	goto ay
ae:
	av = 0
	goto g
af:
	br = bq
	goto ag
ah:
	ap = ao
	goto ai
aj:
	bs = 8
	goto ak
al:
	ar = aq
	goto am
an:
	bt = 4
	goto ao
ap:
	at = as
	goto aq
ar:
	bu = 2
	goto as
at:
	bv = au
	goto au
c:
	aK = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg == aK {
		aL = A
		aM = aK
		i = B
		aN = C
		aO = D
		aP = E
		aQ = F
		aR = G
		goto e
	}
	base.MemoryFill(m, l1, int32(0), cg)
	aL = A
	aM = aK
	i = B
	aN = C
	aO = D
	aP = E
	aQ = F
	aR = G
	goto e
p:
	base.MemoryFill(m, l1, int32(255), by)
	goto q
b:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8431330)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = b - 1
	Fn11734(m, 53, k, cf, cf)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	A = j
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	goto c
h:
	j = 0
	k = cb
	l = cc
	n = s
	o = ce
	p = cd
	q = s
	r = s
	goto b
d:
	ca = 0
	cb = V
	cc = ca
	cd = W
	ce = ca
	goto h
r:
	V = 100
	W = 0
	goto d
s:
	V = 107
	W = c
	goto d
t:
	V = 524291
	W = c
	goto d
u:
	cb = 524291
	cc = d
	cd = c
	ce = 0
	goto h
v:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
w:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
x:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
y:
	j = w
	k = 524304
	l = d
	n = e
	o = 0
	p = c
	q = f
	r = g
	goto b
z:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
A:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
B:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
C:
	bF = -1
	goto D
E:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
F:
	bH = -1
	goto G
H:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
I:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
J:
	ay = w
	bL = bK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ay + e
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = c4 | (c5 | (c6 | (c7 | bL)))
	aA = ay + 4
	if u&-4 != aA {
		ay = aA
		bL = az
		goto aU
	}
	if bJ == 0 {
		bT = az
		goto M
	}
	bM = aA
	bN = az
	goto K
N:
	j = 0
	k = aw
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
O:
	I = bU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = l1 + I
	bW = I + e
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = I + bC
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	db = c9 ^ da
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(db)
	aC = 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aC))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bX+aC))))
	de = dc ^ dd
	*(*uint8)(unsafe.Add(a, uint32(bV+aC))) = uint8(de)
	aD = I + 2
	if u&-2 != aD {
		I = aD
		goto aV
	}
	if u&1 == 0 {
		goto Q
	}
	R = aD
	goto P
R:
	j = 0
	k = z
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
S:
	b9 = 0
	goto X
T:
	S = J
	bZ = J
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = g + S
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = bB + S
	du = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b0 = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(T+b0))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(U+b0))))
	b1 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T+b1))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(U+b1))))
	b2 = 3
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(T+b2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U+b2))))
	aE = bZ | (dt ^ du) | (dv ^ dw) | (dx ^ dy) | (dz ^ dA)
	aF = S + 4
	if x&-4 != aF {
		S = aF
		bZ = aE
		goto aW
	}
	if bY == 0 {
		b8 = aE
		goto W
	}
	aG = aF
	b3 = aE
	goto U
Y:
	j = t
	k = 102
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ch != 0 {
		goto aX
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = dK - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = *(*int32)(unsafe.Add(a, uint32(dL+ci<<2)))
	if uint32(aS) <= uint32(X) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = aS - X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT - Y
	aU = 1
	cj = (aT - aU) & 15
	if Y&aU == 0 {
		aW = Y
		aX = cj
		goto j
	}
	aV = 1
	ck = Y - aV
	if aT&15 != aV {
		aW = ck
		aX = cj - aV
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dN
	aW = ck
	aX = 15
j:
	if aS == X+aU {
		goto i
	}
	cl = aW
	aY = aX
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto aZ
	}
	aZ = aY - 1
a0:
	if aZ != 0 {
		goto a1
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dR
	cm = 15
a2:
	cn = cl - 2
	if cn != 0 {
		cl = cn
		aY = cm
		goto aY
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = X
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ch - 1
	goto f
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dP
	aZ = 15
	goto a0
a1:
	cm = aZ - 1
	goto a2
}
func Fn11098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kW, c, eT, kX, h, kY, eU, kZ, n, V, W, X, k0, eV, k1, Y int32
	var F, eW, eX, eY, Z, eZ, e0, aa, ab, e1, e2, ac, ad, e3, ae, af int32
	var e4, ag, ah, e5, e6, e7, e8, e9, fa, fb, fc, k2, ai, fd, fe, aj int32
	var ff, ak, al, fg, am, an, fh, ao, ap, fi, fj, aq, k3, j, k4, k5 int32
	var k6, fk, k7, o, ar, as, at, k8, fl, k9, au, G, fm, fn, fo, av int32
	var fp, fq, aw, ax, fr, fs, ay, az, ft, aA, aB, fu, aC, aD, fv, fw int32
	var fx, fy, fz, fA, fB, fC, la, aE, fD, fE, aF, fF, aG, aH, fG, aI int32
	var aJ, fH, aK, aL, fI, fJ, aM, lb, fK, fL, lc, ld, fM, fN, fO, le int32
	var lf, lg, p, aN, aO, aP, lh, fP, li, aQ, H, fQ, fR, fS, aR, fT int32
	var fU, aS, aT, fV, fW, aU, aV, fX, aW, aX, fY, aY, aZ, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, lj, a0, f7, f8, a1, f9, a2, a3, ga, a4, a5 int32
	var gb, a6, a7, gc, gd, a8, lk, q, r, a9, ba, bb, ll, ge, lm, bc int32
	var I, gf, gg, gh, bd, gi, gj, be, bf, gk, gl, bg, bh, gm, bi, bj int32
	var gn, bk, bl, gp, gq, gr, gs, gt, gu, gv, gw, ln, bm, gx, gy, bn int32
	var gz, bo, bp, gA, bq, br, gB, bs, bt, gC, gD, bu, lo, s, bv, bw int32
	var bx, lp, gE, lq, by, J, gF, gG, gH, bz, gI, gJ, bA, bB, gK, gL int32
	var bC, bD, gM, bE, bF, gN, bG, bH, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var lr, bI, gW, gX, bJ, gY, bK, bL, gZ, bM, bN, g0, bO, bP, g1, g2 int32
	var bQ, ls, t, bR, bS, bT, lt, g3, lu, bU, K, g4, g5, g6, bV, g7 int32
	var g8, bW, bX, g9, ha, bY, bZ, hb, b0, b1, hc, b2, b3, hd, he, hf int32
	var hg, hh, hi, hj, hk, lv, b4, hl, hm, b5, hn, b6, b7, ho, b8, b9 int32
	var hp, ca, cb, hq, hr, cc, lw, u, cd, ce, cf, lx, hs, ly, cg, L int32
	var ht, hu, hv, ch, hw, hx, ci, cj, hy, hz, ck, cl, hA, cm, cn, hB int32
	var co, cp, hC, hD, hE, hF, hG, hH, hI, hJ, lz, cq, hK, hL, cr, hM int32
	var cs, ct, hN, cu, cv, hO, cw, cx, hP, hQ, cy, lA, lB, lC, hR, lD int32
	var N, lE, lF, cz, lG, v, hS, hT, lH, lI, w, cA, cB, cC, lJ, hU int32
	var lK, cD, O, hV, hW, hX, cE, hY, hZ, cF, cG, h0, h1, cH, cI, h2 int32
	var cJ, cK, h3, cL, cM, h4, h5, h6, h7, h8, h9, ia, ib, lL, cN, ic int32
	var id, cO, ie, cP, cQ, ig, cR, cS, ih, cT, cU, ii, ij, e, x, cV int32
	var cW, cX, lM, ik, lN, cY, P, il, im, in, cZ, io, ip, c0, c1, iq int32
	var ir, c2, c3, is, c4, c5, it, c6, c7, iu, iv, iw, ix, iy, iz, iA int32
	var iB, lO, c8, iC, iD, c9, iE, da, db, iF, dc, dd, iG, de, df, iH int32
	var iI, dg, y, dh, di, dj, lP, iJ, lQ, dk, Q, iK, iL, iM, dl, iN int32
	var iO, dm, dn, iP, iQ, do, dp, iR, dq, dr, iS, ds, dt, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, lR, du, i1, i2, dv, i3, dw, dx, i4, dy, dz int32
	var i5, dA, dB, i6, i7, dC, z, dD, dE, dF, lS, i8, lT, dG, R, i9 int32
	var ja, jb, dH, jc, jd, dI, dJ, je, jf, dK, dL, jg, dM, dN, jh, dO int32
	var dP, ji, jj, jk, jl, jm, jn, jo, jp, lU, dQ, jq, jr, dR, js, dS int32
	var dT, jt, dU, dV, ju, dW, dX, jv, jw, dY, jx, A, dZ, d0, d1, lV int32
	var jy, lW, d2, S, jz, jA, jB, d3, jC, jD, d4, d5, jE, jF, d6, d7 int32
	var jG, d8, d9, jH, ea, eb, jI, jJ, jK, jL, jM, jN, jO, jP, lX, ec int32
	var jQ, jR, ed, jS, ee, ef, jT, eg, eh, jU, ei, ej, jV, jW, ek, lY int32
	var lZ, jX, l3, jY, jZ, j0, j1, j2, el, em, en, eo, l, B, ep, eq int32
	var l4, i, l5, l6, j3, er, g, l7, l8, l9, C, ma, mb, j4, j5, j6 int32
	var mc, md, me, mf, j7, mg, mh, j8, j9, mi, ka, kb, mj, mk, kc, kd int32
	var ml, mm, mn, mo, ke, d, kf, mp, mq, kg, kh, mr, ms, ki, kj, mt int32
	var mu, kk, kl, mv, mw, km, kn, mx, my, ko, mz, es, mA, D, et, eu int32
	var mB, mC, E, ev, ew, ex, mD, kp, mE, ey, T, kq, kr, ks, ez, kt int32
	var ku, eA, eB, kv, kw, eC, eD, kx, eE, eF, ky, eG, eH, kz, kA, kB int32
	var kC, kD, kE, kF, kG, mF, eI, kH, kI, eJ, kJ, eK, eL, kK, eM, eN int32
	var kL, eO, eP, kM, kN, eQ, mG, k, kO, mH, mI, kP, kQ, mJ, mK, kR int32
	var kS, mL, kT, mM, kU, U, kV, mN, eR, mO, f int32
	var eS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mg, mi, mp, mr, mt, mv, mx, mz, mH, mJ, mL, mN
	kW = m.G0
	c = kW - 32
	m.G0 = c
	m.StepsLeft = b - 1
	eT = Fn8238(m, l1, 8832266)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if eT != 0 {
		goto v
	}
	N = -1
	m.StepsLeft = b - 1
	lE = Fn8238(m, l1, 8832310)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE == 0 {
		f = N
		goto b
	}
	m.StepsLeft = b - 1
	cz = Fn8231(m, l1)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b - 1
	Fn7186(m, cz+8, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	hS = c + 16
	hT = c + 12
	if hS != 0 {
		goto w
	}
x:
	if hT != 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cC = cB - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if lJ&4 != 0 {
		goto A
	}
	if cB == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(w)))
	cN = *(*int32)(unsafe.Add(a, uint32(lL+cC<<2)))
	ic = 0
	id = 16
	cO = int32(uint32(cN) >> (uint(id) % 32))
	if cO != 0 {
		goto C
	}
	ie = ic
D:
	if cO != 0 {
		goto E
	}
	cP = cN
F:
	cQ = int32(uint32(cP) >> 8)
	if cQ != 0 {
		goto G
	}
	ig = 0
H:
	if cQ != 0 {
		goto I
	}
	cR = cP
J:
	cS = int32(uint32(cR) >> 4)
	if cS != 0 {
		goto K
	}
	ih = 0
L:
	if cS != 0 {
		goto M
	}
	cT = cR
N:
	cU = int32(uint32(cT) >> 2)
	if cU != 0 {
		goto O
	}
	ii = 0
P:
	if cU != 0 {
		goto Q
	}
	ij = cT
R:
	e = cC<<5 | base.B2i32(cN != ic) | ie | ig | ih | ii + base.B2i32(1 < uint32(ij))
f:
	if e&7 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cV = 0
	cW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cX = cW - 1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lM&4 != 0 {
		goto S
	}
	if cW == 0 {
		goto T
	}
	lO = *(*int32)(unsafe.Add(a, uint32(x)))
	c8 = *(*int32)(unsafe.Add(a, uint32(lO+cX<<2)))
	iC = 0
	iD = 16
	c9 = int32(uint32(c8) >> (uint(iD) % 32))
	if c9 != 0 {
		goto U
	}
	iE = iC
V:
	if c9 != 0 {
		goto W
	}
	da = c8
X:
	db = int32(uint32(da) >> 8)
	if db != 0 {
		goto Y
	}
	iF = 0
Z:
	if db != 0 {
		goto aa
	}
	dc = da
ab:
	dd = int32(uint32(dc) >> 4)
	if dd != 0 {
		goto ac
	}
	iG = 0
ad:
	if dd != 0 {
		goto ae
	}
	de = dc
af:
	df = int32(uint32(de) >> 2)
	if df != 0 {
		goto ag
	}
	iH = 0
ah:
	if df != 0 {
		goto ai
	}
	iI = de
aj:
	dg = cX<<5 | base.B2i32(c8 != iC) | iE | iF | iG | iH + base.B2i32(1 < uint32(iI))
g:
	if dg != 160 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dh = 0
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dj = di - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if lP&4 != 0 {
		goto ak
	}
	if di == 0 {
		goto al
	}
	lR = *(*int32)(unsafe.Add(a, uint32(y)))
	du = *(*int32)(unsafe.Add(a, uint32(lR+dj<<2)))
	i1 = 0
	i2 = 16
	dv = int32(uint32(du) >> (uint(i2) % 32))
	if dv != 0 {
		goto am
	}
	i3 = i1
an:
	if dv != 0 {
		goto ao
	}
	dw = du
ap:
	dx = int32(uint32(dw) >> 8)
	if dx != 0 {
		goto aq
	}
	i4 = 0
ar:
	if dx != 0 {
		goto as
	}
	dy = dw
at:
	dz = int32(uint32(dy) >> 4)
	if dz != 0 {
		goto au
	}
	i5 = 0
av:
	if dz != 0 {
		goto aw
	}
	dA = dy
ax:
	dB = int32(uint32(dA) >> 2)
	if dB != 0 {
		goto ay
	}
	i6 = 0
az:
	if dB != 0 {
		goto aA
	}
	i7 = dA
aB:
	dC = dj<<5 | base.B2i32(du != i1) | i3 | i4 | i5 | i6 + base.B2i32(1 < uint32(i7))
h:
	if e < dC {
		goto d
	}
	if l2 != 0 {
		goto aC
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d1 = d0 - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if lV&4 != 0 {
		goto aD
	}
	if d0 == 0 {
		goto aE
	}
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(lX+d1<<2)))
	jQ = 0
	jR = 16
	ed = int32(uint32(ec) >> (uint(jR) % 32))
	if ed != 0 {
		goto aF
	}
	jS = jQ
aG:
	if ed != 0 {
		goto aH
	}
	ee = ec
aI:
	ef = int32(uint32(ee) >> 8)
	if ef != 0 {
		goto aJ
	}
	jT = 0
aK:
	if ef != 0 {
		goto aL
	}
	eg = ee
aM:
	eh = int32(uint32(eg) >> 4)
	if eh != 0 {
		goto aN
	}
	jU = 0
aO:
	if eh != 0 {
		goto aP
	}
	ei = eg
aQ:
	ej = int32(uint32(ei) >> 2)
	if ej != 0 {
		goto aR
	}
	jV = 0
aS:
	if ej != 0 {
		goto aT
	}
	jW = ei
aU:
	ek = d1<<5 | base.B2i32(ec != jQ) | jS | jT | jU | jV + base.B2i32(1 < uint32(jW))
i:
	if ek < 161 {
		goto aV
	}
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8773907)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	jX = 0
	m.StepsLeft = b - 1
	Fn11734(m, 9, 126, jX, jX)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	f = N
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
e:
	B = em + 16
	if l0 == 0 {
		f = B
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ep == 0 {
		goto aW
	}
	i = ep
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = en
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(l5)
	l6 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(l6)
	if l != 0 {
		goto aY
	}
	j3 = 6
aZ:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(j3)
	er = i + 16
	if eT != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	es = Fn8231(m, l1)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	m.StepsLeft = b - 1
	Fn7186(m, es+8, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	et = c + 16
	eu = c + 12
	if et != 0 {
		goto a1
	}
a2:
	if eu != 0 {
		goto a3
	}
a4:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ex = ew - 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if mD&4 != 0 {
		goto a5
	}
	if ew == 0 {
		goto a6
	}
	mF = *(*int32)(unsafe.Add(a, uint32(E)))
	eI = *(*int32)(unsafe.Add(a, uint32(mF+ex<<2)))
	kH = 0
	kI = 16
	eJ = int32(uint32(eI) >> (uint(kI) % 32))
	if eJ != 0 {
		goto a7
	}
	kJ = kH
a8:
	if eJ != 0 {
		goto a9
	}
	eK = eI
ba:
	eL = int32(uint32(eK) >> 8)
	if eL != 0 {
		goto bb
	}
	kK = 0
bc:
	if eL != 0 {
		goto bd
	}
	eM = eK
be:
	eN = int32(uint32(eM) >> 4)
	if eN != 0 {
		goto bf
	}
	kL = 0
bg:
	if eN != 0 {
		goto bh
	}
	eO = eM
bi:
	eP = int32(uint32(eO) >> 2)
	if eP != 0 {
		goto bj
	}
	kM = 0
bk:
	if eP != 0 {
		goto bl
	}
	kN = eO
bm:
	eQ = ex<<5 | base.B2i32(eI != kH) | kJ | kK | kL | kM + base.B2i32(1 < uint32(kN))
j:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = base.I32_div_s(eQ+7, int32(8))
	if k < 0 {
		goto bn
	}
	kO = 1
	m.StepsLeft = b - 1
	mH = Fn6509(m, mG, er, k, kO, kO)
	a = m.M
	b = m.StepsLeft
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kP = k + er
	kQ = 1
	m.StepsLeft = b - 1
	mJ = Fn6509(m, mI, kP, 20, kQ, kQ)
	a = m.M
	b = m.StepsLeft
	mK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kR = kP + 20
	if k < 0 {
		goto bo
	}
	kS = 1
	m.StepsLeft = b - 1
	mL = Fn6509(m, mK, kR, k, kS, kS)
	a = m.M
	b = m.StepsLeft
bo:
	if l != 0 {
		goto bp
	}
	kT = et
bq:
	mM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = k + kR
	if l != 0 {
		goto br
	}
	U = k
bs:
	if U < 0 {
		goto k
	}
	kV = 1
	m.StepsLeft = b - 1
	mN = Fn6509(m, mM, kU, U, kV, kV)
	a = m.M
	b = m.StepsLeft
k:
	eR = U + kU
	eS = -1
	*(*int64)(unsafe.Add(a, uint32(eR)+16)) = eS
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(eR))) = eS
l:
	if ep == 0 {
		f = B
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = mO + B
	f = B
	goto b
m:
	el = jZ
	em = j2
	en = j0
	eo = j1
	l = 1
	goto e
bt:
	jY = 4
	jZ = j
	j0 = 41984
	j1 = 843141970
	j2 = int32(uint32(j+15)>>(uint(jY)%32))*5 + int32(uint32(j+7)>>2)&1073741822 + jY
	goto m
bu:
	el = j
	em = int32(uint32(j+7)>>3) + 4
	en = 41984
	eo = 826364754
	l = 0
	goto e
aV:
	if e == 0 {
		f = N
		goto b
	}
	jZ = e
	j0 = 8704
	j1 = 844321604
	j2 = int32(uint32(e)>>2) - -64
	goto m
bv:
	if j != 0 {
		goto bu
	}
	f = -1
	goto b
bw:
	if j != 0 {
		goto bt
	}
	f = -1
	goto b
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	h = Fn7234(m, l1)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	eU = c + 28
	if eU != 0 {
		goto bx
	}
by:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = W - 1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if k0&4 != 0 {
		goto bz
	}
	if W == 0 {
		goto bA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(k2+X<<2)))
	fd = 0
	fe = 16
	aj = int32(uint32(ai) >> (uint(fe) % 32))
	if aj != 0 {
		goto bB
	}
	ff = fd
bC:
	if aj != 0 {
		goto bD
	}
	ak = ai
bE:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto bF
	}
	fg = 0
bG:
	if al != 0 {
		goto bH
	}
	am = ak
bI:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto bJ
	}
	fh = 0
bK:
	if an != 0 {
		goto bL
	}
	ao = am
bM:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bN
	}
	fi = 0
bO:
	if ap != 0 {
		goto bP
	}
	fj = ao
bQ:
	aq = X<<5 | base.B2i32(ai != fd) | ff | fg | fh | fi + base.B2i32(1 < uint32(fj))
n:
	if 32 < aq {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	j = Fn6495(m, k3)
	a = m.M
	b = m.StepsLeft
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	k5 = Fn6495(m, k4)
	a = m.M
	b = m.StepsLeft
	k6 = base.I32_div_s(k5+7, int32(8))
	if l2 != 0 {
		goto bv
	}
	fk = c + 24
	if fk != 0 {
		goto bR
	}
bS:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = as - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if k8&4 != 0 {
		goto bT
	}
	if as == 0 {
		goto bU
	}
	la = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(la+at<<2)))
	fD = 0
	fE = 16
	aF = int32(uint32(aE) >> (uint(fE) % 32))
	if aF != 0 {
		goto bV
	}
	fF = fD
bW:
	if aF != 0 {
		goto bX
	}
	aG = aE
bY:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto bZ
	}
	fG = 0
b0:
	if aH != 0 {
		goto b1
	}
	aI = aG
b2:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto b3
	}
	fH = 0
b4:
	if aJ != 0 {
		goto b5
	}
	aK = aI
b6:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto b7
	}
	fI = 0
b8:
	if aL != 0 {
		goto b9
	}
	fJ = aK
ca:
	aM = at<<5 | base.B2i32(aE != fD) | fF | fG | fH | fI + base.B2i32(1 < uint32(fJ))
o:
	lb = base.I32_div_s(aM+7, int32(8))
	if k6 < lb {
		goto c
	}
	fK = c + 20
	fL = c + 16
	if fK != 0 {
		goto cb
	}
cc:
	if fL != 0 {
		goto cd
	}
ce:
	fM = c + 8
	fN = c + 4
	fO = c + 12
	if fM != 0 {
		goto cf
	}
cg:
	if fN != 0 {
		goto ch
	}
ci:
	if fO != 0 {
		goto cj
	}
ck:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = aO - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if lh&4 != 0 {
		goto cl
	}
	if aO == 0 {
		goto cm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(lj+aP<<2)))
	f7 = 0
	f8 = 16
	a1 = int32(uint32(a0) >> (uint(f8) % 32))
	if a1 != 0 {
		goto cn
	}
	f9 = f7
co:
	if a1 != 0 {
		goto cp
	}
	a2 = a0
cq:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto cr
	}
	ga = 0
cs:
	if a3 != 0 {
		goto ct
	}
	a4 = a2
cu:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto cv
	}
	gb = 0
cw:
	if a5 != 0 {
		goto cx
	}
	a6 = a4
cy:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto cz
	}
	gc = 0
cA:
	if a7 != 0 {
		goto cB
	}
	gd = a6
cC:
	a8 = aP<<5 | base.B2i32(a0 != f7) | f9 | ga | gb | gc + base.B2i32(1 < uint32(gd))
p:
	lk = base.I32_div_s(a8+7, int32(8))
	q = (j + 15) >> 4
	if q < lk {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = ba - 1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ll&4 != 0 {
		goto cD
	}
	if ba == 0 {
		goto cE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(ln+bb<<2)))
	gx = 0
	gy = 16
	bn = int32(uint32(bm) >> (uint(gy) % 32))
	if bn != 0 {
		goto cF
	}
	gz = gx
cG:
	if bn != 0 {
		goto cH
	}
	bo = bm
cI:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto cJ
	}
	gA = 0
cK:
	if bp != 0 {
		goto cL
	}
	bq = bo
cM:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto cN
	}
	gB = 0
cO:
	if br != 0 {
		goto cP
	}
	bs = bq
cQ:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto cR
	}
	gC = 0
cS:
	if bt != 0 {
		goto cT
	}
	gD = bs
cU:
	bu = bb<<5 | base.B2i32(bm != gx) | gz | gA | gB | gC + base.B2i32(1 < uint32(gD))
q:
	lo = base.I32_div_s(bu+7, int32(8))
	if q < lo {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = bw - 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if lp&4 != 0 {
		goto cV
	}
	if bw == 0 {
		goto cW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(lr+bx<<2)))
	gW = 0
	gX = 16
	bJ = int32(uint32(bI) >> (uint(gX) % 32))
	if bJ != 0 {
		goto cX
	}
	gY = gW
cY:
	if bJ != 0 {
		goto cZ
	}
	bK = bI
c0:
	bL = int32(uint32(bK) >> 8)
	if bL != 0 {
		goto c1
	}
	gZ = 0
c2:
	if bL != 0 {
		goto c3
	}
	bM = bK
c4:
	bN = int32(uint32(bM) >> 4)
	if bN != 0 {
		goto c5
	}
	g0 = 0
c6:
	if bN != 0 {
		goto c7
	}
	bO = bM
c8:
	bP = int32(uint32(bO) >> 2)
	if bP != 0 {
		goto c9
	}
	g1 = 0
da:
	if bP != 0 {
		goto db
	}
	g2 = bO
dc:
	bQ = bx<<5 | base.B2i32(bI != gW) | gY | gZ | g0 | g1 + base.B2i32(1 < uint32(g2))
r:
	ls = base.I32_div_s(bQ+7, int32(8))
	if q < ls {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = bS - 1
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if lt&4 != 0 {
		goto dd
	}
	if bS == 0 {
		goto de
	}
	lv = *(*int32)(unsafe.Add(a, uint32(t)))
	b4 = *(*int32)(unsafe.Add(a, uint32(lv+bT<<2)))
	hl = 0
	hm = 16
	b5 = int32(uint32(b4) >> (uint(hm) % 32))
	if b5 != 0 {
		goto df
	}
	hn = hl
dg:
	if b5 != 0 {
		goto dh
	}
	b6 = b4
di:
	b7 = int32(uint32(b6) >> 8)
	if b7 != 0 {
		goto dj
	}
	ho = 0
dk:
	if b7 != 0 {
		goto dl
	}
	b8 = b6
dm:
	b9 = int32(uint32(b8) >> 4)
	if b9 != 0 {
		goto dn
	}
	hp = 0
do:
	if b9 != 0 {
		goto dp
	}
	ca = b8
dq:
	cb = int32(uint32(ca) >> 2)
	if cb != 0 {
		goto dr
	}
	hq = 0
ds:
	if cb != 0 {
		goto dt
	}
	hr = ca
du:
	cc = bT<<5 | base.B2i32(b4 != hl) | hn | ho | hp | hq + base.B2i32(1 < uint32(hr))
s:
	lw = base.I32_div_s(cc+7, int32(8))
	if q < lw {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cf = ce - 1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if lx&4 != 0 {
		goto dv
	}
	if ce == 0 {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(u)))
	cq = *(*int32)(unsafe.Add(a, uint32(lz+cf<<2)))
	hK = 0
	hL = 16
	cr = int32(uint32(cq) >> (uint(hL) % 32))
	if cr != 0 {
		goto dx
	}
	hM = hK
dy:
	if cr != 0 {
		goto dz
	}
	cs = cq
dA:
	ct = int32(uint32(cs) >> 8)
	if ct != 0 {
		goto dB
	}
	hN = 0
dC:
	if ct != 0 {
		goto dD
	}
	cu = cs
dE:
	cv = int32(uint32(cu) >> 4)
	if cv != 0 {
		goto dF
	}
	hO = 0
dG:
	if cv != 0 {
		goto dH
	}
	cw = cu
dI:
	cx = int32(uint32(cw) >> 2)
	if cx != 0 {
		goto dJ
	}
	hP = 0
dK:
	if cx != 0 {
		goto dL
	}
	hQ = cw
dM:
	cy = cf<<5 | base.B2i32(cq != hK) | hM | hN | hO | hP + base.B2i32(1 < uint32(hQ))
t:
	lA = base.I32_div_s(cy+7, int32(8))
	if lA <= q {
		goto bw
	}
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8773346)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	hR = 0
	m.StepsLeft = b - 1
	Fn11734(m, 9, 126, hR, hR)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	f = -1
	goto b
bx:
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(eU))) = kZ
	goto by
bz:
	eV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < eV {
		goto dN
	}
	fb = V
dO:
	if W != 0 {
		goto dP
	}
	fc = 0
dQ:
	aq = fc
	goto n
dN:
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = k1
	F = X
	eW = V
	eX = eV
	eY = V
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto dS
	}
	Z = -1
dT:
	eZ = 0
	e0 = 16
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = int32(uint32(aa) >> (uint(e0) % 32))
	if ab != 0 {
		goto dU
	}
	e1 = eZ
dV:
	e2 = 0
	if ab != 0 {
		goto dW
	}
	ac = aa
dX:
	ad = int32(uint32(ac) >> 8)
	if ad != 0 {
		goto dY
	}
	e3 = e2
dZ:
	if ad != 0 {
		goto d0
	}
	ae = ac
d1:
	af = int32(uint32(ae) >> 4)
	if af != 0 {
		goto d2
	}
	e4 = 0
d3:
	if af != 0 {
		goto d4
	}
	ag = ae
d5:
	ah = int32(uint32(ag) >> 2)
	if ah != 0 {
		goto d6
	}
	e5 = 0
d7:
	if ah != 0 {
		goto d8
	}
	e6 = ag
d9:
	if F != 0 {
		goto ea
	}
	e7 = e1 | base.B2i32(aa != e2) | e3 | e4 | e5 + base.B2i32(1 < uint32(e6))
eb:
	e8 = (Z^-1)&32 + eW + e7
	e9 = 1
	fa = eX - e9
	if fa != 0 {
		Y = Y + 4
		F = F - e9
		eW = e8
		eX = fa
		eY = Z
		goto dR
	}
	fb = e8
	goto dO
dS:
	Z = eY
	goto dT
dU:
	e1 = e0
	goto dV
dW:
	ac = ab
	goto dX
dY:
	e3 = 8
	goto dZ
d0:
	ae = ad
	goto d1
d2:
	e4 = 4
	goto d3
d4:
	ag = af
	goto d5
d6:
	e5 = 2
	goto d7
d8:
	e6 = ah
	goto d9
ea:
	e7 = eZ
	goto eb
dP:
	fc = fb
	goto dQ
bA:
	aq = 0
	goto n
bB:
	ff = fe
	goto bC
bD:
	ak = aj
	goto bE
bF:
	fg = 8
	goto bG
bH:
	am = al
	goto bI
bJ:
	fh = 4
	goto bK
bL:
	ao = an
	goto bM
bN:
	fi = 2
	goto bO
bP:
	fj = ap
	goto bQ
bR:
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(fk))) = k7
	goto bS
bT:
	fl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < fl {
		goto ec
	}
	fB = ar
ed:
	if as != 0 {
		goto ee
	}
	fC = 0
ef:
	aM = fC
	goto o
ec:
	k9 = *(*int32)(unsafe.Add(a, uint32(o)))
	au = k9
	G = at
	fm = ar
	fn = fl
	fo = ar
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto eh
	}
	av = -1
ei:
	fp = 0
	fq = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(fq) % 32))
	if ax != 0 {
		goto ej
	}
	fr = fp
ek:
	fs = 0
	if ax != 0 {
		goto el
	}
	ay = aw
em:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto en
	}
	ft = fs
eo:
	if az != 0 {
		goto ep
	}
	aA = ay
eq:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto er
	}
	fu = 0
es:
	if aB != 0 {
		goto et
	}
	aC = aA
eu:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto ev
	}
	fv = 0
ew:
	if aD != 0 {
		goto ex
	}
	fw = aC
ey:
	if G != 0 {
		goto ez
	}
	fx = fr | base.B2i32(aw != fs) | ft | fu | fv + base.B2i32(1 < uint32(fw))
eA:
	fy = (av^-1)&32 + fm + fx
	fz = 1
	fA = fn - fz
	if fA != 0 {
		au = au + 4
		G = G - fz
		fm = fy
		fn = fA
		fo = av
		goto eg
	}
	fB = fy
	goto ed
eh:
	av = fo
	goto ei
ej:
	fr = fq
	goto ek
el:
	ay = ax
	goto em
en:
	ft = 8
	goto eo
ep:
	aA = az
	goto eq
er:
	fu = 4
	goto es
et:
	aC = aB
	goto eu
ev:
	fv = 2
	goto ew
ex:
	fw = aD
	goto ey
ez:
	fx = fp
	goto eA
ee:
	fC = fB
	goto ef
bU:
	aM = 0
	goto o
bV:
	fF = fE
	goto bW
bX:
	aG = aF
	goto bY
bZ:
	fG = 8
	goto b0
b1:
	aI = aH
	goto b2
b3:
	fH = 4
	goto b4
b5:
	aK = aJ
	goto b6
b7:
	fI = 2
	goto b8
b9:
	fJ = aL
	goto ca
cb:
	lc = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(fK))) = lc
	goto cc
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(fL))) = ld
	goto ce
cf:
	le = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(fM))) = le
	goto cg
ch:
	lf = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(fN))) = lf
	goto ci
cj:
	lg = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(fO))) = lg
	goto ck
cl:
	fP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < fP {
		goto eB
	}
	f5 = aN
eC:
	if aO != 0 {
		goto eD
	}
	f6 = 0
eE:
	a8 = f6
	goto p
eB:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = li
	H = aP
	fQ = aN
	fR = fP
	fS = aN
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto eG
	}
	aR = -1
eH:
	fT = 0
	fU = 16
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aT = int32(uint32(aS) >> (uint(fU) % 32))
	if aT != 0 {
		goto eI
	}
	fV = fT
eJ:
	fW = 0
	if aT != 0 {
		goto eK
	}
	aU = aS
eL:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto eM
	}
	fX = fW
eN:
	if aV != 0 {
		goto eO
	}
	aW = aU
eP:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto eQ
	}
	fY = 0
eR:
	if aX != 0 {
		goto eS
	}
	aY = aW
eT:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto eU
	}
	fZ = 0
eV:
	if aZ != 0 {
		goto eW
	}
	f0 = aY
eX:
	if H != 0 {
		goto eY
	}
	f1 = fV | base.B2i32(aS != fW) | fX | fY | fZ + base.B2i32(1 < uint32(f0))
eZ:
	f2 = (aR^-1)&32 + fQ + f1
	f3 = 1
	f4 = fR - f3
	if f4 != 0 {
		aQ = aQ + 4
		H = H - f3
		fQ = f2
		fR = f4
		fS = aR
		goto eF
	}
	f5 = f2
	goto eC
eG:
	aR = fS
	goto eH
eI:
	fV = fU
	goto eJ
eK:
	aU = aT
	goto eL
eM:
	fX = 8
	goto eN
eO:
	aW = aV
	goto eP
eQ:
	fY = 4
	goto eR
eS:
	aY = aX
	goto eT
eU:
	fZ = 2
	goto eV
eW:
	f0 = aZ
	goto eX
eY:
	f1 = fT
	goto eZ
eD:
	f6 = f5
	goto eE
cm:
	a8 = 0
	goto p
cn:
	f9 = f8
	goto co
cp:
	a2 = a1
	goto cq
cr:
	ga = 8
	goto cs
ct:
	a4 = a3
	goto cu
cv:
	gb = 4
	goto cw
cx:
	a6 = a5
	goto cy
cz:
	gc = 2
	goto cA
cB:
	gd = a7
	goto cC
cD:
	ge = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < ge {
		goto e0
	}
	gv = a9
e1:
	if ba != 0 {
		goto e2
	}
	gw = 0
e3:
	bu = gw
	goto q
e0:
	lm = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = lm
	I = bb
	gf = a9
	gg = ge
	gh = a9
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto e5
	}
	bd = -1
e6:
	gi = 0
	gj = 16
	be = *(*int32)(unsafe.Add(a, uint32(bc)))
	bf = int32(uint32(be) >> (uint(gj) % 32))
	if bf != 0 {
		goto e7
	}
	gk = gi
e8:
	gl = 0
	if bf != 0 {
		goto e9
	}
	bg = be
fa:
	bh = int32(uint32(bg) >> 8)
	if bh != 0 {
		goto fb
	}
	gm = gl
fc:
	if bh != 0 {
		goto fd
	}
	bi = bg
fe:
	bj = int32(uint32(bi) >> 4)
	if bj != 0 {
		goto ff
	}
	gn = 0
fg:
	if bj != 0 {
		goto fh
	}
	bk = bi
fi:
	bl = int32(uint32(bk) >> 2)
	if bl != 0 {
		goto fj
	}
	gp = 0
fk:
	if bl != 0 {
		goto fl
	}
	gq = bk
fm:
	if I != 0 {
		goto fn
	}
	gr = gk | base.B2i32(be != gl) | gm | gn | gp + base.B2i32(1 < uint32(gq))
fo:
	gs = (bd^-1)&32 + gf + gr
	gt = 1
	gu = gg - gt
	if gu != 0 {
		bc = bc + 4
		I = I - gt
		gf = gs
		gg = gu
		gh = bd
		goto e4
	}
	gv = gs
	goto e1
e5:
	bd = gh
	goto e6
e7:
	gk = gj
	goto e8
e9:
	bg = bf
	goto fa
fb:
	gm = 8
	goto fc
fd:
	bi = bh
	goto fe
ff:
	gn = 4
	goto fg
fh:
	bk = bj
	goto fi
fj:
	gp = 2
	goto fk
fl:
	gq = bl
	goto fm
fn:
	gr = gi
	goto fo
e2:
	gw = gv
	goto e3
cE:
	bu = 0
	goto q
cF:
	gz = gy
	goto cG
cH:
	bo = bn
	goto cI
cJ:
	gA = 8
	goto cK
cL:
	bq = bp
	goto cM
cN:
	gB = 4
	goto cO
cP:
	bs = br
	goto cQ
cR:
	gC = 2
	goto cS
cT:
	gD = bt
	goto cU
cV:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < gE {
		goto fp
	}
	gU = bv
fq:
	if bw != 0 {
		goto fr
	}
	gV = 0
fs:
	bQ = gV
	goto r
fp:
	lq = *(*int32)(unsafe.Add(a, uint32(s)))
	by = lq
	J = bx
	gF = bv
	gG = gE
	gH = bv
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto fu
	}
	bz = -1
fv:
	gI = 0
	gJ = 16
	bA = *(*int32)(unsafe.Add(a, uint32(by)))
	bB = int32(uint32(bA) >> (uint(gJ) % 32))
	if bB != 0 {
		goto fw
	}
	gK = gI
fx:
	gL = 0
	if bB != 0 {
		goto fy
	}
	bC = bA
fz:
	bD = int32(uint32(bC) >> 8)
	if bD != 0 {
		goto fA
	}
	gM = gL
fB:
	if bD != 0 {
		goto fC
	}
	bE = bC
fD:
	bF = int32(uint32(bE) >> 4)
	if bF != 0 {
		goto fE
	}
	gN = 0
fF:
	if bF != 0 {
		goto fG
	}
	bG = bE
fH:
	bH = int32(uint32(bG) >> 2)
	if bH != 0 {
		goto fI
	}
	gO = 0
fJ:
	if bH != 0 {
		goto fK
	}
	gP = bG
fL:
	if J != 0 {
		goto fM
	}
	gQ = gK | base.B2i32(bA != gL) | gM | gN | gO + base.B2i32(1 < uint32(gP))
fN:
	gR = (bz^-1)&32 + gF + gQ
	gS = 1
	gT = gG - gS
	if gT != 0 {
		by = by + 4
		J = J - gS
		gF = gR
		gG = gT
		gH = bz
		goto ft
	}
	gU = gR
	goto fq
fu:
	bz = gH
	goto fv
fw:
	gK = gJ
	goto fx
fy:
	bC = bB
	goto fz
fA:
	gM = 8
	goto fB
fC:
	bE = bD
	goto fD
fE:
	gN = 4
	goto fF
fG:
	bG = bF
	goto fH
fI:
	gO = 2
	goto fJ
fK:
	gP = bH
	goto fL
fM:
	gQ = gI
	goto fN
fr:
	gV = gU
	goto fs
cW:
	bQ = 0
	goto r
cX:
	gY = gX
	goto cY
cZ:
	bK = bJ
	goto c0
c1:
	gZ = 8
	goto c2
c3:
	bM = bL
	goto c4
c5:
	g0 = 4
	goto c6
c7:
	bO = bN
	goto c8
c9:
	g1 = 2
	goto da
db:
	g2 = bP
	goto dc
dd:
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < g3 {
		goto fO
	}
	hj = bR
fP:
	if bS != 0 {
		goto fQ
	}
	hk = 0
fR:
	cc = hk
	goto s
fO:
	lu = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = lu
	K = bT
	g4 = bR
	g5 = g3
	g6 = bR
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto fT
	}
	bV = -1
fU:
	g7 = 0
	g8 = 16
	bW = *(*int32)(unsafe.Add(a, uint32(bU)))
	bX = int32(uint32(bW) >> (uint(g8) % 32))
	if bX != 0 {
		goto fV
	}
	g9 = g7
fW:
	ha = 0
	if bX != 0 {
		goto fX
	}
	bY = bW
fY:
	bZ = int32(uint32(bY) >> 8)
	if bZ != 0 {
		goto fZ
	}
	hb = ha
f0:
	if bZ != 0 {
		goto f1
	}
	b0 = bY
f2:
	b1 = int32(uint32(b0) >> 4)
	if b1 != 0 {
		goto f3
	}
	hc = 0
f4:
	if b1 != 0 {
		goto f5
	}
	b2 = b0
f6:
	b3 = int32(uint32(b2) >> 2)
	if b3 != 0 {
		goto f7
	}
	hd = 0
f8:
	if b3 != 0 {
		goto f9
	}
	he = b2
ga:
	if K != 0 {
		goto gb
	}
	hf = g9 | base.B2i32(bW != ha) | hb | hc | hd + base.B2i32(1 < uint32(he))
gc:
	hg = (bV^-1)&32 + g4 + hf
	hh = 1
	hi = g5 - hh
	if hi != 0 {
		bU = bU + 4
		K = K - hh
		g4 = hg
		g5 = hi
		g6 = bV
		goto fS
	}
	hj = hg
	goto fP
fT:
	bV = g6
	goto fU
fV:
	g9 = g8
	goto fW
fX:
	bY = bX
	goto fY
fZ:
	hb = 8
	goto f0
f1:
	b0 = bZ
	goto f2
f3:
	hc = 4
	goto f4
f5:
	b2 = b1
	goto f6
f7:
	hd = 2
	goto f8
f9:
	he = b3
	goto ga
gb:
	hf = g7
	goto gc
fQ:
	hk = hj
	goto fR
de:
	cc = 0
	goto s
df:
	hn = hm
	goto dg
dh:
	b6 = b5
	goto di
dj:
	ho = 8
	goto dk
dl:
	b8 = b7
	goto dm
dn:
	hp = 4
	goto do
dp:
	ca = b9
	goto dq
dr:
	hq = 2
	goto ds
dt:
	hr = cb
	goto du
dv:
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 0 < hs {
		goto gd
	}
	hI = cd
ge:
	if ce != 0 {
		goto gf
	}
	hJ = 0
gg:
	cy = hJ
	goto t
gd:
	ly = *(*int32)(unsafe.Add(a, uint32(u)))
	cg = ly
	L = cf
	ht = cd
	hu = hs
	hv = cd
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto gi
	}
	ch = -1
gj:
	hw = 0
	hx = 16
	ci = *(*int32)(unsafe.Add(a, uint32(cg)))
	cj = int32(uint32(ci) >> (uint(hx) % 32))
	if cj != 0 {
		goto gk
	}
	hy = hw
gl:
	hz = 0
	if cj != 0 {
		goto gm
	}
	ck = ci
gn:
	cl = int32(uint32(ck) >> 8)
	if cl != 0 {
		goto gp
	}
	hA = hz
gq:
	if cl != 0 {
		goto gr
	}
	cm = ck
gs:
	cn = int32(uint32(cm) >> 4)
	if cn != 0 {
		goto gt
	}
	hB = 0
gu:
	if cn != 0 {
		goto gv
	}
	co = cm
gw:
	cp = int32(uint32(co) >> 2)
	if cp != 0 {
		goto gx
	}
	hC = 0
gy:
	if cp != 0 {
		goto gz
	}
	hD = co
gA:
	if L != 0 {
		goto gB
	}
	hE = hy | base.B2i32(ci != hz) | hA | hB | hC + base.B2i32(1 < uint32(hD))
gC:
	hF = (ch^-1)&32 + ht + hE
	hG = 1
	hH = hu - hG
	if hH != 0 {
		cg = cg + 4
		L = L - hG
		ht = hF
		hu = hH
		hv = ch
		goto gh
	}
	hI = hF
	goto ge
gi:
	ch = hv
	goto gj
gk:
	hy = hx
	goto gl
gm:
	ck = cj
	goto gn
gp:
	hA = 8
	goto gq
gr:
	cm = cl
	goto gs
gt:
	hB = 4
	goto gu
gv:
	co = cn
	goto gw
gx:
	hC = 2
	goto gy
gz:
	hD = cp
	goto gA
gB:
	hE = hw
	goto gC
gf:
	hJ = hI
	goto gg
dw:
	cy = 0
	goto t
dx:
	hM = hL
	goto dy
dz:
	cs = cr
	goto dA
dB:
	hN = 8
	goto dC
dD:
	cu = ct
	goto dE
dF:
	hO = 4
	goto dG
dH:
	cw = cv
	goto dI
dJ:
	hP = 2
	goto dK
dL:
	hQ = cx
	goto dM
w:
	lH = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	*(*int32)(unsafe.Add(a, uint32(hS))) = lH
	goto x
y:
	lI = *(*int32)(unsafe.Add(a, uint32(cz)+68))
	*(*int32)(unsafe.Add(a, uint32(hT))) = lI
	goto z
A:
	hU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < hU {
		goto gD
	}
	ia = cA
gE:
	if cB != 0 {
		goto gF
	}
	ib = 0
gG:
	e = ib
	goto f
gD:
	lK = *(*int32)(unsafe.Add(a, uint32(w)))
	cD = lK
	O = cC
	hV = cA
	hW = hU
	hX = cA
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto gI
	}
	cE = -1
gJ:
	hY = 0
	hZ = 16
	cF = *(*int32)(unsafe.Add(a, uint32(cD)))
	cG = int32(uint32(cF) >> (uint(hZ) % 32))
	if cG != 0 {
		goto gK
	}
	h0 = hY
gL:
	h1 = 0
	if cG != 0 {
		goto gM
	}
	cH = cF
gN:
	cI = int32(uint32(cH) >> 8)
	if cI != 0 {
		goto gO
	}
	h2 = h1
gP:
	if cI != 0 {
		goto gQ
	}
	cJ = cH
gR:
	cK = int32(uint32(cJ) >> 4)
	if cK != 0 {
		goto gS
	}
	h3 = 0
gT:
	if cK != 0 {
		goto gU
	}
	cL = cJ
gV:
	cM = int32(uint32(cL) >> 2)
	if cM != 0 {
		goto gW
	}
	h4 = 0
gX:
	if cM != 0 {
		goto gY
	}
	h5 = cL
gZ:
	if O != 0 {
		goto g0
	}
	h6 = h0 | base.B2i32(cF != h1) | h2 | h3 | h4 + base.B2i32(1 < uint32(h5))
g1:
	h7 = (cE^-1)&32 + hV + h6
	h8 = 1
	h9 = hW - h8
	if h9 != 0 {
		cD = cD + 4
		O = O - h8
		hV = h7
		hW = h9
		hX = cE
		goto gH
	}
	ia = h7
	goto gE
gI:
	cE = hX
	goto gJ
gK:
	h0 = hZ
	goto gL
gM:
	cH = cG
	goto gN
gO:
	h2 = 8
	goto gP
gQ:
	cJ = cI
	goto gR
gS:
	h3 = 4
	goto gT
gU:
	cL = cK
	goto gV
gW:
	h4 = 2
	goto gX
gY:
	h5 = cM
	goto gZ
g0:
	h6 = hY
	goto g1
gF:
	ib = ia
	goto gG
B:
	e = 0
	goto f
C:
	ie = id
	goto D
E:
	cP = cO
	goto F
G:
	ig = 8
	goto H
I:
	cR = cQ
	goto J
K:
	ih = 4
	goto L
M:
	cT = cS
	goto N
O:
	ii = 2
	goto P
Q:
	ij = cU
	goto R
S:
	ik = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < ik {
		goto g2
	}
	iA = cV
g3:
	if cW != 0 {
		goto g4
	}
	iB = 0
g5:
	dg = iB
	goto g
g2:
	lN = *(*int32)(unsafe.Add(a, uint32(x)))
	cY = lN
	P = cX
	il = cV
	im = ik
	in = cV
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto g7
	}
	cZ = -1
g8:
	io = 0
	ip = 16
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	c1 = int32(uint32(c0) >> (uint(ip) % 32))
	if c1 != 0 {
		goto g9
	}
	iq = io
ha:
	ir = 0
	if c1 != 0 {
		goto hb
	}
	c2 = c0
hc:
	c3 = int32(uint32(c2) >> 8)
	if c3 != 0 {
		goto hd
	}
	is = ir
he:
	if c3 != 0 {
		goto hf
	}
	c4 = c2
hg:
	c5 = int32(uint32(c4) >> 4)
	if c5 != 0 {
		goto hh
	}
	it = 0
hi:
	if c5 != 0 {
		goto hj
	}
	c6 = c4
hk:
	c7 = int32(uint32(c6) >> 2)
	if c7 != 0 {
		goto hl
	}
	iu = 0
hm:
	if c7 != 0 {
		goto hn
	}
	iv = c6
ho:
	if P != 0 {
		goto hp
	}
	iw = iq | base.B2i32(c0 != ir) | is | it | iu + base.B2i32(1 < uint32(iv))
hq:
	ix = (cZ^-1)&32 + il + iw
	iy = 1
	iz = im - iy
	if iz != 0 {
		cY = cY + 4
		P = P - iy
		il = ix
		im = iz
		in = cZ
		goto g6
	}
	iA = ix
	goto g3
g7:
	cZ = in
	goto g8
g9:
	iq = ip
	goto ha
hb:
	c2 = c1
	goto hc
hd:
	is = 8
	goto he
hf:
	c4 = c3
	goto hg
hh:
	it = 4
	goto hi
hj:
	c6 = c5
	goto hk
hl:
	iu = 2
	goto hm
hn:
	iv = c7
	goto ho
hp:
	iw = io
	goto hq
g4:
	iB = iA
	goto g5
T:
	dg = 0
	goto g
U:
	iE = iD
	goto V
W:
	da = c9
	goto X
Y:
	iF = 8
	goto Z
aa:
	dc = db
	goto ab
ac:
	iG = 4
	goto ad
ae:
	de = dd
	goto af
ag:
	iH = 2
	goto ah
ai:
	iI = df
	goto aj
ak:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < iJ {
		goto hr
	}
	iZ = dh
hs:
	if di != 0 {
		goto ht
	}
	i0 = 0
hu:
	dC = i0
	goto h
hr:
	lQ = *(*int32)(unsafe.Add(a, uint32(y)))
	dk = lQ
	Q = dj
	iK = dh
	iL = iJ
	iM = dh
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto hw
	}
	dl = -1
hx:
	iN = 0
	iO = 16
	dm = *(*int32)(unsafe.Add(a, uint32(dk)))
	dn = int32(uint32(dm) >> (uint(iO) % 32))
	if dn != 0 {
		goto hy
	}
	iP = iN
hz:
	iQ = 0
	if dn != 0 {
		goto hA
	}
	do = dm
hB:
	dp = int32(uint32(do) >> 8)
	if dp != 0 {
		goto hC
	}
	iR = iQ
hD:
	if dp != 0 {
		goto hE
	}
	dq = do
hF:
	dr = int32(uint32(dq) >> 4)
	if dr != 0 {
		goto hG
	}
	iS = 0
hH:
	if dr != 0 {
		goto hI
	}
	ds = dq
hJ:
	dt = int32(uint32(ds) >> 2)
	if dt != 0 {
		goto hK
	}
	iT = 0
hL:
	if dt != 0 {
		goto hM
	}
	iU = ds
hN:
	if Q != 0 {
		goto hO
	}
	iV = iP | base.B2i32(dm != iQ) | iR | iS | iT + base.B2i32(1 < uint32(iU))
hP:
	iW = (dl^-1)&32 + iK + iV
	iX = 1
	iY = iL - iX
	if iY != 0 {
		dk = dk + 4
		Q = Q - iX
		iK = iW
		iL = iY
		iM = dl
		goto hv
	}
	iZ = iW
	goto hs
hw:
	dl = iM
	goto hx
hy:
	iP = iO
	goto hz
hA:
	do = dn
	goto hB
hC:
	iR = 8
	goto hD
hE:
	dq = dp
	goto hF
hG:
	iS = 4
	goto hH
hI:
	ds = dr
	goto hJ
hK:
	iT = 2
	goto hL
hM:
	iU = dt
	goto hN
hO:
	iV = iN
	goto hP
ht:
	i0 = iZ
	goto hu
al:
	dC = 0
	goto h
am:
	i3 = i2
	goto an
ao:
	dw = dv
	goto ap
aq:
	i4 = 8
	goto ar
as:
	dy = dx
	goto at
au:
	i5 = 4
	goto av
aw:
	dA = dz
	goto ax
ay:
	i6 = 2
	goto az
aA:
	i7 = dB
	goto aB
aC:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dF = dE - 1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if lS&4 != 0 {
		goto hQ
	}
	if dE == 0 {
		goto hR
	}
	lU = *(*int32)(unsafe.Add(a, uint32(z)))
	dQ = *(*int32)(unsafe.Add(a, uint32(lU+dF<<2)))
	jq = 0
	jr = 16
	dR = int32(uint32(dQ) >> (uint(jr) % 32))
	if dR != 0 {
		goto hS
	}
	js = jq
hT:
	if dR != 0 {
		goto hU
	}
	dS = dQ
hV:
	dT = int32(uint32(dS) >> 8)
	if dT != 0 {
		goto hW
	}
	jt = 0
hX:
	if dT != 0 {
		goto hY
	}
	dU = dS
hZ:
	dV = int32(uint32(dU) >> 4)
	if dV != 0 {
		goto h0
	}
	ju = 0
h1:
	if dV != 0 {
		goto h2
	}
	dW = dU
h3:
	dX = int32(uint32(dW) >> 2)
	if dX != 0 {
		goto h4
	}
	jv = 0
h5:
	if dX != 0 {
		goto h6
	}
	jw = dW
h7:
	dY = dF<<5 | base.B2i32(dQ != jq) | js | jt | ju | jv + base.B2i32(1 < uint32(jw))
u:
	if e < dY {
		goto d
	}
	if e == 0 {
		f = N
		goto b
	}
	jx = 3
	el = e
	em = int32(uint32(e)>>(uint(jx)%32))*jx + 44
	en = 8704
	eo = 827544388
	l = 0
	goto e
hQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 0 < i8 {
		goto h8
	}
	jo = dD
h9:
	if dE != 0 {
		goto ia
	}
	jp = 0
ib:
	dY = jp
	goto u
h8:
	lT = *(*int32)(unsafe.Add(a, uint32(z)))
	dG = lT
	R = dF
	i9 = dD
	ja = i8
	jb = dD
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto id
	}
	dH = -1
ie:
	jc = 0
	jd = 16
	dI = *(*int32)(unsafe.Add(a, uint32(dG)))
	dJ = int32(uint32(dI) >> (uint(jd) % 32))
	if dJ != 0 {
		goto ig
	}
	je = jc
ih:
	jf = 0
	if dJ != 0 {
		goto ii
	}
	dK = dI
ij:
	dL = int32(uint32(dK) >> 8)
	if dL != 0 {
		goto ik
	}
	jg = jf
il:
	if dL != 0 {
		goto im
	}
	dM = dK
in:
	dN = int32(uint32(dM) >> 4)
	if dN != 0 {
		goto io
	}
	jh = 0
ip:
	if dN != 0 {
		goto iq
	}
	dO = dM
ir:
	dP = int32(uint32(dO) >> 2)
	if dP != 0 {
		goto is
	}
	ji = 0
it:
	if dP != 0 {
		goto iu
	}
	jj = dO
iv:
	if R != 0 {
		goto iw
	}
	jk = je | base.B2i32(dI != jf) | jg | jh | ji + base.B2i32(1 < uint32(jj))
ix:
	jl = (dH^-1)&32 + i9 + jk
	jm = 1
	jn = ja - jm
	if jn != 0 {
		dG = dG + 4
		R = R - jm
		i9 = jl
		ja = jn
		jb = dH
		goto ic
	}
	jo = jl
	goto h9
id:
	dH = jb
	goto ie
ig:
	je = jd
	goto ih
ii:
	dK = dJ
	goto ij
ik:
	jg = 8
	goto il
im:
	dM = dL
	goto in
io:
	jh = 4
	goto ip
iq:
	dO = dN
	goto ir
is:
	ji = 2
	goto it
iu:
	jj = dP
	goto iv
iw:
	jk = jc
	goto ix
ia:
	jp = jo
	goto ib
hR:
	dY = 0
	goto u
hS:
	js = jr
	goto hT
hU:
	dS = dR
	goto hV
hW:
	jt = 8
	goto hX
hY:
	dU = dT
	goto hZ
h0:
	ju = 4
	goto h1
h2:
	dW = dV
	goto h3
h4:
	jv = 2
	goto h5
h6:
	jw = dX
	goto h7
aD:
	jy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 0 < jy {
		goto iy
	}
	jO = dZ
iz:
	if d0 != 0 {
		goto iA
	}
	jP = 0
iB:
	ek = jP
	goto i
iy:
	lW = *(*int32)(unsafe.Add(a, uint32(A)))
	d2 = lW
	S = d1
	jz = dZ
	jA = jy
	jB = dZ
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != 0 {
		goto iD
	}
	d3 = -1
iE:
	jC = 0
	jD = 16
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d5 = int32(uint32(d4) >> (uint(jD) % 32))
	if d5 != 0 {
		goto iF
	}
	jE = jC
iG:
	jF = 0
	if d5 != 0 {
		goto iH
	}
	d6 = d4
iI:
	d7 = int32(uint32(d6) >> 8)
	if d7 != 0 {
		goto iJ
	}
	jG = jF
iK:
	if d7 != 0 {
		goto iL
	}
	d8 = d6
iM:
	d9 = int32(uint32(d8) >> 4)
	if d9 != 0 {
		goto iN
	}
	jH = 0
iO:
	if d9 != 0 {
		goto iP
	}
	ea = d8
iQ:
	eb = int32(uint32(ea) >> 2)
	if eb != 0 {
		goto iR
	}
	jI = 0
iS:
	if eb != 0 {
		goto iT
	}
	jJ = ea
iU:
	if S != 0 {
		goto iV
	}
	jK = jE | base.B2i32(d4 != jF) | jG | jH | jI + base.B2i32(1 < uint32(jJ))
iW:
	jL = (d3^-1)&32 + jz + jK
	jM = 1
	jN = jA - jM
	if jN != 0 {
		d2 = d2 + 4
		S = S - jM
		jz = jL
		jA = jN
		jB = d3
		goto iC
	}
	jO = jL
	goto iz
iD:
	d3 = jB
	goto iE
iF:
	jE = jD
	goto iG
iH:
	d6 = d5
	goto iI
iJ:
	jG = 8
	goto iK
iL:
	d8 = d7
	goto iM
iN:
	jH = 4
	goto iO
iP:
	ea = d9
	goto iQ
iR:
	jI = 2
	goto iS
iT:
	jJ = eb
	goto iU
iV:
	jK = jC
	goto iW
iA:
	jP = jO
	goto iB
aE:
	ek = 0
	goto i
aF:
	jS = jR
	goto aG
aH:
	ee = ed
	goto aI
aJ:
	jT = 8
	goto aK
aL:
	eg = ef
	goto aM
aN:
	jU = 4
	goto aO
aP:
	ei = eh
	goto aQ
aR:
	jV = 2
	goto aS
aT:
	jW = ej
	goto aU
aW:
	m.StepsLeft = b - 1
	eq = Fn11736(m, B, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if eq != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = eq
		i = eq
		goto aX
	}
	f = -1
	goto b
aY:
	j3 = 7
	goto aZ
a0:
	m.StepsLeft = b - 1
	g = Fn7234(m, l1)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	l9 = Fn6495(m, l8)
	a = m.M
	b = m.StepsLeft
	C = base.I32_div_s(l9+7, int32(8))
	ma = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	mb = Fn6495(m, ma)
	a = m.M
	b = m.StepsLeft
	j4 = c + 28
	j5 = c + 20
	j6 = c + 24
	if j4 != 0 {
		goto iX
	}
iY:
	if j5 != 0 {
		goto iZ
	}
i0:
	if j6 != 0 {
		goto i1
	}
i2:
	mf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j7 = 1
	m.StepsLeft = b - 1
	mg = Fn6509(m, mf, er, 4, j7, j7)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j8 = i + 20
	if C < 0 {
		goto i3
	}
	j9 = 1
	m.StepsLeft = b - 1
	mi = Fn6509(m, mh, j8, C, j9, j9)
	a = m.M
	b = m.StepsLeft
i3:
	if l == 0 {
		goto l
	}
	ka = c + 16
	kb = c + 12
	if ka != 0 {
		goto i4
	}
i5:
	if kb != 0 {
		goto i6
	}
i7:
	kc = c + 4
	kd = c + 8
	if kc != 0 {
		goto i8
	}
i9:
	if c != 0 {
		goto ja
	}
jb:
	if kd != 0 {
		goto jc
	}
jd:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ke = j8 + C
	d = (mb + 15) >> 4
	if d < 0 {
		goto je
	}
	kf = 1
	m.StepsLeft = b - 1
	mp = Fn6509(m, mo, ke, d, kf, kf)
	a = m.M
	b = m.StepsLeft
je:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = d + ke
	if d < 0 {
		goto jf
	}
	kh = 1
	m.StepsLeft = b - 1
	mr = Fn6509(m, mq, kg, d, kh, kh)
	a = m.M
	b = m.StepsLeft
jf:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ki = d + kg
	if d < 0 {
		goto jg
	}
	kj = 1
	m.StepsLeft = b - 1
	mt = Fn6509(m, ms, ki, d, kj, kj)
	a = m.M
	b = m.StepsLeft
jg:
	mu = *(*int32)(unsafe.Add(a, uint32(c)))
	kk = d + ki
	if d < 0 {
		goto jh
	}
	kl = 1
	m.StepsLeft = b - 1
	mv = Fn6509(m, mu, kk, d, kl, kl)
	a = m.M
	b = m.StepsLeft
jh:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	km = d + kk
	if d < 0 {
		goto ji
	}
	kn = 1
	m.StepsLeft = b - 1
	mx = Fn6509(m, mw, km, d, kn, kn)
	a = m.M
	b = m.StepsLeft
ji:
	my = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C < 0 {
		goto jj
	}
	ko = 1
	m.StepsLeft = b - 1
	mz = Fn6509(m, my, d+km, C, ko, ko)
	a = m.M
	b = m.StepsLeft
jj:
	goto l
iX:
	mc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(j4))) = mc
	goto iY
iZ:
	md = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j5))) = md
	goto i0
i1:
	me = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(j6))) = me
	goto i2
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(ka))) = mj
	goto i5
i6:
	mk = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(kb))) = mk
	goto i7
i8:
	ml = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ml
	goto i9
ja:
	mm = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	goto jb
jc:
	mn = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(kd))) = mn
	goto jd
a1:
	mB = *(*int32)(unsafe.Add(a, uint32(es)+64))
	*(*int32)(unsafe.Add(a, uint32(et))) = mB
	goto a2
a3:
	mC = *(*int32)(unsafe.Add(a, uint32(es)+68))
	*(*int32)(unsafe.Add(a, uint32(eu))) = mC
	goto a4
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < kp {
		goto jk
	}
	kF = ev
jl:
	if ew != 0 {
		goto jm
	}
	kG = 0
jn:
	eQ = kG
	goto j
jk:
	mE = *(*int32)(unsafe.Add(a, uint32(E)))
	ey = mE
	T = ex
	kq = ev
	kr = kp
	ks = ev
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto jp
	}
	ez = -1
jq:
	kt = 0
	ku = 16
	eA = *(*int32)(unsafe.Add(a, uint32(ey)))
	eB = int32(uint32(eA) >> (uint(ku) % 32))
	if eB != 0 {
		goto jr
	}
	kv = kt
js:
	kw = 0
	if eB != 0 {
		goto jt
	}
	eC = eA
ju:
	eD = int32(uint32(eC) >> 8)
	if eD != 0 {
		goto jv
	}
	kx = kw
jw:
	if eD != 0 {
		goto jx
	}
	eE = eC
jy:
	eF = int32(uint32(eE) >> 4)
	if eF != 0 {
		goto jz
	}
	ky = 0
jA:
	if eF != 0 {
		goto jB
	}
	eG = eE
jC:
	eH = int32(uint32(eG) >> 2)
	if eH != 0 {
		goto jD
	}
	kz = 0
jE:
	if eH != 0 {
		goto jF
	}
	kA = eG
jG:
	if T != 0 {
		goto jH
	}
	kB = kv | base.B2i32(eA != kw) | kx | ky | kz + base.B2i32(1 < uint32(kA))
jI:
	kC = (ez^-1)&32 + kq + kB
	kD = 1
	kE = kr - kD
	if kE != 0 {
		ey = ey + 4
		T = T - kD
		kq = kC
		kr = kE
		ks = ez
		goto jo
	}
	kF = kC
	goto jl
jp:
	ez = ks
	goto jq
jr:
	kv = ku
	goto js
jt:
	eC = eB
	goto ju
jv:
	kx = 8
	goto jw
jx:
	eE = eD
	goto jy
jz:
	ky = 4
	goto jA
jB:
	eG = eF
	goto jC
jD:
	kz = 2
	goto jE
jF:
	kA = eH
	goto jG
jH:
	kB = kt
	goto jI
jm:
	kG = kF
	goto jn
a6:
	eQ = 0
	goto j
a7:
	kJ = kI
	goto a8
a9:
	eK = eJ
	goto ba
bb:
	kK = 8
	goto bc
bd:
	eM = eL
	goto be
bf:
	kL = 4
	goto bg
bh:
	eO = eN
	goto bi
bj:
	kM = 2
	goto bk
bl:
	kN = eP
	goto bm
bp:
	kT = eu
	goto bq
br:
	U = 20
	goto bs
	goto k
}
func Fn11315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn11316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c, d, C, D, E, l, u, F, G, ay, az, aA, aB, aC, H int32
	var I, v, J, K, w, aD, aE, aF, L, N, g, x, O, P, n, aG int32
	var Q, R, e, h, aH, S, aI, aJ, aK, aL, o, aM, T, y, U, aN int32
	var aO, aP, aQ, aR, V, W, z, X, Y, Z, aS, aT, aU, aV, aW, aa int32
	var ab, p, ac, ad, aX, aY, aZ, a0, ae, af, ag, ah, A, ai, a1, a2 int32
	var aj, ak, q, al, am, r, a3, an, ao, f, i, a4, ap, a5, a6, a7 int32
	var a8, s, a9, aq, B, ba, bb, bc, ar, as, at, au, bd, be, bf, j int32
	var k, bg, av, bh, bi, bj, bk, aw, t int32
	_, _, _, _, _, _ = aP, aS, aU, ba, bd, bi
	ax = m.G0
	c = ax - 16
	m.G0 = c
	d = l7 & 512
	C = l7 & 256
	if l3 != 0 {
		goto i
	}
	if C != 0 {
		goto j
	}
	aj = 0
	if aj < l5 {
		goto k
	}
	ak = aj
l:
	q = l2
	al = ak + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al - 1
	if am != 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ar = l4 - l5
	if uint32(ar) <= uint32(l4) {
		goto o
	}
	as = 0
p:
	at = as + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at - 1
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bd = Fn4587(m, l0, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	if bf == 0 {
		at = au
		goto q
	}
c:
	t = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	if l6 != 0 {
		goto r
	}
s:
	bk = *(*int32)(unsafe.Add(a, _consts[50]))
	if bk != 0 {
		goto t
	}
	aw = 0
u:
	t = aw
	goto d
i:
	if C != 0 {
		goto v
	}
	L = 0
	if L < l5 {
		goto w
	}
	N = L
x:
	g = l2
	x = l3
	O = N + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P != 0 {
		goto z
	}
	if d == 0 {
		goto b
	}
	V = l4 - l5
	if uint32(V) <= uint32(l4) {
		goto A
	}
	W = 0
B:
	z = l3 + l5<<2
	X = W + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X - 1
	if Y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	aU = Fn4587(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[50]))
	if aW == 0 {
		z = z + 4
		X = Y
		goto C
	}
	goto c
v:
	D = 0
	if D < l5 {
		goto F
	}
	E = D
G:
	l = l2
	u = l3
	F = E + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G != 0 {
		goto I
	}
	if d == 0 {
		goto b
	}
	H = l4 - l5
	if uint32(H) <= uint32(l4) {
		goto J
	}
	I = 0
K:
	v = l3 + l5<<2
	J = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K == 0 {
		goto b
	}
	w = -1
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn12156(m, l0, 0, w, w, aD, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[50]))
	if aF == 0 {
		v = v + 4
		J = K
		goto L
	}
	t = w
	goto d
F:
	E = l5
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12156(m, l0, l1, ay, az, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[50]))
	if aC == 0 {
		l = l + 8
		u = u + 4
		F = G
		goto H
	}
	goto c
a:
	m.StepsLeft = b
	return 0
J:
	I = H
	goto K
w:
	N = l5
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == -1 {
		goto M
	}
	Q = l1 + n
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e = R - n
	if 2 <= uint32(e) {
		goto N
	}
	if n == R {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[51])))
	o = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 != 0 {
		goto P
	}
	T = 262
Q:
	y = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	aP = Fn4587(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	if aR == 0 {
		g = g + 8
		x = x + 4
		O = P
		goto y
	}
	goto c
M:
	if d != 0 {
		y = 1
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = 6
	goto f
N:
	m.StepsLeft = b - 1
	h = Fn5017(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = h + 16
	if e != 0 {
		goto T
	}
U:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(aI)
	o = h
	goto e
T:
	base.MemoryCopy(m, S, Q, e)
	goto U
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	o = aJ
	goto e
P:
	T = 6
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12160(m, l0, U, c, base.B2i32(aN == -1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto S
A:
	W = V
	goto B
D:
	m.StepsLeft = b - 1
	aS = Fn4571(m, l0, Z, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto E
j:
	aa = 0
	if aa < l5 {
		goto V
	}
	ab = aa
W:
	p = l2
	ac = ab + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac - 1
	if ad != 0 {
		goto Y
	}
	if d == 0 {
		goto b
	}
	ae = l4 - l5
	if uint32(ae) <= uint32(l4) {
		goto Z
	}
	af = 0
aa:
	ag = af + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag - 1
	if ah == 0 {
		goto b
	}
	A = -1
	ai = 0
	m.StepsLeft = b - 1
	Fn12156(m, l0, ai, A, A, ai, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a2 == 0 {
		ag = ah
		goto ab
	}
	t = A
	goto d
V:
	ab = l5
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	m.StepsLeft = b - 1
	Fn12156(m, l0, l1, aX, aY, 0, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a0 == 0 {
		p = p + 8
		ac = ad
		goto X
	}
	goto c
Z:
	af = ae
	goto aa
k:
	ak = l5
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto ac
	}
	an = l1 + r
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ao - r
	if 2 <= uint32(f) {
		goto ad
	}
	if r == ao {
		goto ae
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[51])))
	s = a8
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a9&64 != 0 {
		goto af
	}
	aq = 262
ag:
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	ba = Fn4587(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[50]))
	if bc == 0 {
		q = q + 8
		al = am
		goto m
	}
	goto c
ac:
	if d != 0 {
		B = 1
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	B = 6
	goto h
ad:
	m.StepsLeft = b - 1
	i = Fn5017(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ap = i + 16
	if f != 0 {
		goto ah
	}
ai:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ap))) = uint8(a5)
	s = i
	goto g
ah:
	base.MemoryCopy(m, ap, an, f)
	goto ai
ae:
	a6 = *(*int32)(unsafe.Add(a, _consts[52]))
	s = a6
	goto g
af:
	aq = 6
	goto ag
o:
	as = ar
	goto p
r:
	m.StepsLeft = b - 1
	j = Fn18585(m, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn5014(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	av = k + 16
	if j != 0 {
		goto aj
	}
ak:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	bi = Fn4579(m, l0, 8813079, 4, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto s
aj:
	base.MemoryCopy(m, av, l6, j)
	goto ak
t:
	aw = -1
	goto u
}
func Fn13787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bO, h, aB, o, aC, bP, bQ, c, bR, aD, aE, bS, bT, w, aF int32
	var bU, U, V, aG, bV, bW, aH, aI, x, W, bX, aJ, aK, bY, bZ, aL int32
	var b0, b1, b2, aM, b3, aN, b4, aO, b5, b6, j, aP, aQ, y, aR, b7 int32
	var b8, X, p, e, aS, q, k, aT, Y, Z, aa, z, A, b9, ab, ac int32
	var aU, ad, aV, aW, ae, B, C, ca, af, ag, aX, ah, aY, aZ, r, a0 int32
	var ai, cb, aj, a1, a2, s, a3, a4, D, E, F, cc, a5, cd, a6, ce int32
	var a7, cf, a8, a9, ba, ak, al, bb, cg, bc, bd, t, ch, G, be, am int32
	var d, l, an, ci, bf, cj, bg, ck, cl, cm, cn, ao, u, bh, f, v int32
	var n, ap, aq, ar, H, I, co, as, at, bi, au, bj, bk, av, J, K int32
	var cp, aw, ax, bl, ay, bm, bn, L, bo, az, bp, bq, N, cq, br, cr int32
	var cs, ct, O, P, cu, bs, aA, bt, cv, i int32
	var bu, Q, bv, bw, bx, by, cw, bz, R, bA, bB, bC, bD, cx, bE, S int64
	var bF, bG, bH, bI, cy, bJ, T, bK, bL, bM, bN, cz int64
	_, _, _, _ = b9, ca, co, cp
	g = 0
	bO = m.G0
	h = bO - 16
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if aB == g {
		i = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = 65535
	if base.B2i32(o == 0)|base.B2i32(l2 == aC)&base.B2i32(l3 == aC) != 0 {
		i = g
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bP) <= uint32(l2) {
		i = g
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = bQ + l2*20
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bR) <= uint32(l3) {
		i = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		i = g
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = h + 12
	m.StepsLeft = b - 1
	aK = Fn13660(m, x, 4, W, bX, W, aJ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aK
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bZ == 0 {
		goto l
	}
	aN = aK
m:
	m.StepsLeft = b - 1
	Fn13604(m, x, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aO
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn13604(m, x, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	t = aO
c:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ch != 0 {
		G = t
		goto d
	}
	i = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return i
d:
	if aE != 0 {
		goto n
	}
	be = 1
o:
	am = 0
	d = bT + (aD+bS)<<(uint(base.B2i32(aE != am))%32)*l3
	l = am
	an = am
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ci+l<<2)))
	if G != 0 {
		goto q
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if bg == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+bf<<2)))
	ao = cl
	u = cn
	bh = bg
	f = 65536
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.B2i32(v == n)|base.B2i32(v == 0) != 0 {
		L = f
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if n <= ap {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aq <= n {
		goto e
	}
	if n < v {
		goto t
	}
	av = aq - n
	J = aq - v
	K = 0
	bJ = base.I64_extend_i32_s(J)
	cp = base.B2i32(J < K)
	if J < K {
		goto u
	}
	T = bJ
v:
	if T == 0 {
		goto w
	}
	bK = base.I64_extend_i32_s(av)
	if av < 0 {
		goto x
	}
	bL = bK
y:
	bM = base.I64_extend_i32_s(f)
	if f < 0 {
		goto z
	}
	bN = bM
A:
	cz = base.I64_div_u_s(bL*bN+int64(uint64(T)>>1), T)
	aw = base.I32_wrap_i64(cz)
B:
	ax = 0
	bl = f>>31 | 1
	if av < ax {
		goto C
	}
	ay = bl
D:
	if J < K {
		goto E
	}
	bm = ay
F:
	if bm < 0 {
		goto G
	}
	bn = aw
H:
	L = bn
h:
	bo = bh - 1
	if bo != 0 {
		ao = ao + 4
		u = u + 12
		bh = bo
		f = L
		goto s
	}
	az = L
I:
	if az == 0 {
		goto e
	}
	bp = az
J:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cq != 0 {
		goto K
	}
	if uint32(l) < uint32(bq) {
		goto L
	}
	O = base.I32_extend8_s(N)
	P = d + 1
f:
	bs = P
	aA = O*bp + an
M:
	bt = l + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bt) < uint32(cv) {
		d = bs
		l = bt
		an = aA
		goto p
	}
	i = (aA + 32768) >> 16
	goto a
i:
	if j == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aP != 0 {
		goto O
	}
P:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if s == 0 {
		t = j
		goto c
	}
	a3 = s & 3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 4 <= uint32(s) {
		goto Q
	}
	a9 = 0
R:
	ba = a9 << 2
	ak = ba + a4
	al = o + ba
	bb = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	bc = 4
	bd = bb - 1
	if bd != 0 {
		ak = ak + bc
		al = al + bc
		bb = bd
		goto S
	}
	t = j
	goto c
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if aF == 0 {
		G = w
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = o
	V = bU
	aG = aF
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV != bW {
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
		j = w
		goto i
	}
	aH = 4
	aI = aG - 1
	if aI != 0 {
		U = U + aH
		V = V + aH
		aG = aI
		goto T
	}
	G = w
	goto d
b:
	m.StepsLeft = b
	return 0
l:
	aL = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	m.StepsLeft = b - 1
	b1 = Fn13660(m, x, 4, aL, b0, aL, aJ)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b3 == 0 {
		j = aM
		goto i
	}
	aN = aM
	goto m
N:
	t = 0
	goto c
O:
	aQ = aP
	y = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 0 {
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+y<<2)))
	X = o
	p = b8
	e = 65536
	aS = aR
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	if q == k {
		r = e
		goto g
	}
	if q == 0 {
		r = e
		goto g
	}
	aT = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if k <= Y {
		ai = aT
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if Z <= k {
		ai = aT
		goto j
	}
	if k < q {
		goto X
	}
	ae = Z - k
	B = Z - q
	C = 0
	bz = base.I64_extend_i32_s(B)
	ca = base.B2i32(B < C)
	if B < C {
		goto Y
	}
	R = bz
Z:
	if R == 0 {
		goto aa
	}
	bA = base.I64_extend_i32_s(ae)
	if ae < 0 {
		goto ab
	}
	bB = bA
ac:
	bC = base.I64_extend_i32_s(e)
	if e < 0 {
		goto ad
	}
	bD = bC
ae:
	cx = base.I64_div_u_s(bB*bD+int64(uint64(R)>>1), R)
	af = base.I32_wrap_i64(cx)
af:
	ag = 0
	aX = e>>31 | 1
	if ae < ag {
		goto ag
	}
	ah = aX
ah:
	if B < C {
		goto ai
	}
	aY = ah
aj:
	if aY < 0 {
		goto ak
	}
	aZ = af
al:
	r = aZ
g:
	a0 = aS - 1
	if a0 != 0 {
		X = X + 4
		p = p + 12
		e = r
		aS = a0
		goto W
	}
	ai = r
j:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = cb
	a1 = ai
am:
	*(*int32)(unsafe.Add(a, uint32(j+y<<2))) = a1
	a2 = y + 1
	if uint32(a2) < uint32(aj) {
		aQ = aj
		y = a2
		goto U
	}
	goto P
V:
	aj = aQ
	a1 = 65536
	goto am
X:
	aa = k - Y
	z = q - Y
	A = 0
	bu = base.I64_extend_i32_s(z)
	b9 = base.B2i32(z < A)
	if z < A {
		goto an
	}
	Q = bu
ao:
	if Q == 0 {
		goto ap
	}
	bv = base.I64_extend_i32_s(aa)
	if aa < 0 {
		goto aq
	}
	bw = bv
ar:
	bx = base.I64_extend_i32_s(e)
	if e < 0 {
		goto as
	}
	by = bx
at:
	cw = base.I64_div_u_s(bw*by+int64(uint64(Q)>>1), Q)
	ab = base.I32_wrap_i64(cw)
au:
	ac = 0
	aU = e>>31 | 1
	if aa < ac {
		goto av
	}
	ad = aU
aw:
	if z < A {
		goto ax
	}
	aV = ad
ay:
	if aV < 0 {
		goto az
	}
	aW = ab
aA:
	r = aW
	goto g
an:
	Q = 0 - bu
	goto ao
ap:
	ab = 2147483647
	goto au
aq:
	bw = 0 - bv
	goto ar
as:
	by = 0 - bx
	goto at
av:
	ad = ac - aU
	goto aw
ax:
	aV = ac - ad
	goto ay
az:
	aW = A - ab
	goto aA
Y:
	R = 0 - bz
	goto Z
aa:
	af = 2147483647
	goto af
ab:
	bB = 0 - bA
	goto ac
ad:
	bD = 0 - bC
	goto ae
ag:
	ah = ag - aX
	goto ah
ai:
	aY = ag - ah
	goto aj
ak:
	aZ = C - af
	goto al
Q:
	D = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + a4
	F = D + o
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	a5 = 4
	cd = *(*int32)(unsafe.Add(a, uint32(F+a5)))
	*(*int32)(unsafe.Add(a, uint32(E+a5))) = cd
	a6 = 8
	ce = *(*int32)(unsafe.Add(a, uint32(F+a6)))
	*(*int32)(unsafe.Add(a, uint32(E+a6))) = ce
	a7 = 12
	cf = *(*int32)(unsafe.Add(a, uint32(F+a7)))
	*(*int32)(unsafe.Add(a, uint32(E+a7))) = cf
	a8 = D + 16
	if s<<2&262128 != a8 {
		D = a8
		goto aB
	}
	if a3 == 0 {
		t = j
		goto c
	}
	a9 = s & 65532
	goto R
n:
	be = 2
	goto o
e:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bs = int32(int64(d) + int64(be<<(uint(base.B2i32(uint32(l) < uint32(cu)))%32)))
	aA = an
	goto M
q:
	cj = *(*int32)(unsafe.Add(a, uint32(G+bf<<2)))
	az = cj
	goto I
r:
	bp = 65536
	goto J
t:
	ar = n - ap
	H = v - ap
	I = 0
	bE = base.I64_extend_i32_s(H)
	co = base.B2i32(H < I)
	if H < I {
		goto aC
	}
	S = bE
aD:
	if S == 0 {
		goto aE
	}
	bF = base.I64_extend_i32_s(ar)
	if ar < 0 {
		goto aF
	}
	bG = bF
aG:
	bH = base.I64_extend_i32_s(f)
	if f < 0 {
		goto aH
	}
	bI = bH
aI:
	cy = base.I64_div_u_s(bG*bI+int64(uint64(S)>>1), S)
	as = base.I32_wrap_i64(cy)
aJ:
	at = 0
	bi = f>>31 | 1
	if ar < at {
		goto aK
	}
	au = bi
aL:
	if H < I {
		goto aM
	}
	bj = au
aN:
	if bj < 0 {
		goto aO
	}
	bk = as
aP:
	L = bk
	goto h
aC:
	S = 0 - bE
	goto aD
aE:
	as = 2147483647
	goto aJ
aF:
	bG = 0 - bF
	goto aG
aH:
	bI = 0 - bH
	goto aI
aK:
	au = at - bi
	goto aL
aM:
	bj = at - au
	goto aN
aO:
	bk = I - as
	goto aP
u:
	T = 0 - bJ
	goto v
w:
	aw = 2147483647
	goto B
x:
	bL = 0 - bK
	goto y
z:
	bN = 0 - bM
	goto A
C:
	ay = ax - bl
	goto D
E:
	bm = ax - ay
	goto F
G:
	bn = K - aw
	goto H
K:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if !(uint32(l) < uint32(bq)) {
		O = base.I32_extend16_s(N<<8 | br)
		P = d + 2
		goto f
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	O = cr | (br<<16 | N<<24 | cs<<8)
	P = d + 4
	goto f
L:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	O = base.I32_extend16_s(ct | N<<8)
	P = d + 2
	goto f
}
func Fn13905(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, i, aR, d, aS, aT, c, j, l, aU, aV, aW, n, aX, aY, aZ int32
	var g, P, e, Q, a0, a1, a2, R, S, a3, T, U, a4, a5, V, W int32
	var a6, a7, X, a8, a9, u, ba, Y, Z, k, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, v, aa, w, ab, bn, bo, bp, ac, ad, bq int32
	var br, ae, bs, f, h, af, x, bt, bu, bv, ag, bw, bx, by, bz, bA int32
	var ah, bB, bC, bD, o, y, bE, p, bF, bG, ai, bH, aj, bI, ak, bJ int32
	var bK, bL, bM, z, A, bN, bO, al, q, B, am, an, C, r, D, E int32
	var ao, ap, F, aq, ar, as, at, au, av, bP, aw, ax, G, s, H, I int32
	var ay, az, J, aA, aB, aC, aD, aE, aF, bQ, aG, aH, K, t, L, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, bR int32
	_, _, _, _, _ = bc, bf, bi, bl, bo
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(c) {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(j != 91)&base.B2i32(9 < uint32((j-48)&255)) == 0 {
		goto o
	}
	if uint32(d) <= uint32(c+17) {
		goto f
	}
	am = 8630819
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an == 0 {
		goto p
	}
	C = c + 1
	r = am
	D = 15
	E = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(D == ao)|(base.B2i32(E != ap)|base.B2i32(ap == ao)) != 0 {
		as = r
		at = E
		goto r
	}
	F = 1
	aq = r + F
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 0 {
		C = C + F
		r = aq
		D = D - F
		E = ar
		goto q
	}
	as = aq
	at = 0
r:
	au = as
	av = at
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av-bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 2
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 91 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = aV
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(aZ) {
		goto b
	}
	g = l1 + 100
	P = 256
	if P <= n {
		goto v
	}
	e = n
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if Q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn13604(m, l, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn13604(m, l, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if S == R {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = e
	T = 0
	U = i + 12
	m.StepsLeft = b - 1
	a4 = Fn13660(m, l, 2, T, e, T, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = a4
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V != 0 {
		B = V
		goto d
	}
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn13660(m, l, 4, W, e, W, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a6
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != 0 {
		B = X
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	u = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, g, e, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if u != 0 {
		B = u
		goto d
	}
	if n <= 0 {
		goto h
	}
	Y = e & 3
	Z = 0
	if 4 <= uint32(e) {
		goto x
	}
	aa = Z
y:
	w = aa
	ab = Y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, w, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		w = w + ac
		ab = ad
		goto z
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ae) {
		q = c
		goto e
	}
	bs = base.B2i32(j == 91)
	f = ae
	h = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch af - 93 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
c:
	ag = 0
	if base.B2i32(bs == ag)&base.B2i32(9 < uint32((af-48)&255)) == ag {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bD != 0 {
		goto b
	}
	z = f
	A = h
i:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(al) < uint32(d) {
		f = al
		h = A
		goto A
	}
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	n = 256
	goto u
v:
	e = P
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	goto b
x:
	k = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+1, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+2, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+3, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = k + 4
	if v != e&-4 {
		k = v
		goto E
	}
	if Y == 0 {
		goto h
	}
	aa = v
	goto y
B:
	q = f + 1
	goto e
C:
	x = f + 3
	if uint32(d) <= uint32(x) {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bt != 101 {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bu != 102 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch bv {
	case 0, 9, 10, 12, 13, 32, 37, 40, 41, 47, 60, 62, 91, 93, 123, 125:
		q = x
		goto e
	default:
		goto c
	}
j:
	if uint32(d) <= uint32(o+2) {
		goto k
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(bE != 47)|base.B2i32(n <= h) != 0 {
		goto k
	}
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ai) {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bH != 0 {
		goto b
	}
	if h < e {
		goto F
	}
G:
	z = p
	A = h + 1
	goto i
D:
	if j == 91 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != ah {
		o = ah
		y = bx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
H:
	o = f
	y = h
	goto j
k:
	if j != 91 {
		z = o
		A = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
F:
	aj = ai - p
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	ak = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, y, p, aj+1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak
	if ak != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+y<<2)))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+aj))) = uint8(bM)
	goto G
f:
	if uint32(d) <= uint32(c+15) {
		goto l
	}
	aw = 8630760
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 0 {
		goto I
	}
	G = c + 1
	s = aw
	H = 13
	I = ax
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(H == ay)|(base.B2i32(I != az)|base.B2i32(az == ay)) != 0 {
		aC = s
		aD = I
		goto K
	}
	J = 1
	aA = s + J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aB != 0 {
		G = G + J
		s = aA
		H = H - J
		I = aB
		goto J
	}
	aC = aA
	aD = 0
K:
	aE = aC
	aF = aD
L:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-bQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 4
	goto b
p:
	au = am
	av = 0
	goto s
l:
	if uint32(d) <= uint32(c+18) {
		goto m
	}
	aG = 8630836
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == 0 {
		goto M
	}
	K = c + 1
	t = aG
	L = 16
	N = aH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(L == aI)|(base.B2i32(N != aJ)|base.B2i32(aJ == aI)) != 0 {
		aM = t
		aN = N
		goto O
	}
	O = 1
	aK = t + O
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL != 0 {
		K = K + O
		t = aK
		L = L - O
		N = aL
		goto N
	}
	aM = aK
	aN = 0
O:
	aO = aM
	aP = aN
P:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP-bR != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 3
	goto b
I:
	aE = aw
	aF = 0
	goto L
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 162
	goto b
M:
	aO = aG
	aP = 0
	goto P
}
func Fn14051(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, d, aN, aO, j, Z, aa, aP, z, aQ, aR, A, ab, aS, aT int32
	var aU, aV, aW, k, ac, o, aX, ad, ae, aY, aZ, a0, a1, a2, B, l int32
	var a3, p, a4, a5, a6, af, a7, q, a8, a9, ba, ag, bb, n, bc, bd int32
	var ah, be, bf, bg, ai, C, f, e, g, h, aj, ak, bh, bi, bj, bk int32
	var bl, al, bm, r, am, bn, an, ao, D, ap, bo, aq, bp, E, bq, br int32
	var bs, bt, bu, ar, F, as, G, H, I, s, at, J, K, au, av, aw int32
	var L, N, bv, bw, bx, by, ax, bz, bA, bB, ay, az, bC, aA, bD, bE int32
	var bF, bG, O, bH, P, Q, R, bI, bJ, aB, t, i, u, bK, S, T int32
	var aC, U, V, W, v, aD, X, Y, bL, bM, bN, aE, bO, bP, bQ, bR int32
	var bS, bT, aF, bU, aG, w, bV, bW, bX, bY, bZ, aH, b0, b1, b2, b3 int32
	var b4, b5, aI, b6, b7, b8, b9, ca, cb, aJ, cc, cd, ce, cf, cg, ch int32
	var aK, ci, cj, ck, cl, cm, cn, aL, co, cp, cq, cr, cs, ct, aM, cu int32
	var c int32
	_ = bA
	x = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = 3
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(Z) {
		c = j
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((aa-48)&255) <= 9 {
		goto i
	}
	if aa != 60 {
		c = j
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(k) {
		goto j
	}
	ac = k
	o = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = aX - 47
	if ad != 0 {
		goto l
	}
	ae = o + 1
m:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(B) < uint32(d) {
		ac = B
		o = ae
		goto k
	}
	l = B
d:
	if uint32(d) <= uint32(l) {
		c = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if a3 != 0 {
		c = j
		goto b
	}
	p = l1 + 192
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	af = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, p, a4, y)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if af != 0 {
		c = af
		goto b
	}
	q = l1 + 144
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	ag = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, q, a8, y)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ag != 0 {
		c = ag
		goto b
	}
	n = l1 + 240
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	ah = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, n, 4, y)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ah != 0 {
		c = ah
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ai) {
		goto n
	}
	C = 0
	f = ai
	e = C
	g = C
	h = C
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj != 101 {
		goto p
	}
	ak = f + 3
	if uint32(d) <= uint32(ak) {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bh != 110 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bi != 100 {
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch bj {
	case 0, 9, 10, 12, 13, 32:
		t = e
		i = g
		u = h
		goto f
	default:
	}
e:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(al) {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bm != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch r - 40 {
	case 0, 7:
		goto r
	default:
		P = e
		Q = g
		R = h
	}
s:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aB) < uint32(d) {
		f = aB
		e = P
		g = Q
		h = R
		goto o
	}
	t = P
	i = Q
	u = R
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = t
	if u&255 == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	S = *(*int32)(unsafe.Add(a, uint32(bK)))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(T == 0)|base.B2i32(T != aC) != 0 {
		X = T
		Y = aC
		goto g
	}
	U = 8635516
	V = S + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if v == 0 {
		X = v
		Y = W
		goto g
	}
	aD = 1
	if v == W {
		U = U + aD
		V = V + aD
		goto u
	}
	X = v
	Y = W
g:
	if X-Y == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aE = m.T0[bN].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 0, S, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aE != 0 {
		c = aE
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aF = m.T0[bT].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 1, bQ, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aF != 0 {
		c = aF
		goto b
	}
	aG = 2
	w = i << (uint(aG) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(w+bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+w)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aH = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, aG, bW, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aH != 0 {
		c = aH
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+w)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+w)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	m.StepsLeft = b - 1
	aI = m.T0[b5].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 3, b2, b4)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aI != 0 {
		c = aI
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aJ = m.T0[cb].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, i, b8, ca)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aJ != 0 {
		c = aJ
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aK = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, i, ce, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aK != 0 {
		c = aK
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aL = m.T0[cn].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, 0, ck, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aL != 0 {
		c = aL
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aM = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, 0, cq, cs)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aM == 0 {
		goto c
	}
	c = aM
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	z = m.T0[aP].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = z
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aR != 0 {
		goto c
	}
	if z < 0 {
		c = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = (d - A) >> 2
	if z <= ab {
		l = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ab
	l = A
	goto d
j:
	l = k
	goto d
l:
	if ad != 15 {
		ae = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = o
	l = k
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	c = 3
	goto b
p:
	if aj == 62 {
		t = e
		i = g
		u = h
		goto f
	}
	goto e
q:
	c = 3
	goto b
r:
	am = 3
	bn = base.B2i32(r == 40)
	if r == 40 {
		goto v
	}
	an = 2
w:
	if uint32(d) <= uint32(f+an) {
		c = am
		goto b
	}
	ao = 1
	D = f + ao
	ap = al - D - bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	m.StepsLeft = b - 1
	aq = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, e, D, ap+ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aq != 0 {
		c = aq
		goto b
	}
	E = e << 2
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	br = *(*int32)(unsafe.Add(a, uint32(E+bq)))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+br))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bt == 46 {
		goto x
	}
	L = g
	N = h
y:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if r == 40 {
		goto z
	}
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ay) {
		c = 3
		goto b
	}
	az = ay - ax
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	m.StepsLeft = b - 1
	aA = m.T0[bC].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, e, ax, az+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aA != 0 {
		c = aA
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+E)))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+az))) = uint8(bG)
	O = e + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bH <= O {
		t = O
		i = L
		u = N
		goto f
	}
	P = O
	Q = L
	R = N
	goto s
v:
	an = am
	goto w
x:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(bu+E)))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(F == 0)|base.B2i32(F != as) != 0 {
		J = F
		K = as
		goto h
	}
	G = 8635516
	H = ar + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if s == 0 {
		J = s
		K = I
		goto h
	}
	at = 1
	if s == I {
		G = G + at
		H = H + at
		goto B
	}
	J = s
	K = I
h:
	au = J - K
	if au != 0 {
		goto C
	}
	av = 1
D:
	if au != 0 {
		goto E
	}
	aw = e
F:
	L = aw
	N = av
	goto y
C:
	av = h
	goto D
E:
	aw = g
	goto F
z:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto A
t:
	c = 3
	goto b
}
func Fn14106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, h, at, L, au, av, aw, d, ax, ay, az, N, aA, aB, aC int32
	var n, O, aD, P, o, aE, Q, p, q, aF, R, r, S, aG, i, T int32
	var s, aH, U, t, u, aI, V, v, W, aJ, j, X, aK, w, aL, aM int32
	var Y, aN, Z, aa, aO, ab, aP, x, ac, aQ, ad, aR, ae, aS, aT, aU int32
	var aV, af, y, aW, aX, aY, aZ, a0, a1, a2, a3, e, z, a4, k, f int32
	var ag, a5, ah, a6, a7, a8, a9, ba, A, ai, bb, aj, B, bc, ak, C int32
	var D, bd, al, E, am, be, l, an, F, bf, ao, G, H, bg, ap, I int32
	var aq, bh, J, g, bi, bj, ar, bk, bl, K, bm int32
	as = m.G0
	c = as - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	L = Fn13619(m, l1, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	j = l0 + 108
	m.StepsLeft = b - 1
	X = Fn13619(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	af = X
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == aW {
		goto k
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = a2 + a3<<4
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 82 <= uint32(z) {
		goto m
	}
	k = z<<4 + 11271104
n:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	switch ag - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		g = f
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	ar = Fn13618(m, g, bi, bj, h)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	if ar != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bl + 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return bm
a:
	m.StepsLeft = b
	return 0
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	d = av + aw<<4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ax - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
	default:
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(aH)>>(uint(s&7)%32))&1 == 0 {
		goto t
	}
	U = s
	t = 0
	u = l2 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(t) {
		goto v
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[55]))))
	V = aI + t*10
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	W = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(aJ)>>(uint(v&7)%32))&W != 0 {
		U = v
		t = V
		u = u + W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	goto b
s:
	n = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aD = base.B2i32(O == 45)
	P = l2 + aD
	o = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(aE)>>(uint(o&7)%32))&1 == n {
		i = n
		goto e
	}
	Q = o
	p = n
	q = P + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < p {
		goto x
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[55]))))
	R = aF + p*10
	r = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	S = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(aG)>>(uint(r&7)%32))&S != 0 {
		Q = r
		p = R
		q = q + S
		goto w
	}
	i = R
e:
	if O == 45 {
		goto y
	}
	T = i
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn13604(m, h, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if l2 == N {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn13706(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	goto b
x:
	i = 2147483647
	goto e
y:
	T = 0 - i
	goto z
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	aL = Fn13619(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aU = Fn13619(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = aU
	goto j
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Z = c + 12
	m.StepsLeft = b - 1
	aa = Fn13660(m, w, 16, Y, Y+1, aN, Z)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		K = ab
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = aa + aP<<4
	m.StepsLeft = b - 1
	ac = Fn13706(m, w, l1, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		K = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	ae = Fn13618(m, ac, aR+82, j, w)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae != 0 {
		K = ae
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aT + 1
	goto B
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	aY = Fn13660(m, h, 16, y, y+1, aX, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a1 + 1
	goto l
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	k = a4 + z<<4 - 1312
	goto n
q:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(bf)>>(uint(F&7)%32))&1 == 0 {
		goto C
	}
	ao = F
	G = 0
	H = l2 + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(G) {
		goto E
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[55]))))
	ap = bg + G*10
	I = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aq = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(bh)>>(uint(I&7)%32))&aq != 0 {
		ao = I
		G = ap
		H = H + aq
		goto D
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	g = f
	goto c
p:
	A = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bb = base.B2i32(ai == 45)
	aj = l2 + bb
	B = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(bc)>>(uint(B&7)%32))&1 == A {
		l = A
		goto g
	}
	ak = B
	C = aj + 1
	D = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < D {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[55]))))
	al = bd + D*10
	E = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	am = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E&248)>>3))+uint32(_consts[54]))))
	if int32(uint32(be)>>(uint(E&7)%32))&am != 0 {
		ak = E
		C = C + am
		D = al
		goto F
	}
	l = al
g:
	if ai == 45 {
		goto H
	}
	an = l
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	g = f
	goto c
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if l2 == ah {
		g = f
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a6 == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	a7 = Fn13706(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ba
	goto c
G:
	l = 2147483647
	goto g
H:
	an = 0 - l
	goto I
C:
	J = 0
	goto f
E:
	J = -1
	goto f
}
func Fn14362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, g, aN, aO, aP, X, aQ, C, aR, o, aS, D, p, aT, E, q int32
	var aU, F, r, aV, G, aW, Y, s, Z, t, u, aa, ab, ac, aX, ad int32
	var aY, aZ, a0, a1, H, I, ae, a2, af, a3, ag, a4, a5, ah, a6, a7 int32
	var a8, a9, ba, bb, ai, v, bc, bd, J, be, w, bf, bg, bh, bi, c int32
	var h, i, j, bj, K, bk, bl, bm, bn, aj, ak, bo, al, bp, am, L int32
	var an, ao, N, ap, O, e, aq, d, bq, k, x, br, bs, bt, ar, bu int32
	var bv, P, bw, bx, as, at, by, bz, bA, bB, bC, bD, bE, bF, au, av int32
	var bG, bH, Q, R, aw, bI, ax, ay, l, bJ, bK, bL, y, az, S, T int32
	var aA, aB, U, aC, aD, aE, f, z, bM, bN, A, bO, bP, aF, bQ, bR int32
	var bS, aG, bT, bU, bV, aH, bW, bX, bY, bZ, n, aI, b0, b1, aJ, V int32
	var W, aK, b2, aL, B int32
	var b3 int64
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if aN == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	D = o - aS
	p = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	E = p - aT
	q = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	F = q + aU
	r = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	G = r + aV
	if base.B2i32(base.B2i32(G < F)|base.B2i32(q < r)|base.B2i32(p < o) == 0)&base.B2i32(E <= D) != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if F < G {
		goto g
	}
	Y = F
h:
	if r < q {
		goto i
	}
	s = q
j:
	Z = Y - s
	t = Z << 2
	if o < p {
		goto k
	}
	u = o
l:
	if E < D {
		goto m
	}
	aa = D
n:
	ab = u - aa
	m.StepsLeft = b - 1
	ac = Fn13607(m, aW, t, 0, ab, 0, g+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		B = ad
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if aY != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn13628(m, l2, ac)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = 1651078259
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+156))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a6 | 1
e:
	if l1 == 65535 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	w = be + l1<<2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	c = bf
	h = bh
	i = bg
	j = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aj = bj + K*(bk-bl) + (bm-bn)<<2
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	switch bo - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = 18
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return B
f:
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(l2)+94)) = uint8(aO)
	aP = 256
	*(*uint16)(unsafe.Add(a, uint32(l2)+92)) = uint16(aP)
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+100))
	*(*int64)(unsafe.Add(a, uint32(l2)+100)) = b3
	X = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = X << 2
	m.StepsLeft = b - 1
	C = Fn13629(m, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	if C == 0 {
		goto e
	}
	B = C
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	Y = G
	goto h
i:
	s = r
	goto j
k:
	u = p
	goto l
m:
	aa = E
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	H = ac + (u-aZ)*t + (a0-s)<<2
	I = a1
	ae = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	af = a2 << 2
	if af != 0 {
		goto u
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ag = ae + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if uint32(ag) < uint32(a4) {
		H = H + t
		I = I + a3
		ae = ag
		goto t
	}
	goto p
u:
	base.MemoryCopy(m, H, I, af)
	goto v
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+728)))
	if a7 != 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if ai != 0 {
		goto x
	}
y:
	J = 0
	c = 255
	h = J
	i = J
	j = J
	goto d
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+730)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+729)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+731)))
	c = a8
	h = ba
	i = a9
	j = bb
	goto d
x:
	v = 255
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+720)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bc<<1))))
	if bd&2 != 0 {
		c = v
		h = v
		i = v
		j = v
		goto d
	}
	goto y
a:
	B = 0
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if ay == 0 {
		goto a
	}
	l = 255
	bJ = base.I32_div_u_s(j&l*c, l)
	bK = base.I32_div_u_s(c*i, l)
	bL = base.I32_div_u_s(c*h, l)
	y = c ^ l
	az = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	S = az
	T = aj
	aA = K
	aB = az
	U = ak
	aC = ay
	aD = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto A
	}
	aJ = S
	V = aA
	W = aC
	aK = 0
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = aD + 1
	if uint32(aL) < uint32(W) {
		S = aJ
		T = T + V
		aA = V
		aB = aK
		U = U + b2
		aC = W
		aD = aL
		goto z
	}
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if al == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	am = al
	L = aj
	an = K
	ao = bp
	N = ak
	ap = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		goto D
	}
	Q = am
	R = an
	aw = 0
E:
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ax = ap + 1
	if uint32(ax) < uint32(Q) {
		am = Q
		L = L + R
		an = R
		ao = aw
		N = N + bI
		ap = ax
		goto C
	}
	goto a
D:
	O = 0
	e = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = e + 3
	d = 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	k = base.I32_div_u_s(bq*c, d)
	x = d - k
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = base.I32_div_u_s(x*br, d)
	bt = bs + k
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bt)
	ar = e + 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bv = base.I32_div_u_s(x*bu, d)
	P = 65535
	bw = base.I32_div_u_s(k*(j&255)&P, d)
	bx = bv + bw
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bx)
	as = 1
	at = e + as
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bz = base.I32_div_u_s(x*by, d)
	bA = base.I32_div_u_s(k*i&P, d)
	bB = bz + bA
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bD = base.I32_div_u_s(x*bC, d)
	bE = base.I32_div_u_s(k*h&P, d)
	bF = bD + bE
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bF)
	au = O + as
	av = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if uint32(au) < uint32(av) {
		O = au
		e = e + 4
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	Q = bH
	R = bG
	aw = av
	goto E
A:
	aE = S
	f = T
	z = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(z)>>3)))))
	if bM<<(uint(z&7)%32)&128 != 0 {
		goto H
	}
	n = aE
I:
	aI = z + 1
	if uint32(aI) < uint32(n) {
		aE = n
		f = f + 4
		z = aI
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aJ = n
	V = b1
	W = b0
	aK = n
	goto B
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = 255
	bO = base.I32_div_u_s(y*bN, A)
	bP = bO + bL
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bP)
	aF = f + 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bR = base.I32_div_u_s(y*bQ, A)
	bS = c + bR
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bS)
	aG = f + 2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = base.I32_div_u_s(y*bT, A)
	bV = bU + bJ
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bV)
	aH = f + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bX = base.I32_div_u_s(y*bW, A)
	bY = bX + bK
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	n = bZ
	goto I
}
func Fn14901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bz, d, bA, aF, bB, w, n, bC, bD, x, bE, aG, aH, O, P int32
	var aI, aJ, bF, bG, aK, y, aL, z, aM, bH, Q, aN, r, aO, aP, A int32
	var s, bI, aQ, aR, R, S, aS, aT, bJ, bK, aU, B, aV, C, aW, bL int32
	var bM, aX, bN, aY, bO, bP, D, T, bQ, bR, aZ, bS, bT, a0, bU, bV int32
	var bW, U, a1, bX, bY, bZ, b0, a2, V, b1, b2, a3, a4, b3, W, X int32
	var b4, a5, a6, b5, b6, a7, g, h, i, j, k, b7, b8, t, a8, b9 int32
	var E, ca, a9, cb, ba, cc, cd, o, u, Y, f, e, bb, ce, cf, cg int32
	var ch, ci, cj, bc, ck, c, Z, cl, bd, be, bf, bg, aa, F, G, H int32
	var bh, cm, cn, co, cp, bi, bj, cq, ab, ac, p, ad, ae, cr, af, ag int32
	var ah, ai, bk, aj, ak, bl, al, I, J, am, cs, ct, cu, bm, bn, bo int32
	var cv, an, ao, l, ap, aq, cw, ar, as, bp, bq, br, at, au, bs, av int32
	var K, v, cx, cy, cz, bt, bu, cA, aw, cB, ax, ay, az, aA, bv, aB int32
	var aC, bw, aD, L, N, aE, cC, cD, cE, bx, by, cF int32
	q = 0
	bz = m.G0
	d = bz - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA != 6 {
		goto q
	}
	w = l0 + 48
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bC == 8 {
		goto r
	}
	Q = n
s:
	aN = 1
	if Q != 0 {
		goto t
	}
	g = 18
	h = aN
	i = q
	j = w
	k = 9
b:
	m.StepsLeft = b - 1
	Fn673(m, k, h, i, g, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	a8 = W + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	E = *(*int32)(unsafe.Add(a, uint32(b9-40)))
	if uint32(l2) <= 1 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	ba = Fn5024(m, a8, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn18585(m, ba)
	a = m.M
	b = m.StepsLeft
	o = q
	u = ba
	Y = cd
w:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto x
	}
	switch bb - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
	}
	if bb <= 0 {
		goto D
	}
	bc = 13582884
E:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = ck
c:
	switch l2 - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < aw {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB+aw <= o {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = f + ay
	if base.B2i32(f < 0)^base.B2i32(az < ay) != 0 {
		goto I
	}
	aA = az
J:
	if f < aA {
		goto K
	}
	bv = f
L:
	aB = e + ax
	if base.B2i32(e < 0)^base.B2i32(aB < ax) != 0 {
		goto M
	}
	aC = aB
N:
	if e < aC {
		goto O
	}
	bw = e
P:
	aD = e
	L = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == bw-e {
		goto e
	}
	N = f
	aE = (o - aw) * (ax * ay)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != bv {
		goto S
	}
	by = 1
	aD = aD + by
	L = L + by
	goto Q
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = b8
	goto k
q:
	aF = 6
	m.StepsLeft = b - 1
	Fn672(m, aF, aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		g = 0
		h = q
		i = q
		j = q
		k = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	U = l0 + 96
	a1 = 4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bX == a1 {
		goto U
	}
	m.StepsLeft = b - 1
	bZ = Fn697(m, U, d+8, 4)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto m
	}
	a2 = 0
	g = a2
	h = a1
	i = a2
	j = U
	k = 9
	goto b
V:
	bV = *(*int32)(unsafe.Add(a, _consts[57]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	g = 0
	h = aY
	i = bW + 16
	j = r
	k = 7
	goto b
t:
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g = 0
	h = aN
	i = bU + 16
	j = w
	k = 3
	goto b
f:
	r = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 8 {
		goto W
	}
	aX = aO
X:
	if aX&255 == 4 {
		goto Y
	}
	aY = 2
	m.StepsLeft = b - 1
	bO = Fn697(m, r, d, aY)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto V
	}
Z:
	D = 0
n:
	T = l0 + 80
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bQ == 4 {
		goto aa
	}
	aZ = 3
	m.StepsLeft = b - 1
	bS = Fn697(m, T, d+12, aZ)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto l
	}
	a0 = 0
	g = a0
	h = aZ
	i = a0
	j = T
	k = 9
	goto b
r:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if x == n {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bE&1 != 0 {
		goto ab
	}
	aK = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = base.B2i32(y == n)
	if y == n {
		z = aL
		goto g
	}
	if y != 0 {
		aK = y
		goto ac
	}
	z = aL
g:
	aM = z
ad:
	if aM != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = bH
	goto s
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aG == 0 {
		goto ae
	}
	aH = aG + 1
	O = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = aH - 1
	aI = 0
	aJ = base.B2i32(P != aI)
	if P == aI {
		z = aJ
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+O)))
	if bG != n {
		aH = P
		O = O + 4
		goto af
	}
	z = aJ
	goto g
ae:
	aM = 0
	goto ad
W:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	if A == s {
		D = aP
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bI&1 != 0 {
		goto ag
	}
	aU = A
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = base.B2i32(B == s)
	if B == s {
		C = aV
		goto h
	}
	if B != 0 {
		aU = B
		goto ah
	}
	C = aV
h:
	aW = C
ai:
	if aW != 0 {
		goto aj
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aX = bM
	goto X
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aQ == 0 {
		goto ak
	}
	aR = aQ + 1
	R = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aR - 1
	aS = 0
	aT = base.B2i32(S != aS)
	if S == aS {
		C = aT
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+288))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+R)))
	if bK != s {
		aR = S
		R = R + 4
		goto al
	}
	C = aT
	goto h
ak:
	aW = 0
	goto ai
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	D = bL
	goto n
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	goto Z
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR
	goto l
m:
	V = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b1 == 6 {
		goto am
	}
	a3 = 5
	m.StepsLeft = b - 1
	a4 = Fn690(m, V, a3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if a4 != 0 {
		W = a4
		goto o
	}
	g = 4
	h = a3
	i = 0
	j = V
	k = 9
	goto b
U:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bY
	goto m
o:
	X = l0 + 128
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b4 == 4 {
		goto an
	}
	a6 = 6
	m.StepsLeft = b - 1
	b5 = Fn697(m, X, d+4, a6)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto T
	}
	a7 = 0
	g = a7
	h = a6
	i = a7
	j = X
	k = 9
	goto b
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = b2
	goto o
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	t = a5
	goto k
v:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = 0
	o = ca
	u = a9
	Y = a9
	goto w
x:
	ce = *(*int32)(unsafe.Add(a, uint32(D-8)))
	c = ce
	goto c
C:
	cj = *(*int32)(unsafe.Add(a, _consts[58]))
	c = cj
	goto c
B:
	ci = *(*int32)(unsafe.Add(a, _consts[59]))
	c = ci
	goto c
A:
	ch = *(*int32)(unsafe.Add(a, _consts[60]))
	c = ch
	goto c
z:
	cg = *(*int32)(unsafe.Add(a, _consts[61]))
	c = cg
	goto c
y:
	cf = *(*int32)(unsafe.Add(a, _consts[62]))
	c = cf
	goto c
D:
	bc = 13472164
	goto E
d:
	if u != 0 {
		goto ao
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto u
H:
	an = Y
	ao = u
	l = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq < ap {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw+ap <= aq {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = l - ar
	if bp < l {
		goto aq
	}
	bq = l
ar:
	if l < ar|-2147483648 {
		goto as
	}
	br = bq
at:
	at = f + as
	if base.B2i32(f < 0)^base.B2i32(at < as) != 0 {
		goto au
	}
	au = at
av:
	if f < au {
		goto aw
	}
	bs = f
ax:
	av = l
	K = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == l-br {
		goto i
	}
	v = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v+(f-bs) != 0 {
		goto aA
	}
	bt = 1
	av = av - bt
	K = K + bt
	goto ay
G:
	ab = Y
	ac = u
	p = f
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad < ae {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr+ae <= ad {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = p + ag
	if base.B2i32(p < 0)^base.B2i32(ah < ag) != 0 {
		goto aC
	}
	ai = ah
aD:
	if p < ai {
		goto aE
	}
	bk = p
aF:
	aj = e + af
	if base.B2i32(e < 0)^base.B2i32(aj < af) != 0 {
		goto aG
	}
	ak = aj
aH:
	if e < ak {
		goto aI
	}
	bl = e
aJ:
	al = e
	I = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == bl-e {
		goto j
	}
	J = p
	am = (ad - ae) * (af * ag)
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bk {
		goto aM
	}
	bn = 1
	al = al + bn
	I = I + bn
	goto aK
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < Z {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl+Z <= o {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = bd
	bg = be
	aa = 0
	F = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= e-bf {
		goto d
	}
	G = 0
	H = bg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = G + f
	if !(bh < H+f) {
		bj = 1
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		bf = cq
		bg = H
		aa = aa + bj
		F = F - bj
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+bd*(be*(o-Z))+cn*G+aa))))
	if co != 0 {
		goto aP
	}
	bi = H
aQ:
	G = G + 1
	H = bi
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn14469(m, E, bh, F, t)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = cp
	goto aQ
aR:
	bo = 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = ab - bo
	ac = ac + bo
	p = cv + p
	goto aB
j:
	goto aR
aC:
	ai = ah>>31 ^ -2147483648
	goto aD
aE:
	bk = ai
	goto aF
aG:
	ak = aj>>31 ^ -2147483648
	goto aH
aI:
	bl = ak
	goto aJ
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cs+I*ct+am))))
	if cu != 0 {
		goto aS
	}
aT:
	bm = 1
	J = J + bm
	am = am + bm
	goto aL
aS:
	m.StepsLeft = b - 1
	Fn14469(m, E, J, al, t)
	a = m.M
	b = m.StepsLeft
	goto aT
i:
	bu = 1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = an - bu
	ao = ao + bu
	l = l - cA
	goto ap
aq:
	bq = bp
	goto ar
as:
	br = -2147483648
	goto at
au:
	au = at>>31 ^ -2147483648
	goto av
aw:
	bs = au
	goto ax
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+(aq-ap)*(ar*as)+cy*v+K))))
	if cz != 0 {
		goto aU
	}
aV:
	v = v + 1
	goto az
aU:
	m.StepsLeft = b - 1
	Fn14469(m, E, v+f, av, t)
	a = m.M
	b = m.StepsLeft
	goto aV
e:
	goto d
I:
	aA = az>>31 ^ -2147483648
	goto J
K:
	bv = aA
	goto L
M:
	aC = aB>>31 ^ -2147483648
	goto N
O:
	bw = aC
	goto P
S:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cC+L*cD+aE))))
	if cE != 0 {
		goto aW
	}
aX:
	bx = 1
	N = N + bx
	aE = aE + bx
	goto R
aW:
	m.StepsLeft = b - 1
	Fn14469(m, E, N, aD, t)
	a = m.M
	b = m.StepsLeft
	goto aX
ao:
	m.StepsLeft = b - 1
	Fn4966(m, u)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn15202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, ba, bb, O, P, w, n, o, Q, R, S, T, U, V, x, bc int32
	var bd, W, X, be, d, i, Y, y, e, p, j, z, Z, aa, bf, bg int32
	var ab, bh, ac, bi, k, bj, bk, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var bl, am, an, bm, ao, A, ap, aq, ar, as, at, au, av, aw, ax, B int32
	var C, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, D, E, aO, g, f, b, F, l, bn, aP, aQ, aR, bo, G, H int32
	var h, I, aS, aT, aU, q, aV, aW, J, aX, aY, bp, K, L, r, s int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, bq, t, u, v, br, a9 int32
	_ = bk
	N = 0
	ba = base.I32_div_u_s(l1<<2+8, int32(3))
	bb = base.I32_div_u_s(l1+44, int32(45))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 0 {
		goto h
	}
	P = 21
i:
	w = ba + bb<<1 + P + 4
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(n-o) < uint32(w) {
		goto j
	}
	d = o
	i = O
	Y = n
k:
	y = int32(uint32(i) >> 16)
	e = int32(uint32(i)>>8) & 255
	p = int32(uint32(i)>>1) & 127
	if i == 0 {
		goto l
	}
	ac = 0
	if base.B2i32(l3 == ac)|(l1|p|e) == ac {
		goto m
	}
	k = 2
	bj = base.I32_div_u_s(p<<(uint(k)%32), int32(3))
	bk = base.B2i32(e == k)
	if e == k {
		goto n
	}
	ad = -2
o:
	if e != 0 {
		goto p
	}
	ae = 0
q:
	af = 1
	if e == k {
		goto r
	}
	ag = 2
s:
	if e != 0 {
		goto t
	}
	ah = 0
u:
	ai = l1 + p + ah
	if 45 <= uint32(ai) {
		goto v
	}
	aj = ai + 32
w:
	*(*uint8)(unsafe.Add(a, uint32(d-bj+ae-af))) = uint8(aj)
	if e == 0 {
		au = d
		goto b
	}
	if e == k {
		goto x
	}
	am = 0
	if l1 == am {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = l0 + 4
	A = bm
	ap = l1 - 1
z:
	aq = A & 63
	if aq != 0 {
		goto A
	}
	ar = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ar)
	as = int32(uint32(A)>>6)&3 | y<<2
	if as != 0 {
		goto C
	}
	at = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	aG = ao
	aH = ap
	aI = am
	aJ = 0
	aK = d + 2
E:
	aL = aG
	aM = aH
	aN = aK
	D = aI
	E = aJ
	aO = 1
F:
	g = aL
	f = aM
	b = aN
	F = aO
	l = p
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 0 {
		goto G
	}
	if f != 0 {
		goto H
	}
	a8 = 0
	if base.B2i32(l3 == a8)|base.B2i32(l == a8) != 0 {
		t = b
		u = D
		v = E
		goto a
	}
	bq = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bq)
	t = b + 1
	u = D
	v = E
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = br&a9 | (v<<16&16711680 | (u<<8 | l<<(uint(a9)%32)))
	m.StepsLeft = c
	return
d:
	az = C & 63
	if az != 0 {
		goto I
	}
	aA = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aA)
	aB = int32(uint32(C)>>6)&3 | B<<2&60
	if aB != 0 {
		goto K
	}
	aC = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aC)
	aD = 4
	aE = int32(uint32(B)>>(uint(aD)%32))&15 | y<<(uint(aD)%32)
	if aE != 0 {
		goto M
	}
	aF = 96
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	aG = ax
	aH = ay
	aI = ak
	aJ = 0
	aK = d + 3
	goto E
e:
	ax = av
	B = aw
	C = N
	ay = 0
	goto d
b:
	aL = l0
	aM = l1
	aN = au
	D = e
	E = y
	aO = 0
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.StepsLeft = c
	return
h:
	P = N
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	S = n - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(w) < uint32(T) {
		goto P
	}
	U = w
Q:
	V = U + S
	m.StepsLeft = c - 1
	x = Fn5031(m, Q, R, V, 17)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto R
	}
	if x == 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	W = 16
	X = x + W
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = X + (o - bd) - W
	i = be
	Y = X + V
	goto k
P:
	U = T
	goto Q
R:
	m.StepsLeft = c
	return
l:
	j = 0
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = d + j
	if j != 20 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))))
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bh)
		j = j + 1
		goto S
	}
	Z = 45
	if uint32(Z) <= uint32(l1) {
		goto T
	}
	aa = l1
U:
	bf = aa + 32
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg | ab
	au = z + ab
	goto b
T:
	aa = Z
	goto U
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi - 1
	m.StepsLeft = c
	return
n:
	ad = -1
	goto o
p:
	ae = ad
	goto q
r:
	ag = af
	goto s
t:
	ah = ag
	goto u
v:
	aj = 77
	goto w
x:
	ak = 0
	if l1 == ak {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 1 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = l0 + 8
	B = al
	C = bl
	ay = l1 - 2
	goto d
V:
	av = l0
	aw = 0
	goto e
W:
	av = l0 + 4
	aw = al
	goto e
y:
	an = 0
	ao = l0
	A = an
	ap = an
	goto z
A:
	ar = aq + 32
	goto B
C:
	at = as + 32
	goto D
I:
	aA = az + 32
	goto J
K:
	aC = aB + 32
	goto L
M:
	aF = aE + 32
	goto N
G:
	if uint32(l) < 42 {
		goto X
	}
	bn = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bn)
	aP = 0
	if l3 != 0 {
		goto Y
	}
Z:
	aQ = 45
	if uint32(aQ) <= uint32(f) {
		goto aa
	}
	aR = f
ab:
	bo = aR + 32
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bo)
	G = b + 2
	H = aP
f:
	b = G
	F = 0
	l = H
	goto c
X:
	G = b
	H = l + 3
	goto f
ac:
	G = b + 1
	H = aP
	goto f
Y:
	if f == 0 {
		goto ac
	}
	goto Z
aa:
	aR = aQ
	goto ab
H:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 1 {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == 2 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = g + 12
	L = f - 3
	r = bp
	s = q
g:
	aZ = r & 63
	if aZ != 0 {
		goto af
	}
	a0 = 96
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a0)
	a1 = int32(uint32(h)>>2) & 63
	if a1 != 0 {
		goto ah
	}
	a2 = 96
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	a3 = int32(uint32(r)>>6)&3 | s<<2&60
	if a3 != 0 {
		goto aj
	}
	a4 = 96
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a4)
	a5 = 4
	a6 = int32(uint32(s)>>(uint(a5)%32))&15 | h<<(uint(a5)%32)&48
	if a6 != 0 {
		goto al
	}
	a7 = 96
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
	g = K
	f = L
	b = b + 4
	F = 1
	goto c
ad:
	I = 0
	if l3 != 0 {
		K = g + 4
		L = I
		r = I
		s = I
		goto g
	}
	aS = 2
	aT = int32(uint32(h)>>(uint(aS)%32)) & 63
	if aT != 0 {
		goto an
	}
	aU = 96
ao:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	t = b + 1
	u = aS
	v = h & 3
	goto a
an:
	aU = aT + 32
	goto ao
ae:
	if l3 != 0 {
		goto ap
	}
	aV = int32(uint32(h)>>2) & 63
	if aV != 0 {
		goto aq
	}
	aW = 96
ar:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	J = 4
	aX = int32(uint32(q)>>(uint(J)%32))&15 | h<<(uint(J)%32)&48
	if aX != 0 {
		goto as
	}
	aY = 96
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	t = b + 2
	u = J
	v = q & 15
	goto a
ap:
	K = g + 8
	L = 0
	r = 0
	s = q
	goto g
aq:
	aW = aV + 32
	goto ar
as:
	aY = aX + 32
	goto at
af:
	a0 = aZ + 32
	goto ag
ah:
	a2 = a1 + 32
	goto ai
aj:
	a4 = a3 + 32
	goto ak
al:
	a7 = a6 + 32
	goto am
}
func Fn15248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, e, A, B, C, D, E, F, l, f, G int32
	var H, I, J, K, n, o, L, N, p, q, d, r, s, t, u, O int32
	var v, w, x, P, y, z, c int32
	b = 0
	g = 92
	if base.B2i32(base.B2i32(l4&1 == b)|(base.B2i32(l0 == g)|base.B2i32(l0 == 39)|(base.B2i32(l0 == 34)|base.B2i32(uint32(g) < uint32(l0-33)))) == b)|(base.B2i32(base.B2i32(l4&2 == b)|base.B2i32(25 < uint32(l0&-33-65)) == b)|base.B2i32(base.B2i32(l4&4 == b)|base.B2i32(9 < uint32(l0-48)) == b)) == b {
		goto j
	}
	return l0 + 65248
k:
	return l0 - 65248
j:
	h = 0
	if base.B2i32(l4&8 == h)|base.B2i32(l0 != 32) == h {
		goto l
	}
	if l4&48 == 0 {
		goto b
	}
	i = l0 - 65377
	j = base.B2i32(62 < uint32(i))
	k = 65552
	if j|base.B2i32(l4&k != k) == 0 {
		goto m
	}
	l = 65568
	if j|base.B2i32(l4&l != l) == 0 {
		goto n
	}
	n = base.B2i32(62 < uint32(i))
	o = 0
	if n|base.B2i32(l4&16 == o) == o {
		goto o
	}
	if n|base.B2i32(l4&32 == 0) != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))))
	return N | 12288
l:
	return 12288
b:
	if l4&64 == 0 {
		goto c
	}
	if l0 != 34 {
		goto p
	}
	return 8221
m:
	e = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto d
	}
	if l1 == 65438 {
		goto q
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(D)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
		return E + 12290
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	return F | 12288
q:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) == 0 {
		goto r
	}
	if e != 19 {
		goto d
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	return 12532
r:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	return B + 12289
n:
	f = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto e
	}
	if l1 == 65438 {
		goto s
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
		J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
		return J + 12290
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
	return K | 12288
s:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
	return H + 12289
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	return L | 12288
a:
	return c
t:
	c = 34
	goto a
f:
	return 126
g:
	return 65507
c:
	if l4&3840 == 0 {
		goto h
	}
	q = l4 & 256
	d = 0
	if base.B2i32(base.B2i32(q == d)|(base.B2i32(l0 == 65340)|base.B2i32(l0 == 65287)|(base.B2i32(l0 == 65282)|base.B2i32(92 < uint32(l0-65281)))) == d)|(base.B2i32(base.B2i32(l4&512 == d)|base.B2i32(25 < uint32(l0-65345))&base.B2i32(26 <= uint32(l0-65313)) == d)|base.B2i32(base.B2i32(l4&1024 == d)|base.B2i32(9 < uint32(l0-65296)) == d)) != 0 {
		goto k
	}
	r = 0
	if base.B2i32(l4&2048 == r)|base.B2i32(l0 != 12288) == r {
		goto u
	}
	if base.B2i32(q == 0)|base.B2i32(l0 != 8722) != 0 {
		goto h
	}
	return 45
p:
	if l0 == 8254 {
		goto g
	}
	p = 65509
	if l0 == 92 {
		c = p
		goto a
	}
	if l0 == 126 {
		goto g
	}
	if l0 == 165 {
		c = p
		goto a
	}
	if l0 != 39 {
		goto c
	}
	return 8217
h:
	if l4&12288 == 0 {
		goto v
	}
	s = 0
	if base.B2i32(l4&4096 == s)|base.B2i32(83 < uint32(l0-12449)) == s {
		goto w
	}
	v = 0
	if base.B2i32(l4&8192 == v)|base.B2i32(82 < uint32(l0-12353)) == v {
		goto x
	}
	switch l0 - 12289 {
	case 0:
		c = 65380
		goto a
	case 1:
		goto y
	default:
	}
	switch l0 - 12300 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	switch l0 - 12443 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch l0 - 12539 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
v:
	if l4&32896 == 0 {
		goto i
	}
	y = 0
	if base.B2i32(l4&128 == y)|base.B2i32(1 < uint32(l0-12445))&base.B2i32(83 <= uint32(l0-12353)) == y {
		goto F
	}
	if base.B2i32(l4&32768 == 0)|base.B2i32(1 < uint32(l0-12541))&base.B2i32(83 <= uint32(l0-12449)) != 0 {
		goto i
	}
	return l0 - 96
u:
	return 32
w:
	t = l0 << 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[68]))))
	if u != 0 {
		goto G
	}
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))))
	return O | 65280
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u | 65280
	goto H
x:
	w = l0 << 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))))
	if x != 0 {
		goto I
	}
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[71]))))
	return P | 65280
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x | 65280
	goto J
D:
	return 65381
E:
	return 65392
C:
	return 65439
B:
	return 65438
A:
	return 65379
z:
	return 65378
y:
	return 65377
i:
	if l4&16384 == 0 {
		goto K
	}
	z = 92
	switch l0 - 65507 {
	case 0:
		goto f
	case 1:
		goto L
	case 2:
		c = z
		goto a
	default:
	}
	if l0 == 8254 {
		goto f
	}
	if l0 == 65340 {
		c = z
		goto a
	}
L:
	switch l0&-2 - 8216 {
	case 0:
		c = 39
		goto a
	default:
	case 4:
		goto t
	}
K:
	return l0
F:
	return l0 + 96
}
func Fn15315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var y, c, z, A, B, C, k, f, a, l, D, h, o, E, F, G int32
	var p, q, r, H, e, g, i, I, J, K, L, N, O, P, s, Q int32
	var R, t, S, T, U, u, V, v, W, X, w, Y, Z, aa, ab, j int32
	var ac, ad, n, ae, af, ag, x, ah, ai, aj int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	m.StepsLeft = d - 1
	B = Fn15192(m, l2, c+12, c+8, l1)
	b = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	k = l0
	f = l1 + 1
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if f != 1 {
		goto g
	}
	if l3 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ae == 0 {
		goto d
	}
	m.StepsLeft = d - 1
	af = Fn15192(m, l2, c+12, c+8, 2)
	b = m.M
	d = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ah = 32126
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(ah)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x + 2
d:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = ai
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aj
c:
	m.G0 = c + 16
	m.StepsLeft = d
	return
b:
	m.StepsLeft = d
	return
g:
	a = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a) <= 1105 {
		goto h
	}
	if uint32(a+-8192) <= 1602 {
		goto i
	}
	if uint32(a-12288) <= 981 {
		goto j
	}
	if uint32(a-19968) <= 20903 {
		goto k
	}
	if 254 < uint32(a-65280) {
		goto l
	}
	p = a & 255
	if p == 4 {
		goto m
	}
	if p == 94 {
		goto n
	}
	if uint32(a-65281) <= 92 {
		goto o
	}
	if a&65534 != 65504 {
		goto p
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[72]))))
	e = H
a:
	g = e & -32897
	i = 0
	if base.B2i32(base.B2i32(g == i)&base.B2i32(a != i) == i)&base.B2i32(8352 < uint32(g-128)) == i {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if uint32(g) <= 127 {
		goto r
	}
	if s != 1 {
		goto s
	}
	m.StepsLeft = d - 1
	Z = Fn15192(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = ab
t:
	ac = e & 127
	*(*uint8)(unsafe.Add(b, uint32(j)+1)) = uint8(ac)
	ad = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ad)
	n = j + 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
u:
	k = k + 4
	f = f - 1
	goto f
h:
	l = 0
	if a&2046 == 714 {
		e = l
		goto a
	}
	switch a - 324 {
	case 0, 4:
		e = l
		goto a
	case 1, 2, 3:
		goto v
	default:
	}
	if base.B2i32(a == 183)|base.B2i32(a == 593)|(base.B2i32(a == 609)|base.B2i32(a == 729)) != 0 {
		e = l
		goto a
	}
v:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[73]))))
	e = D
	goto a
i:
	if a == 8213 {
		goto w
	}
	h = 0
	if base.B2i32(a == 8481)|base.B2i32(a == 8457)|(base.B2i32(a == 8453)|base.B2i32(a&10223 == 8229))|(base.B2i32(a == 8214)|base.B2i32(a == 8211)|(base.B2i32(a&10235 == 8208)|base.B2i32(uint32(a-8560) < 10))) != 0 {
		e = h
		goto a
	}
	o = a & 10238
	if base.B2i32(o == 8806)|base.B2i32(uint32(a-8598) < 4) != 0 {
		e = h
		goto a
	}
	switch a - 8735 {
	case 0, 4:
		e = h
		goto a
	case 1, 2, 3:
		goto x
	default:
	}
	if base.B2i32(a == 8725)|base.B2i32(a == 8786)|base.B2i32(a == 8853) != 0 {
		e = h
		goto a
	}
x:
	if base.B2i32(a == 8895)|base.B2i32(uint32(a-9552) < 36)|(base.B2i32(a == 9737)|base.B2i32(uint32(a-9601) < 15))|(base.B2i32(o == 9660)|base.B2i32(uint32(a-9698) < 4)|base.B2i32(uint32(a-9619) < 3)) != 0 {
		e = h
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[74]))))
	e = E
	goto a
w:
	e = 41386
	goto a
j:
	if a == 12539 {
		goto y
	}
	if base.B2i32(a == 12963)|base.B2i32(13055 < uint32(a))|(base.B2i32(a == 12849)|base.B2i32(a == 12306))|(base.B2i32(a&13310 == 12294)|base.B2i32(uint32(a-12312) < 41)|(base.B2i32(uint32(a-12443) < 4)|base.B2i32(uint32(a-12540) < 3))) != 0 {
		e = 0
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[75]))))
	e = F
	goto a
y:
	e = 41380
	goto a
k:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[76]))))
	e = G
	goto a
l:
	e = 0
	goto a
m:
	e = 41447
	goto a
n:
	e = 41387
	goto a
o:
	e = a - 23392
	goto a
p:
	if a == 65507 {
		goto z
	}
	q = 0
A:
	if a == 65509 {
		goto B
	}
	r = q
C:
	e = r
	goto a
z:
	q = 41982
	goto A
B:
	r = 41892
	goto C
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J
	m.StepsLeft = d - 1
	Fn15439(m, a, 9946, l2)
	b = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = L
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = N
	m.StepsLeft = d - 1
	O = Fn15192(m, l2, c+12, c+8, f-2)
	b = m.M
	d = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto u
	}
	goto c
r:
	if s != 0 {
		goto D
	}
E:
	if g == 126 {
		goto F
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(g)
	n = v + 1
	goto e
D:
	m.StepsLeft = d - 1
	Q = Fn15192(m, l2, c+12, c+8, f+1)
	b = m.M
	d = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	S = 32126
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(S)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t + 2
	goto E
F:
	m.StepsLeft = d - 1
	T = Fn15192(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	V = 32382
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(V)
	n = u + 2
	goto e
s:
	m.StepsLeft = d - 1
	W = Fn15192(m, l2, c+12, c+8, f+2)
	b = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = 31614
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(Y)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	j = w + 2
	goto t
}
func Fn15323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, ac, k, N, d, l, n, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, g, u, O, p, P, v, Q int32
	var w, at, R, x, S, q, T, y, U, z, au, V, A, W, r, X int32
	var B, Y, C, av, f, e, Z, D, E, aw, h, F, j, G, s, H int32
	var ax, ay, az, i, I, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, a9, ab, K, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, c int32
	t = l0 << 1
	if uint32(l0) <= 1119 {
		k = t + 11450064
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		k = t + 11435920
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		k = t + 11421072
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	if l0 < L {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	if ac <= l0 {
		goto j
	}
	k = (l0-L)<<1 + 11502992
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		d = N
		goto d
	}
j:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		goto t
	}
	d = 8512
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l&15 != 1 {
		goto u
	}
	n = l & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto v
	}
	if l&65280 != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	g = 0
y:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto z
	}
	if l0 == 169 {
		f = g
		e = 10204
		goto e
	}
	if l0 == 174 {
		f = g
		e = 10205
		goto e
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto c
	}
	V = l0 - 983040
	A = 14
	W = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= r {
		goto E
	}
	X = r + (A - 1)
	B = int32(uint32(X) >> 1)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X&-2)+uint32(_consts[79]))))
	if V < Y {
		goto F
	}
	if uint32(V) <= uint32(Y) {
		C = B
		goto k
	}
	r = B + 1
	goto D
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
G:
	d = 8541
	goto d
H:
	d = 8514
	goto d
t:
	if l0 == 8741 {
		goto H
	}
	if l0 == 65293 {
		goto G
	}
	if l0 != 165 {
		d = 0
		goto d
	}
	d = 8559
	goto d
b:
	m.StepsLeft = b
	return c
f:
	c = 0
	goto b
h:
	G = 0
	if base.B2i32(F&base.B2i32(41376 < h) == G)&base.B2i32(G < h) == G {
		goto I
	}
	if uint32(h) <= 127 {
		ab = h
		goto l
	}
	i = h
J:
	if uint32(i-161) <= 62 {
		goto K
	}
	if 32382 < uint32(i) {
		goto f
	}
	if j&65280 != 512 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	aa = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, int32(uint32(i)>>8), a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		c = aa
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i&127, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto f
	}
	c = aa
	goto b
c:
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E&255 != D {
		h = d
		F = D
		j = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aw != 0 {
		goto f
	}
	h = d
	F = D
	j = E
	goto h
e:
	Z = base.I32_div_s(e, int32(94))
	h = Z<<8 + 8448 | (e + Z*-94 + 33) - 5632
	F = 0
	j = f
	goto h
u:
	g = l
	goto y
v:
	if o == 35 {
		f = n
		e = 9660
		goto e
	}
	if o == 48 {
		f = n
		e = 10288
		goto e
	}
	f = n
	e = o + 10101
	goto e
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 27, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 40, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 66, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto c
	}
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g | 1
	goto c
A:
	u = 112
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= p {
		goto P
	}
	P = p + (u - 1)
	v = int32(uint32(P) >> 1)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P&-2)+uint32(_consts[80]))))
	if l0 < Q {
		goto Q
	}
	if uint32(l0) <= uint32(Q) {
		w = v
		goto m
	}
	p = v + 1
	goto O
R:
	if w < 0 {
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[81]))))
	f = g
	e = at
	goto e
m:
	goto R
P:
	w = -1
	goto m
Q:
	u = v
	O = p
	goto N
B:
	R = l0 - 65536
	x = 508
	S = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = S
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= q {
		goto U
	}
	T = q + (x - 1)
	y = int32(uint32(T) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T&-2)+uint32(_consts[82]))))
	if R < U {
		goto V
	}
	if uint32(R) <= uint32(U) {
		z = y
		goto n
	}
	q = y + 1
	goto T
W:
	if z < 0 {
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[83]))))
	f = g
	e = au
	goto e
n:
	goto W
U:
	z = -1
	goto n
V:
	x = y
	S = q
	goto S
X:
	if C < 0 {
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[84]))))
	f = g
	e = av
	goto e
k:
	goto X
E:
	C = -1
	goto k
F:
	A = B
	W = r
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
i:
	m.StepsLeft = b
	return -1
l:
	if j&65280 != 0 {
		goto Z
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ab, bm)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= bo {
		goto Y
	}
	goto i
p:
	ab = 0
	goto l
I:
	s = 11553
	H = 11503456
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 11647 {
		goto ab
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ax != l0 {
		goto ac
	}
	if l0 != 0 {
		i = s
		goto J
	}
	goto p
ab:
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn15434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		goto i
	}
	goto f
ac:
	s = s + 1
	H = H + 2
	goto aa
K:
	if j&65280 != 256 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i&127, aM)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto i
	}
	goto f
ad:
	I = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 27, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = I
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 40, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		c = I
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 73, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		c = I
		goto b
	}
	goto ae
L:
	J = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, 27, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		c = J
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 36, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = J
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 66, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = J
		goto b
	}
	goto M
Z:
	K = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 27, ba)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = K
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, 40, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		c = K
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, 66, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 0 {
		c = K
		goto b
	}
	goto o
	goto o
}
func Fn15544(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, f, L, ad, bn, N, bo, bp, ae, af, bq, O, P, br, bs int32
	var ag, ah, bt, Q, bu, R, ai, aj, ak, bv, bw, s, al, z, i, A int32
	var x, bx, by, am, S, B, an, T, U, ao, ap, aq, ar, bz, as, bA int32
	var bB, bC, bD, bE, V, at, au, W, X, Y, Z, bF, e, C, D, bG int32
	var E, av, bH, aw, ax, o, bI, bJ, bK, ay, F, t, j, k, az, aa int32
	var c, aA, ab, u, y, aB, aC, aD, aE, aF, aG, G, bL, bM, bN, bO int32
	var bP, bQ, aH, ac, bR, bS, bT, bU, bV, aI, aJ, bW, bX, aK, aL, v int32
	var aM, aN, aO, aP, bY, aQ, aR, aS, bZ, aT, aU, p, g, aV, H, b0 int32
	var b1, l, aW, d, aX, aY, aZ, a0, a1, a2, b2, a3, b3, a4, a5, b4 int32
	var b5, a6, a7, w, a8, a9, ba, bb, b6, bc, bd, be, b7, bf, bg, q int32
	var h, bh, b8, I, J, bi, b9, ca, cb, bj, cc, K, bk, n, cd, ce int32
	var cf, cg, ch, bl int32
	var ci int64
	r = 0
	bm = m.G0
	f = bm - 848
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-4) <= 4294967292 {
		goto C
	}
	N = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto D
	}
	ae = 1
	m.StepsLeft = b - 1
	af = Fn690(m, N, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if af == 0 {
		at = N
		au = ae
		goto l
	}
	O = af
E:
	if L == 1 {
		goto F
	}
	P = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 6 {
		goto G
	}
	ag = 2
	m.StepsLeft = b - 1
	ah = Fn690(m, P, ag)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if ah == 0 {
		at = P
		au = ag
		goto l
	}
	Q = ah
H:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if L != 3 {
		s = r
		goto h
	}
	R = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	s = bw
h:
	al = Q + 16
	z = al
	i = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(al+bu) {
		goto K
	}
	am = i & int32(uint32(i)>>8) & 255
	if am != 0 {
		goto L
	}
	as = 48
	if i&as == as {
		goto M
	}
	if i&8192 != 0 {
		goto N
	}
	if i&4096 == 0 {
		e = i
		C = s
		goto g
	}
	if i&128 != 0 {
		goto O
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489289, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
d:
	m.G0 = f + 848
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn15492(m, C, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = O + 16
	E = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	ci = *(*int64)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	av = Fn5014(m, E+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_rotl(ci, int64(32))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = av
	aw = av + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = E + aw
	ax = E
	o = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		goto Q
	}
	K = f + 40
	bk = 0
	n = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd - n - 16
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(bk)
	if D != 12087632 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cf == 4 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cg | 512
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ch&64 != 0 {
		goto R
	}
	bl = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	goto d
i:
	m.StepsLeft = b - 1
	Fn673(m, W, Y, 0, Z, X)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	goto d
C:
	ad = 1
	m.StepsLeft = b - 1
	Fn672(m, ad, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn == 0 {
		W = ad
		X = r
		Y = r
		Z = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
l:
	W = 9
	X = at
	Y = au
	Z = 4
	goto i
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bp
	goto E
F:
	e = 65552
	C = r
	goto g
G:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bs
	goto H
I:
	if ai == 1 {
		s = r
		goto h
	}
	aj = 3
	m.StepsLeft = b - 1
	ak = Fn690(m, R, aj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if ak != 0 {
		s = ak
		goto h
	}
	W = 9
	X = R
	Y = aj
	Z = 5
	goto i
j:
	z = z + 1
	i = V | i
	goto J
T:
	V = 1792
	goto j
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 65 {
		V = 7
		goto j
	}
	if A == 97 {
		goto T
	}
	x = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 17 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn680(m, 2, 8928654, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto d
W:
	V = int32(1) << (uint(x) % 32)
	goto j
V:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[86]))))
	if A == bx {
		goto W
	}
	x = x + 1
	goto U
L:
	S = am
	B = 13584480
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&1 == 0 {
		goto Y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch U - 78 {
	case 0, 4:
		goto Z
	default:
		ap = U
	}
aa:
	switch T - 110 {
	case 0, 4:
		goto ab
	default:
		ar = T
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_extend8_s(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_extend8_s(ap)
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489359, f+16)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto d
Y:
	an = 1
	S = int32(uint32(S) >> (uint(an) % 32))
	B = B + an
	goto X
Z:
	if i&1 != 0 {
		goto ad
	}
	ao = U
ae:
	ap = ao
	goto aa
ad:
	ao = 65
	goto ae
ab:
	if i&256 != 0 {
		goto af
	}
	aq = T
ag:
	ar = aq
	goto ac
af:
	aq = 97
	goto ag
M:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489396, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	goto d
N:
	if i&128 != 0 {
		goto ah
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489324, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto d
ah:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489466, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	goto d
O:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8489431, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	goto d
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f+72, f+68, f+592+o<<2, 64-o, f+76)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	ay = bJ + o
	if ay != 0 {
		goto ai
	}
	bj = o
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ax = cc
	o = bj
	goto P
ai:
	F = ay - 1
	t = 0
	j = f + 80
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(t) {
		goto ak
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(k)
	az = f + 592
	aa = 2
	c = *(*int32)(unsafe.Add(a, uint32(az+t<<(uint(aa)%32))))
	aA = 1
	ab = t + aA
	u = *(*int32)(unsafe.Add(a, uint32(az+ab<<(uint(aa)%32))))
	y = f + 35
	aB = f + 36
	aC = 92
	if base.B2i32(base.B2i32(e&aA == k)|(base.B2i32(c == aC)|base.B2i32(c == 39)|(base.B2i32(c == 34)|base.B2i32(uint32(aC) < uint32(c-33)))) == k)|(base.B2i32(base.B2i32(e&aa == k)|base.B2i32(25 < uint32(c&-33-65)) == k)|base.B2i32(base.B2i32(e&4 == k)|base.B2i32(9 < uint32(c-48)) == k)) == k {
		goto al
	}
	g = c + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	aV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aV != 0 {
		goto am
	}
	H = j + 4
an:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if b0 != 1 {
		goto ao
	}
	if ab != F {
		goto ap
	}
	I = H
	J = 0
k:
	bi = f + 80
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32, int32, int32))(m, bi, (I-bi)>>2, f+40, base.B2i32(b9 == 0))
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bj = J
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if b1 == 0 {
		goto aq
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+592+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = b8
	I = j
	J = 1
	goto k
ar:
	g = c - 65248
	goto a
al:
	aD = 0
	if base.B2i32(e&8 == aD)|base.B2i32(c != 32) == aD {
		goto as
	}
	if e&48 == 0 {
		goto o
	}
	aE = c - 65377
	aF = base.B2i32(62 < uint32(aE))
	aG = 65552
	if aF|base.B2i32(e&aG != aG) == 0 {
		goto at
	}
	aH = 65568
	if aF|base.B2i32(e&aH != aH) == 0 {
		goto au
	}
	aI = base.B2i32(62 < uint32(aE))
	aJ = 0
	if aI|base.B2i32(e&16 == aJ) == aJ {
		goto av
	}
	if aI|base.B2i32(e&32 == 0) != 0 {
		goto o
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	g = bX | 12288
	goto a
as:
	g = 12288
	goto a
o:
	if e&64 == 0 {
		goto p
	}
	if c != 34 {
		goto aw
	}
	g = 8221
	goto a
at:
	G = c - 65376
	if 62 < uint32(u-65377) {
		goto q
	}
	if u == 65438 {
		goto ax
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bO = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))))
		g = bP + 12290
		goto a
	}
q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))))
	g = bQ | 12288
	goto a
ax:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) == 0 {
		goto ay
	}
	if G != 19 {
		goto q
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bN)
	g = 12532
	goto a
ay:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))))
	g = bM + 12289
	goto a
au:
	ac = c - 65376
	if 62 < uint32(u-65377) {
		goto r
	}
	if u == 65438 {
		goto az
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bT = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bT)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[66]))))
		g = bU + 12290
		goto a
	}
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[66]))))
	g = bV | 12288
	goto a
az:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) != 0 {
		goto r
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[66]))))
	g = bS + 12289
	goto a
av:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	g = bW | 12288
	goto a
e:
	g = p
	goto a
aA:
	p = 34
	goto e
s:
	g = 126
	goto a
t:
	g = 65507
	goto a
p:
	if e&3840 == 0 {
		goto u
	}
	aL = e & 256
	v = 0
	if base.B2i32(base.B2i32(aL == v)|(base.B2i32(c == 65340)|base.B2i32(c == 65287)|(base.B2i32(c == 65282)|base.B2i32(92 < uint32(c-65281)))) == v)|(base.B2i32(base.B2i32(e&512 == v)|base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == v)|base.B2i32(base.B2i32(e&1024 == v)|base.B2i32(9 < uint32(c-65296)) == v)) != 0 {
		goto ar
	}
	aM = 0
	if base.B2i32(e&2048 == aM)|base.B2i32(c != 12288) == aM {
		goto aB
	}
	if base.B2i32(aL == 0)|base.B2i32(c != 8722) != 0 {
		goto u
	}
	g = 45
	goto a
aw:
	if c == 8254 {
		goto t
	}
	aK = 65509
	if c == 92 {
		p = aK
		goto e
	}
	if c == 126 {
		goto t
	}
	if c == 165 {
		p = aK
		goto e
	}
	if c != 39 {
		goto p
	}
	g = 8217
	goto a
u:
	if e&12288 == 0 {
		goto aC
	}
	aN = 0
	if base.B2i32(e&4096 == aN)|base.B2i32(83 < uint32(c-12449)) == aN {
		goto aD
	}
	aQ = 0
	if base.B2i32(e&8192 == aQ)|base.B2i32(82 < uint32(c-12353)) == aQ {
		goto aE
	}
	switch c - 12289 {
	case 0:
		p = 65380
		goto e
	case 1:
		goto aF
	default:
	}
	switch c - 12300 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	switch c - 12443 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	switch c - 12539 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
aC:
	if e&32896 == 0 {
		goto v
	}
	aT = 0
	if base.B2i32(e&128 == aT)|base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) == aT {
		goto aM
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto v
	}
	g = c - 96
	goto a
aB:
	g = 32
	goto a
aD:
	aO = c << 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[68]))))
	if aP != 0 {
		goto aN
	}
aO:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[69]))))
	g = bY | 65280
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aP | 65280
	goto aO
aE:
	aR = c << 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[70]))))
	if aS != 0 {
		goto aP
	}
aQ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[71]))))
	g = bZ | 65280
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS | 65280
	goto aQ
aK:
	g = 65381
	goto a
aL:
	g = 65392
	goto a
aJ:
	g = 65439
	goto a
aI:
	g = 65438
	goto a
aH:
	g = 65379
	goto a
aG:
	g = 65378
	goto a
aF:
	g = 65377
	goto a
v:
	if e&16384 == 0 {
		goto aR
	}
	aU = 92
	switch c - 65507 {
	case 0:
		goto s
	case 1:
		goto aS
	case 2:
		p = aU
		goto e
	default:
	}
	if c == 8254 {
		goto s
	}
	if c == 65340 {
		p = aU
		goto e
	}
aS:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto e
	default:
	case 4:
		goto aA
	}
aR:
	g = c
	goto a
aM:
	g = c + 96
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	H = j + 8
	goto an
ao:
	t = ab
	j = H
	goto n
ap:
	t = t + 2
	j = H
	goto n
aq:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	aW = 2
	d = *(*int32)(unsafe.Add(a, uint32(f+592+F<<(uint(aW)%32))))
	aX = f + 36
	aY = 92
	if base.B2i32(base.B2i32(e&1 == l)|(base.B2i32(d == aY)|base.B2i32(d == 39)|(base.B2i32(d == 34)|base.B2i32(uint32(aY) < uint32(d-33)))) == l)|(base.B2i32(base.B2i32(e&aW == l)|base.B2i32(25 < uint32(d&-33-65)) == l)|base.B2i32(base.B2i32(e&4 == l)|base.B2i32(9 < uint32(d-48)) == l)) == l {
		goto aT
	}
	h = d + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bh == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	I = j + 8
	J = o
	goto k
aV:
	h = d - 65248
	goto b
aT:
	aZ = 0
	if base.B2i32(e&8 == aZ)|base.B2i32(d != 32) == aZ {
		goto aW
	}
	if e&48 == 0 {
		goto w
	}
	a0 = d - 65377
	a1 = base.B2i32(62 < uint32(a0))
	a2 = 65552
	if a1|base.B2i32(e&a2 != a2) == 0 {
		goto aX
	}
	a3 = 65568
	if a1|base.B2i32(e&a3 != a3) == 0 {
		goto aY
	}
	a4 = base.B2i32(62 < uint32(a0))
	a5 = 0
	if a4|base.B2i32(e&16 == a5) == a5 {
		goto aZ
	}
	if a4|base.B2i32(e&32 == 0) != 0 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))))
	h = b5 | 12288
	goto b
aW:
	h = 12288
	goto b
w:
	if e&64 == 0 {
		goto x
	}
	if d != 34 {
		goto a0
	}
	h = 8221
	goto b
aX:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[65]))))
	h = b2 | 12288
	goto b
aY:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[66]))))
	h = b3 | 12288
	goto b
aZ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	h = b4 | 12288
	goto b
f:
	h = q
	goto b
a1:
	q = 34
	goto f
y:
	h = 126
	goto b
z:
	h = 65507
	goto b
x:
	if e&3840 == 0 {
		goto A
	}
	a7 = e & 256
	w = 0
	if base.B2i32(base.B2i32(a7 == w)|(base.B2i32(d == 65340)|base.B2i32(d == 65287)|(base.B2i32(d == 65282)|base.B2i32(92 < uint32(d-65281)))) == w)|(base.B2i32(base.B2i32(e&512 == w)|base.B2i32(25 < uint32(d-65345))&base.B2i32(26 <= uint32(d-65313)) == w)|base.B2i32(base.B2i32(e&1024 == w)|base.B2i32(9 < uint32(d-65296)) == w)) != 0 {
		goto aV
	}
	a8 = 0
	if base.B2i32(e&2048 == a8)|base.B2i32(d != 12288) == a8 {
		goto a2
	}
	if base.B2i32(a7 == 0)|base.B2i32(d != 8722) != 0 {
		goto A
	}
	h = 45
	goto b
a0:
	if d == 8254 {
		goto z
	}
	a6 = 65509
	if d == 92 {
		q = a6
		goto f
	}
	if d == 126 {
		goto z
	}
	if d == 165 {
		q = a6
		goto f
	}
	if d != 39 {
		goto x
	}
	h = 8217
	goto b
A:
	if e&12288 == 0 {
		goto a3
	}
	a9 = 0
	if base.B2i32(e&4096 == a9)|base.B2i32(83 < uint32(d-12449)) == a9 {
		goto a4
	}
	bc = 0
	if base.B2i32(e&8192 == bc)|base.B2i32(82 < uint32(d-12353)) == bc {
		goto a5
	}
	switch d - 12289 {
	case 0:
		q = 65380
		goto f
	case 1:
		goto a6
	default:
	}
	switch d - 12300 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	switch d - 12443 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch d - 12539 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
a3:
	if e&32896 == 0 {
		goto B
	}
	bf = 0
	if base.B2i32(e&128 == bf)|base.B2i32(1 < uint32(d-12445))&base.B2i32(83 <= uint32(d-12353)) == bf {
		goto bd
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(d-12541))&base.B2i32(83 <= uint32(d-12449)) != 0 {
		goto B
	}
	h = d - 96
	goto b
a2:
	h = 32
	goto b
a4:
	ba = d << 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[68]))))
	if bb != 0 {
		goto be
	}
bf:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[69]))))
	h = b6 | 65280
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bb | 65280
	goto bf
a5:
	bd = d << 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[70]))))
	if be != 0 {
		goto bg
	}
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[71]))))
	h = b7 | 65280
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(aX))) = be | 65280
	goto bh
bb:
	h = 65381
	goto b
bc:
	h = 65392
	goto b
ba:
	h = 65439
	goto b
a9:
	h = 65438
	goto b
a8:
	h = 65379
	goto b
a7:
	h = 65378
	goto b
a6:
	h = 65377
	goto b
B:
	if e&16384 == 0 {
		goto bi
	}
	bg = 92
	switch d - 65507 {
	case 0:
		goto y
	case 1:
		goto bj
	case 2:
		q = bg
		goto f
	default:
	}
	if d == 8254 {
		goto y
	}
	if d == 65340 {
		q = bg
		goto f
	}
bj:
	switch d&-2 - 8216 {
	case 0:
		q = 39
		goto f
	default:
	case 4:
		goto a1
	}
bi:
	h = d
	goto b
bd:
	h = d + 96
	goto b
aU:
	I = j + 4
	J = o
	goto k
R:
	bl = 6
	goto S
}
func Fn16236(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, p, q, e, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, k, d, l, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, n, o, i, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, X, Z, as, au, aJ, aL, a3, a5, bj, bl
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if j == 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	m.StepsLeft = c - 1
	Fn16241(m, j, p<<1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(r) <= uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(s) <= uint32(e) {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(e) < uint32(u) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if k != 0 {
		goto p
	}
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = c - 1
	Fn16241(m, ae, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ah) <= uint32(f) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ai) <= uint32(f) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(f) < uint32(ak) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if g == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ay) <= uint32(g) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(az) <= uint32(g) {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(g) < uint32(aB) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = c - 1
	Fn16242(m, b, aP, aQ)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(aS) <= uint32(h) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aT) <= uint32(h) {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(h) < uint32(aV) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if n != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(a9) <= uint32(l0) {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ba) <= uint32(l0) {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(l0) < uint32(bc) {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if w != 0 {
		goto v
	}
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	if y != 0 {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	goto b
v:
	m.StepsLeft = c - 1
	Fn16238(m, b, e)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
w:
	z = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 13710252
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = D - A
	E = 13710288
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = F - 1
	goto x
p:
	d = k
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	Fn16242(m, b, I, J)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(L) <= uint32(d) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(N) <= uint32(d) {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
f:
	if l != 0 {
		d = l
		goto y
	}
	goto q
m:
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	if T != 0 {
		goto A
	}
B:
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if R == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn16238(m, b, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto f
A:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 13710252
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = Y - V
	Z = 13710288
	aa = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aa - 1
	goto B
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if am != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	if ao != 0 {
		goto D
	}
E:
	aw = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	goto d
C:
	m.StepsLeft = c - 1
	Fn16238(m, b, f)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
D:
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 13710252
	at = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = at - aq
	au = 13710288
	av = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = av - 1
	goto E
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aD != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	if aF != 0 {
		goto G
	}
H:
	aN = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	goto c
F:
	m.StepsLeft = c - 1
	Fn16238(m, b, g)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
G:
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 13710252
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aK - aH
	aL = 13710288
	aM = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aM - 1
	goto H
j:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aX != 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	if aZ != 0 {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[a7].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
t:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h
	goto e
I:
	m.StepsLeft = c - 1
	Fn16238(m, b, h)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 13710252
	a4 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a4 - a1
	a5 = 13710288
	a6 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = a6 - 1
	goto K
l:
	if n != 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, _consts[87]))
	if bf != 0 {
		goto M
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c
	return
u:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	m.StepsLeft = c
	return
L:
	m.StepsLeft = c - 1
	Fn16238(m, b, l0)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = c
	return
M:
	bg = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = c - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 13710252
	bk = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = bk - bh
	bl = 13710288
	bm = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = bm - 1
	goto N
}
func Fn16511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, f, i, J, o, aG, aH, K, aI, L, aJ, aK, aL, N, aM, O int32
	var P, c, aN, z, aO, Q, aP, l, j, A, R, S, aQ, T, U, V int32
	var W, X, Y, B, Z, aR, aa, aS, C, ab, D, ac, ad, ae, af, E int32
	var ag, ah, aT, ai, aj, ak, F, v, al, w, am, aU, aV, aW, aX, an int32
	var ao, G, aY, ap, aZ, aq, a0, ar, a1, a2, a3, n, a4, p, x, a5 int32
	var a6, d, a7, a8, q, a9, as, h, ba, bb, r, at, au, av, bc, aw int32
	var bd, be, ax, bf, bg, bh, bi, ay, bj, bk, bl, g, y, az, bm, k int32
	var H, bn, bo, bp, bq, s, t, I, aA, br, bs, bt, bu, bv, e int32
	var bw, bx, by, bz, aB, u, bA, aC, bB, bC, aD, bD, bE, bF, aE, bG int64
	var bH int64
	aF = m.G0
	f = aF - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l3 != 0 {
		goto l
	}
	J = 72
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = b - 1
	K = m.T0[aH].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, f+12, 4, bw)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if K != 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m.StepsLeft = b - 1
	N = m.T0[aL].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, i, aJ, bx+4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if N != 0 {
		e = N
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aB = by + (bz + base.I64_extend_i32_u(l3<<2+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	O = 101
	P = 16711935
	c = base.I32_rotr(L, int32(24))&P | base.I32_rotr(L&P, int32(8))
	if c == 0 {
		e = O
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c == aN {
		e = O
		goto a
	}
	z = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aO) < uint32(c) {
		e = z
		goto a
	}
	if l2 == 0 {
		goto c
	}
	Q = c - 1
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aP) <= uint32(Q) {
		goto c
	}
	l = l2
	j = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(aQ) {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(j)>>3))+12)))
	if int32(uint32(aR)>>(uint(j&7)%32))&1 != 0 {
		e = z
		goto a
	}
c:
	if l3 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn16513(m, o, aB-4, f+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aa != 0 {
		e = aa
		goto a
	}
	if l4 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = ab - 200
	if D <= 0 {
		G = C
		goto i
	}
	ac = ab - 201
	ad = base.I32_div_u_s(ac, int32(200))
	ae = 3
	if ad&ae != ae {
		goto q
	}
	ak = D
	F = C
r:
	if uint32(ac) < 600 {
		G = F
		goto i
	}
	v = ak - 600
	al = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + i
	am = 600
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+400))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+200))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	an = al + aU + aV + aW + aX
	ao = 800
	if ao < v+am {
		v = v - ao
		al = an
		goto s
	}
	G = an
i:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != aY {
		e = 101
		goto a
	}
h:
	if l2 != 0 {
		goto t
	}
u:
	if c != 1 {
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+150)))
	if aq == a0 {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(aq)
j:
	ar = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	n = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a2, c, ar)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if n != 0 {
		goto v
	}
	as = ar
w:
	h = as
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	if l3 != 0 {
		goto y
	}
	if h == 0 {
		r = 1
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	r = base.B2i32(bb&8 == 0)
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(av) <= 3 {
		goto z
	}
	if r == 0 {
		goto f
	}
A:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	bc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	aw = m.T0[bc].(func(*base.Module, int32, int32, int32, int64) int32)(m, at, i, base.I32_wrap_i64(aE), aE*base.I64_extend_i32_u(c-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(be) < uint32(c) {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ax == 0 {
		s = aw
		t = h
		goto g
	}
	m.StepsLeft = b - 1
	Fn16514(m, ax, c, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	s = aw
	t = h
g:
	if t == 0 {
		e = s
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aA != 0 {
		goto D
	}
E:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if c == 1 {
		goto F
	}
G:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn16289(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	e = s
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
l:
	J = 68
	goto m
b:
	m.StepsLeft = b
	return 0
o:
	R = base.I32_div_u_s(j, A)
	S = *(*int32)(unsafe.Add(a, uint32(l+R<<2)+12))
	if S != 0 {
		l = S
		j = j - A*R
		goto n
	}
	goto c
p:
	T = l + 12
	U = base.I32_rem_u_s(j, int32(125))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if V == 0 {
		goto c
	}
	W = V
	X = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == j+1 {
		e = z
		goto a
	}
	Y = X + 1
	if Y != 125 {
		goto I
	}
	B = 0
J:
	Z = *(*int32)(unsafe.Add(a, uint32(T+B<<2)))
	if Z != 0 {
		W = Z
		X = B
		goto H
	}
	goto c
I:
	B = Y
	goto J
q:
	af = (ad + 1) & 3
	E = D
	ag = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E - 200
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E+i))))
	ai = ag + aT
	aj = af - 1
	if aj != 0 {
		af = aj
		E = ah
		ag = ai
		goto K
	}
	ak = ah
	F = ai
	goto r
t:
	m.StepsLeft = b - 1
	ap = Fn16460(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ap != 0 {
		e = ap
		goto a
	}
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		bC = *(*int64)(unsafe.Add(a, uint32(p)+16))
		aD = 1
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = bC + aD
		bD = *(*int64)(unsafe.Add(a, uint32(x)+32))
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = bD + aD
		as = x
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 == 0 {
		d = q
		goto L
	}
	bA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bA + aC
	bB = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bB + aC
	h = q
	goto x
y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ba != 0 {
		r = 1
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	r = base.B2i32(bE <= bF)
	goto e
f:
	if l3|h != 0 {
		s = 0
		t = h
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bh = bg | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	ay = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, f+8, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bl = bk & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bl)
	if ay != 0 {
		e = ay
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+28)))
	if y&17 == 0 {
		goto d
	}
	az = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(az)
	if y&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	bm = az ^ 3
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bm)
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	if H != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bn == 0 {
		goto k
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(bo)
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	if y&8 != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bp != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
d:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	t = bq
	goto g
z:
	if base.B2i32(av == 0)&r != 0 {
		goto A
	}
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	goto C
M:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = g
	goto k
D:
	base.MemoryCopy(m, I, i, aA)
	goto E
F:
	bG = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bH
	goto G
}
func Fn16576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, c, D, am, an, bB, E, F, bC, bD, bE, bF, ao, G, ap int32
	var bG, bH, bI, aq, bJ, bK, bL, bM, ar, as, bN, H, I, at, bO, bP int32
	var bQ, J, au, av, K, L, aw, n, N, ax, bR, bS, bT, r, ay, bU int32
	var O, e, bV, az, aA, bW, aB, P, aC, bX, Q, bY, aD, aE, aF, aG int32
	var aH, aI, o, aJ, R, S, aK, aL, T, bZ, aM, s, t, U, V, aN int32
	var b0, g, aO, W, aP, b1, X, b2, aQ, aR, aS, aT, aU, aV, p, aW int32
	var Y, Z, aX, y, aY, aa, aZ, b3, q, a0, a1, ab, b4, a2, b5, d int32
	var f, a3, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a4, cg, a5, ch int32
	var ci, cj, ck, a6, a7, a8, cl, ac, cm, cn, ad, ae, co, cp, a9, cq int32
	var cr, ba, cs, u, ct, bb, bc, i, h, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, bd, cE, z, A, be, bf, af, bg, bh, cF, cG, j, cH int32
	var bi, ag, B, v, bj, w, bk, ah, bl, bm, bn, bo, bp, cI, k, bq int64
	var C, br, ai, bs, bt, bu, bv, bw, cJ, l, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aj int64
	var bx, ak, al, by, bz int64
	_, _ = cy, cA
	x = 0
	bi = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if D == x {
		j = x
		goto c
	}
	am = 64
	if uint32(am) <= uint32(D) {
		goto o
	}
	an = D
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = bB
	ag = bi
	B = bi
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	if F != -2 {
		goto r
	}
s:
	v = int64(1)<<(uint(ag)%64) | B
j:
	bj = ag + 1
	if base.I64_extend_i32_u(an) != bj {
		E = E + 2
		ag = bj
		B = v
		goto q
	}
	if v == 0 {
		j = x
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF != 0 {
		j = x
		goto c
	}
	ao = 0
	G = ao
	ap = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bI = bH & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bI)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if aq != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bL = Fn16591(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = bL
	I = ar
	at = base.B2i32(ar == 0)
w:
	if at != 0 {
		goto x
	}
y:
	if H == 101 {
		goto z
	}
	J = H
	au = 20
	av = I
A:
	if av&255 != 0 {
		j = J
		goto c
	}
	K = J
	L = au
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		z = K
		A = aw
		goto g
	}
	n = aw
	N = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	bf = n
	af = 0
E:
	bg = 0
	if l4|base.B2i32(L < bg)|(af|base.B2i32(bf == bg)) != 0 {
		j = af
		goto c
	}
	m.StepsLeft = b - 1
	bh = Fn16374(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cG == 0 {
		K = bh
		L = -1
		goto B
	}
	j = bh
c:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cH
	m.G0 = c + 96
	m.StepsLeft = b
	return j
o:
	an = am
	goto p
r:
	if F < 0 {
		v = B
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+F*12)+10)))
	if bE&32 == 0 {
		v = B
		goto j
	}
	goto s
F:
	as = 1
	bN = aq - as
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(bN)
	H = 0
	I = ap
	at = as
	goto w
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if bK != 0 {
		goto F
	}
	goto v
a:
	m.StepsLeft = b
	return 0
x:
	if uint32(G) < 9 {
		G = G + 1
		ap = I
		goto t
	}
	goto y
z:
	m.StepsLeft = b - 1
	bO = Fn16374(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = bO
	au = -1
	av = bQ
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	if z != 101 {
		goto G
	}
	be = 0
H:
	bf = A
	af = be
	goto E
I:
	z = bd
	A = h
	goto g
d:
	cu = *(*int32)(unsafe.Add(a, _consts[87]))
	if cu != 0 {
		goto J
	}
K:
	cC = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if i|base.B2i32(h == 0) != 0 {
		z = i
		A = h
		goto g
	}
	m.StepsLeft = b - 1
	bd = Fn16373(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bd == 0 {
		n = h
		N = N + 1
		goto C
	}
	goto I
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(bZ)+8)))
	if bq == 0 {
		goto L
	}
	s = aL
	t = T
	U = 20
	V = 0
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(s) {
		goto N
	}
	g = s + e
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= aO {
		goto O
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aP = W & 255
	if 0 <= W {
		goto P
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= X {
		goto Q
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	br = base.I64_extend_i32_u(aQ) & 255
	if 0 <= aQ {
		l = br
		p = g
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ai = 255
	bs = base.I64_extend_i32_u(aR)&ai ^ (base.I64_extend_i32_u(W)&ai<<14 ^ base.I64_extend_i32_u(X)&ai<<7 ^ br<<21) ^ 270548992
	if 0 <= aR {
		l = bs
		p = g + 3
		goto e
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	bt = base.I64_extend_i32_u(aS)&255 ^ bs<<7 ^ 16384
	if 0 <= aS {
		l = bt
		p = g + 4
		goto e
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bu = base.I64_extend_i32_u(aT)&255 ^ bt<<7 ^ 16384
	if 0 <= aT {
		l = bu
		p = g + 5
		goto e
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bv = base.I64_extend_i32_u(aU)&255 ^ bu<<7 ^ 16384
	if 0 <= aU {
		l = bv
		p = g + 6
		goto e
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bw = base.I64_extend_i32_u(aV)&255 ^ bv<<7 ^ 16384
	if 0 <= aV {
		l = bw
		p = g + 7
		goto e
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	l = cJ | bw<<8 ^ 32768
	p = g + 8
e:
	if 4294967296 <= uint64(l) {
		goto R
	}
	aW = base.I32_wrap_i64(l)
S:
	Y = aW
	Z = p - g + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	aX = Z&255 + s
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(y) < 128 {
		aa = y
		aZ = aX
		goto m
	}
	aY = 1
	q = y
	a0 = aX
	a1 = aY
	ab = int32(uint32(y-12) >> (uint(aY) % 32))
T:
	b4 = base.B2i32(uint32(ab+t) <= uint32(r))
	if b4 == 0 {
		goto U
	}
	d = t + e
	f = c + 56
	switch q {
	case 0, 11:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9:
		goto ad
	case 10:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(q-12) >> (uint(ac) % 32))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q&ac<<(uint(ac)%32))+uint32(_consts[93]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cm)
b:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = cn + V
	if base.B2i32(int64(uint64(v)>>(uint(C)%64))&1 == 0)|base.B2i32(63 < uint64(C)) != 0 {
		goto h
	}
	ae = 0
	if l4 == ae {
		u = ae
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&8 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cp&8 == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(ad)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(al) < uint64(ak) {
		goto af
	}
	by = al - ak
ag:
	if uint64(by) < 3 {
		u = ae
		goto i
	}
h:
	a9 = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+U)))
	m.StepsLeft = b - 1
	ba = Fn16568(m, c+56, ad, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ba != 0 {
		i = a9
		h = ba
		goto d
	}
	u = a9
i:
	if a1 != 0 {
		goto ah
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))))
	bb = ct
ai:
	bc = 0
	bz = C + 1
	if uint64(bq) <= uint64(bz) {
		i = u
		h = bc
		goto d
	}
	if uint32(ab+t) <= uint32(r) {
		s = a0
		t = bb + t
		U = U + 4
		V = V + 40
		C = bz
		goto M
	}
	i = u
	h = bc
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	j = 7
	goto c
D:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	m.StepsLeft = b - 1
	Fn16375(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r < 0 {
		goto ak
	}
	O = r + 5
	m.StepsLeft = b - 1
	e = Fn16244(m, base.I64_extend_i32_u(O))
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	if O != 0 {
		goto al
	}
am:
	az = 0
	m.StepsLeft = b - 1
	aA = Fn16419(m, l0, az, r, e, az)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aA != 0 {
		i = aA
		h = n
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aB {
		goto an
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aC = P & 255
	if 0 <= P {
		goto ao
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= Q {
		goto ap
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bk = base.I64_extend_i32_u(aD) & 255
	if 0 <= aD {
		k = bk
		o = e
		goto f
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ah = 255
	bl = base.I64_extend_i32_u(aE)&ah ^ (base.I64_extend_i32_u(P)&ah<<14 ^ base.I64_extend_i32_u(Q)&ah<<7 ^ bk<<21) ^ 270548992
	if 0 <= aE {
		k = bl
		o = e + 3
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	bm = base.I64_extend_i32_u(aF)&255 ^ bl<<7 ^ 16384
	if 0 <= aF {
		k = bm
		o = e + 4
		goto f
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bn = base.I64_extend_i32_u(aG)&255 ^ bm<<7 ^ 16384
	if 0 <= aG {
		k = bn
		o = e + 5
		goto f
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bo = base.I64_extend_i32_u(aH)&255 ^ bn<<7 ^ 16384
	if 0 <= aH {
		k = bo
		o = e + 6
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bp = base.I64_extend_i32_u(aI)&255 ^ bo<<7 ^ 16384
	if 0 <= aI {
		k = bp
		o = e + 7
		goto f
	}
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	k = cI | bp<<8 ^ 32768
	o = e + 8
f:
	if 4294967296 <= uint64(k) {
		goto aq
	}
	aJ = base.I32_wrap_i64(k)
ar:
	R = aJ
	S = o - e + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(aK) <= 98307 {
		aL = S & 255
		T = aK
		goto k
	}
	i = 11
	h = n
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	ay = 11
	m.StepsLeft = b - 1
	Fn16233(m, ay, 8777808, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = ay
	goto c
al:
	base.MemoryFill(m, e, int32(0), O)
	goto am
an:
	aL = 1
	T = aB
	goto k
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = bX&127<<7 | aC
	S = 2
	goto n
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = Q&255 | (aC<<7&16256 | bY&127<<14)
	S = 3
	goto n
aq:
	aJ = -1
	goto ar
L:
	aM = 0
	i = aM
	h = aM
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 94551
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8557890
	aN = 11
	m.StepsLeft = b - 1
	Fn16233(m, aN, 8777808, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = aN
	h = 0
	goto d
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[94]))))
	q = aa
	a0 = aZ
	a1 = 0
	ab = b3
	goto T
O:
	aa = aO
	aZ = s + 1
	goto m
P:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = b1&127<<7 | aP
	Z = 2
	goto l
Q:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = X&255 | (aP<<7&16256 | b2&127<<14)
	Z = 3
	goto l
R:
	aW = -1
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 94557
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	a2 = 11
	m.StepsLeft = b - 1
	Fn16233(m, a2, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = a2
	goto i
ad:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(q - 8)
	goto b
ac:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aj = cX + (cY<<48 | cZ<<56 | c0<<40 | c1<<32 | c2<<24 | c3<<16 | c4<<8)
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	a6 = 8
	if aj&4503599627370495 != 0 {
		goto as
	}
	a7 = a6
at:
	bx = 9218868437227405312
	if aj&bx != bx {
		goto au
	}
	a8 = a7
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a8)
	goto b
ab:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cP + (cV<<48 | cW<<56 | cU<<40 | cT<<32 | cS<<24 | cR<<16 | cQ<<8)
	goto b
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f))) = cL | (cN<<16 | cO<<24 | cM<<8) | base.I64_extend_i32_u(ch|ci<<8)<<32
	goto b
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cg)
	a5 = 16711935
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(base.I32_rotr(a4, int32(24))&a5 | base.I32_rotr(a4&a5, int32(8)))
	goto b
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(cc | (cd<<8 | ce<<16))
	goto b
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(b9 | ca<<8)
	goto b
W:
	cK = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	b8 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	goto b
V:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b7)
	goto b
ae:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	b6 = 1025
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto b
as:
	a7 = 1
	goto at
au:
	a8 = a6
	goto av
af:
	by = ak - al
	goto ag
ah:
	bb = int32(uint32(q-12) >> 1)
	goto ai
J:
	cv = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 13710252
	cz = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = cz - cw
	cA = 13710288
	cB = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = cB - 1
	goto K
G:
	be = z
	goto H
}
func Fn17167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aY, f, ac, aZ, a0, a1, a2, b, ad, C, a3, a4, a5, u, D, a6 int32
	var ae, af, ag, ah, ai, j, E, a7, a8, aj, p, a9, ba, bb, bc, k int32
	var F, bd, be, ak, q, bf, bg, bh, bi, bj, c, v, w, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, bk, bl, x, G, bm, aw, ax, ay int32
	var az, aA, l, H, bn, bo, aB, r, bp, bq, br, bs, bt, bu, bv, d int32
	var y, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var bw, aN, bx, I, by, aO, i, aP, bz, bA, aQ, bB, s, J, A, t int64
	var bC, aR, bD, g, aS, bE, bF, bG, aT, bH, h, B, aU, aV, bI int64
	var aW, bJ, bK, n, K, bL, bM, bN, bO, bP, L, N, O, P, bQ, bR float64
	var bS, bT, bU, Q, R, bV, bW, bX, bY, bZ, S, T, b0, b1, b2, b3 float64
	var b4, b5, b6, o, U, b7, b8, b9, ca, cb, V, aX, W, X, cc, cd float64
	var ce, cf, cg, Y, Z, ch, ci, cj, ck, cl, aa, ab, cm, cn, co, cp float64
	var cq float64
	_, _, _ = bc, bi, bs
	aY = m.G0
	f = aY - 32
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(ac)+16)))
	if 0 <= aZ {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b = a2
l:
	ad = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	aN = int64(1) << (uint(bw) % 64)
	if base.B2i32(aN&1125899907104772 == 0) == ad {
		goto m
	}
	I = aN
n:
	if base.B2i32(b == ad)|base.B2i32(I&6148914691236517205 == 0) != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by + 1
	aO = I & 1347440720
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a4 == 0 {
		goto o
	}
	if base.B2i32(aO == 0) == 0 {
		goto p
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bl)
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if G&8 != 0 {
		goto q
	}
	if G&36 != 0 {
		goto r
	}
	if G&18 == 0 {
		o = float64(0)
		goto e
	}
	m.StepsLeft = e - 1
	b6 = Fn16250(m, x)
	a = m.M
	e = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	o = b6
e:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = o
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(U, o)
	aw = f + 16
	ax = f + 24
	ay = base.F64_gt(base.F64_abs(U), base.F64_abs(o))
	if ay != 0 {
		goto s
	}
	az = ax
t:
	b7 = *(*float64)(unsafe.Add(a, uint32(az)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto u
	}
	aA = aw
v:
	b9 = *(*float64)(unsafe.Add(a, uint32(aA)))
	ca = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b8, base.F64_add(b9, base.F64_sub(b7, ca)))
	cb = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cb
a:
	m.G0 = f + 32
	m.StepsLeft = e
	return
k:
	m.StepsLeft = e - 1
	a0 = Fn16379(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		b = a0
		goto l
	}
f:
	m.StepsLeft = e
	return
m:
	m.StepsLeft = e - 1
	Fn16389(m, C, 0)
	a = m.M
	e = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	bx = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	I = int64(1) << (uint(bx) % 64)
	goto n
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if H&36 != 0 {
		goto w
	}
	if H&8 != 0 {
		goto x
	}
	aT = 0
	if H&18 == 0 {
		h = aT
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bn == 0 {
		h = aT
		goto b
	}
	bo = m.G0
	aB = 16
	r = bo - aB
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	m.StepsLeft = e - 1
	bs = Fn16391(m, bp, r+8, bq, br)
	a = m.M
	e = m.StepsLeft
	bH = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + aB
	h = bH
b:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bt)
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(B-4503599627370496) <= 18437736874454810624 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B)
	aX = float64(0)
z:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aX
	bv = m.G0
	d = bv - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto A
	}
	aa = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ab, aa)
	aI = d + 16
	aJ = d + 24
	aK = base.F64_gt(base.F64_abs(ab), base.F64_abs(aa))
	if aK != 0 {
		goto B
	}
	aL = aJ
C:
	cm = *(*float64)(unsafe.Add(a, uint32(aL)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto D
	}
	aM = aI
E:
	co = *(*float64)(unsafe.Add(a, uint32(aM)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cn, base.F64_add(co, base.F64_sub(cm, cp)))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cq
F:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI + h
	goto a
o:
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aO == 0 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if E&36 != 0 {
		goto H
	}
	if E&8 != 0 {
		goto I
	}
	aQ = 0
	if E&18 == 0 {
		t = aQ
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == 0 {
		t = aQ
		goto d
	}
	a8 = m.G0
	aj = 16
	p = a8 - aj
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	m.StepsLeft = e - 1
	bc = Fn16391(m, a9, p+8, ba, bb)
	a = m.M
	e = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aj
	s = bB
i:
	if s < 0 {
		A = s
		goto j
	}
	J = s
J:
	if base.B2i32(i <= 0)|base.B2i32(uint64(J) <= uint64(i^9223372036854775807)) != 0 {
		t = J
		goto d
	}
	goto h
G:
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i)
	aW = float64(0)
L:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aW
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	if D&8 != 0 {
		goto M
	}
	if D&36 != 0 {
		goto N
	}
	if D&18 == 0 {
		n = float64(0)
		goto g
	}
	m.StepsLeft = e - 1
	bK = Fn16250(m, u)
	a = m.M
	e = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	n = bK
g:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = n
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(K, n)
	ae = f + 16
	af = f + 24
	ag = base.F64_gt(base.F64_abs(K), base.F64_abs(n))
	if ag != 0 {
		goto O
	}
	ah = af
P:
	bL = *(*float64)(unsafe.Add(a, uint32(ah)))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ag != 0 {
		goto Q
	}
	ai = ae
R:
	bN = *(*float64)(unsafe.Add(a, uint32(ai)))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bM, base.F64_add(bN, base.F64_sub(bL, bO)))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bP
	goto a
K:
	aP = base.I64_rem_s(i, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i - aP)
	aW = base.F64_convert_i64_s(aP)
	goto L
M:
	bJ = *(*float64)(unsafe.Add(a, uint32(u)))
	n = bJ
	goto g
N:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	n = base.F64_convert_i64_s(bz)
	goto g
O:
	ah = ae
	goto P
Q:
	ai = af
	goto R
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t + i
	goto a
j:
	if 0 <= i {
		t = A
		goto d
	}
	if A+1 < -9223372036854775807-i {
		goto h
	}
	t = A
	goto d
H:
	bA = *(*int64)(unsafe.Add(a, uint32(j)))
	s = bA
	goto i
I:
	L = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		A = int64(-9223372036854775807 - 1)
		goto j
	}
	if base.F64_gt(L, float64(9.223372036854775e+18)) != 0 {
		J = 9223372036854775807
		goto J
	}
	s = base.I64_trunc_sat_f64_s(L)
	goto i
p:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if F&36 != 0 {
		goto S
	}
	if F&8 != 0 {
		goto T
	}
	aR = 0
	if F&18 == 0 {
		g = aR
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bd == 0 {
		g = aR
		goto c
	}
	be = m.G0
	ak = 16
	q = be - ak
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	bi = Fn16391(m, bf, q+8, bg, bh)
	a = m.M
	e = m.StepsLeft
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + ak
	g = bD
c:
	bj = m.G0
	c = bj - 32
	if uint64(g-4503599627370496) <= 18437736874454810624 {
		goto U
	}
	S = base.F64_convert_i64_s(g)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(T, S)
	ar = c + 16
	as = c + 24
	at = base.F64_gt(base.F64_abs(T), base.F64_abs(S))
	if at != 0 {
		goto V
	}
	au = as
W:
	b0 = *(*float64)(unsafe.Add(a, uint32(au)))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = ar
Y:
	b2 = *(*float64)(unsafe.Add(a, uint32(av)))
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b1, base.F64_add(b2, base.F64_sub(b0, b3)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = b4
Z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bk == 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE + g
	goto a
S:
	bC = *(*int64)(unsafe.Add(a, uint32(k)))
	g = bC
	goto c
T:
	N = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto aa
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto ab
	}
	g = base.I64_trunc_sat_f64_s(N)
	goto c
aa:
	g = int64(-9223372036854775807 - 1)
	goto c
ab:
	g = 9223372036854775807
	goto c
U:
	aS = base.I64_rem_s(g, int64(16384))
	O = base.F64_convert_i64_s(g - aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	v = c + 16
	w = c + 24
	al = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if al != 0 {
		goto ac
	}
	am = w
ad:
	bQ = *(*float64)(unsafe.Add(a, uint32(am)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto ae
	}
	an = v
af:
	bS = *(*float64)(unsafe.Add(a, uint32(an)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bR, base.F64_add(bS, base.F64_sub(bQ, bT)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bU
	Q = base.F64_convert_i64_s(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(R, Q)
	ao = base.F64_gt(base.F64_abs(R), base.F64_abs(Q))
	if ao != 0 {
		goto ag
	}
	ap = w
ah:
	bV = *(*float64)(unsafe.Add(a, uint32(ap)))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ao != 0 {
		goto ai
	}
	aq = v
aj:
	bX = *(*float64)(unsafe.Add(a, uint32(aq)))
	bY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bW, base.F64_add(bX, base.F64_sub(bV, bY)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bZ
	goto Z
ac:
	am = v
	goto ad
ae:
	an = w
	goto af
ag:
	ap = v
	goto ah
ai:
	aq = w
	goto aj
V:
	au = ar
	goto W
X:
	av = as
	goto Y
q:
	b5 = *(*float64)(unsafe.Add(a, uint32(x)))
	o = b5
	goto e
r:
	bF = *(*int64)(unsafe.Add(a, uint32(x)))
	o = base.F64_convert_i64_s(bF)
	goto e
s:
	az = aw
	goto t
u:
	aA = ax
	goto v
w:
	bG = *(*int64)(unsafe.Add(a, uint32(l)))
	h = bG
	goto b
x:
	V = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(V, float64(-9.223372036854775e+18)) != 0 {
		goto ak
	}
	if base.F64_gt(V, float64(9.223372036854775e+18)) != 0 {
		goto al
	}
	h = base.I64_trunc_sat_f64_s(V)
	goto b
ak:
	h = int64(-9223372036854775807 - 1)
	goto b
al:
	h = 9223372036854775807
	goto b
y:
	aU = base.I64_rem_s(B, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B - aU)
	aX = base.F64_convert_i64_s(aU)
	goto z
A:
	aV = base.I64_rem_s(h, int64(16384))
	W = base.F64_convert_i64_s(h - aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = X
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(X, W)
	y = d + 16
	z = d + 24
	aC = base.F64_gt(base.F64_abs(X), base.F64_abs(W))
	if aC != 0 {
		goto am
	}
	aD = z
an:
	cc = *(*float64)(unsafe.Add(a, uint32(aD)))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aC != 0 {
		goto ao
	}
	aE = y
ap:
	ce = *(*float64)(unsafe.Add(a, uint32(aE)))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cd, base.F64_add(ce, base.F64_sub(cc, cf)))
	cg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cg
	Y = base.F64_convert_i64_s(aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(Z, Y)
	aF = base.F64_gt(base.F64_abs(Z), base.F64_abs(Y))
	if aF != 0 {
		goto aq
	}
	aG = z
ar:
	ch = *(*float64)(unsafe.Add(a, uint32(aG)))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aF != 0 {
		goto as
	}
	aH = y
at:
	cj = *(*float64)(unsafe.Add(a, uint32(aH)))
	ck = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ci, base.F64_add(cj, base.F64_sub(ch, ck)))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cl
	goto F
am:
	aD = y
	goto an
ao:
	aE = z
	goto ap
aq:
	aG = y
	goto ar
as:
	aH = z
	goto at
B:
	aL = aI
	goto C
D:
	aM = aJ
	goto E
}
func Fn17170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, aF, R, aG, y, aH, g, aI, aJ, i, q, S, r, z, s, T int64
	var aK, U, aL, t, n, u, V, W, aM, X, aN int64
	var aO, c, Y, aP, aQ, aR, aS, b, Z, A, aT, aU, h, B, aV, aW int32
	var aa, o, aX, aY, aZ, a0, a1, f, j, a2, a3, ab, p, a4, a5, a6 int32
	var a7, a8, d, v, w, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, l, an, ao, ap, aq, ar, as, at, au, av, a9, ba, bb, aw, ax int32
	var ay, az, aA int32
	var C, aB, D, E, F, bc, bd, be, bf, bg, G, H, bh, bi, bj, bk float64
	var bl, I, J, bm, bn, bo, bp, bq, K, aC, br, bs, bt, bu, bv, L float64
	var aD, bw, bx, by, bz, bA, N, aE, bB, bC, bD, bE, bF, bG, bH, bI float64
	var bJ, x, O, P, bK, bL, bM, bN, bO float64
	_, _ = a0, a7
	Q = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(Y)+16)))
	if 0 <= aP {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b = aS
m:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	R = int64(1) << (uint(aF) % 64)
	if base.B2i32(R&1125899907104772 == 0) == Z {
		goto n
	}
	y = R
o:
	if base.B2i32(b == Z)|base.B2i32(y&6148914691236517205 == 0) != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aU == 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(y&1347440720 == 0) == 0 {
		goto r
	}
	if j&8 != 0 {
		goto s
	}
	if j&36 != 0 {
		goto t
	}
	if j&18 == 0 {
		x = float64(0)
		goto b
	}
	m.StepsLeft = e - 1
	bJ = Fn16250(m, f)
	a = m.M
	e = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	x = bJ
b:
	O = base.F64_neg(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	aw = c + 16
	ax = c + 24
	ay = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if ay != 0 {
		goto u
	}
	az = ax
v:
	bK = *(*float64)(unsafe.Add(a, uint32(az)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto w
	}
	aA = aw
x:
	bM = *(*float64)(unsafe.Add(a, uint32(aA)))
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bL, base.F64_add(bM, base.F64_sub(bK, bN)))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bO
a:
	m.G0 = c + 32
	m.StepsLeft = e
	return
l:
	m.StepsLeft = e - 1
	aQ = Fn16379(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		b = aQ
		goto m
	}
f:
	m.StepsLeft = e
	return
n:
	m.StepsLeft = e - 1
	Fn16389(m, A, 0)
	a = m.M
	e = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aG = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = int64(1) << (uint(aG) % 64)
	goto o
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if B&36 != 0 {
		goto y
	}
	if B&8 != 0 {
		goto z
	}
	if B&18 == 0 {
		q = Q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV == 0 {
		q = Q
		goto c
	}
	aW = m.G0
	aa = 16
	o = aW - aa
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = e - 1
	a0 = Fn16391(m, aX, o+8, aY, aZ)
	a = m.M
	e = m.StepsLeft
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aa
	i = aJ
g:
	if i != int64(-9223372036854775807-1) {
		goto A
	}
B:
	if !(0 <= g) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g & 9223372036854775807
		goto a
	}
h:
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(a1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(s-4503599627370496) <= 18437736874454810624 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s)
	aB = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aB
	goto q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g - z
	goto a
i:
	if 0 <= g {
		z = r
		goto d
	}
	if 1-r < -9223372036854775807-g {
		goto h
	}
	z = r
	goto d
c:
	S = 0
	if base.B2i32(g <= S)|base.B2i32(uint64(S-q) <= uint64(g^9223372036854775807)) != 0 {
		z = q
		goto d
	}
	goto h
A:
	if 0 < i {
		r = i
		goto i
	}
	q = i
	goto c
y:
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	i = aI
	goto g
z:
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(C, float64(-9.223372036854775e+18)) != 0 {
		goto B
	}
	if base.F64_gt(C, float64(9.223372036854775e+18)) != 0 {
		r = 9223372036854775807
		goto i
	}
	i = base.I64_trunc_sat_f64_s(C)
	goto g
C:
	T = base.I64_rem_s(s, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s - T)
	aB = base.F64_convert_i64_s(T)
	goto D
r:
	if j&36 != 0 {
		goto E
	}
	if j&8 != 0 {
		goto F
	}
	U = 0
	if j&18 == 0 {
		n = U
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a2 == 0 {
		n = U
		goto e
	}
	a3 = m.G0
	ab = 16
	p = a3 - ab
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = e - 1
	a7 = Fn16391(m, a4, p+8, a5, a6)
	a = m.M
	e = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + ab
	t = aL
j:
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	n = t
e:
	u = 0 - n
	a8 = m.G0
	d = a8 - 32
	if uint64(u-4503599627370496) <= 18437736874454810624 {
		goto G
	}
	I = base.F64_convert_i64_s(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(J, I)
	ai = d + 16
	aj = d + 24
	ak = base.F64_gt(base.F64_abs(J), base.F64_abs(I))
	if ak != 0 {
		goto H
	}
	al = aj
I:
	bm = *(*float64)(unsafe.Add(a, uint32(al)))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ak != 0 {
		goto J
	}
	am = ai
K:
	bo = *(*float64)(unsafe.Add(a, uint32(am)))
	bp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bn, base.F64_add(bo, base.F64_sub(bm, bp)))
	bq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bq
L:
	W = n
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a9 == 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = aM - W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(bG, bH), base.F64_convert_i64_s(X)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ba)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(K, aC)
	k = c + 16
	l = c + 24
	an = base.F64_gt(base.F64_abs(K), base.F64_abs(aC))
	if an != 0 {
		goto N
	}
	ao = l
O:
	br = *(*float64)(unsafe.Add(a, uint32(ao)))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if an != 0 {
		goto P
	}
	ap = k
Q:
	bt = *(*float64)(unsafe.Add(a, uint32(ap)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bs, base.F64_add(bt, base.F64_sub(br, bu)))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = L
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(L, aD)
	aq = base.F64_gt(base.F64_abs(L), base.F64_abs(aD))
	if aq != 0 {
		goto R
	}
	ar = l
S:
	bw = *(*float64)(unsafe.Add(a, uint32(ar)))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto T
	}
	as = k
U:
	by = *(*float64)(unsafe.Add(a, uint32(as)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bx, base.F64_add(by, base.F64_sub(bw, bz)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = N
	aE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(N, aE)
	at = base.F64_gt(base.F64_abs(N), base.F64_abs(aE))
	if at != 0 {
		goto V
	}
	au = l
W:
	bB = *(*float64)(unsafe.Add(a, uint32(au)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = k
Y:
	bD = *(*float64)(unsafe.Add(a, uint32(av)))
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bC, base.F64_add(bD, base.F64_sub(bB, bE)))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bF
	W = int64(-9223372036854775807 - 1)
	goto M
E:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	t = aK
	goto j
F:
	D = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(D, float64(-9.223372036854775e+18)) != 0 {
		goto k
	}
	if base.F64_gt(D, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto e
	}
	t = base.I64_trunc_sat_f64_s(D)
	goto j
G:
	V = base.I64_rem_s(u, int64(16384))
	E = base.F64_convert_i64_s(u - V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(F, E)
	v = d + 16
	w = d + 24
	ac = base.F64_gt(base.F64_abs(F), base.F64_abs(E))
	if ac != 0 {
		goto Z
	}
	ad = w
aa:
	bc = *(*float64)(unsafe.Add(a, uint32(ad)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto ab
	}
	ae = v
ac:
	be = *(*float64)(unsafe.Add(a, uint32(ae)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bd, base.F64_add(be, base.F64_sub(bc, bf)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bg
	G = base.F64_convert_i64_s(V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(H, G)
	af = base.F64_gt(base.F64_abs(H), base.F64_abs(G))
	if af != 0 {
		goto ad
	}
	ag = w
ae:
	bh = *(*float64)(unsafe.Add(a, uint32(ag)))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto af
	}
	ah = v
ag:
	bj = *(*float64)(unsafe.Add(a, uint32(ah)))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bi, base.F64_add(bj, base.F64_sub(bh, bk)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bl
	goto L
Z:
	ad = v
	goto aa
ab:
	ae = w
	goto ac
ad:
	ag = v
	goto ae
af:
	ah = w
	goto ag
H:
	al = ai
	goto I
J:
	am = aj
	goto K
N:
	ao = k
	goto O
P:
	ap = l
	goto Q
R:
	ar = k
	goto S
T:
	as = l
	goto U
V:
	au = k
	goto W
X:
	av = l
	goto Y
s:
	bI = *(*float64)(unsafe.Add(a, uint32(f)))
	x = bI
	goto b
t:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	x = base.F64_convert_i64_s(aN)
	goto b
u:
	az = aw
	goto v
w:
	aA = ax
	goto x
}
func Fn17373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bc, c, bd, be, at, au, bf, X, K, w, bg, j, Y, L, av int32
	var x, Z, aw, ax, ay, y, bh, az, bi, z, N, p, bj, k, aa, aA int32
	var aB, bk, ab, O, aC, A, ac, aD, aE, f, bl, bm, ad, ae, bn, af int32
	var bo, bp, bq, br, ag, g, bs, bt, bu, bv, bw, h, bx, by, bz, aF int32
	var bA, bB, aG, bC, l, bD, bE, bF, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, aJ, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var B, q, b1, aK, b2, b3, b4, P, Q, r, b5, n, ah, aL, aM, b6 int32
	var ai, R, aN, C, aj, aO, aP, s, b7, D, ak, S, aQ, aR, aS, aT int32
	var aU, aV, aW, E, T, U, b8, b9, ca, cb, cc, o, cd, ce, cf, al int32
	var F, i, cg, t, am, aX, ch, an, aY, aZ, G, ci, ao, H, cj, a0 int32
	var ap, e, d, I, a1, a2, aq, ck, a3, V, a4, cl, cm, a5, a6, a7 int32
	var a8, a9, cn, co, cp, cq, W, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, cK, v, J, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ba int32
	var ar, bb, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _ = bd, bq, bt, bA, bN, bV, ci, cl, co, cR
	as = 0
	bc = m.G0
	c = bc - 1376
	m.G0 = c
	m.StepsLeft = b - 1
	bd = Fn3174(m, l1, as, as)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = l0 + 200
	au = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if au != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch X - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	if uint32(X-16) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 3
m:
	z = c + 80
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(z))) = -4942790177982912921
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 352
	m.StepsLeft = b - 1
	p = Fn3161(m, l1, N, 1024)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn18724(m, c+288, c+80, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4993(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bm)
	cU = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cX
	v = f
	J = 32
c:
	m.StepsLeft = b - 1
	cL = Fn17372(m, v+16, J, at)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cL
	ba = v
r:
	m.G0 = c + 1376
	m.StepsLeft = b
	return ba
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4966(m, au)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto j
b:
	ba = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn8226(m, g)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8430(m, h)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cQ + 16
	m.StepsLeft = b - 1
	cR = Fn4480(m, l2, 0, 8934292, c+32)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
k:
	al = c + 80
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 352
	m.StepsLeft = b - 1
	i = Fn3161(m, l1, F, 1024)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if i != 0 {
		goto u
	}
	e = c + 288
	d = c + 80
	I = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 63
	aq = a1 & a2
	ck = 128
	*(*uint8)(unsafe.Add(a, uint32(I+aq))) = uint8(ck)
	a3 = aq + 1
	V = aq ^ a2
	if 7 < uint32(V) {
		goto v
	}
	if V != 0 {
		goto w
	}
x:
	a4 = 64
	m.StepsLeft = b - 1
	cl = Fn3210(m, d, I, a4)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 0
	a6 = a4
	a7 = cm
y:
	a8 = a6 - 8
	if a8 != 0 {
		goto z
	}
A:
	a9 = a7 << 3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cn
	m.StepsLeft = b - 1
	co = Fn3210(m, d, I, 64)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = 8
	cr = int32(uint32(cq) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cr)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = int32(uint32(cv) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = int32(uint32(cA) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = int32(uint32(cF) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cI)
	m.StepsLeft = b - 1
	Fn18570(m, d, 152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4991(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(cK)
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c1
	v = u
	J = 16
	goto c
l:
	P = c + 80
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(P))) = -1167088121787636991
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = c + 352
	m.StepsLeft = b - 1
	r = Fn3161(m, l1, Q, 1024)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	s = c + 80
	b7 = m.G0
	D = b7 - 16
	m.G0 = D
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	S = 16711935
	aQ = 8
	aR = 24
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = base.I32_rotr(ak&S, aQ) | base.I32_rotr(ak, aR)&S
	aS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = base.I32_rotr(aS&S, aQ) | base.I32_rotr(aS, aR)&S
	aT = 56
	aU = int32(uint32(ak)>>3) & 63
	if uint32(aU) < uint32(aT) {
		goto D
	}
	aV = 120
E:
	m.StepsLeft = b - 1
	Fn1533(m, s, 9616160, aV-aU)
	a = m.M
	b = m.StepsLeft
	aW = 8
	m.StepsLeft = b - 1
	Fn1533(m, s, D+aW, aW)
	a = m.M
	b = m.StepsLeft
	E = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 20 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn18570(m, s, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	m.StepsLeft = b - 1
	o = Fn4991(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(ce)
	cY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cZ
	cf = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cf
	v = o
	J = 20
	goto c
o:
	switch X - 17 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	ad = 13260788
e:
	ae = *(*int32)(unsafe.Add(a, _consts[95]))
	if ae != 0 {
		goto J
	}
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 16
	m.StepsLeft = b - 1
	bq = Fn4480(m, l2, 0, 8656571, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn18725(m, c+80, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	a = m.M
	b = m.StepsLeft
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 352
	m.StepsLeft = b - 1
	w = Fn3161(m, l1, K, 1024)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
	ay = c + 288
	m.StepsLeft = b - 1
	Fn18726(m, ay, c+80, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4996(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	az = 64
	base.MemoryCopy(m, y+16, ay, az)
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+80)) = uint8(bi)
	v = y
	J = az
	goto c
M:
	j = c + 80
	ar = *(*int64)(unsafe.Add(a, uint32(j)+64))
	bb = ar + base.I64_extend_i32_u(w)<<3
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = bb
	Y = int32(uint32(base.I32_wrap_i64(ar))>>3) & 127
	if uint64(bb) < uint64(ar) {
		goto N
	}
O:
	L = 128 - Y
	if uint32(w) < uint32(L) {
		goto P
	}
	av = c + 160
	if L != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn14962(m, j, av)
	a = m.M
	b = m.StepsLeft
	x = L
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(x+127) {
		goto T
	}
	m.StepsLeft = b - 1
	Fn14962(m, j, K+x)
	a = m.M
	b = m.StepsLeft
	x = x + 128
	goto S
N:
	cT = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = cT + 1
	goto O
f:
	ax = w - Z
	if ax != 0 {
		goto U
	}
V:
	goto L
P:
	Z = 0
	aw = Y
	goto f
Q:
	base.MemoryCopy(m, Y+av, K, L)
	goto R
T:
	Z = x
	aw = 0
	goto f
U:
	base.MemoryCopy(m, j+aw+80, K+Z, ax)
	goto V
q:
	k = c + 80
	aa = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aA = 3
	aB = aa + p<<(uint(aA)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aB
	bk = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bk + base.B2i32(uint32(aB) < uint32(aa)) + int32(uint32(p)>>29)
	ab = int32(uint32(aa)>>(uint(aA)%32)) & 63
	O = 64 - ab
	if uint32(p) < uint32(O) {
		goto W
	}
	aC = c + 120
	if O != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn14956(m, k, aC)
	a = m.M
	b = m.StepsLeft
	A = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(A+63) {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn14956(m, k, N+A)
	a = m.M
	b = m.StepsLeft
	A = A - -64
	goto Z
g:
	aE = p - ac
	if aE != 0 {
		goto ab
	}
ac:
	goto p
W:
	ac = 0
	aD = ab
	goto g
X:
	base.MemoryCopy(m, ab+aC, N, O)
	goto Y
aa:
	ac = A
	aD = 0
	goto g
ab:
	base.MemoryCopy(m, k+aD+40, N+ac, aE)
	goto ac
H:
	ad = 13261052
	goto e
I:
	ad = 13261580
	goto e
ad:
	ag = 0
	m.StepsLeft = b - 1
	g = Fn10800(m, af, ag, 8993003, ag, ag, 135)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn6315(m, af)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	h = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aG = Fn8248(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	m.StepsLeft = b - 1
	l = Fn5014(m, aG+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn8435(m, h, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto s
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = c + 352
	m.StepsLeft = b - 1
	aI = Fn3161(m, l1, aH, 1024)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bH = Fn8437(m, h, aH, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn8226(m, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8430(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM + 16
	m.StepsLeft = b - 1
	bN = Fn4480(m, l2, 0, 8934345, c - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
J:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	af = Fn7101(m, ae+16, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if af != 0 {
		goto ad
	}
	goto K
ae:
	m.StepsLeft = b - 1
	bv = Fn5023(m, 8403258)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv
	goto b
af:
	m.StepsLeft = b - 1
	Fn8226(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz + aF
	m.StepsLeft = b - 1
	bA = Fn4480(m, l2, 0, 8934292, c+aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
ah:
	aJ = 0
	m.StepsLeft = b - 1
	bP = Fn7812(m, h, l, c+80, g, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bX))) = uint8(bY)
	m.StepsLeft = b - 1
	Fn8226(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8430(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	q = Fn5014(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aK = q + 16
	if B != 0 {
		goto aj
	}
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(b2)
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	v = q
	J = b4
	goto c
ai:
	m.StepsLeft = b - 1
	Fn8226(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8430(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU + 16
	m.StepsLeft = b - 1
	bV = Fn4480(m, l2, 0, 8656633, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
aj:
	base.MemoryCopy(m, aK, l, B)
	goto ak
C:
	n = c + 80
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = 3
	aM = ah + r<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b6 + base.B2i32(uint32(aM) < uint32(ah)) + int32(uint32(r)>>29)
	ai = int32(uint32(ah)>>(uint(aL)%32)) & 63
	R = 64 - ai
	if uint32(r) < uint32(R) {
		goto al
	}
	aN = c + 108
	if R != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1536(m, n, aN)
	a = m.M
	b = m.StepsLeft
	C = R
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(C+63) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1536(m, n, Q+C)
	a = m.M
	b = m.StepsLeft
	C = C - -64
	goto ao
h:
	aP = r - aj
	if aP != 0 {
		goto aq
	}
ar:
	goto B
al:
	aj = 0
	aO = ai
	goto h
am:
	base.MemoryCopy(m, ai+aN, Q, R)
	goto an
ap:
	aj = C
	aO = 0
	goto h
aq:
	base.MemoryCopy(m, n+aO+28, Q+aj, aP)
	goto ar
D:
	aV = aT
	goto E
G:
	T = c + 288 + E
	U = s + E
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = int32(uint32(ca) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(cc)
	E = E + 4
	goto F
u:
	t = c + 80
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = (am + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch + base.B2i32(uint32(aX) < uint32(am)) + int32(uint32(i)>>29)
	an = am & 63
	if an != 0 {
		goto as
	}
	ao = F
	H = i
at:
	if uint32(H) < 64 {
		goto au
	}
	m.StepsLeft = b - 1
	cj = Fn3210(m, t, ao, H&-64)
	a = m.M
	b = m.StepsLeft
	a0 = cj
	ap = H & 63
av:
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, c+104, a0, ap)
d:
	goto t
as:
	aY = c + 104
	aZ = aY + an
	G = 64 - an
	if uint32(i) < uint32(G) {
		goto aw
	}
	if G != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	ci = Fn3210(m, t, aY, 64)
	a = m.M
	b = m.StepsLeft
	ao = F + G
	H = i - G
	goto at
aw:
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, aZ, F, i)
	goto d
ax:
	base.MemoryCopy(m, aZ, F, G)
	goto ay
au:
	a0 = ao
	ap = H
	goto av
v:
	a5 = a3
	a6 = V
	a7 = a1
	goto y
w:
	base.MemoryFill(m, a3+I, int32(0), V)
	goto x
z:
	base.MemoryFill(m, a5+I, int32(0), a8)
	goto A
}
func Fn17552(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aj, b, D, e, f, d, E, r, ak, al, am, q, F, s, G int32
	var H, an, t, I, J, u, K, L, ao, l, v, ap, aq, i, ar, as int32
	var j, at, w, N, au, av, aw, ax, ay, n, O, az, P, aA, aB, k int32
	var Q, aC, R, aD, aE, aF, S, T, aG, aH, U, aI, aJ, aK, aL, aM int32
	var V, aN, aO, aP, W, aQ, aR, h, aS, aT, x, X, Y, g, o, y int32
	var Z, aU, aa, aV, ab, z, ac, aW, ad, aX, aY, aZ, ae, af, A, ag int32
	var B, ah, a0, C, a1, a2, a3, a4, ai int32
	var a5 int64
	_, _, _ = aN, aQ, aS
	p = 0
	aj = m.G0
	b = aj - 240
	m.G0 = b
	D = -1
	e = p
	f = p
	d = p
	E = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 1 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ai = al
l:
	m.G0 = b + 240
	m.StepsLeft = c
	return ai
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto m
a:
	aZ = int32(m.ExcTag)
	a5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = c
	return 0
g:
	Z = 0
	if y == Z {
		goto q
	}
	ab = Z
	z = d
r:
	*(*int32)(unsafe.Add(a, _consts[97])) = o
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4966(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	if y == 0 {
		ai = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4490(m)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
i:
	g = e
	o = f
	y = E
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	q = r + 16
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 0 {
		goto v
	}
	G = s - 1
	H = G + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 47 {
		s = G
		goto u
	}
	t = H
w:
	if t != 0 {
		goto x
	}
	I = q
y:
	J = I
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	u = Fn18593(m, J, 8541662)
	a = m.M
	c = m.StepsLeft
	K = 0
	if u == K {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if L != 46 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	ao = Fn18593(m, q, 8898659)
	a = m.M
	c = m.StepsLeft
	l = 0
	if ao != 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	v = 0
	m.StepsLeft = c - 1
	ap = Fn17517(m, q, F, v, v, b+224, v)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+236)))
	if ar&96 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+170)))
	if aH&240 == 0 {
		h = l
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11245
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 11246
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aJ&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(i)+180))
	W = 0
	m.StepsLeft = c - 1
	aQ = Fn3174(m, aP, W, W)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = l
b:
	aS = 13689536
	aT = *(*int32)(unsafe.Add(a, _consts[97]))
	x = b + 16
	*(*int32)(unsafe.Add(a, _consts[97])) = x
	X = b + 12
	Y = 0
	if 0|base.B2i32(X == Y) == Y {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto t
	}
	goto k
v:
	t = 0
	goto w
x:
	I = t + 1
	goto y
A:
	h = 0
	goto b
B:
	if L != 0 {
		J = u + 5
		goto z
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8547071
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	m.StepsLeft = c - 1
	j = Fn4482(m, 4096, 8506186, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	w = b + 184
	N = 0
	base.MemoryFill(m, w, N, int32(40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 == N {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+204))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if O&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	if O&128 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4966(m, n)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto d
	}
	if Q&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4966(m, k)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aF != 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, T)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	base.MemoryCopy(m, l0, b+184, int32(40))
	h = j
	goto b
G:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	goto H
I:
	m.StepsLeft = c - 1
	Fn18598(m, n)
	a = m.M
	c = m.StepsLeft
	goto e
J:
	m.StepsLeft = c - 1
	Fn18598(m, k)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aK = *(*int32)(unsafe.Add(a, _consts[99]))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL*12)))
	V = 0
	m.StepsLeft = c - 1
	aN = Fn3174(m, aM, V, V)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = l
	goto b
K:
	g = h
	o = aT
	y = K
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	goto K
q:
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	aU = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = c - 1
	aa = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = aa
	z = aa
	goto r
s:
	m.StepsLeft = c - 1
	Fn18598(m, g)
	a = m.M
	c = m.StepsLeft
	goto c
o:
	ae = int32(a5)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 12
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.B2i32(ah == B)|base.B2i32(ag == B) == B {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if C != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn18384(m, A, af)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 == ag {
		goto O
	}
	C = 0
P:
	goto M
O:
	C = ah
	goto P
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	D = C
	e = a1
	f = a2
	d = a3
	E = af
	goto h
}
func Fn17808(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, h, ab, ac, bd, A, ad, ae, af, be, bf, B, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, bg, bh, d, C, f, aq, bi, bj, ar int32
	var bk, k, D, bl, bm, bn, bo, s, l, bp, as, at, E, F, au, av int32
	var bq, br, aw, t, ax, u, ay, bs, n, bt, bu, az, bv, aA, bw, G int32
	var aB, e, aC, g, H, i, aD, bx, by, I, J, bz, aE, K, aF, v int32
	var w, bA, aG, bB, bC, aH, L, aI, N, aJ, bD, bE, bF, bG, aK, O int32
	var x, aL, bH, bI, P, Q, aM, bJ, aN, bK, o, bL, aO, bM, aP, aQ int32
	var bN, aR, bO, bP, R, bQ, bR, aS, bS, S, bT, bU, aT, bV, aU, aV int32
	var bW, bX, aW, aX, bY, bZ, b0, c, b1, b2, b3, p, b4, b5, b6, b7 int32
	var aY, b8, aZ, b9, ca, a0, cb, cc, q, a1, cd, ce, T, U, cf, a2 int32
	var cg, ch, ci, a3, cj, ck, cl, cm, a4, cn, V, j, a5, co, cp, W int32
	var X, cq, a6, Y, a7, y, z, cr, a8, cs, ct, a9, Z, ba, aa, bb int32
	var cu int64
	_, _, _, _ = bn, bx, bZ, co
	r = 0
	bc = m.G0
	h = bc - 32
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto v
	}
	A = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 6 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bf
j:
	ag = 0
	if ab == 1 {
		d = ag
		goto g
	}
	ah = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 8 {
		goto x
	}
	if ai == 1 {
		d = ag
		goto g
	}
	aj = ah
	ak = 2
	al = 19
y:
	am = 9
	an = al
	ao = aj
	ap = ak
z:
	m.StepsLeft = b - 1
	Fn673(m, am, ap, 0, an, ao)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if f == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	if base.B2i32(k == D)|base.B2i32(d == D) == D {
		goto B
	}
	e = k
C:
	if d != 0 {
		goto D
	}
	aC = C - 12
E:
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bE = Fn17809(m, h+12, B)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == -1 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = bG & 7
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = 0
	if aK&1|base.B2i32(O == x) != 0 {
		goto k
	}
	if base.B2i32(x == 0)|base.B2i32(3 < uint32(aK)) != 0 {
		P = aL
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn4753(m, x, O)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn4753(m, O, x)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		P = aL
		goto l
	}
k:
	P = 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P == 0 {
		goto G
	}
	if Q&512 != 0 {
		goto H
	}
	if d == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aN != 0 {
		goto I
	}
J:
	o = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = o + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if bM != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = 0
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aP&4 == aQ)|base.B2i32(uint32(bN) < 1073741824) == aQ {
		goto L
	}
	if aP&1 == 0 {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = bh
	goto g
v:
	ac = 1
	m.StepsLeft = b - 1
	Fn672(m, ac, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		am = ac
		an = r
		ao = r
		ap = r
		goto z
	}
b:
	m.StepsLeft = b
	return
w:
	ae = 1
	if ad == ae {
		B = r
		goto j
	}
	m.StepsLeft = b - 1
	af = Fn690(m, A, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if af != 0 {
		B = af
		goto j
	}
	aj = A
	ak = ae
	al = 5
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	if aq != 0 {
		goto M
	}
N:
	ar = 0
	m.StepsLeft = b - 1
	Fn4505(m, ar, 8455441, ar)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
M:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[101]))
	if bi == bj {
		goto a
	}
	goto N
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
O:
	if c == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cm) < 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn4413(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if a4 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if V == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 == 0 {
		goto P
	}
	W = a5
Q:
	X = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X+(cq|W)<<2)))
	if a6 == -1 {
		goto n
	}
	Y = a6 + X
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a7 == j {
		aa = Y
		goto o
	}
	y = Y
	z = a7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(cr != W) != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a8 != cs {
		goto p
	}
	m.StepsLeft = b - 1
	ct = Fn18572(m, z+16, j+16, a8)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		aa = y
		goto o
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if a9 == -1 {
		goto n
	}
	Z = a9 + X
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if ba != j {
		y = Z
		z = ba
		goto R
	}
	aa = Z
o:
	bb = aa
S:
	if bb == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if b1 == 0 {
		goto O
	}
	if c == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	p = Fn4431(m, c, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b5&8 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b7 | 8
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if b8&64 != 0 {
		goto T
	}
	aZ = 262
U:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aZ
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = 0
	m.StepsLeft = b - 1
	Fn3240(m, b9, c, ca, l1, 1, h+16, a0, a0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cc != 10 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 - 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if a2&65280 == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cg + 1
h:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ch & -9
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 == 0 {
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ck&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4665(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
X:
	bY = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	bZ = Fn507(m, bY, 8578695, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto a
B:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bl&16 != 0 {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s != l {
		goto Z
	}
	n = k
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(C-12)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bu == az {
		G = n
		goto q
	}
	if n != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aA = Fn4538(m, az+88, bt)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto ad
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	G = bw
q:
	aB = G
ae:
	e = aB
	goto C
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	bn = Fn507(m, bm, 8497911, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
Z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bp&1 != 0 {
		goto af
	}
	aw = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(t == l)
	if t == l {
		u = ax
		goto i
	}
	if t != 0 {
		aw = t
		goto ag
	}
	u = ax
i:
	ay = u
ah:
	if ay == 0 {
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bs
	goto aa
af:
	as = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if as == 0 {
		goto ai
	}
	at = as + 1
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = at - 1
	au = 0
	av = base.B2i32(F != au)
	if F == au {
		u = av
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+E)))
	if br != l {
		at = F
		E = E + 4
		goto aj
	}
	u = av
	goto i
ai:
	ay = 0
	goto ah
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&4 != 0 {
		G = n
		goto q
	}
	goto ac
ad:
	aB = 0
	goto ae
D:
	aC = d + 16
	goto E
F:
	if d != 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if bD != 0 {
		goto f
	}
	goto c
ak:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == 0 {
		c = d
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD == 0 {
		goto al
	}
	I = aD
am:
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(J+(bz|I)<<2)))
	if aE == -1 {
		goto r
	}
	K = aE + J
	aF = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aF == i {
		N = K
		goto s
	}
	v = K
	w = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bA != I) != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG != bB {
		goto t
	}
	m.StepsLeft = b - 1
	bC = Fn18572(m, w+16, i+16, aG)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		N = v
		goto s
	}
t:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aH == -1 {
		goto r
	}
	L = aH + J
	aI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aI != i {
		v = L
		w = aI
		goto an
	}
	N = L
s:
	aJ = N
ao:
	if aJ == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
al:
	m.StepsLeft = b - 1
	bx = Fn4520(m, i)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = by
	goto am
r:
	aJ = 0
	goto ao
G:
	if Q&16 == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
H:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aM == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	if Q&16 == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bP == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if R&1 != 0 {
		goto ap
	}
	aS = R
aq:
	if aS != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4465(m, g)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if S&1 != 0 {
		goto ar
	}
	aT = S
as:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = aT + bV<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if aV == 12 {
		goto at
	}
	aW = aV
au:
	if aW&255 != 0 {
		goto av
	}
	aX = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto a
I:
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bK != 0 {
		goto m
	}
	goto J
L:
	m.StepsLeft = b - 1
	aR = Fn4413(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if aR != 0 {
		o = aR
		goto K
	}
	goto a
ap:
	bQ = *(*int32)(unsafe.Add(a, _consts[32]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+R)))
	aS = bR
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[32]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+S)))
	aT = bU
	goto as
at:
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	aW = bX
	goto au
av:
	aX = 3
	goto aw
T:
	aZ = 6
	goto U
V:
	cu = *(*int64)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l1))) = cu
	m.StepsLeft = b - 1
	Fn5010(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
W:
	m.StepsLeft = b - 1
	Fn4404(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	co = Fn4520(m, j)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = cp
	goto Q
n:
	bb = 0
	goto S
}
func Fn18008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, i, aP, aQ, w, P, aR, aS, Q, aT, e, R, x, S, aU int32
	var T, U, V, aV, y, aW, W, X, aX, aY, Y, aZ, g, z, a0, A int32
	var B, C, Z, a1, aa, l, D, a2, q, ab, a3, ac, a4, ad, a5, r int32
	var a6, a7, a8, E, a9, ba, ae, af, ag, ah, ai, aj, bb, bc, bd, be int32
	var bf, bg, bh, bi, ak, al, F, bj, am, f, bk, an, bl, bm, bn, G int32
	var bo, bp, ao, bq, br, s, bs, n, ap, H, bt, bu, bv, bw, bx, by int32
	var bz, j, h, aq, ar, d, bA, bB, bC, as, bD, at, I, bE, au, av int32
	var aw, ax, bF, bG, bH, J, bI, bJ, ay, bK, bL, bM, az, K, bN, t int32
	var aA, bO, aB, bP, aC, bQ, u, v, aD, aE, aF, aG, bR, k, o, bS int32
	var aH, bT, aI, L, bU, aJ, aK, bV, bW, N, bX, bY, aL, bZ, b0, p int32
	var b1, O, b2, b3, b4, b5, b6, aM, b7, b8, b9, ca, cb, aN, cc, cd int32
	var ce int32
	_, _, _ = bq, bK, b7
	aO = m.G0
	c = aO - 32
	m.G0 = c
	i = l0 - 72
	if l1 != 0 {
		goto t
	}
	w = l0 + -64
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if P != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	e = Q
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 0 {
		goto v
	}
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4505(m, S, 8719806, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
t:
	m.StepsLeft = b - 1
	aP = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		e = aP
		goto m
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn4601(m, P)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	e = aS
	goto m
x:
	T = l0 - 44
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(l1 == 0)&base.B2i32(U == 2) != 0 {
		goto f
	}
	if U == 1 {
		goto y
	}
	y = x
z:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aW == 17 {
		goto f
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	X = l0 - 56
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if aX != 0 {
		goto A
	}
	Y = W
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+44))
	g = aZ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	if Y != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if D == 0 {
		goto F
	}
	if q == 0 {
		goto G
	}
H:
	if a2 != 0 {
		goto I
	}
	ac = 8
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	if D != 0 {
		goto K
	}
	ad = 0
L:
	m.StepsLeft = b - 1
	a5 = Fn5061(m, a4, ad)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		r = 1
		goto i
	}
G:
	r = 0
i:
	if r == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	E = Fn18011(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ba&64 != 0 {
		goto M
	}
	ae = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ag = Fn18585(m, af)
	a = m.M
	b = m.StepsLeft
	ah = 0
	if ah < ag {
		goto P
	}
	ai = ah
Q:
	aj = ai
R:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 0 {
		goto S
	}
T:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn729(m, c, bf, aj, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	if bh != 0 {
		goto b
	}
n:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	g = bi
	goto C
v:
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x != 0 {
		goto x
	}
	goto w
b:
	m.StepsLeft = b - 1
	Fn4601(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 0 {
		goto U
	}
V:
	F = 0
	m.StepsLeft = b - 1
	Fn4505(m, F, 8719806, F)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = F
W:
	m.StepsLeft = b - 1
	f = Fn18009(m, i, am)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if an == 3 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl == 2 {
		goto X
	}
	s = 0
	switch an {
	case 0:
		goto Y
	default:
	case 2:
		j = f
		h = s
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto Z
	}
aa:
	ap = 0
	j = ap
	h = ap
d:
	aq = l0 - 48
	ar = l0 - 52
	d = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bA != 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bC != 0 {
		goto j
	}
	if d == 0 {
		goto p
	}
	as = 1
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(as) < uint32(bD-3) {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if at == 0 {
		au = as
		goto ab
	}
	I = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bE {
	case 0:
		goto ad
	default:
	case 9, 10, 13, 32:
		goto ae
	}
p:
	au = 0
ab:
	av = au
af:
	if av == 0 {
		goto ag
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == 3 {
		goto e
	}
	az = aw
ah:
	if az == 1 {
		goto ai
	}
aj:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto e
	}
	if v == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	aD = Fn18585(m, v)
	a = m.M
	b = m.StepsLeft
	aE = 0
	if aE < aD {
		goto al
	}
	aF = aE
am:
	aG = aF
an:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bS != 3 {
		goto k
	}
	if o == 0 {
		goto q
	}
	aH = 1
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aH) < uint32(bT-3) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if aI == 0 {
		aJ = aH
		goto ao
	}
	L = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch bU {
	case 0:
		goto aq
	default:
	case 9, 10, 13, 32:
		goto ar
	}
q:
	aJ = 0
ao:
	aK = aJ
as:
	if aK != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn18011(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if bY&64 != 0 {
		goto at
	}
	aL = 262
au:
	aM = aL
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if h != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn18012(m, e, v, aG, c+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	ca = *(*int32)(unsafe.Add(a, _consts[50]))
	if ca != 0 {
		goto b
	}
e:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cb == 17 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		d = aN
		goto o
	}
	m.StepsLeft = b - 1
	cc = Fn18015(m, i, aN, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = cc
	goto o
y:
	m.StepsLeft = b - 1
	V = Fn18009(m, i, x)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	y = V
	goto z
A:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = base.B2i32(aY == 3)
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	A = a0 + 16
	if z == A {
		goto ax
	}
	if z == 0 {
		goto ay
	}
	if A == 0 {
		goto az
	}
	B = z
	C = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Z != a1 {
		goto aB
	}
	aa = 1
	if Z != 0 {
		B = B + aa
		C = C + aa
		goto aA
	}
	l = 1
g:
	if l == 0 {
		goto n
	}
	goto E
ax:
	l = 1
	goto g
ay:
	l = 0
	goto g
az:
	l = 0
	goto g
aB:
	l = 0
	goto g
F:
	ab = 1
	if q == 0 {
		r = ab
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a3 != 0 {
		goto H
	}
	r = ab
	goto i
I:
	ac = 12
	goto J
K:
	ad = D + 16
	goto L
M:
	ae = 6
	goto N
O:
	aj = 0
	goto R
P:
	ai = ag
	goto Q
S:
	m.StepsLeft = b - 1
	bc = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn18012(m, e, 8492265, 11, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto T
U:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		am = al
		goto W
	}
	goto V
Z:
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bt == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bu != 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bv != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bw == bx {
		j = n
		h = s
		goto d
	}
	m.StepsLeft = b - 1
	by = Fn18013(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = by
	h = 1
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	G = Fn18011(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bp&64 != 0 {
		goto aC
	}
	ao = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	m.StepsLeft = b - 1
	bq = Fn4586(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto aa
aC:
	ao = 6
	goto aD
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bs
	h = s
	goto d
h:
	j = n
	h = s
	goto d
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax != 3 {
		az = ax
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	J = Fn18011(m, bH, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bJ&64 != 0 {
		goto aE
	}
	ay = 262
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	m.StepsLeft = b - 1
	bK = Fn4586(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	if bM == 0 {
		goto e
	}
	goto b
ad:
	av = 1
	goto af
ae:
	I = I + 1
	goto ac
aE:
	ay = 6
	goto aF
ai:
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if K == 0 {
		goto aG
	}
	if t == 0 {
		goto aH
	}
aI:
	if bN != 0 {
		goto aJ
	}
	aB = 8
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(t+aB)))
	if K != 0 {
		goto aL
	}
	aC = 0
aM:
	m.StepsLeft = b - 1
	bQ = Fn5061(m, bP, aC)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		u = 1
		goto l
	}
aH:
	u = 0
l:
	if u == 0 {
		goto e
	}
	goto aj
aG:
	aA = 1
	if t == 0 {
		u = aA
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bO != 0 {
		goto aI
	}
	u = aA
	goto l
aJ:
	aB = 12
	goto aK
aL:
	aC = K + 16
	goto aM
ak:
	aG = 0
	goto an
al:
	aF = aD
	goto am
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	p = Fn18014(m, bZ, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = b2 + 1
	if k == 0 {
		goto s
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if b3 == 0 {
		goto s
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b4&64 == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
s:
	m.StepsLeft = b - 1
	Fn6219(m, p, d, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p + 72
	aM = 776
	goto av
aq:
	aK = 1
	goto as
ar:
	L = L + 1
	goto ap
at:
	aL = 6
	goto au
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
	goto aO
aw:
	m.StepsLeft = b - 1
	b7 = Fn4586(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn18305(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, c, af, ag, ah, A, ai, aj, ak, al, d, B, am, an, C int32
	var ao, ap, aq, D, ar, r, j, s, q, t, as, w, x, u, E, F int32
	var at, G, au, H, av, I, aw, J, ax, ay, g, h, az, aA, K, aB int32
	var aC, v, aD, k, aE, aF, f, aG, y, aH, aI, l, aJ, aK, aL, n int32
	var aM, aN, aO, o, aP, aQ, aR, L, aS, aT, N, O, aU, aV, P, aW int32
	var aX, Q, aY, R, aZ, S, a0, T, a1, U, a2, a3, V, W, a4, a5 int32
	var X, a6, a7, Y, a8, z, a9, Z, ba, bb, aa, bc, e, ab, bd, i int32
	var ac, ad int32
	_, _, _, _, _ = az, aE, aJ, aM, aP
	p = 0
	ae = m.G0
	c = ae - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(p)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 99
	*(*int32)(unsafe.Add(a, uint32(c+44))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+60))) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 116
	if ag == 8 {
		goto f
	}
	A = p
g:
	m.StepsLeft = b - 1
	ai = Fn711(m, af, A, 8943600, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if d == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+124))
	C = 0
	m.StepsLeft = b - 1
	ao = Fn18814(m, an, C, C)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	j = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = 0
	as = base.B2i32(s|q == t)
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+99)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if u != 0 {
		goto j
	}
	E = t
k:
	if as&base.B2i32(w == t)|E != 0 {
		i = j
		goto c
	}
	if s|q == t {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn18261(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J == -1 {
		i = j
		goto c
	}
	ay = m.G0
	g = ay - 80
	m.G0 = g
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
o:
	if v == 0 {
		goto p
	}
	f = -1
	if v == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = aG
r:
	if y == 0 {
		e = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch aH - 13 {
	case 0:
		goto e
	default:
	case 2:
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8991871
	n = 0
	m.StepsLeft = b - 1
	aM = Fn5530(m, n, n, n, aL, n, 25, 1, 3, n, n, n, n, n, 8515931, g+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = f
b:
	m.G0 = g + 80
	if e < 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn18243(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ab == -1 {
		i = j
		goto c
	}
	i = e + J + ab
c:
	ac = i
t:
	if ac == -1 {
		goto u
	}
	ad = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return
f:
	A = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	B = 0
	m.StepsLeft = b - 1
	Fn4505(m, B, 8455221, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8672895
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	if ap == 8 {
		goto w
	}
	D = 2
x:
	m.StepsLeft = b - 1
	Fn680(m, D, 8584092, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
w:
	D = 1
	goto x
j:
	E = x
	goto k
l:
	F = 0
	if base.B2i32(r == F)|base.B2i32(w == F) != 0 {
		i = j
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn18261(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn18246(m, d, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if H == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn18243(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == -1 {
		i = j
		goto c
	}
	ac = G + H + I
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8992147
	h = 0
	m.StepsLeft = b - 1
	az = Fn5530(m, h, h, h, h, h, 25, 1, 3, h, h, h, h, h, 8515931, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = -1
	goto b
n:
	v = 0
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8991871
	k = 0
	m.StepsLeft = b - 1
	aE = Fn5530(m, k, k, k, aD, k, 25, 1, 3, k, k, k, k, k, 8515931, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = -1
	goto b
q:
	y = 0
	goto r
e:
	if s != 0 {
		goto y
	}
	R = 0
	if q == R {
		z = R
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	S = Fn5327(m, aZ, 8809297)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if S < 0 {
		e = f
		goto b
	}
	T = S
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn5327(m, a1, 8952340)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if U < 0 {
		e = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d + 28
	m.StepsLeft = b - 1
	W = Fn5296(m, a3, 1, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W < 0 {
		e = f
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = Fn5327(m, a5, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if X < 0 {
		e = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn5296(m, a7, 1, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if Y < 0 {
		e = f
		goto b
	}
	z = T + U + W + X + Y
z:
	if u == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Z = Fn5327(m, a9, 8949588)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Z < 0 {
		e = f
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = Fn5327(m, bb, u)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if aa < 0 {
		e = f
		goto b
	}
	e = z + Z + aa
	goto b
s:
	if u == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 8991557
	l = 0
	m.StepsLeft = b - 1
	aJ = Fn5530(m, l, l, l, aI, l, 25, 1, 3, l, l, l, l, l, 8515931, g - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = f
	goto b
y:
	if q == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	L = Fn5327(m, aR, 8949579)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L < 0 {
		e = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	N = d + 28
	m.StepsLeft = b - 1
	O = Fn5296(m, aT, 1, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 0 {
		e = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn5327(m, aV, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P < 0 {
		e = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn5296(m, aX, 1, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if Q < 0 {
		e = f
		goto b
	}
	T = L + O + P + Q
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 8992219
	o = 0
	m.StepsLeft = b - 1
	aP = Fn5530(m, o, o, o, aO, o, 25, 1, 3, o, o, o, o, o, 8515931, g+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = f
	goto b
B:
	e = z
	goto b
u:
	ad = 2
	goto v
}
func Fn18603(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if base.B2i32(l3|h == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if h == i {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	s = aW
	av = n
	K = l
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = bb
	j = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = 16 - aY
	av = a7
	K = a8
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
